package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var kubectlCmd = &cobra.Command{
	Use:                "kubectl <subcommand> [args...]",
	Short:              "kubectl operations with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "kubectl"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "kubectl-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "kubectl",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(kubectlCmd)
}
