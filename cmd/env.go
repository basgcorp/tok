package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var sensitivePatterns = []string{"KEY", "SECRET", "TOKEN", "PASSWORD"}

var envCmd = &cobra.Command{
	Use:   "env [flags]",
	Short: "Show environment variables with sensitive value masking",
	Run: func(cmd *cobra.Command, args []string) {
		prefix, _ := cmd.Flags().GetString("filter")
		showAll, _ := cmd.Flags().GetBool("show-all")

		stdout, stderr, exitCode := runner.Exec("env", nil, "", nil)
		if exitCode != 0 {
			fmt.Fprint(os.Stderr, stderr)
			os.Exit(exitCode)
		}

		lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
		for _, line := range lines {
			if prefix != "" {
				if !strings.HasPrefix(line, prefix) {
					continue
				}
			}

			if !showAll {
				name := strings.SplitN(line, "=", 2)[0]
				upperName := strings.ToUpper(name)
				sensitive := false
				for _, p := range sensitivePatterns {
					if strings.Contains(upperName, p) {
						sensitive = true
						break
					}
				}
				if sensitive {
					fmt.Printf("%s=***\n", name)
					continue
				}
			}

			fmt.Println(line)
		}
	},
}

func init() {
	envCmd.Flags().StringP("filter", "f", "", "Filter by variable name prefix")
	envCmd.Flags().Bool("show-all", false, "Show sensitive values unmasked")
	rootCmd.AddCommand(envCmd)
}
