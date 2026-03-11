package whitelist

import "regexp"

// Entry defines a built-in whitelisted command pattern.
type Entry struct {
	Pattern     string // regex pattern matching the command
	Handler     string // tok subcommand handler name
	Description string // human-readable description
	Rewrite     string // rewrite template ("tok <handler> $REST")
	compiled    *regexp.Regexp
}

// builtinEntries lists all built-in whitelisted commands.
// Order matters: longer/more specific patterns first.
var builtinEntries = []Entry{
	// Git
	{Pattern: `^git\s+(status|log|diff|show|add|commit|push|pull|branch|fetch|stash|worktree)`, Handler: "git", Description: "Git operations", Rewrite: "tok git"},
	{Pattern: `^git\s+`, Handler: "git", Description: "Git (other subcommands)", Rewrite: "tok git"},

	// GitHub CLI
	{Pattern: `^gh\s+(pr|issue|run|repo|api|release)`, Handler: "gh", Description: "GitHub CLI operations", Rewrite: "tok gh"},

	// Files
	{Pattern: `^(cat|head|tail)\s+`, Handler: "read", Description: "File reading", Rewrite: "tok read"},
	{Pattern: `^(rg|grep)\s+`, Handler: "grep", Description: "Pattern search", Rewrite: "tok grep"},
	{Pattern: `^find\s+`, Handler: "find", Description: "File finding", Rewrite: "tok find"},
	{Pattern: `^ls(\s|$)`, Handler: "ls", Description: "Directory listing", Rewrite: "tok ls"},
	{Pattern: `^tree(\s|$)`, Handler: "tree", Description: "Tree listing", Rewrite: "tok tree"},
	{Pattern: `^diff\s+`, Handler: "diff", Description: "File diff", Rewrite: "tok diff"},
	{Pattern: `^wc(\s|$)`, Handler: "wc", Description: "Word/line count", Rewrite: "tok wc"},

	// Rust
	{Pattern: `^cargo\s+(build|test|clippy|check|fmt|install)`, Handler: "cargo", Description: "Cargo operations", Rewrite: "tok cargo"},

	// Go
	{Pattern: `^go\s+(test|build|vet|run|install)`, Handler: "go-cmd", Description: "Go operations", Rewrite: "tok go-cmd"},
	{Pattern: `^golangci-lint`, Handler: "golangci", Description: "Go linter", Rewrite: "tok golangci"},

	// Node.js
	{Pattern: `^pnpm\s+(list|ls|outdated|install|add|remove)`, Handler: "pnpm", Description: "pnpm operations", Rewrite: "tok pnpm"},
	{Pattern: `^npm\s+(run|exec|install|test)`, Handler: "npm", Description: "npm operations", Rewrite: "tok npm"},
	{Pattern: `^npx\s+`, Handler: "npx", Description: "npx execution", Rewrite: "tok npx"},

	// Python
	{Pattern: `^(pip|pip3|uv pip)\s+`, Handler: "pip", Description: "pip operations", Rewrite: "tok pip"},
	{Pattern: `^pytest`, Handler: "pytest", Description: "Python tests", Rewrite: "tok pytest"},
	{Pattern: `^ruff\s+`, Handler: "ruff", Description: "Ruff linter", Rewrite: "tok ruff"},

	// Testing
	{Pattern: `^(vitest|jest)`, Handler: "vitest", Description: "Vitest/Jest tests", Rewrite: "tok vitest"},
	{Pattern: `^playwright\s+`, Handler: "playwright", Description: "Playwright E2E", Rewrite: "tok playwright"},

	// Build & Lint
	{Pattern: `^pnpm\s+tsc`, Handler: "tsc", Description: "TypeScript compiler", Rewrite: "tok tsc"},
	{Pattern: `^tsc(\s|$)`, Handler: "tsc", Description: "TypeScript compiler", Rewrite: "tok tsc"},
	{Pattern: `^(eslint|biome)\s+`, Handler: "lint", Description: "Linter", Rewrite: "tok lint"},
	{Pattern: `^prettier\s+`, Handler: "prettier", Description: "Prettier formatter", Rewrite: "tok prettier"},
	{Pattern: `^next\s+build`, Handler: "next", Description: "Next.js build", Rewrite: "tok next"},

	// Containers
	{Pattern: `^docker\s+(ps|images|logs|run|compose|build)`, Handler: "docker", Description: "Docker operations", Rewrite: "tok docker"},
	{Pattern: `^kubectl\s+(get|logs|describe|apply|delete)`, Handler: "kubectl", Description: "Kubernetes operations", Rewrite: "tok kubectl"},

	// Data & Network
	{Pattern: `^curl\s+`, Handler: "curl", Description: "HTTP client", Rewrite: "tok curl"},
	{Pattern: `^wget\s+`, Handler: "wget", Description: "Download", Rewrite: "tok wget"},

	// Utilities
	{Pattern: `^make(\s|$)`, Handler: "make", Description: "Make build", Rewrite: "tok make"},
	{Pattern: `^env(\s|$)`, Handler: "env", Description: "Environment variables", Rewrite: "tok env"},
}

func init() {
	for i := range builtinEntries {
		builtinEntries[i].compiled = regexp.MustCompile(builtinEntries[i].Pattern)
	}
}

// BuiltinEntries returns a copy of all built-in whitelist entries.
func BuiltinEntries() []Entry {
	out := make([]Entry, len(builtinEntries))
	copy(out, builtinEntries)
	return out
}

// MatchBuiltin returns the first matching built-in entry for a command, or nil.
func MatchBuiltin(command string) *Entry {
	for i := range builtinEntries {
		if builtinEntries[i].compiled.MatchString(command) {
			return &builtinEntries[i]
		}
	}
	return nil
}
