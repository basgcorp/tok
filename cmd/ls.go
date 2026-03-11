package cmd

import "github.com/spf13/cobra"

var lsCmd = &cobra.Command{
	Use:                "ls [args...]",
	Short:              "Directory listing with compact output",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		runFiltered("ls", args)
	},
}

func init() {
	rootCmd.AddCommand(lsCmd)
}
