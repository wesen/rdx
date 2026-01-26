package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/rdx/pkg/rtk/reports"
	"github.com/pkg/errors"
)

func runReportList(ctx context.Context, settings *ReportListSettings, gp middlewares.Processor) error {
	client := reports.NewClient(settings.Server, nil)
	reportList, err := client.ListReports(ctx)
	if err != nil {
		return err
	}

	since, err := parseOptionalTime(settings.Since)
	if err != nil {
		return err
	}
	until, err := parseOptionalTime(settings.Until)
	if err != nil {
		return err
	}

	filtered := reports.FilterReports(reportList, reports.ReportFilter{
		Type:        settings.Type,
		InstanceID:  settings.InstanceID,
		Since:       since,
		Until:       until,
		Limit:       settings.Limit,
		Offset:      settings.Offset,
		NewestFirst: true,
	})

	for _, report := range filtered {
		row := types.NewRow(
			types.MRP("id", report.ID),
			types.MRP("type", report.Type),
			types.MRP("title", report.Title),
			types.MRP("instance_id", report.InstanceID),
			types.MRP("added", report.Added),
			types.MRP("user", report.User),
			types.MRP("app_id", report.AppID),
			types.MRP("meta", report.Meta),
		)
		if added, err := reports.ParseReportTime(report.Added); err == nil {
			row.Set("added_unix_ms", added.UnixMilli())
		}
		if err := gp.AddRow(ctx, row); err != nil {
			return err
		}
	}
	return nil
}

func runReportShow(ctx context.Context, settings *ReportShowSettings, gp middlewares.Processor) error {
	client := reports.NewClient(settings.Server, nil)
	report, err := client.GetReport(ctx, settings.ID)
	if err != nil {
		return err
	}

	row := types.NewRow(
		types.MRP("id", report.ID),
		types.MRP("type", report.Type),
		types.MRP("title", report.Title),
		types.MRP("description", report.Description),
		types.MRP("preloaded_state", report.PreloadedState),
		types.MRP("screenshot", report.Screenshot),
		types.MRP("user_agent", report.UserAgent),
		types.MRP("version", report.Version),
		types.MRP("user_id", report.UserID),
		types.MRP("user", report.User),
		types.MRP("meta", report.Meta),
		types.MRP("exception", report.Exception),
		types.MRP("instance_id", report.InstanceID),
		types.MRP("added", report.Added),
		types.MRP("app_id", report.AppID),
	)
	if added, err := reports.ParseReportTime(report.Added); err == nil {
		row.Set("added_unix_ms", added.UnixMilli())
	}

	actionValue, actionErr := reports.DecodeJSONString(report.Action)
	if actionErr != nil {
		row.Set("action_raw", report.Action)
		row.Set("action_parse_error", actionErr.Error())
	} else {
		row.Set("action", actionValue)
		row.Set("action_type", reports.ActionTypeFromValue(actionValue))
	}

	payloadValue, payloadErr := reports.DecodeJSONString(report.Payload)
	if payloadErr != nil {
		row.Set("payload_raw", report.Payload)
		row.Set("payload_parse_error", payloadErr.Error())
	} else {
		row.Set("payload", payloadValue)
	}

	return gp.AddRow(ctx, row)
}

func runReportExport(ctx context.Context, settings *ReportExportSettings, gp middlewares.Processor) error {
	if strings.TrimSpace(settings.Out) == "" {
		return errors.New("output path is required")
	}
	client := reports.NewClient(settings.Server, nil)
	report, err := client.GetReport(ctx, settings.ID)
	if err != nil {
		return err
	}

	format := strings.ToLower(strings.TrimSpace(settings.Format))
	var rows int

	switch format {
	case "json":
		payload, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return errors.Wrap(err, "marshal report")
		}
		if err := os.WriteFile(settings.Out, payload, 0o644); err != nil {
			return errors.Wrap(err, "write report")
		}
		rows = 1
	case "jsonl":
		events, err := reports.ReplayEventsFromReport(report)
		if err != nil {
			return err
		}
		file, err := os.Create(settings.Out)
		if err != nil {
			return errors.Wrap(err, "create output file")
		}
		defer file.Close()
		enc := json.NewEncoder(file)
		for idx, event := range events {
			record := reportReplayRecord(report, event, idx)
			if err := enc.Encode(record); err != nil {
				return errors.Wrap(err, "write replay record")
			}
			rows++
		}
	default:
		return fmt.Errorf("unsupported format %q", format)
	}

	row := types.NewRow(
		types.MRP("report_id", report.ID),
		types.MRP("path", settings.Out),
		types.MRP("format", format),
		types.MRP("rows", rows),
	)
	return gp.AddRow(ctx, row)
}

