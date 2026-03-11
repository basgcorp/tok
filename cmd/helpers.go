package cmd

import (
	"github.com/basgcorp/tok/internal/runner"
)

// runFiltered is the standard pattern for simple command handlers:
// execute the command, apply the matching TOML filter, handle tee, output, and exit.
func runFiltered(command string, args []string) {
	runner.Run(runner.Opts{
		Command: command,
		Args:    args,
	})
}

// runFilteredAs runs a command but uses an explicit filter name.
func runFilteredAs(command string, args []string, filterName string) {
	runner.Run(runner.Opts{
		Command:    command,
		Args:       args,
		FilterName: filterName,
	})
}

// runPassthrough runs a command without any filtering.
func runPassthrough(command string, args []string) {
	runner.Run(runner.Opts{
		Command:  command,
		Args:     args,
		NoFilter: true,
	})
}
