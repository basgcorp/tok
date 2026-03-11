package cmd

import "github.com/spf13/cobra"

var nextCmd = &cobra.Command{
	Use:                "next [args...]",
	Short:              "Next.js with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("next", args)
	},
}

func init() {
	rootCmd.AddCommand(nextCmd)
}
