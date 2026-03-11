package config

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Whitelist WhitelistConfig `toml:"whitelist"`
	Display   DisplayConfig   `toml:"display"`
	Tee       TeeConfig       `toml:"tee"`
	Filters   FiltersConfig   `toml:"filters"`
}

type WhitelistConfig struct {
	Add    []string `toml:"add"`
	Remove []string `toml:"remove"`
}

type DisplayConfig struct {
	Colors   bool `toml:"colors"`
	MaxWidth int  `toml:"max_width"`
}

type TeeConfig struct {
	Enabled     bool   `toml:"enabled"`
	Mode        string `toml:"mode"`
	Directory   string `toml:"directory"`
	MaxFiles    int    `toml:"max_files"`
	MaxFileSize int64  `toml:"max_file_size"`
}

type FiltersConfig struct {
	IgnoreDirs  []string `toml:"ignore_dirs"`
	IgnoreFiles []string `toml:"ignore_files"`
}

var (
	globalConfig *Config
	configOnce   sync.Once
)

func DefaultConfig() *Config {
	return &Config{
		Display: DisplayConfig{
			Colors:   true,
			MaxWidth: 120,
		},
		Tee: TeeConfig{
			Enabled:     true,
			Mode:        "failures",
			MaxFiles:    20,
			MaxFileSize: 1 << 20, // 1MB
		},
		Filters: FiltersConfig{
			IgnoreDirs:  []string{".git", "node_modules", "target", "__pycache__", ".venv", "vendor"},
			IgnoreFiles: []string{"*.lock", "*.min.js", "*.min.css"},
		},
	}
}

func ConfigDir() string {
	if dir := os.Getenv("TOK_CONFIG_DIR"); dir != "" {
		return dir
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "tok")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "tok")
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

func Load() *Config {
	configOnce.Do(func() {
		globalConfig = DefaultConfig()
		data, err := os.ReadFile(ConfigPath())
		if err != nil {
			return
		}
		_ = toml.Unmarshal(data, globalConfig)
	})
	return globalConfig
}

func ProjectConfigPath() string {
	return filepath.Join(".tok", "filters.toml")
}