func runReportReplay(ctx context.Context, settings *ReportReplaySettings, gp middlewares.Processor) error {
	client := reports.NewClient(settings.Server, nil)
	report, err := client.GetReport(ctx, settings.ID)
	if err != nil {
		return err
	}

	events, err := reports.ReplayEventsFromReport(report)
	if err != nil {
		return err
	}
	events = filterReplayEvents(events, settings.StartAt)

	speed := settings.Speed
	if speed <= 0 {
		speed = 1.0
	}
	var lastTimestamp *time.Time

	for idx, event := range events {
		if event.EventType == "ACTION" && event.ActionTimestamp != nil && speed > 0 {
			if lastTimestamp != nil {
				delta := event.ActionTimestamp.Sub(*lastTimestamp)
				if delta > 0 {
					sleep := time.Duration(float64(delta) / speed)
					if sleep > 0 {
						select {
						case <-ctx.Done():
							return ctx.Err()
						case <-time.After(sleep):
						}
					}
				}
			}
			lastTimestamp = event.ActionTimestamp
		}

		row := types.NewRowFromMap(reportReplayRecord(report, event, idx))
		if err := gp.AddRow(ctx, row); err != nil {
			return err
		}
	}

	return nil
}

func runReportGraphiQL(ctx context.Context, settings *ReportGraphiQLSettings, gp middlewares.Processor) error {
	client := reports.NewClient(settings.Server, nil)
	url := client.GraphiQLURL()
	opened := false
	if settings.Open {
		if err := openBrowser(ctx, url); err != nil {
			return err
		}
		opened = true
	}
	row := types.NewRow(
		types.MRP("url", url),
		types.MRP("opened", opened),
	)
	return gp.AddRow(ctx, row)
}

func parseOptionalTime(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	t, err := reports.ParseReportTime(value)
	if err != nil {
		return nil, errors.Wrap(err, "parse timestamp")
	}
	return &t, nil
}

func filterReplayEvents(events []reports.ReplayEvent, startAt int) []reports.ReplayEvent {
	if startAt <= 0 {
		return events
	}
	filtered := make([]reports.ReplayEvent, 0, len(events))
	actionIndex := -1
	for _, event := range events {
		if event.EventType == "ACTION" {
			actionIndex++
		}
		if actionIndex >= startAt {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func reportReplayRecord(report *reports.Report, event reports.ReplayEvent, sequence int) map[types.FieldName]types.GenericCellValue {
	row := map[types.FieldName]types.GenericCellValue{
		"sequence":     sequence,
		"event_type":   event.EventType,
		"report_id":    report.ID,
		"report_type":  report.Type,
		"instance_id":  report.InstanceID,
		"report_added": report.Added,
	}
	if event.ActionID != nil {
		row["action_id"] = *event.ActionID
	}
	if event.StateIndex != nil {
		row["state_index"] = *event.StateIndex
	}
	if event.ActionType != "" {
		row["action_type"] = event.ActionType
	}
	if event.Action != nil {
		row["action"] = event.Action
	}
	if event.State != nil {
		row["state"] = event.State
	}
	if event.ActionTimestamp != nil {
		row["action_timestamp"] = event.ActionTimestamp.Format(time.RFC3339Nano)
	}
	if event.ActionTimestampUnixMs != nil {
		row["action_timestamp_unix_ms"] = *event.ActionTimestampUnixMs
	}
	return row
}

func openBrowser(ctx context.Context, url string) error {
	var command string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		command = "open"
		args = []string{url}
	case "windows":
		command = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		command = "xdg-open"
		args = []string{url}
	}

	if _, err := exec.LookPath(command); err != nil {
		return errors.Wrap(err, "browser launcher not found")
	}

	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = filepath.Dir(".")
	if err := cmd.Start(); err != nil {
		return errors.Wrap(err, "start browser")
	}
	return nil
}
