package cmd

import "github.com/spf13/cobra"

var npmCmd = &cobra.Command{
	Use:                "npm [args...]",
	Short:              "npm with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("npm", args)
	},
}

func init() {
	rootCmd.AddCommand(npmCmd)
}
