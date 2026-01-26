package session_registry

import "testing"

func TestSelectSessionsExact(t *testing.T) {
	sessions := []Session{{InstanceID: "abc123"}, {InstanceID: "def456"}}
	sel, err := ParseSelector("abc123")
	if err != nil {
		t.Fatalf("parse selector: %v", err)
	}
	matches := SelectSessions(sel, sessions)
	if len(matches) != 1 || matches[0].InstanceID != "abc123" {
		t.Fatalf("expected abc123 match, got %+v", matches)
	}
}

func TestSelectSessionsLabel(t *testing.T) {
	sessions := []Session{{InstanceID: "abc123", Label: "api"}, {InstanceID: "def456"}}
	sel, err := ParseSelector("api")
	if err != nil {
		t.Fatalf("parse selector: %v", err)
	}
	matches := SelectSessions(sel, sessions)
	if len(matches) != 1 || matches[0].InstanceID != "abc123" {
		t.Fatalf("expected label match, got %+v", matches)
	}
}

func TestSelectSessionsPrefix(t *testing.T) {
	sessions := []Session{{InstanceID: "abc123"}, {InstanceID: "abc999"}}
	sel, err := ParseSelector("abc")
	if err != nil {
		t.Fatalf("parse selector: %v", err)
	}
	matches := SelectSessions(sel, sessions)
	if len(matches) != 2 {
		t.Fatalf("expected 2 prefix matches, got %d", len(matches))
	}
}

func TestSelectSessionsRegex(t *testing.T) {
	sessions := []Session{{InstanceID: "abc123"}, {InstanceID: "def456", AppName: "app"}}
	sel, err := ParseSelector("/def/")
	if err != nil {
		t.Fatalf("parse selector: %v", err)
	}
	matches := SelectSessions(sel, sessions)
	if len(matches) != 1 || matches[0].InstanceID != "def456" {
		t.Fatalf("expected regex match, got %+v", matches)
	}
}
