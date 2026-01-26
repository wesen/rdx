package main

import (
	"fmt"
	"os"

	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/layers"
	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/go-go-golems/glazed/pkg/help"
	help_cmd "github.com/go-go-golems/glazed/pkg/help/cmd"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "rdx",
		Short: "RDX DevTools CLI",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return logging.InitLoggerFromCobra(cmd)
		},
	}

	_ = logging.AddLoggingLayerToRootCommand(rootCmd, "rdx")

	commands, err := buildCommands()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating commands: %v\n", err)
		os.Exit(1)
	}

	for _, cmd := range commands {
		options := []cli.CobraOption{
			cli.WithParserConfig(cli.CobraParserConfig{
				ShortHelpLayers: []string{layers.DefaultSlug},
				MiddlewaresFunc: cli.CobraCommandDefaultMiddlewares,
			}),
		}
		if _, ok := cmd.(cmds.BareCommand); ok {
			if _, ok := cmd.(cmds.GlazeCommand); ok {
				options = append(options, cli.WithDualMode(true))
			}
		}
		cobraCmd, err := cli.BuildCobraCommand(cmd, options...)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error building command: %v\n", err)
			os.Exit(1)
		}
		rootCmd.AddCommand(cobraCmd)
	}

	reportCommands, err := buildReportCommands()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating report commands: %v\n", err)
		os.Exit(1)
	}

	reportCmd := &cobra.Command{
		Use:   "report",
		Short: "Historical reports and sessions",
	}

	for _, cmd := range reportCommands {
		options := []cli.CobraOption{
			cli.WithParserConfig(cli.CobraParserConfig{
				ShortHelpLayers: []string{layers.DefaultSlug},
				MiddlewaresFunc: cli.CobraCommandDefaultMiddlewares,
			}),
		}
		if _, ok := cmd.(cmds.BareCommand); ok {
			if _, ok := cmd.(cmds.GlazeCommand); ok {
				options = append(options, cli.WithDualMode(true))
			}
		}
		cobraCmd, err := cli.BuildCobraCommand(cmd, options...)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error building report command: %v\n", err)
			os.Exit(1)
		}
		reportCmd.AddCommand(cobraCmd)
	}

	rootCmd.AddCommand(reportCmd)

	sessionsListCmd, sessionsLabelCmd, err := buildSessionsCommands()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating sessions commands: %v\n", err)
		os.Exit(1)
	}

	sessionsOptions := []cli.CobraOption{
		cli.WithParserConfig(cli.CobraParserConfig{
			ShortHelpLayers: []string{layers.DefaultSlug},
			MiddlewaresFunc: cli.CobraCommandDefaultMiddlewares,
		}),
	}
	sessionsCobraCmd, err := cli.BuildCobraCommand(sessionsListCmd, sessionsOptions...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building sessions command: %v\n", err)
		os.Exit(1)
	}

	labelCobraCmd, err := cli.BuildCobraCommand(sessionsLabelCmd, sessionsOptions...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building sessions label command: %v\n", err)
		os.Exit(1)
	}
	sessionsCobraCmd.AddCommand(labelCobraCmd)
	rootCmd.AddCommand(sessionsCobraCmd)

	helpSystem := help.NewHelpSystem()
	help_cmd.SetupCobraRootCommand(helpSystem, rootCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
