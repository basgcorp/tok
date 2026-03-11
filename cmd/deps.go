package cmd

import "github.com/spf13/cobra"

var depsCmd = &cobra.Command{
	Use:                "deps [path]",
	Short:              "Dependency listing with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("deps", args)
	},
}

func init() {
	rootCmd.AddCommand(depsCmd)
}
