package main

import (
	"context"
	"reflect"

	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/layers"
	"github.com/go-go-golems/glazed/pkg/cmds/parameters"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/settings"
)

const defaultServerURL = "ws://localhost:8000/socketcluster/"

func buildCommands() ([]cmds.Command, error) {
	listCmd, err := NewListCommand()
	if err != nil {
		return nil, err
	}
	tailCmd, err := NewTailCommand()
	if err != nil {
		return nil, err
	}
	stateCmd, err := NewStateCommand()
	if err != nil {
		return nil, err
	}
	watchCmd, err := NewWatchCommand()
	if err != nil {
		return nil, err
	}
	debugCmd, err := NewDebugRawCommand()
	if err != nil {
		return nil, err
	}
	return []cmds.Command{listCmd, tailCmd, stateCmd, watchCmd, debugCmd}, nil
}

func baseFlags() []*parameters.ParameterDefinition {
	return []*parameters.ParameterDefinition{
		parameters.NewParameterDefinition(
			"server",
			parameters.ParameterTypeString,
			parameters.WithDefault(defaultServerURL),
			parameters.WithHelp("SocketCluster WebSocket server URL"),
			parameters.WithShortFlag("s"),
		),
		parameters.NewParameterDefinition(
			"token",
			parameters.ParameterTypeString,
			parameters.WithDefault(""),
			parameters.WithHelp("Optional auth token to include in requests"),
		),
	}
}

func timeoutFlag(defaultSeconds int) *parameters.ParameterDefinition {
	return parameters.NewParameterDefinition(
		"timeout-seconds",
		parameters.ParameterTypeInteger,
		parameters.WithDefault(defaultSeconds),
		parameters.WithHelp("Timeout in seconds for the initial response"),
		parameters.WithShortFlag("t"),
	)
}

type ListCommand struct {
	*cmds.CommandDescription
}

type ListSettings struct {
	Server         string `glazed.parameter:"server"`
	Token          string `glazed.parameter:"token"`
	TimeoutSeconds int    `glazed.parameter:"timeout-seconds"`
}

