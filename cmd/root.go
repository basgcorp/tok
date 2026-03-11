package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	verbose      int
	ultraCompact bool
)

var rootCmd = &cobra.Command{
	Use:   "tok",
	Short: "Token Output Killer - reduce LLM token consumption by 60-90%",
	Long: `tok is a high-performance CLI proxy that intercepts command outputs and
reduces token consumption through intelligent filtering, grouping,
truncation, and deduplication.

Whitelisted commands are filtered; everything else passes through unchanged.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().CountVarP(&verbose, "verbose", "v", "increase verbosity (-v, -vv, -vvv)")
	rootCmd.PersistentFlags().BoolVarP(&ultraCompact, "ultra-compact", "u", false, "ASCII icons + inline format")
}
