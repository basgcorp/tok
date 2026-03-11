package whitelist

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/basgcorp/tok/internal/config"
)

// EffectiveEntry represents a command in the effective (merged) whitelist.
type EffectiveEntry struct {
	Name        string `json:"name"`
	Pattern     string `json:"pattern"`
	Handler     string `json:"handler"`
	Description string `json:"description"`
	Source      string `json:"source"` // "builtin" or "user"
}

// Effective returns the merged whitelist: built-in entries minus removals, plus user additions.
func Effective() []EffectiveEntry {
	cfg := config.Load()
	removeSet := make(map[string]bool)
	for _, r := range cfg.Whitelist.Remove {
		removeSet[strings.ToLower(r)] = true
	}

	var entries []EffectiveEntry

	// Add built-in entries (unless removed)
	for _, e := range builtinEntries {
		if removeSet[strings.ToLower(e.Handler)] {
			continue
		}
		entries = append(entries, EffectiveEntry{
			Name:        e.Handler,
			Pattern:     e.Pattern,
			Handler:     e.Handler,
			Description: e.Description,
			Source:      "builtin",
		})
	}

	// Add user entries
	for _, a := range cfg.Whitelist.Add {
		entries = append(entries, EffectiveEntry{
			Name:        a,
			Pattern:     "^" + regexp.QuoteMeta(a),
			Handler:     "proxy",
			Description: "User-added command",
			Source:      "user",
		})
	}

	return entries
}

// EffectiveJSON returns the whitelist as formatted JSON.
func EffectiveJSON() (string, error) {
	entries := Effective()
	data, err := json.MarshalIndent(map[string]any{
		"commands": entries,
	}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// IsWhitelisted checks if a command matches any effective whitelist entry.
func IsWhitelisted(command string) bool {
	cfg := config.Load()
	removeSet := make(map[string]bool)
	for _, r := range cfg.Whitelist.Remove {
		removeSet[strings.ToLower(r)] = true
	}

	// Check built-in patterns
	for _, e := range builtinEntries {
		if removeSet[strings.ToLower(e.Handler)] {
			continue
		}
		if e.compiled.MatchString(command) {
			return true
		}
	}

	// Check user-added patterns
	for _, a := range cfg.Whitelist.Add {
		if strings.HasPrefix(command, a) {
			return true
		}
	}

	return false
}

// RewriteCommand rewrites a command to use tok, if whitelisted.
// Returns the rewritten command and true, or empty string and false.
func RewriteCommand(command string) (string, bool) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", false
	}

	// Already a tok command
	if strings.HasPrefix(command, "tok ") {
		return command, true
	}

	// Skip ignored commands
	if isIgnored(command) {
		return "", false
	}

	cfg := config.Load()
	removeSet := make(map[string]bool)
	for _, r := range cfg.Whitelist.Remove {
		removeSet[strings.ToLower(r)] = true
	}

	// Check built-in patterns
	for _, e := range builtinEntries {
		if removeSet[strings.ToLower(e.Handler)] {
			continue
		}
		if e.compiled.MatchString(command) {
			return rewrite(command, e), true
		}
	}

	// Check user-added patterns
	for _, a := range cfg.Whitelist.Add {
		if strings.HasPrefix(command, a) {
			rest := strings.TrimPrefix(command, a)
			return "tok proxy " + command, rest != ""
		}
	}

	return "", false
}

func rewrite(command string, entry Entry) string {
	// For commands like "cat file.txt" → "tok read file.txt"
	// For commands like "rg pattern" → "tok grep pattern"
	// For commands like "git status" → "tok git status"

	switch entry.Handler {
	case "read":
		// cat/head/tail → tok read
		parts := strings.SplitN(command, " ", 2)
		if len(parts) > 1 {
			return "tok read " + parts[1]
		}
		return "tok read"
	case "grep":
		// rg/grep → tok grep
		parts := strings.SplitN(command, " ", 2)
		if len(parts) > 1 {
			return "tok grep " + parts[1]
		}
		return "tok grep"
	default:
		// Replace the base command with tok + handler
		return "tok " + command
	}
}

var ignoredExact = map[string]bool{
	"":    true,
	"cd":  true,
	"pwd": true,
}

var ignoredPrefixes = []string{
	"#",
	"sudo su",
	"&&",
	"||",
	";",
	"<<",
	"$((",
	"$[",
}

func isIgnored(command string) bool {
	cmd := strings.TrimSpace(command)
	if ignoredExact[cmd] {
		return true
	}
	for _, p := range ignoredPrefixes {
		if strings.HasPrefix(cmd, p) {
			return true
		}
	}
	return false
}
