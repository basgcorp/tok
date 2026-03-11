package filter

import (
	"path/filepath"
	"strings"
)

type Level int

const (
	None Level = iota
	Minimal
	Aggressive
)

func ParseLevel(s string) Level {
	switch strings.ToLower(s) {
	case "none":
		return None
	case "aggressive":
		return Aggressive
	default:
		return Minimal
	}
}

func DetectLanguage(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".go":
		return "go"
	case ".rs":
		return "rust"
	case ".py":
		return "python"
	case ".js", ".mjs", ".cjs":
		return "javascript"
	case ".ts", ".tsx":
		return "typescript"
	case ".jsx":
		return "javascript"
	case ".java":
		return "java"
	case ".c", ".h":
		return "c"
	case ".cpp", ".cc", ".cxx", ".hpp":
		return "cpp"
	case ".rb":
		return "ruby"
	case ".sh", ".bash", ".zsh":
		return "shell"
	case ".css", ".scss", ".less":
		return "css"
	case ".html", ".htm":
		return "html"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	case ".xml":
		return "xml"
	case ".md", ".markdown":
		return "markdown"
	case ".sql":
		return "sql"
	case ".swift":
		return "swift"
	case ".kt", ".kts":
		return "kotlin"
	case ".cs":
		return "csharp"
	case ".php":
		return "php"
	case ".r":
		return "r"
	case ".lua":
		return "lua"
	case ".zig":
		return "zig"
	default:
		return ""
	}
}

func usesSlashComments(lang string) bool {
	switch lang {
	case "go", "rust", "javascript", "typescript", "java", "c", "cpp",
		"csharp", "swift", "kotlin", "css", "php", "zig":
		return true
	default:
		return false
	}
}

func usesHashComments(lang string) bool {
	switch lang {
	case "python", "ruby", "shell", "yaml", "toml", "r":
		return true
	default:
		return false
	}
}

func FilterCode(input, filename string, level Level) string {
	if level == None {
		return input
	}

	lang := DetectLanguage(filename)
	lines := strings.Split(input, "\n")
	var result []string
	inBlockComment := false
	inDocstring := false
	blankCount := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Handle Python docstrings
		if lang == "python" {
			if !inDocstring && (strings.HasPrefix(trimmed, `"""`) || strings.HasPrefix(trimmed, `'''`)) {
				quote := trimmed[:3]
				if strings.Count(trimmed, quote) >= 2 && len(trimmed) > 3 {
					if level == Aggressive {
						continue
					}
					result = append(result, line)
					blankCount = 0
					continue
				}
				inDocstring = true
				if level == Aggressive {
					continue
				}
				result = append(result, line)
				blankCount = 0
				continue
			}
			if inDocstring {
				if strings.Contains(trimmed, `"""`) || strings.Contains(trimmed, `'''`) {
					inDocstring = false
				}
				if level == Aggressive {
					continue
				}
				result = append(result, line)
				blankCount = 0
				continue
			}
		}

		// Handle block comments /* ... */
		if usesSlashComments(lang) {
			if !inBlockComment && strings.HasPrefix(trimmed, "/*") {
				// Preserve doc comments (/** ... */) in minimal mode
				if level == Minimal && strings.HasPrefix(trimmed, "/**") {
					result = append(result, line)
					if !strings.Contains(trimmed, "*/") {
						inBlockComment = true
					}
					blankCount = 0
					continue
				}
				if strings.Contains(trimmed, "*/") {
					continue
				}
				inBlockComment = true
				continue
			}
			if inBlockComment {
				if strings.Contains(trimmed, "*/") {
					inBlockComment = false
				}
				if level == Minimal && strings.HasPrefix(trimmed, " *") {
					result = append(result, line)
					blankCount = 0
				}
				continue
			}
		}

		// Handle single-line comments
		if usesSlashComments(lang) && strings.HasPrefix(trimmed, "//") {
			// Preserve doc comments (/// or //!) in minimal mode
			if level == Minimal && (strings.HasPrefix(trimmed, "///") || strings.HasPrefix(trimmed, "//!")) {
				result = append(result, line)
				blankCount = 0
				continue
			}
			continue
		}
		if usesHashComments(lang) && strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "#!") {
			continue
		}

		// Handle blank lines
		if trimmed == "" {
			blankCount++
			if level == Aggressive {
				if blankCount <= 1 {
					result = append(result, "")
				}
			} else {
				if blankCount <= 2 {
					result = append(result, "")
				}
			}
			continue
		}

		blankCount = 0

		// Aggressive: strip trailing whitespace
		if level == Aggressive {
			result = append(result, strings.TrimRight(line, " \t"))
		} else {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}
