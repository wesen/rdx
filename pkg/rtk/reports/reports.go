package reports

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/pkg/errors"
)

const reportFields = "id type title description action payload preloadedState screenshot userAgent version userId user meta exception instanceId added appId"

type Report struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Action         string `json:"action"`
	Payload        string `json:"payload"`
	PreloadedState string `json:"preloadedState"`
	Screenshot     string `json:"screenshot"`
	UserAgent      string `json:"userAgent"`
	Version        string `json:"version"`
	UserID         string `json:"userId"`
	User           string `json:"user"`
	Meta           string `json:"meta"`
	Exception      string `json:"exception"`
	InstanceID     string `json:"instanceId"`
	Added          string `json:"added"`
	AppID          string `json:"appId"`
}

func ParseReportTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("empty timestamp")
	}
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, value)
}

func DecodeJSONString(raw string) (interface{}, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var value interface{}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, errors.Wrap(err, "decode json string")
	}
	return value, nil
}

func ActionTypeFromValue(action interface{}) string {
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
