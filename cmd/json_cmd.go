package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/basgcorp/tok/internal/runner"
	"github.com/spf13/cobra"
)

var jsonCmd = &cobra.Command{
	Use:   "json <file> [flags]",
	Short: "Extract JSON structure (keys only) up to depth",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		file := args[0]
		depth, _ := cmd.Flags().GetInt("depth")

		stdout, stderr, exitCode := runner.Exec("cat", []string{file}, "", nil)
		if exitCode != 0 {
			fmt.Fprint(os.Stderr, stderr)
			os.Exit(exitCode)
		}

		var data interface{}
		if err := json.Unmarshal([]byte(stdout), &data); err != nil {
			fmt.Fprintf(os.Stderr, "tok: invalid JSON: %v\n", err)
			os.Exit(1)
		}

		result := extractStructure(data, depth, 0)
		out, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(out))
	},
}

func extractStructure(v interface{}, maxDepth, currentDepth int) interface{} {
	if currentDepth >= maxDepth {
		return summarizeType(v)
	}

	switch val := v.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{})
		for k, child := range val {
			result[k] = extractStructure(child, maxDepth, currentDepth+1)
		}
		return result
	case []interface{}:
		if len(val) == 0 {
			return []interface{}{}
		}
		return []interface{}{extractStructure(val[0], maxDepth, currentDepth+1)}
	default:
		return summarizeType(v)
	}
}

func summarizeType(v interface{}) interface{} {
	switch v.(type) {
	case map[string]interface{}:
		return "{...}"
	case []interface{}:
		return "[...]"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	case nil:
		return "null"
	default:
		return "?"
	}
}

func init() {
	jsonCmd.Flags().IntP("depth", "d", 5, "Maximum depth to extract")
	rootCmd.AddCommand(jsonCmd)
}
