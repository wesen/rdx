package rtk

import (
	"fmt"
	"strings"
)

func GetByDotPath(value interface{}, path string) (interface{}, bool) {
	if path == "" {
		return value, true
	}
	segments := strings.Split(path, ".")
	current := value
	for _, segment := range segments {
		if segment == "" {
			return nil, false
		}
		switch typed := current.(type) {
		case map[string]interface{}:
			next, ok := typed[segment]
			if !ok {
				return nil, false
			}
			current = next
		case []interface{}:
			return nil, false
		default:
			return nil, false
		}
	}
	return current, true
}

func FormatPath(path string) string {
	if path == "" {
		return "<root>"
	}
	return path
}

func RequirePath(value interface{}, path string) (interface{}, error) {
	result, ok := GetByDotPath(value, path)
	if !ok {
		return nil, fmt.Errorf("path not found: %s", path)
	}
	return result, nil
}
