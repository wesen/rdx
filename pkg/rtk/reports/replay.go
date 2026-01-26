package reports

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/pkg/errors"
)

type ReplayEvent struct {
	EventType             string
	ActionID              *int
	StateIndex            *int
	Action                interface{}
	State                 interface{}
	ActionType            string
	ActionTimestamp       *time.Time
	ActionTimestampUnixMs *int64
}

func ReplayEventsFromReport(report *Report) ([]ReplayEvent, error) {
	if report == nil {
		return nil, errors.New("report is nil")
	}
	return ReplayEventsFromPayload(report.Payload)
}

func ReplayEventsFromPayload(payload string) ([]ReplayEvent, error) {
	value, err := DecodeJSONString(payload)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, errors.New("empty payload")
	}

	switch typed := value.(type) {
	case map[string]interface{}:
		if isLiftedStatePayload(typed) {
			return replayLiftedState(typed)
		}
	case []interface{}:
		return replayActionList(typed), nil
	}

	return nil, errors.New("unsupported payload shape for replay")
}

func isLiftedStatePayload(payload map[string]interface{}) bool {
	_, hasActions := payload["actionsById"]
	_, hasStates := payload["computedStates"]
	return hasActions && hasStates
}

type liftedActionEntry struct {
	Action    interface{} `json:"action"`
	Timestamp interface{} `json:"timestamp"`
}

func replayLiftedState(payload map[string]interface{}) ([]ReplayEvent, error) {
	actionsByIDRaw, ok := payload["actionsById"]
	if !ok {
		return nil, errors.New("missing actionsById")
	}
	computedStates, ok := payload["computedStates"].([]interface{})
	if !ok {
		return nil, errors.New("computedStates is not an array")
	}

	actionMap := map[int]liftedActionEntry{}
	switch typed := actionsByIDRaw.(type) {
	case map[string]interface{}:
		for key, value := range typed {
			id, err := strconv.Atoi(key)
			if err != nil {
				continue
			}
			entry := liftedActionEntry{Action: value}
			if m, ok := value.(map[string]interface{}); ok {
				if action, ok := m["action"]; ok {
					entry.Action = action
				}
				if ts, ok := m["timestamp"]; ok {
					entry.Timestamp = ts
				}
			}
			actionMap[id] = entry
		}
	case map[string]json.RawMessage:
		for key, value := range typed {
			id, err := strconv.Atoi(key)
			if err != nil {
				continue
			}
			var entry liftedActionEntry
			if err := json.Unmarshal(value, &entry); err != nil {
				continue
			}
			if entry.Action == nil {
				var fallback interface{}
				if err := json.Unmarshal(value, &fallback); err == nil {
					entry.Action = fallback
				}
			}
			actionMap[id] = entry
		}
	default:
		return nil, fmt.Errorf("unexpected actionsById type %T", actionsByIDRaw)
	}

	stagedIDs := extractStagedActionIDs(payload)
	if len(stagedIDs) == 0 {
		for id := range actionMap {
			stagedIDs = append(stagedIDs, id)
		}
		sort.Ints(stagedIDs)
	}

	events := make([]ReplayEvent, 0, len(stagedIDs)*2)
	for idx, actionID := range stagedIDs {
		entry, ok := actionMap[actionID]
		if !ok {
			continue
		}
		actionIDCopy := actionID
		stateIndex := idx
		if stateIndex >= len(computedStates) {
			stateIndex = len(computedStates) - 1
		}
		actionEvent := ReplayEvent{
			EventType:  "ACTION",
			ActionID:   &actionIDCopy,
			Action:     entry.Action,
			ActionType: ActionTypeFromValue(entry.Action),
		}
		if ts, unixMs := parseActionTimestamp(entry.Timestamp); ts != nil {
			actionEvent.ActionTimestamp = ts
			actionEvent.ActionTimestampUnixMs = unixMs
		}
		events = append(events, actionEvent)

		stateIndexCopy := stateIndex
		stateEvent := ReplayEvent{
			EventType:  "STATE",
			StateIndex: &stateIndexCopy,
			State:      computedStates[stateIndex],
		}
		events = append(events, stateEvent)
	}

	return events, nil
}

func extractStagedActionIDs(payload map[string]interface{}) []int {
	raw, ok := payload["stagedActionIds"]
	if !ok {
		return nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	ids := make([]int, 0, len(items))
	for _, item := range items {
		if id, ok := coerceInt(item); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func replayActionList(actions []interface{}) []ReplayEvent {
	events := make([]ReplayEvent, 0, len(actions))
	for idx, action := range actions {
		idxCopy := idx
		events = append(events, ReplayEvent{
			EventType:  "ACTION",
			ActionID:   &idxCopy,
			Action:     action,
			ActionType: ActionTypeFromValue(action),
		})
	}
	return events
}

func coerceInt(value interface{}) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		return int(typed), true
	case float64:
		return int(typed), true
	case json.Number:
		if i, err := typed.Int64(); err == nil {
			return int(i), true
		}
	}
	return 0, false
}

func parseActionTimestamp(value interface{}) (*time.Time, *int64) {
	if value == nil {
		return nil, nil
	}
	switch typed := value.(type) {
	case string:
		if t, err := time.Parse(time.RFC3339Nano, typed); err == nil {
			unixMs := t.UnixMilli()
			return &t, &unixMs
		}
	case float64:
		return parseActionTimestampFloat(typed)
	case int64:
		return parseActionTimestampFloat(float64(typed))
	case int:
		return parseActionTimestampFloat(float64(typed))
	case json.Number:
		if f, err := typed.Float64(); err == nil {
			return parseActionTimestampFloat(f)
		}
	}
	return nil, nil
}

func parseActionTimestampFloat(value float64) (*time.Time, *int64) {
	if value <= 0 {
		return nil, nil
	}
	var unixMs int64
	if value > 1e12 {
		unixMs = int64(value)
	} else {
		unixMs = int64(value * 1000)
	}
	t := time.UnixMilli(unixMs)
	return &t, &unixMs
}
