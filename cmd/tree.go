package cmd

import "github.com/spf13/cobra"

var treeCmd = &cobra.Command{
	Use:                "tree [args...]",
	Short:              "Directory tree with filtered output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("tree", args)
	},
}

func init() {
	rootCmd.AddCommand(treeCmd)
}
