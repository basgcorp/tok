package cmd

import "github.com/spf13/cobra"

var golangciCmd = &cobra.Command{
	Use:                "golangci [args...]",
	Short:              "golangci-lint with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("golangci-lint", args)
	},
}

func init() {
	rootCmd.AddCommand(golangciCmd)
}
