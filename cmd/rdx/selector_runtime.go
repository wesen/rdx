package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-go-golems/rdx/pkg/rtk/session_registry"
	"github.com/pkg/errors"
)

func resolveInstanceID(ctx context.Context, server string, instanceID string, selector string, timeoutSeconds int) (string, error) {
	instanceID = strings.TrimSpace(instanceID)
	selector = strings.TrimSpace(selector)
	if instanceID != "" {
		return instanceID, nil
	}
	if selector == "" {
		return "", errors.New("instance-id or --instance-select is required")
	}

	labels, err := session_registry.LoadLabels()
	if err != nil {
		return "", err
	}
	labelMatches := session_registry.FindLabelMatches(labels, selector)
	if len(labelMatches) == 1 {
		return labelMatches[0], nil
	}
	if len(labelMatches) > 1 {
		return "", fmt.Errorf("selector %q matches multiple labels: %s", selector, strings.Join(labelMatches, ", "))
	}

	sessions, err := collectSessions(ctx, server, timeoutSeconds)
	if err != nil {
		return "", err
	}
	sessions = session_registry.ApplyLabels(sessions, labels)

	sel, err := session_registry.ParseSelector(selector)
	if err != nil {
		return "", errors.Wrap(err, "parse selector")
	}
	matches := session_registry.SelectSessions(sel, sessions)
	if len(matches) == 1 {
		return matches[0].InstanceID, nil
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("selector %q did not match any instances", selector)
	}

	ids := make([]string, 0, len(matches))
	for _, match := range matches {
		ids = append(ids, match.InstanceID)
	}
	return "", fmt.Errorf("selector %q matched multiple instances: %s", selector, strings.Join(ids, ", "))
}

func normalizeTimeoutSeconds(timeoutSeconds int) int {
	if timeoutSeconds <= 0 {
		return 5
	}
	return timeoutSeconds
}

func collectSessions(ctx context.Context, server string, timeoutSeconds int) ([]session_registry.Session, error) {
	callCtx, cancel := context.WithTimeout(ctx, time.Duration(normalizeTimeoutSeconds(timeoutSeconds))*time.Second)
	defer cancel()

	monitor, err := newSocketClusterMonitor(callCtx, server)
	if err != nil {
		return nil, err
	}
	defer monitor.Close()

	registry := session_registry.NewRegistry()

	for {
		select {
		case <-callCtx.Done():
			return registry.List(), nil
		case msg := <-monitor.messages:
			registry.Observe(msg, time.Now())
		}
	}
}
