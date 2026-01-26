package main

import (
	"context"
	"strings"

	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/rdx/pkg/rtk/session_registry"
	"github.com/pkg/errors"
)

func runSessionsList(ctx context.Context, settings *SessionsListSettings, gp middlewares.Processor) error {
	sessions, err := collectSessions(ctx, settings.Server, settings.TimeoutSeconds)
	if err != nil {
		return err
	}
	labels, err := session_registry.LoadLabels()
	if err != nil {
		return err
	}
	sessions = session_registry.ApplyLabels(sessions, labels)

	appFilter := strings.TrimSpace(settings.App)
	prefixFilter := strings.TrimSpace(settings.InstancePrefix)
	labelFilter := strings.TrimSpace(settings.Label)

	for _, session := range sessions {
		if appFilter != "" && session.AppName != appFilter {
			continue
		}
		if prefixFilter != "" && !strings.HasPrefix(session.InstanceID, prefixFilter) {
			continue
		}
		if labelFilter != "" && session.Label != labelFilter {
			continue
		}

		row := types.NewRow(
			types.MRP("instance_id", session.InstanceID),
			types.MRP("app", session.AppName),
			types.MRP("label", session.Label),
			types.MRP("first_seen", session.FirstSeen.Format("2006-01-02T15:04:05Z07:00")),
			types.MRP("last_seen", session.LastSeen.Format("2006-01-02T15:04:05Z07:00")),
			types.MRP("last_seen_unix_ms", session.LastSeen.UnixMilli()),
			types.MRP("meta", session.Meta),
		)
		if err := gp.AddRow(ctx, row); err != nil {
			return err
		}
	}
	return nil
}

func runSessionsLabel(ctx context.Context, settings *SessionsLabelSettings, gp middlewares.Processor) error {
	labels, err := session_registry.LoadLabels()
	if err != nil {
		return err
	}
	labels[settings.InstanceID] = settings.Label
	path, err := session_registry.SaveLabels(labels)
	if err != nil {
		return err
	}

	row := types.NewRow(
		types.MRP("instance_id", settings.InstanceID),
		types.MRP("label", settings.Label),
		types.MRP("path", path),
	)
	return gp.AddRow(ctx, row)
}

func ensureSelector(instanceID string, selector string) error {
	if strings.TrimSpace(instanceID) == "" && strings.TrimSpace(selector) == "" {
		return errors.New("instance-id or --instance-select is required")
	}
	return nil
}
