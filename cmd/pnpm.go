package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var pnpmCmd = &cobra.Command{
	Use:                "pnpm <subcommand> [args...]",
	Short:              "pnpm with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "pnpm"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "pnpm-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "pnpm",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(pnpmCmd)
}
