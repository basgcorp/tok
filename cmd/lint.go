package cmd

import "github.com/spf13/cobra"

var lintCmd = &cobra.Command{
	Use:                "lint [args...]",
	Short:              "ESLint with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("eslint", args)
	},
}

func init() {
	rootCmd.AddCommand(lintCmd)
}
