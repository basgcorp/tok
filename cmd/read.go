package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/basgcorp/tok/internal/filter"
	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var readCmd = &cobra.Command{
	Use:   "read <file> [flags]",
	Short: "Smart file reading with code filtering",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		file := args[0]
		level, _ := cmd.Flags().GetString("level")
		maxLines, _ := cmd.Flags().GetInt("max-lines")
		lineNumbers, _ := cmd.Flags().GetBool("line-numbers")

		stdout, stderr, exitCode := runner.Exec("cat", []string{file}, "", nil)
		if exitCode != 0 {
			fmt.Fprint(os.Stderr, stderr)
			os.Exit(exitCode)
		}

		result := filter.FilterCode(stdout, file, filter.ParseLevel(level))

		lines := strings.Split(result, "\n")

		if maxLines > 0 && len(lines) > maxLines {
			lines = lines[:maxLines]
			lines = append(lines, fmt.Sprintf("... (%d lines truncated)", len(strings.Split(result, "\n"))-maxLines))
		}

		if lineNumbers {
			for i, line := range lines {
				lines[i] = fmt.Sprintf("%4d  %s", i+1, line)
			}
		}

		fmt.Println(strings.Join(lines, "\n"))
	},
}

func init() {
	readCmd.Flags().StringP("level", "l", "minimal", "Filter level: none, minimal, aggressive")
	readCmd.Flags().IntP("max-lines", "m", 0, "Maximum lines to output (0 = unlimited)")
	readCmd.Flags().BoolP("line-numbers", "n", false, "Show line numbers")
	rootCmd.AddCommand(readCmd)
}
