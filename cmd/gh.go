package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var ghCmd = &cobra.Command{
	Use:                "gh <subcommand> [args...]",
	Short:              "GitHub CLI with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "gh"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "gh-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "gh",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(ghCmd)
}
