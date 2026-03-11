package cmd

import (
	"fmt"
	"os"

	"github.com/basgcorp/tok/internal/whitelist"
	"github.com/spf13/cobra"
)

var whitelistJSON bool

var whitelistCmd = &cobra.Command{
	Use:   "whitelist",
	Short: "Show whitelisted commands",
	Long:  "Display the effective whitelist (built-in + user config). Use --json for machine-readable output.",
	Run: func(cmd *cobra.Command, args []string) {
		if whitelistJSON {
			data, err := whitelist.EffectiveJSON()
			if err != nil {
				fmt.Fprintf(os.Stderr, "tok: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(data)
			return
		}

		entries := whitelist.Effective()
		seen := make(map[string]bool)
		for _, e := range entries {
			key := e.Handler + ":" + e.Source
			if seen[key] {
				continue
			}
			seen[key] = true
			source := ""
			if e.Source == "user" {
				source = " (user)"
			}
			fmt.Printf("  %-15s %s%s\n", e.Handler, e.Description, source)
		}
	},
}

func init() {
	whitelistCmd.Flags().BoolVar(&whitelistJSON, "json", false, "output as JSON")
	rootCmd.AddCommand(whitelistCmd)
}
