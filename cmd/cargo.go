package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var cargoCmd = &cobra.Command{
	Use:                "cargo <subcommand> [args...]",
	Short:              "Cargo (Rust) operations with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "cargo"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "cargo-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "cargo",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(cargoCmd)
}
