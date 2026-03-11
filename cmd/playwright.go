package cmd

import "github.com/spf13/cobra"

var playwrightCmd = &cobra.Command{
	Use:                "playwright [args...]",
	Short:              "Playwright with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("playwright", args)
	},
}

func init() {
	rootCmd.AddCommand(playwrightCmd)
}
