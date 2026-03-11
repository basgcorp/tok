package cmd

import (
	"github.com/spf13/cobra"
)

var proxyCmd = &cobra.Command{
	Use:                "proxy <command> [args...]",
	Short:              "Run a command with passthrough (no filtering)",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			return
		}
		runPassthrough(args[0], args[1:])
	},
}

func init() {
	rootCmd.AddCommand(proxyCmd)
}
