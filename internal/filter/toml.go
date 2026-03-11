package filter

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/basgcorp/tok/internal/config"
)

// TOMLFilterFile represents a TOML file containing filter definitions.
type TOMLFilterFile struct {
	Filters map[string]TOMLFilter `toml:"filters"`
}

// TOMLFilter defines a declarative 8-stage filter pipeline.
type TOMLFilter struct {
	Description        string        `toml:"description"`
	MatchCommand       string        `toml:"match_command"`
	StripAnsi          bool          `toml:"strip_ansi"`
	Replace            []ReplaceRule `toml:"replace"`
	MatchOutput        []MatchRule   `toml:"match_output"`
	StripLinesMatching []string      `toml:"strip_lines_matching"`
	KeepLinesMatching  []string      `toml:"keep_lines_matching"`
	TruncateLinesAt    int           `toml:"truncate_lines_at"`
	HeadLines          int           `toml:"head_lines"`
	TailLines          int           `toml:"tail_lines"`
	MaxLines           int           `toml:"max_lines"`
	OnEmpty            string        `toml:"on_empty"`
}

type ReplaceRule struct {
	Pattern     string `toml:"pattern"`
	Replacement string `toml:"replacement"`
}

type MatchRule struct {
	Pattern string `toml:"pattern"`
	Message string `toml:"message"`
}

// compiledFilter holds pre-compiled regexes for fast application.
type compiledFilter struct {
	name         string
	description  string
	matchCommand *regexp.Regexp
	stripAnsi    bool
	replace      []compiledReplace
	matchOutput  []compiledMatch
	stripLines   []*regexp.Regexp
	keepLines    []*regexp.Regexp
	truncateAt   int
	headLines    int
	tailLines    int
	maxLines     int
	onEmpty      string
}

type compiledReplace struct {
	pattern     *regexp.Regexp
	replacement string
}

