package tee

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/basgcorp/tok/internal/config"
)

func Dir() string {
	cfg := config.Load()
	if cfg.Tee.Directory != "" {
		return cfg.Tee.Directory
	}
	if dir := os.Getenv("TOK_TEE_DIR"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "tok", "tee")
}

func IsEnabled() bool {
	if os.Getenv("TOK_TEE") == "0" {
		return false
	}
	cfg := config.Load()
	return cfg.Tee.Enabled
}

// MaybeSave saves full output if tee is enabled and the command failed.
func MaybeSave(command string, exitCode int, stdout, stderr string) {
	if !IsEnabled() {
		return
	}
	cfg := config.Load()
	if cfg.Tee.Mode == "failures" && exitCode == 0 {
		return
	}
	if cfg.Tee.Mode == "never" {
		return
	}
	_ = Save(command, stdout, stderr)
}

// Save writes full unfiltered output to a tee file.
func Save(command string, stdout, stderr string) error {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	ts := time.Now().Format("20060102-150405")
	safe := sanitizeFilename(command)
	if len(safe) > 60 {
		safe = safe[:60]
	}
	filename := fmt.Sprintf("%s-%s.txt", ts, safe)
	path := filepath.Join(dir, filename)

	var content strings.Builder
	content.WriteString("# Command: " + command + "\n")
	content.WriteString("# Time: " + time.Now().Format(time.RFC3339) + "\n")
	content.WriteString("# ---\n\n")
	if stdout != "" {
		content.WriteString("=== STDOUT ===\n")
		content.WriteString(stdout)
		content.WriteString("\n")
	}
	if stderr != "" {
		content.WriteString("=== STDERR ===\n")
		content.WriteString(stderr)
		content.WriteString("\n")
	}

	data := content.String()
	cfg := config.Load()
	if cfg.Tee.MaxFileSize > 0 && int64(len(data)) > cfg.Tee.MaxFileSize {
		data = data[:cfg.Tee.MaxFileSize]
	}

	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		return err
	}

	return cleanup(dir, cfg.Tee.MaxFiles)
}

func cleanup(dir string, maxFiles int) error {
	if maxFiles <= 0 {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) <= maxFiles {
		return nil
	}

	type fileInfo struct {
		name    string
		modTime time.Time
	}
	var files []fileInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, fileInfo{name: e.Name(), modTime: info.ModTime()})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].modTime.Before(files[j].modTime)
	})

	toDelete := len(files) - maxFiles
	for i := 0; i < toDelete; i++ {
		_ = os.Remove(filepath.Join(dir, files[i].name))
	}
	return nil
}

func sanitizeFilename(s string) string {
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, s)
	return s
}
