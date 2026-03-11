package cmd

import "github.com/spf13/cobra"

var logCmd = &cobra.Command{
	Use:                "log [file]",
	Short:              "Log file reading with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) > 0 {
			runFilteredAs("cat", args, "log")
		} else {
			runFilteredAs("cat", nil, "log")
		}
	},
}

func init() {
	rootCmd.AddCommand(logCmd)
}
