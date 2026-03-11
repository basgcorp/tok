package cmd

import "github.com/spf13/cobra"

var wcCmd = &cobra.Command{
	Use:                "wc [args...]",
	Short:              "Word count with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("wc", args)
	},
}

func init() {
	rootCmd.AddCommand(wcCmd)
}
