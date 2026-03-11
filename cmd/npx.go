package cmd

import "github.com/spf13/cobra"

var npxCmd = &cobra.Command{
	Use:                "npx [args...]",
	Short:              "npx with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("npx", args)
	},
}

func init() {
	rootCmd.AddCommand(npxCmd)
}