func NewListCommand() (*ListCommand, error) {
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
		cmds.WithShort("List active instances"),
		cmds.WithLong("List active app instances known by the DevTools server."),
		cmds.WithFlags(append(baseFlags(), timeoutFlag(5))...),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &ListCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &ListCommand{}

func (c *ListCommand) RunIntoGlazeProcessor(
	ctx context.Context,
	parsedLayers *layers.ParsedLayers,
	gp middlewares.Processor,
) error {
	settings := &ListSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runSocketClusterList(ctx, settings, gp)
}

type TailCommand struct {
	*cmds.CommandDescription
}

type TailSettings struct {
	Server               string `glazed.parameter:"server"`
	Token                string `glazed.parameter:"token"`
	InstanceID           string `glazed.parameter:"instance-id"`
	Select               string `glazed.parameter:"instance-select"`
	SelectTimeoutSeconds int    `glazed.parameter:"instance-select-timeout-seconds"`
	IncludeState         bool   `glazed.parameter:"include-state"`
	TimeoutSeconds       int    `glazed.parameter:"timeout-seconds"`
	WaitForCount         int    `glazed.parameter:"wait-for-count"`
}

func NewTailCommand() (*TailCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"tail",
		cmds.WithShort("Stream actions for an instance"),
		cmds.WithLong("Subscribe to an instance and stream action events as structured rows."),
		cmds.WithFlags(append(baseFlags(),
			parameters.NewParameterDefinition(
				"instance-select",
				parameters.ParameterTypeString,
				parameters.WithHelp("Select instance by id, label, or /regex/"),
			),
			parameters.NewParameterDefinition(
				"instance-select-timeout-seconds",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(5),
				parameters.WithHelp("How long to wait to resolve --instance-select"),
			),
			parameters.NewParameterDefinition(
				"include-state",
				parameters.ParameterTypeBool,
				parameters.WithDefault(false),
				parameters.WithHelp("Include the full state in each action row"),
			),
			parameters.NewParameterDefinition(
				"timeout-seconds",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(0),
				parameters.WithHelp("Stop after this many seconds (0 means no timeout)"),
			),
			parameters.NewParameterDefinition(
				"wait-for-count",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(0),
				parameters.WithHelp("Stop after receiving this many actions (0 means no limit)"),
			),
		)...),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"instance-id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Instance ID to subscribe to"),
				parameters.WithRequired(false),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &TailCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &TailCommand{}
var _ cmds.BareCommand = &TailCommand{}

func (c *TailCommand) RunIntoGlazeProcessor(
	ctx context.Context,
	parsedLayers *layers.ParsedLayers,
	gp middlewares.Processor,
) error {
	settings := &TailSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	if err := ensureSelector(settings.InstanceID, settings.Select); err != nil {
		return err
	}
	resolved, err := resolveInstanceID(ctx, settings.Server, settings.InstanceID, settings.Select, settings.SelectTimeoutSeconds)
	if err != nil {
		return err
	}
	settings.InstanceID = resolved
	return runSocketClusterTail(ctx, settings, gp)
}

func (c *TailCommand) Run(ctx context.Context, parsedLayers *layers.ParsedLayers) error {
	settings := &TailSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	if err := ensureSelector(settings.InstanceID, settings.Select); err != nil {
		return err
	}
	resolved, err := resolveInstanceID(ctx, settings.Server, settings.InstanceID, settings.Select, settings.SelectTimeoutSeconds)
	if err != nil {
		return err
	}
	settings.InstanceID = resolved
	return runSocketClusterTailPlain(ctx, settings, nil)
}

type StateCommand struct {
	*cmds.CommandDescription
}

type StateSettings struct {
	Server               string `glazed.parameter:"server"`
	Token                string `glazed.parameter:"token"`
	TimeoutSeconds       int    `glazed.parameter:"timeout-seconds"`
	InstanceID           string `glazed.parameter:"instance-id"`
	Select               string `glazed.parameter:"instance-select"`
	SelectTimeoutSeconds int    `glazed.parameter:"instance-select-timeout-seconds"`
	Path                 string `glazed.parameter:"path"`
}

func NewStateCommand() (*StateCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"state",
		cmds.WithShort("Print current state or a subpath"),
		cmds.WithLong("Fetch the latest state snapshot for an instance and optionally print a dot-path."),
		cmds.WithFlags(append(baseFlags(),
			parameters.NewParameterDefinition(
				"instance-select",
				parameters.ParameterTypeString,
				parameters.WithHelp("Select instance by id, label, or /regex/"),
			),
			parameters.NewParameterDefinition(
				"instance-select-timeout-seconds",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(5),
				parameters.WithHelp("How long to wait to resolve --instance-select"),
			),
			timeoutFlag(5),
		)...),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"instance-id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Instance ID to query"),
				parameters.WithRequired(false),
			),
			parameters.NewParameterDefinition(
				"path",
				parameters.ParameterTypeString,
				parameters.WithHelp("Optional dot path into the state"),
				parameters.WithDefault(""),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &StateCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &StateCommand{}

func (c *StateCommand) RunIntoGlazeProcessor(
	ctx context.Context,
	parsedLayers *layers.ParsedLayers,
	gp middlewares.Processor,
) error {
	settings := &StateSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	if err := ensureSelector(settings.InstanceID, settings.Select); err != nil {
		return err
	}
	resolved, err := resolveInstanceID(ctx, settings.Server, settings.InstanceID, settings.Select, settings.SelectTimeoutSeconds)
	if err != nil {
		return err
	}
	settings.InstanceID = resolved
	return runSocketClusterState(ctx, settings, gp)
}

type WatchCommand struct {
	*cmds.CommandDescription
}

type WatchSettings struct {
	Server               string `glazed.parameter:"server"`
	Token                string `glazed.parameter:"token"`
	InstanceID           string `glazed.parameter:"instance-id"`
	Select               string `glazed.parameter:"instance-select"`
	SelectTimeoutSeconds int    `glazed.parameter:"instance-select-timeout-seconds"`
	Path                 string `glazed.parameter:"path"`
	EmitInitial          bool   `glazed.parameter:"emit-initial"`
	AllowMissing         bool   `glazed.parameter:"allow-missing"`
}

func NewWatchCommand() (*WatchCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"watch",
		cmds.WithShort("Watch a state path for changes"),
		cmds.WithLong("Stream updates when a dot-path changes for an instance."),
		cmds.WithFlags(append(baseFlags(),
			parameters.NewParameterDefinition(
				"instance-select",
				parameters.ParameterTypeString,
				parameters.WithHelp("Select instance by id, label, or /regex/"),
			),
			parameters.NewParameterDefinition(
				"instance-select-timeout-seconds",
				parameters.ParameterTypeInteger,
				parameters.WithDefault(5),
				parameters.WithHelp("How long to wait to resolve --instance-select"),
			),
			parameters.NewParameterDefinition(
				"emit-initial",
				parameters.ParameterTypeBool,
				parameters.WithDefault(true),
				parameters.WithHelp("Emit the initial value before watching for changes"),
			),
			parameters.NewParameterDefinition(
				"allow-missing",
				parameters.ParameterTypeBool,
				parameters.WithDefault(true),
				parameters.WithHelp("Skip updates when the path is missing"),
			),
		)...),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"path",
				parameters.ParameterTypeString,
				parameters.WithHelp("Dot path into the state"),
				parameters.WithRequired(true),
			),
			parameters.NewParameterDefinition(
				"instance-id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Instance ID to watch (optional when using --instance-select)"),
				parameters.WithRequired(false),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &WatchCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &WatchCommand{}

func (c *WatchCommand) RunIntoGlazeProcessor(
	ctx context.Context,
	parsedLayers *layers.ParsedLayers,
	gp middlewares.Processor,
) error {
	settings := &WatchSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	if err := ensureSelector(settings.InstanceID, settings.Select); err != nil {
		return err
	}
	resolved, err := resolveInstanceID(ctx, settings.Server, settings.InstanceID, settings.Select, settings.SelectTimeoutSeconds)
	if err != nil {
		return err
	}
	settings.InstanceID = resolved
	return runSocketClusterWatch(ctx, settings, gp)
}

func valuesEqual(a, b interface{}) bool {
	return reflect.DeepEqual(a, b)
}
