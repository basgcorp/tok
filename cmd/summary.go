package cmd

import (
	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var summaryCmd = &cobra.Command{
	Use:                "summary <command> [args...]",
	Short:              "Run a command and show a heuristic summary",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			return
		}
		runner.Run(runner.Opts{
			Command:    args[0],
			Args:       args[1:],
			FilterName: "summary",
		})
	},
}

func init() {
	rootCmd.AddCommand(summaryCmd)
}
