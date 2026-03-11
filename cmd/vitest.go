package cmd

import "github.com/spf13/cobra"

var vitestCmd = &cobra.Command{
	Use:                "vitest [args...]",
	Short:              "vitest with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("vitest", args)
	},
}

func init() {
	rootCmd.AddCommand(vitestCmd)
}
