package cmd

import "github.com/spf13/cobra"

var wgetCmd = &cobra.Command{
	Use:                "wget [args...]",
	Short:              "wget with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("wget", args)
	},
}

func init() {
	rootCmd.AddCommand(wgetCmd)
}
