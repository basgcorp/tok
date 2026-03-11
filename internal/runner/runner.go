package runner

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/basgcorp/tok/internal/filter"
	"github.com/basgcorp/tok/internal/tee"
)

// Opts controls how a command is executed and filtered.
type Opts struct {
	Command    string   // base command (e.g., "git")
	Args       []string // arguments
	Dir        string   // working directory (empty = current)
	Env        []string // extra environment variables
	FilterName string   // explicit TOML filter name; empty = auto-detect
	NoFilter   bool     // skip filtering entirely
}

// Run executes a command, applies filters, outputs the result, and exits with the command's exit code.
func Run(opts Opts) {
	stdout, stderr, exitCode := Exec(opts.Command, opts.Args, opts.Dir, opts.Env)

	if opts.NoFilter {
		fmt.Print(stdout)
		if stderr != "" {
			fmt.Fprint(os.Stderr, stderr)
		}
		os.Exit(exitCode)
	}

	// Determine filter name
	filterName := opts.FilterName
	if filterName == "" {
		filterName = buildFilterName(opts.Command, opts.Args)
	}

	// Apply TOML filter to stdout
	filtered := filter.ApplyFilter(filterName, stdout)

	// Also try matching by full command string if no filter was found by name
	if filtered == stdout && filterName != "" {
		fullCmd := opts.Command + " " + strings.Join(opts.Args, " ")
		byCmd := filter.ApplyByCommand(fullCmd, stdout)
		if byCmd != stdout {
			filtered = byCmd
		}
	}

	// Tee on failure
	if exitCode != 0 {
		fullCmd := opts.Command + " " + strings.Join(opts.Args, " ")
		tee.MaybeSave(fullCmd, exitCode, stdout, stderr)
	}

	// Output
	if filtered != "" {
		fmt.Print(filtered)
		if !strings.HasSuffix(filtered, "\n") {
			fmt.Println()
		}
	}
	if stderr != "" && exitCode != 0 {
		fmt.Fprint(os.Stderr, stderr)
	}

	os.Exit(exitCode)
}

// RunAndCapture executes a command, applies filters, and returns the result instead of printing.
func RunAndCapture(opts Opts) (filtered string, exitCode int) {
	stdout, stderr, code := Exec(opts.Command, opts.Args, opts.Dir, opts.Env)

	if opts.NoFilter {
		return stdout + stderr, code
	}

	filterName := opts.FilterName
	if filterName == "" {
		filterName = buildFilterName(opts.Command, opts.Args)
	}

	result := filter.ApplyFilter(filterName, stdout)
	if result == stdout {
		fullCmd := opts.Command + " " + strings.Join(opts.Args, " ")
		byCmd := filter.ApplyByCommand(fullCmd, stdout)
		if byCmd != stdout {
			result = byCmd
		}
	}

	if code != 0 {
		fullCmd := opts.Command + " " + strings.Join(opts.Args, " ")
		tee.MaybeSave(fullCmd, code, stdout, stderr)
	}

	if code != 0 && stderr != "" {
		result += "\n" + stderr
	}

	return result, code
}

// Exec runs a command and captures stdout, stderr, and exit code.
func Exec(command string, args []string, dir string, env []string) (stdout, stderr string, exitCode int) {
	cmd := exec.Command(command, args...)

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	if dir != "" {
		cmd.Dir = dir
	}

	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}

	err := cmd.Run()

	stdout = outBuf.String()
	stderr = errBuf.String()
	exitCode = 0

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			// Command not found or other execution error
			fmt.Fprintf(os.Stderr, "tok: %v\n", err)
			exitCode = 127
		}
	}

	return
}

// buildFilterName constructs a filter name from command + first arg.
// e.g., ("git", ["status", "--short"]) → "git-status"
func buildFilterName(command string, args []string) string {
	if len(args) == 0 {
		return command
	}
	// Skip flags to find the subcommand
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return command + "-" + arg
		}
	}
	return command
}
