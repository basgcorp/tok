package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var dockerCmd = &cobra.Command{
	Use:                "docker <subcommand> [args...]",
	Short:              "Docker operations with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "docker"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "docker-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "docker",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(dockerCmd)
}
