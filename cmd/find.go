package cmd

import "github.com/spf13/cobra"

var findCmd = &cobra.Command{
	Use:                "find [args...]",
	Short:              "Find files with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("find", args)
	},
}

func init() {
	rootCmd.AddCommand(findCmd)
}
