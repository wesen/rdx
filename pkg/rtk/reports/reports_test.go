package reports

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeReportListResponse(t *testing.T) {
	path := filepath.Join("testdata", "report_list.json")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var response graphQLResponse
	if err := json.Unmarshal(content, &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	var data struct {
		Reports []Report `json:"reports"`
	}
	if err := json.Unmarshal(response.Data, &data); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if len(data.Reports) != 1 {
		t.Fatalf("expected 1 report, got %d", len(data.Reports))
	}
	if data.Reports[0].ID != "r1" {
		t.Fatalf("expected report id r1, got %q", data.Reports[0].ID)
	}
}

func TestReplayEventsFromPayloadLiftedState(t *testing.T) {
	payload := `{"actionsById":{"0":{"action":{"type":"@@INIT"},"timestamp":1000},"1":{"action":{"type":"INC"},"timestamp":2000}},"computedStates":[{"count":0},{"count":1}],"stagedActionIds":[0,1]}`
	events, err := ReplayEventsFromPayload(payload)
	if err != nil {
		t.Fatalf("replay payload: %v", err)
	}
	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}
	if events[0].EventType != "ACTION" || events[1].EventType != "STATE" {
		t.Fatalf("expected ACTION then STATE, got %s then %s", events[0].EventType, events[1].EventType)
	}
	if events[0].ActionType != "@@INIT" {
		t.Fatalf("expected @@INIT action, got %q", events[0].ActionType)
	}
	if events[2].ActionType != "INC" {
		t.Fatalf("expected INC action, got %q", events[2].ActionType)
	}
}

func TestReplayEventsFromPayloadList(t *testing.T) {
	payload := `[{"type":"PING"},{"type":"PONG"}]`
	events, err := ReplayEventsFromPayload(payload)
	if err != nil {
		t.Fatalf("replay payload: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].ActionType != "PING" || events[1].ActionType != "PONG" {
		t.Fatalf("unexpected action types: %q, %q", events[0].ActionType, events[1].ActionType)
	}
}
