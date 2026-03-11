package cmd

import "github.com/spf13/cobra"

var prettierCmd = &cobra.Command{
	Use:                "prettier [args...]",
	Short:              "Prettier with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("prettier", args)
	},
}

func init() {
	rootCmd.AddCommand(prettierCmd)
}
