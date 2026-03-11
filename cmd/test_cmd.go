package cmd

import (
	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:                "test <command> [args...]",
	Short:              "Run a test command and filter to failures/errors",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			return
		}
		runner.Run(runner.Opts{
			Command:    args[0],
			Args:       args[1:],
			FilterName: "test",
		})
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
}
