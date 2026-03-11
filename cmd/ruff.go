package cmd

import "github.com/spf13/cobra"

var ruffCmd = &cobra.Command{
	Use:                "ruff [args...]",
	Short:              "Ruff linter with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("ruff", args)
	},
}

func init() {
	rootCmd.AddCommand(ruffCmd)
}
