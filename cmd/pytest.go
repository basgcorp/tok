package cmd

import "github.com/spf13/cobra"

var pytestCmd = &cobra.Command{
	Use:                "pytest [args...]",
	Short:              "pytest with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("pytest", args)
	},
}

func init() {
	rootCmd.AddCommand(pytestCmd)
}
