package main

import (
	"context"
	stderrors "errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/rdx/pkg/rtk"
	"github.com/pkg/errors"
)

type tailRow struct {
	InstanceID       string
	ActionType       string
	Timestamp        string
	TimestampUnixMs  int64
	Action           interface{}
	ActionRaw        string
	ActionParseError string
	State            interface{}
	StateRaw         string
	StateParseError  string
}

func runSocketClusterTail(ctx context.Context, settings *TailSettings, gp middlewares.Processor) error {
	monitor, err := newSocketClusterMonitor(ctx, settings.Server)
	if err != nil {
		return err
	}
	defer monitor.Close()

	tailCtx := ctx
	var cancel context.CancelFunc
	if settings.TimeoutSeconds > 0 {
		tailCtx, cancel = context.WithTimeout(ctx, time.Duration(settings.TimeoutSeconds)*time.Second)
		defer cancel()
	}

	count := 0
	limit := settings.WaitForCount

	for {
		select {
		case <-tailCtx.Done():
			return handleTailDone(tailCtx)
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

			rowData := buildTailRow(settings.InstanceID, msg, settings.IncludeState)
			if err := gp.AddRow(ctx, rowData.ToRow()); err != nil {
				return err
			}
			count++
			if limit > 0 && count >= limit {
				return nil
			}
		}
	}
}

func runSocketClusterTailPlain(ctx context.Context, settings *TailSettings, writer io.Writer) error {
	monitor, err := newSocketClusterMonitor(ctx, settings.Server)
	if err != nil {
		return err
	}
	defer monitor.Close()

	if writer == nil {
		writer = os.Stdout
	}

	tailCtx := ctx
	var cancel context.CancelFunc
	if settings.TimeoutSeconds > 0 {
		tailCtx, cancel = context.WithTimeout(ctx, time.Duration(settings.TimeoutSeconds)*time.Second)
		defer cancel()
	}

	count := 0
	limit := settings.WaitForCount

	for {
		select {
		case <-tailCtx.Done():
			return handleTailDone(tailCtx)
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

			rowData := buildTailRow(settings.InstanceID, msg, settings.IncludeState)
			if err := writeTailRow(writer, rowData); err != nil {
				return err
			}
			count++
			if limit > 0 && count >= limit {
				return nil
			}
		}
	}
}

func buildTailRow(instanceID string, msg *rtk.SocketClusterRelayMessage, includeState bool) tailRow {
	timestamp := time.Now()
	actionValue, actionErr := msg.DecodeAction()
	actionType := actionTypeFromValue(actionValue)

	row := tailRow{
		InstanceID:      instanceID,
		ActionType:      actionType,
		Timestamp:       timestamp.Format(time.RFC3339),
		TimestampUnixMs: timestamp.UnixMilli(),
		Action:          actionValue,
	}

	if actionErr != nil {
		row.ActionRaw = fmt.Sprint(msg.Action)
		row.ActionParseError = actionErr.Error()
	}

	if includeState {
		stateValue, stateErr := msg.DecodePayload()
		if stateErr != nil {
			row.StateRaw = msg.Payload
			row.StateParseError = stateErr.Error()
		} else {
			row.State = stateValue
		}
	}

	return row
}

func (t tailRow) ToRow() types.Row {
	row := types.NewRow(
		types.MRP("instance_id", t.InstanceID),
		types.MRP("action_type", t.ActionType),
		types.MRP("timestamp", t.Timestamp),
		types.MRP("timestamp_unix_ms", t.TimestampUnixMs),
		types.MRP("action", t.Action),
	)
	if t.ActionParseError != "" {
		row.Set("action_raw", t.ActionRaw)
		row.Set("action_parse_error", t.ActionParseError)
	}
	if t.StateParseError != "" {
		row.Set("state_raw", t.StateRaw)
		row.Set("state_parse_error", t.StateParseError)
	} else if t.State != nil {
		row.Set("state", t.State)
	}
	return row
}

func writeTailRow(writer io.Writer, row tailRow) error {
	parts := []string{
		row.Timestamp,
		row.InstanceID,
		row.ActionType,
	}
	line := strings.TrimSpace(strings.Join(parts, " "))
	if line == "" {
		return nil
	}
	_, err := io.WriteString(writer, line+"\n")
	return errors.Wrap(err, "write tail output")
}

func handleTailDone(ctx context.Context) error {
	if stderrors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil
	}
	return ctx.Err()
}
