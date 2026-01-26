package main

import (
	"context"
	"time"

	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/rdx/pkg/rtk"
	"github.com/pkg/errors"
)

type observedInstance struct {
	instanceID string
	app        string
	lastSeen   int64
	meta       map[string]interface{}
}

func runSocketClusterList(ctx context.Context, settings *ListSettings, gp middlewares.Processor) error {
	callCtx, cancel := socketClusterTimeout(ctx, settings.TimeoutSeconds)
	defer cancel()

	monitor, err := newSocketClusterMonitor(callCtx, settings.Server)
	if err != nil {
		return err
	}
	defer monitor.Close()

	instances := map[string]*observedInstance{}

	for {
		select {
		case <-callCtx.Done():
			if len(instances) == 0 {
				return errors.New("no instances observed before timeout")
			}
			for _, inst := range instances {
				lastSeen := time.UnixMilli(inst.lastSeen)
				row := types.NewRow(
					types.MRP("instance_id", inst.instanceID),
					types.MRP("app", inst.app),
					types.MRP("last_seen", lastSeen.Format(time.RFC3339)),
					types.MRP("last_seen_unix_ms", inst.lastSeen),
					types.MRP("meta", inst.meta),
				)
				if err := gp.AddRow(ctx, row); err != nil {
					return err
				}
			}
			return nil
		case msg := <-monitor.messages:
			if msg == nil {
				continue
			}
			id := msg.EffectiveInstanceID()
			if id == "" {
				continue
			}
			inst := instances[id]
			if inst == nil {
				inst = &observedInstance{
					instanceID: id,
					app:        msg.Name,
					meta: map[string]interface{}{
						"transport": "socketcluster",
						"id":        msg.ID,
						"name":      msg.Name,
						"type":      msg.Type,
					},
				}
				instances[id] = inst
			}
			if inst.app == "" && msg.Name != "" {
				inst.app = msg.Name
				inst.meta["name"] = msg.Name
			}
			inst.lastSeen = time.Now().UnixMilli()
		}
	}
}

func runSocketClusterTail(ctx context.Context, settings *TailSettings, gp middlewares.Processor) error {
	monitor, err := newSocketClusterMonitor(ctx, settings.Server)
	if err != nil {
		return err
	}
	defer monitor.Close()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-monitor.messages:
			if msg == nil {
				continue
			}
			if msg.Type != "ACTION" {
				continue
			}
			if msg.EffectiveInstanceID() != settings.InstanceID {
				continue
			}

			timestamp := time.Now()
			actionValue, actionErr := msg.DecodeAction()
			actionType := actionTypeFromValue(actionValue)

			row := types.NewRow(
				types.MRP("instance_id", settings.InstanceID),
				types.MRP("action_type", actionType),
				types.MRP("timestamp", timestamp.Format(time.RFC3339)),
				types.MRP("timestamp_unix_ms", timestamp.UnixMilli()),
				types.MRP("action", actionValue),
			)

			if actionErr != nil {
				row.Set("action_raw", msg.Action)
				row.Set("action_parse_error", actionErr.Error())
			}

			if settings.IncludeState {
				stateValue, stateErr := msg.DecodePayload()
				if stateErr != nil {
					row.Set("state_raw", msg.Payload)
					row.Set("state_parse_error", stateErr.Error())
				} else {
					row.Set("state", stateValue)
				}
			}

			if err := gp.AddRow(ctx, row); err != nil {
				return err
			}
		}
	}
}

func runSocketClusterState(ctx context.Context, settings *StateSettings, gp middlewares.Processor) error {
	callCtx, cancel := socketClusterTimeout(ctx, settings.TimeoutSeconds)
	defer cancel()

	monitor, err := newSocketClusterMonitor(callCtx, settings.Server)
	if err != nil {
		return err
	}
	defer monitor.Close()

	for {
		select {
		case <-callCtx.Done():
			return errors.New("no state received before timeout")
		case msg := <-monitor.messages:
			if msg == nil {
				continue
			}
			if msg.Type != "ACTION" && msg.Type != "STATE" {
				continue
			}
			if msg.EffectiveInstanceID() != settings.InstanceID {
				continue
			}
			stateValue, err := msg.DecodePayload()
			if err != nil {
				return errors.Wrap(err, "decode payload")
			}
			if stateValue == nil {
				return errors.New("empty payload for state")
			}
			value, err := rtk.RequirePath(stateValue, settings.Path)
			if err != nil {
				return errors.Wrap(err, "resolve state path")
			}

			ts := time.Now()
			row := types.NewRow(
				types.MRP("instance_id", settings.InstanceID),
				types.MRP("path", rtk.FormatPath(settings.Path)),
				types.MRP("value", value),
				types.MRP("timestamp", ts.Format(time.RFC3339)),
				types.MRP("timestamp_unix_ms", ts.UnixMilli()),
			)
			return gp.AddRow(ctx, row)
		}
	}
}

func runSocketClusterWatch(ctx context.Context, settings *WatchSettings, gp middlewares.Processor) error {
	monitor, err := newSocketClusterMonitor(ctx, settings.Server)
	if err != nil {
		return err
	}
	defer monitor.Close()

	var lastValue interface{}
	var haveValue bool

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-monitor.messages:
			if msg == nil {
				continue
			}
			if msg.Type != "ACTION" && msg.Type != "STATE" {
				continue
			}
			if msg.EffectiveInstanceID() != settings.InstanceID {
				continue
			}

			stateValue, err := msg.DecodePayload()
			if err != nil {
				return errors.Wrap(err, "decode payload")
			}
			if stateValue == nil {
				if settings.AllowMissing {
					continue
				}
				return errors.New("empty payload for state")
			}

			value, ok := rtk.GetByDotPath(stateValue, settings.Path)
			if !ok {
				if settings.AllowMissing {
					continue
				}
				return errors.New("path not found")
			}

			if !haveValue {
				lastValue = value
				haveValue = true
				if !settings.EmitInitial {
					continue
				}
			} else if valuesEqual(lastValue, value) {
				continue
			} else {
				lastValue = value
			}

			actionValue, _ := msg.DecodeAction()
			ts := time.Now()
			row := types.NewRow(
				types.MRP("instance_id", settings.InstanceID),
				types.MRP("path", settings.Path),
				types.MRP("value", value),
				types.MRP("action_type", actionTypeFromValue(actionValue)),
				types.MRP("timestamp", ts.Format(time.RFC3339)),
				types.MRP("timestamp_unix_ms", ts.UnixMilli()),
			)
			if err := gp.AddRow(ctx, row); err != nil {
				return err
			}
		}
	}
}

func actionTypeFromValue(action interface{}) string {
	if action == nil {
		return ""
	}
	if typed, ok := action.(map[string]interface{}); ok {
		if value, ok := typed["type"]; ok {
			if s, ok := value.(string); ok {
				return s
			}
		}
	}
	return ""
}
