package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

func main() {
	app := userapi.New()
	status := app.Status()

	rootCmd := &cobra.Command{
		Use:           "ws",
		Short:         "agent-ws workspace orchestrator CLI",
		Version:       status.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ws: %v\n", err)
		os.Exit(1)
	}
}
