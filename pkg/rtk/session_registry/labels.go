package session_registry

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

const labelsFileName = "labels.json"

func LabelsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil || configDir == "" {
		return filepath.Join(".rdx", labelsFileName), nil
	}
	return filepath.Join(configDir, "rdx", labelsFileName), nil
}

func LoadLabels() (map[string]string, error) {
	path, err := LabelsPath()
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, errors.Wrap(err, "read labels")
	}
	labels := map[string]string{}
	if len(content) == 0 {
		return labels, nil
	}
	if err := json.Unmarshal(content, &labels); err != nil {
		return nil, errors.Wrap(err, "parse labels")
	}
	return labels, nil
}

func SaveLabels(labels map[string]string) (string, error) {
	path, err := LabelsPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", errors.Wrap(err, "create labels dir")
	}
	payload, err := json.MarshalIndent(labels, "", "  ")
	if err != nil {
		return "", errors.Wrap(err, "marshal labels")
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return "", errors.Wrap(err, "write labels")
	}
	return path, nil
}

func FindLabelMatches(labels map[string]string, selector string) []string {
	matches := []string{}
	if selector == "" {
		return matches
	}
	for instanceID, label := range labels {
		if label == selector {
			matches = append(matches, instanceID)
		}
	}
	return matches
}
