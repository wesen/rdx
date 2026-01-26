package main

import (
	"context"

	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/layers"
	"github.com/go-go-golems/glazed/pkg/cmds/parameters"
)

type DebugRawCommand struct {
	*cmds.CommandDescription
}

type DebugRawSettings struct {
	Server         string `glazed.parameter:"server"`
	TimeoutSeconds int    `glazed.parameter:"timeout-seconds"`
	WaitForCount   int    `glazed.parameter:"wait-for-count"`
	Channel        string `glazed.parameter:"channel"`
	NoSubscribe    bool   `glazed.parameter:"no-subscribe"`
	YamlOutput     bool   `glazed.parameter:"yaml"`
	NoDecodeJSON   bool   `glazed.parameter:"no-decode-payload"`
	FilterPayload  bool   `glazed.parameter:"filter-payload"`
}

func NewDebugRawCommand() (*DebugRawCommand, error) {
	commandLayer, err := cli.NewCommandSettingsLayer()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"debug-raw",
		cmds.WithShort("Print raw SocketCluster frames"),
		cmds.WithLong("Connect to the SocketCluster server and print raw frames to stdout for debugging."),
		cmds.WithFlags(append(baseFlags(),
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
				parameters.WithHelp("Stop after receiving this many frames (0 means no limit)"),
			),
			parameters.NewParameterDefinition(
				"channel",
				parameters.ParameterTypeString,
				parameters.WithDefault("log"),
				parameters.WithHelp("Channel to subscribe to"),
			),
			parameters.NewParameterDefinition(
				"no-subscribe",
				parameters.ParameterTypeBool,
				parameters.WithDefault(false),
				parameters.WithHelp("Do not login/subscribe; just print raw frames"),
			),
			parameters.NewParameterDefinition(
				"yaml",
				parameters.ParameterTypeBool,
				parameters.WithDefault(false),
				parameters.WithHelp("Emit YAML documents (decode top-level JSON when possible)"),
			),
			parameters.NewParameterDefinition(
				"no-decode-payload",
				parameters.ParameterTypeBool,
				parameters.WithDefault(false),
				parameters.WithHelp("Disable JSON decoding for embedded payload/app strings"),
			),
			parameters.NewParameterDefinition(
				"filter-payload",
				parameters.ParameterTypeBool,
				parameters.WithDefault(true),
				parameters.WithHelp("Omit payload fields in YAML output"),
			),
		)...),
		cmds.WithLayersList(commandLayer),
	)

	return &DebugRawCommand{CommandDescription: cmdDesc}, nil
}

var _ cmds.BareCommand = &DebugRawCommand{}

func (c *DebugRawCommand) Run(ctx context.Context, parsedLayers *layers.ParsedLayers) error {
	settings := &DebugRawSettings{}
	if err := parsedLayers.InitializeStruct(layers.DefaultSlug, settings); err != nil {
		return err
	}
	return runDebugRaw(ctx, settings)
}