type compiledMatch struct {
	pattern *regexp.Regexp
	message string
}

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func StripAnsiCodes(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

var (
	registry     map[string]*compiledFilter
	commandIndex []*compiledFilter
	registryOnce sync.Once
)

func initRegistry() {
	registry = make(map[string]*compiledFilter)
	commandIndex = nil

	// Load embedded filters
	loadFilterData(EmbeddedFilters())

	// Load user global filters
	globalPath := config.ConfigDir() + "/filters.toml"
	loadFilterFile(globalPath)

	// Load project-local filters
	loadFilterFile(config.ProjectConfigPath())
}

func loadFilterFile(path string) {
	data, err := readFileBytes(path)
	if err != nil {
		return
	}
	loadFilterData(string(data))
}

func readFileBytes(path string) ([]byte, error) {
	import_os_pkg := path // avoid unused import trick
	_ = import_os_pkg
	data, err := osReadFile(path)
	return data, err
}

var osReadFile = func(path string) ([]byte, error) {
	return _osReadFile(path)
}

func _osReadFile(path string) ([]byte, error) {
	// Use os package via import in the file that needs it
	return nil, fmt.Errorf("not found")
}

func loadFilterData(data string) {
	if data == "" {
		return
	}
	var file TOMLFilterFile
	if err := toml.Unmarshal([]byte(data), &file); err != nil {
		return
	}
	for name, f := range file.Filters {
		cf := compile(name, f)
		registry[name] = cf
		if cf.matchCommand != nil {
			commandIndex = append(commandIndex, cf)
		}
	}
}

func compile(name string, f TOMLFilter) *compiledFilter {
	cf := &compiledFilter{
		name:        name,
		description: f.Description,
		stripAnsi:   f.StripAnsi,
		truncateAt:  f.TruncateLinesAt,
		headLines:   f.HeadLines,
		tailLines:   f.TailLines,
		maxLines:    f.MaxLines,
		onEmpty:     f.OnEmpty,
	}

	if f.MatchCommand != "" {
		if re, err := regexp.Compile(f.MatchCommand); err == nil {
			cf.matchCommand = re
		}
	}
	for _, r := range f.Replace {
		if re, err := regexp.Compile(r.Pattern); err == nil {
			cf.replace = append(cf.replace, compiledReplace{pattern: re, replacement: r.Replacement})
		}
	}
	for _, m := range f.MatchOutput {
		if re, err := regexp.Compile(m.Pattern); err == nil {
			cf.matchOutput = append(cf.matchOutput, compiledMatch{pattern: re, message: m.Message})
		}
	}
	for _, s := range f.StripLinesMatching {
		if re, err := regexp.Compile(s); err == nil {
			cf.stripLines = append(cf.stripLines, re)
		}
	}
	for _, k := range f.KeepLinesMatching {
		if re, err := regexp.Compile(k); err == nil {
			cf.keepLines = append(cf.keepLines, re)
		}
	}

	return cf
}

func (f *compiledFilter) Apply(input string) string {
	if input == "" {
		if f.onEmpty != "" {
			return f.onEmpty
		}
		return ""
	}

	result := input

	// Stage 1: Strip ANSI
	if f.stripAnsi {
		result = StripAnsiCodes(result)
	}

	// Stage 2: Replace
	for _, r := range f.replace {
		lines := strings.Split(result, "\n")
		for i, line := range lines {
			lines[i] = r.pattern.ReplaceAllString(line, r.replacement)
		}
		result = strings.Join(lines, "\n")
	}

	// Stage 3: Match output (short circuit)
	for _, m := range f.matchOutput {
		if m.pattern.MatchString(result) {
			return m.message
		}
	}

	// Stage 4: Keep/strip lines
	lines := strings.Split(result, "\n")

	if len(f.keepLines) > 0 {
		var kept []string
		for _, line := range lines {
			for _, re := range f.keepLines {
				if re.MatchString(line) {
					kept = append(kept, line)
					break
				}
			}
		}
		lines = kept
	}

	if len(f.stripLines) > 0 {
		var kept []string
		for _, line := range lines {
			strip := false
			for _, re := range f.stripLines {
				if re.MatchString(line) {
					strip = true
					break
				}
			}
			if !strip {
				kept = append(kept, line)
			}
		}
		lines = kept
	}

	// Stage 5: Truncate lines
	if f.truncateAt > 0 {
		for i, line := range lines {
			if len(line) > f.truncateAt {
				lines[i] = line[:f.truncateAt] + "..."
			}
		}
	}

	// Stage 6: Head/tail
	totalLines := len(lines)
	if f.headLines > 0 && f.tailLines > 0 && totalLines > f.headLines+f.tailLines {
		head := make([]string, f.headLines)
		copy(head, lines[:f.headLines])
		tail := lines[totalLines-f.tailLines:]
		omitted := totalLines - f.headLines - f.tailLines
		lines = append(head, fmt.Sprintf("... (%d lines omitted)", omitted))
		lines = append(lines, tail...)
	} else if f.headLines > 0 && totalLines > f.headLines {
		lines = lines[:f.headLines]
	} else if f.tailLines > 0 && totalLines > f.tailLines {
		lines = lines[totalLines-f.tailLines:]
	}

	// Stage 7: Max lines
	if f.maxLines > 0 && len(lines) > f.maxLines {
		truncated := len(lines) - f.maxLines
		lines = lines[:f.maxLines]
		lines = append(lines, fmt.Sprintf("... (%d lines truncated)", truncated))
	}

	result = strings.Join(lines, "\n")

	// Stage 8: On empty
	if strings.TrimSpace(result) == "" && f.onEmpty != "" {
		return f.onEmpty
	}

	return result
}

// FindFilter finds a compiled filter by name or by matching a command string.
func FindFilter(nameOrCommand string) *compiledFilter {
	registryOnce.Do(initRegistry)

	// Exact name match
	if f, ok := registry[nameOrCommand]; ok {
		return f
	}

	// Match by command regex
	for _, f := range commandIndex {
		if f.matchCommand.MatchString(nameOrCommand) {
			return f
		}
	}

	return nil
}

// ApplyFilter finds and applies the best matching filter.
// Returns the input unchanged if no filter matches.
func ApplyFilter(filterName, input string) string {
	f := FindFilter(filterName)
	if f == nil {
		return input
	}
	return f.Apply(input)
}

// ApplyByCommand finds a filter by matching the full command string and applies it.
func ApplyByCommand(fullCommand, input string) string {
	registryOnce.Do(initRegistry)
	for _, f := range commandIndex {
		if f.matchCommand.MatchString(fullCommand) {
			return f.Apply(input)
		}
	}
	return input
}

// FilterNames returns all registered filter names.
func FilterNames() []string {
	registryOnce.Do(initRegistry)
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}
