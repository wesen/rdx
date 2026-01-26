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

func buildSessionsCommands() (*SessionsListCommand, *SessionsLabelCommand, error) {
	listCmd, err := NewSessionsListCommand()
	if err != nil {
		return nil, nil, err
	}
	labelCmd, err := NewSessionsLabelCommand()
	if err != nil {
		return nil, nil, err
	}
	return listCmd, labelCmd, nil
}

func sessionsBaseFlags() []*parameters.ParameterDefinition {
	return []*parameters.ParameterDefinition{
		parameters.NewParameterDefinition(
			"server",
			parameters.ParameterTypeString,
			parameters.WithDefault(defaultServerURL),
			parameters.WithHelp("SocketCluster WebSocket server URL"),
			parameters.WithShortFlag("s"),
		),
		parameters.NewParameterDefinition(
			"timeout-seconds",
			parameters.ParameterTypeInteger,
			parameters.WithDefault(5),
			parameters.WithHelp("How long to wait for instance traffic"),
		),
	}
}

type SessionsListCommand struct {
	*cmds.CommandDescription
}

type SessionsListSettings struct {
	Server         string `glazed.parameter:"server"`
	TimeoutSeconds int    `glazed.parameter:"timeout-seconds"`
	App            string `glazed.parameter:"app"`
	InstancePrefix string `glazed.parameter:"instance-prefix"`
	Label          string `glazed.parameter:"label"`
}

func NewSessionsListCommand() (*SessionsListCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"sessions",
		cmds.WithShort("List active sessions"),
		cmds.WithLong("List known instances observed on the SocketCluster stream."),
		cmds.WithFlags(append(sessionsBaseFlags(),
			parameters.NewParameterDefinition(
				"app",
				parameters.ParameterTypeString,
				parameters.WithHelp("Filter by app name"),
			),
			parameters.NewParameterDefinition(
				"instance-prefix",
				parameters.ParameterTypeString,
				parameters.WithHelp("Filter by instance ID prefix"),
			),
			parameters.NewParameterDefinition(
				"label",
				parameters.ParameterTypeString,
				parameters.WithHelp("Filter by label"),
			),
		)...),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &SessionsListCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &SessionsListCommand{}

func (c *SessionsListCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &SessionsListSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runSessionsList(ctx, settings, gp)
}

type SessionsLabelCommand struct {
	*cmds.CommandDescription
}

type SessionsLabelSettings struct {
	InstanceID string `glazed.parameter:"instance-id"`
	Label      string `glazed.parameter:"label"`
}

func NewSessionsLabelCommand() (*SessionsLabelCommand, error) {
	glazedLayer, err := settings.NewGlazedParameterLayers()
	if err != nil {
		return nil, err
	}
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"label",
		cmds.WithShort("Label an instance"),
		cmds.WithLong("Set a persistent label for an instance ID."),
		cmds.WithArguments(
			parameters.NewParameterDefinition(
				"instance-id",
				parameters.ParameterTypeString,
				parameters.WithHelp("Instance ID to label"),
				parameters.WithRequired(true),
			),
			parameters.NewParameterDefinition(
				"label",
				parameters.ParameterTypeString,
				parameters.WithHelp("Label text"),
				parameters.WithRequired(true),
			),
		),
		cmds.WithLayersList(glazedLayer, commandLayer),
	)

	return &SessionsLabelCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.GlazeCommand = &SessionsLabelCommand{}

func (c *SessionsLabelCommand) RunIntoGlazeProcessor(ctx context.Context, parsedLayers *layers.ParsedLayers, gp middlewares.Processor) error {
	settings := &SessionsLabelSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runSessionsLabel(ctx, settings, gp)
}
