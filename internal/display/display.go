package display

import (
	"fmt"
	"os"
)

const (
	reset  = "\033[0m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	dim    = "\033[2m"
	bold   = "\033[1m"
	cyan   = "\033[36m"
)

func Success(msg string) {
	fmt.Fprintf(os.Stderr, "%s%s%s\n", green, msg, reset)
}

func Error(msg string) {
	fmt.Fprintf(os.Stderr, "%s%s%s\n", red, msg, reset)
}

func Warning(msg string) {
	fmt.Fprintf(os.Stderr, "%s%s%s\n", yellow, msg, reset)
}

func Info(msg string) {
	fmt.Fprintf(os.Stderr, "%s%s%s\n", cyan, msg, reset)
}

func Dim(msg string) string {
	return dim + msg + reset
}

func Bold(msg string) string {
	return bold + msg + reset
}

func Errorf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, red+"tok: "+format+reset+"\n", args...)
}
