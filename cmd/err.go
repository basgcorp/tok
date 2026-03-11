package cmd

import (
	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var errCmd = &cobra.Command{
	Use:                "err <command> [args...]",
	Short:              "Run a command and filter to errors/warnings only",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			return
		}
		runner.Run(runner.Opts{
			Command:    args[0],
			Args:       args[1:],
			FilterName: "err",
		})
	},
}

func init() {
	rootCmd.AddCommand(errCmd)
}
