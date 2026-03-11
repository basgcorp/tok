package cmd

import "github.com/spf13/cobra"

var makeCmd = &cobra.Command{
	Use:                "make [args...]",
	Short:              "make with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("make", args)
	},
}

func init() {
	rootCmd.AddCommand(makeCmd)
}
