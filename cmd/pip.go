package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var pipCmd = &cobra.Command{
	Use:                "pip <subcommand> [args...]",
	Short:              "pip with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "pip"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "pip-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "pip",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(pipCmd)
}
