package cmd

import "github.com/spf13/cobra"

var diffCmd = &cobra.Command{
	Use:                "diff [args...]",
	Short:              "Diff with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("diff", args)
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)
}
