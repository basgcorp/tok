package cmd

import "github.com/spf13/cobra"

var tscCmd = &cobra.Command{
	Use:                "tsc [args...]",
	Short:              "TypeScript compiler with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("tsc", args)
	},
}

func init() {
	rootCmd.AddCommand(tscCmd)
}
