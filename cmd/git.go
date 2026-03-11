package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var gitCmd = &cobra.Command{
	Use:                "git [flags] <subcommand> [args...]",
	Short:              "Git operations with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "git"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "git-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "git",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(gitCmd)
}
