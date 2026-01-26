package rtk

import (
	"encoding/json"
	"fmt"
)

type SocketClusterRelayMessage struct {
	Type       string      `json:"type"`
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	InstanceID string      `json:"instanceId"`
	Payload    string      `json:"payload"`
	Action     interface{} `json:"action"`
	IsExcess   *bool       `json:"isExcess,omitempty"`
	NextAction int         `json:"nextActionId,omitempty"`
}

func ParseSocketClusterRelayMessage(data interface{}) (*SocketClusterRelayMessage, error) {
	if data == nil {
		return nil, fmt.Errorf("empty socketcluster message")
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal socketcluster message: %w", err)
	}
	var msg SocketClusterRelayMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal socketcluster message: %w", err)
	}
	return &msg, nil
}

func (m *SocketClusterRelayMessage) EffectiveInstanceID() string {
	if m == nil {
		return ""
	}
	if m.InstanceID != "" {
		return m.InstanceID
	}
	return m.ID
}

func (m *SocketClusterRelayMessage) DecodePayload() (interface{}, error) {
	if m == nil || m.Payload == "" {
		return nil, nil
	}
	var value interface{}
	if err := json.Unmarshal([]byte(m.Payload), &value); err != nil {
		return nil, fmt.Errorf("decode payload: %w", err)
	}
	return value, nil
}

func (m *SocketClusterRelayMessage) DecodeAction() (interface{}, error) {
	if m == nil || m.Action == nil {
		return nil, nil
	}
	switch typed := m.Action.(type) {
	case string:
		if typed == "" {
			return nil, nil
		}
		var value interface{}
		if err := json.Unmarshal([]byte(typed), &value); err != nil {
			return nil, fmt.Errorf("decode action: %w", err)
		}
		return value, nil
	default:
		return typed, nil
	}
}
