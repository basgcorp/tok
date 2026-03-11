package cmd

import "github.com/spf13/cobra"

var curlCmd = &cobra.Command{
	Use:                "curl [args...]",
	Short:              "curl with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("curl", args)
	},
}

func init() {
	rootCmd.AddCommand(curlCmd)
}
