package cmd

import (
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var goCmd = &cobra.Command{
	Use:                "go-cmd <subcommand> [args...]",
	Aliases:            []string{"go"},
	Short:              "Go operations with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		filterName := "go"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				filterName = "go-" + a
				break
			}
		}
		runner.Run(runner.Opts{
			Command:    "go",
			Args:       args,
			FilterName: filterName,
		})
	},
}

func init() {
	rootCmd.AddCommand(goCmd)
}
