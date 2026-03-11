package filter

import (
	"os"

	"github.com/basgcorp/tok/filters"
)

// EmbeddedFilters returns all embedded TOML filter definitions as a single string.
func EmbeddedFilters() string {
	entries, err := filters.FS.ReadDir(".")
	if err != nil {
		return ""
	}
	var combined string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := filters.FS.ReadFile(entry.Name())
		if err != nil {
			continue
		}
		combined += string(data) + "\n"
	}
	return combined
}

func init() {
	// Wire up the os.ReadFile function for loading user config files
	osReadFile = os.ReadFile
}
