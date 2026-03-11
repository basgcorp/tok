package cmd

import "github.com/spf13/cobra"

var grepCmd = &cobra.Command{
	Use:                "grep [args...]",
	Short:              "Search files with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("grep", args)
	},
}

func init() {
	rootCmd.AddCommand(grepCmd)
}
