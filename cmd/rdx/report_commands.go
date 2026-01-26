package main

import (
	"context"

	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/layers"
	"github.com/go-go-golems/glazed/pkg/cmds/parameters"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/settings"
)

const defaultReportServerURL = "http://localhost:8000"

func reportBaseFlags() []*parameters.ParameterDefinition {
	return []*parameters.ParameterDefinition{
		parameters.NewParameterDefinition(
			"server",
			parameters.ParameterTypeString,
			parameters.WithDefault(defaultReportServerURL),
			parameters.WithHelp("HTTP base URL for the report GraphQL server"),
			parameters.WithShortFlag("s"),
		),
	}
}

func buildReportCommands() ([]cmds.Command, error) {
	listCmd, err := NewReportListCommand()
	if err != nil {
		return nil, err
	}
	showCmd, err := NewReportShowCommand()
	if err != nil {
		return nil, err
	}
	exportCmd, err := NewReportExportCommand()
	if err != nil {
		return nil, err
	}
	replayCmd, err := NewReportReplayCommand()
	if err != nil {
		return nil, err
	}
	graphiqlCmd, err := NewReportGraphiQLCommand()
	if err != nil {
		return nil, err
	}
	return []cmds.Command{listCmd, showCmd, exportCmd, replayCmd, graphiqlCmd}, nil
}

type ReportListCommand struct {
	*cmds.CommandDescription
}

type ReportListSettings struct {
	Server     string `glazed.parameter:"server"`
	Type       string `glazed.parameter:"type"`
	InstanceID string `glazed.parameter:"instance-id"`
	Since      string `glazed.parameter:"since"`
	Until      string `glazed.parameter:"until"`
	Limit      int    `glazed.parameter:"limit"`
	Offset     int    `glazed.parameter:"offset"`
}

func NewReportListCommand() (*ReportListCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"list",
		cmds.WithShort("List stored reports"),
		cmds.WithLong("List historical reports stored by the remotedev server."),
		cmds.WithFlags(append(reportBaseFlags(),
			parameters.NewParameterDefinition(
				"type",
				parameters.ParameterTypeChoice,
				parameters.WithChoices("STATE", "ACTION", "STATES", "ACTIONS"),
				parameters.WithHelp("Filter by report type"),
			),
			parameters.NewParameterDefinition(
				"instance-id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Filter by instance ID"),
			),
			parameters.NewParameterDefinition(
				"since",
				parameters.ParameterTypeString,
				parameters.WithHelp("Filter reports added after this RFC3339 timestamp"),
			),
			parameters.NewParameterDefinition(
				"until",
				parameters.ParameterTypeString,
				parameters.WithHelp("Filter reports added before this RFC3339 timestamp"),
			),
			parameters.NewParameterDefinition(
				"limit",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(0),
				parameters.WithHelp("Limit number of reports (0 means no limit)"),
			),
			parameters.NewParameterDefinition(
				"offset",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(0),
				parameters.WithHelp("Skip the first N reports"),
			),
		)...),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &ReportListCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &ReportListCommand{}

func (c *ReportListCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &ReportListSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runReportList(ctx, settings, gp)
}

type ReportShowCommand struct {
	*cmds.CommandDescription
}

type ReportShowSettings struct {
	Server string `glazed.parameter:"server"`
	ID     string `glazed.parameter:"id"`
}

func NewReportShowCommand() (*ReportShowCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"show",
		cmds.WithShort("Show report details"),
		cmds.WithLong("Fetch a single report by id and show all fields."),
		cmds.WithFlags(reportBaseFlags()...),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Report ID"),
				parameters.WithRequired(true),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &ReportShowCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &ReportShowCommand{}

func (c *ReportShowCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &ReportShowSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runReportShow(ctx, settings, gp)
}

type ReportExportCommand struct {
	*cmds.CommandDescription
}

type ReportExportSettings struct {
	Server string `glazed.parameter:"server"`
	ID     string `glazed.parameter:"id"`
	Format string `glazed.parameter:"format"`
	Out    string `glazed.parameter:"out"`
}

func NewReportExportCommand() (*ReportExportCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"export",
		cmds.WithShort("Export report to a file"),
		cmds.WithLong("Export a report to JSON or JSONL."),
		cmds.WithFlags(append(reportBaseFlags(),
			parameters.NewParameterDefinition(
				"format",
				parameters.ParameterTypeChoice,
				parameters.WithChoices("json", "jsonl"),
				parameters.WithDefault("json"),
				parameters.WithHelp("Export format"),
			),
			parameters.NewParameterDefinition(
				"out",
				parameters.ParameterTypeString,
				parameters.WithHelp("Output file path"),
				parameters.WithRequired(true),
			),
		)...),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Report ID"),
				parameters.WithRequired(true),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &ReportExportCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &ReportExportCommand{}

func (c *ReportExportCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &ReportExportSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runReportExport(ctx, settings, gp)
}

type ReportReplayCommand struct {
	*cmds.CommandDescription
}

type ReportReplaySettings struct {
	Server  string  `glazed.parameter:"server"`
	ID      string  `glazed.parameter:"id"`
	Speed   float64 `glazed.parameter:"speed"`
	StartAt int     `glazed.parameter:"start-at"`
}

func NewReportReplayCommand() (*ReportReplayCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"replay",
		cmds.WithShort("Replay report payload"),
		cmds.WithLong("Replay report payload into ACTION/STATE rows."),
		cmds.WithFlags(append(reportBaseFlags(),
			parameters.NewParameterDefinition(
				"speed",
				parameters.ParameterTypeFloat,
				parameters.WithDefault(1.0),
				parameters.WithHelp("Replay speed multiplier (requires timestamps)"),
			),
			parameters.NewParameterDefinition(
				"start-at",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(0),
				parameters.WithHelp("Action index to start at"),
			),
		)...),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Report ID"),
				parameters.WithRequired(true),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &ReportReplayCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &ReportReplayCommand{}

func (c *ReportReplayCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &ReportReplaySettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runReportReplay(ctx, settings, gp)
}

type ReportGraphiQLCommand struct {
	*cmds.CommandDescription
}

type ReportGraphiQLSettings struct {
	Server string `glazed.parameter:"server"`
	Open   bool   `glazed.parameter:"open"`
}

func NewReportGraphiQLCommand() (*ReportGraphiQLCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"graphiql",
		cmds.WithShort("Show GraphiQL URL"),
		cmds.WithLong("Return the GraphiQL URL and optionally open it in a browser."),
		cmds.WithFlags(append(reportBaseFlags(),
			parameters.NewParameterDefinition(
				"open",
				parameters.ParameterTypeBool,
				parameters.WithDefault(false),
				parameters.WithHelp("Open the GraphiQL URL in the default browser"),
			),
		)...),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &ReportGraphiQLCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &ReportGraphiQLCommand{}

func (c *ReportGraphiQLCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &ReportGraphiQLSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runReportGraphiQL(ctx, settings, gp)
}
