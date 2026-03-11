package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/basgcorp/tok/internal/whitelist"
	"github.com/spf13/cobra"
)

var rewriteCmd = &cobra.Command{
	Use:    "rewrite <command>",
	Short:  "Rewrite a command to use tok (for hook integration)",
	Hidden: true,
	Args:   cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		command := strings.TrimSpace(args[0])
		rewritten, ok := whitelist.RewriteCommand(command)
		if !ok {
			os.Exit(1)
		}
		fmt.Print(rewritten)
	},
}

func init() {
	rootCmd.AddCommand(rewriteCmd)
}
