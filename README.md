# TOK - Token Output Killer

High-performance CLI proxy that intercepts command outputs and reduces LLM token consumption by 60-90% through intelligent filtering, grouping, truncation, and deduplication.

A Go port heavily influenced by [RTK (Rust Token Killer)](https://github.com/rtk-ai/rtk) by Patrick Szymkowiak. Single static binary, ~3.1 MB, no runtime dependencies.

## Token Savings

Typical 30-minute coding session:

| Command | Raw tokens | Filtered tokens | Reduction |
|---------|-----------|----------------|-----------|
| `git status` (x12) | ~9,600 | ~600 | -94% |
| `git diff` (x8) | ~24,000 | ~6,400 | -73% |
| `cargo build` (x6) | ~18,000 | ~360 | -98% |
| `cargo test` (x4) | ~12,000 | ~2,800 | -77% |
| `find / grep` (x10) | ~16,000 | ~8,000 | -50% |
| **Total** | **~80,000** | **~18,000** | **-78%** |

## Installation

```bash
# Go install
go install github.com/basgcorp/tok@latest

# From source
git clone https://github.com/basgcorp/tok.git
cd tok
make install
```

## Quick Start

```bash
# Use tok as a prefix -- it runs the command and filters the output
tok git status
tok git diff
tok cargo build
tok ls -la src/

# Non-whitelisted commands pass through unchanged
tok cat README.md

# Check what's on the whitelist
tok whitelist
tok whitelist --json

# Passthrough mode (no filtering)
tok proxy git log --oneline -20

# Rewrite a command string (for hook integration)
tok rewrite "git status --short"
# Output: tok git status --short
```

## How It Works

```
User runs:   tok git diff
                |
         tok matches "git" on the whitelist
                |
         Executes:  git diff  (captures stdout + stderr)
                |
         Finds matching TOML filter:  [filters.git-diff]
                |
         8-stage filter pipeline:
           1. Strip ANSI codes
           2. Regex replacements
           3. Pattern matching (short-circuit on known outputs)
           4. Strip/keep lines by regex
           5. Truncate long lines
           6. Head/tail with omission marker
           7. Max line cap
           8. Empty output handling
                |
         Outputs compressed result
         (on failure, saves full output to tee file)
```

## Supported Commands

34 command handlers with 63 built-in TOML filters.

| Category | Commands |
|----------|----------|
| **Files** | `ls`, `read` (cat/head/tail), `find`, `grep` (grep/rg), `diff`, `tree`, `wc` |
| **Git** | `git status`, `git log`, `git diff`, `git show`, `git add`, `git commit`, `git push`, `git pull`, `git branch`, `git fetch`, `git stash` |
| **GitHub CLI** | `gh pr`, `gh issue`, `gh run` |
| **Rust** | `cargo build`, `cargo test`, `cargo clippy`, `cargo check`, `cargo fmt` |
| **Go** | `go test`, `go build`, `go vet`, `golangci-lint` |
| **Node.js** | `npm`, `pnpm`, `npx` |
| **Python** | `pip`, `pytest`, `ruff` |
| **Testing** | `vitest`, `jest`, `playwright` |
| **Build & Lint** | `tsc`, `eslint`, `prettier`, `next build`, `make` |
| **Containers** | `docker`, `kubectl` |
| **Network** | `curl`, `wget` |
| **Utilities** | `env`, `json`, `log`, `deps`, `summary`, `proxy`, `test`, `err` |

## Whitelist System

tok uses a whitelist-based design. Only commands matching the whitelist get filtered; everything else passes through unchanged.

The effective whitelist is built from three layers (last wins):

1. **Built-in** -- 34 command patterns compiled into the binary
2. **User global** -- `~/.config/tok/config.toml` adds or removes entries
3. **Project local** -- `.tok/filters.toml` in the working directory

```bash
# Show effective whitelist
tok whitelist

# Machine-readable output
tok whitelist --json
```

User config to extend the whitelist:

```toml
# ~/.config/tok/config.toml
[whitelist]
add = ["terraform", "ansible"]
remove = ["wget"]
```

## Configuration

tok loads config from `~/.config/tok/config.toml` (or `$TOK_CONFIG_DIR/config.toml`, or `$XDG_CONFIG_HOME/tok/config.toml`).

```toml
[display]
colors = true
max_width = 120

[tee]
enabled = true
mode = "failures"     # "failures" | "always" | "never"
directory = ""        # default: ~/.local/share/tok/tee
max_files = 20
max_file_size = 1048576  # 1 MB

[filters]
ignore_dirs = [".git", "node_modules", "target", "__pycache__", ".venv", "vendor"]
ignore_files = ["*.lock", "*.min.js", "*.min.css"]
```

### Tee Output Recovery

When a command fails (non-zero exit), tok saves the full unfiltered output to a tee file so you can inspect the complete error. Controlled by the `[tee]` config section or `TOK_TEE=0` to disable.

## Custom Filters

Filters are defined in TOML using a declarative 8-stage pipeline. Place them in `~/.config/tok/filters.toml` (global) or `.tok/filters.toml` (project).

```toml
[filters.cargo-build]
description = "Compact cargo build: strip compiling lines, keep errors/warnings"
match_command = "^cargo\\s+build"
strip_ansi = true
match_output = [
  { pattern = "(?s).*Finished.*", message = "ok" },
]
strip_lines_matching = [
  "^\\s+Compiling ",
  "^\\s+Downloading ",
  "^\\s+Downloaded ",
]
max_lines = 50
```

### Filter Pipeline Stages

| Stage | Field | Effect |
|-------|-------|--------|
| 1 | `strip_ansi` | Remove ANSI escape codes |
| 2 | `replace` | Regex find-and-replace on each line |
| 3 | `match_output` | If full output matches pattern, return short message |
| 4 | `strip_lines_matching` / `keep_lines_matching` | Drop or keep lines by regex |
| 5 | `truncate_lines_at` | Cap individual line length |
| 6 | `head_lines` / `tail_lines` | Keep first N and/or last N lines |
| 7 | `max_lines` | Hard cap on total output lines |
| 8 | `on_empty` | Replacement text when output is empty |

## Building from Source

Requires Go 1.24+.

```bash
make build             # Build binary to bin/tok
make test              # Run tests
make install           # Install to $GOPATH/bin
make release-snapshot  # Cross-compile for linux/darwin/windows (amd64 + arm64)
```

Build flags strip debug symbols and inject version metadata via ldflags. CGO is disabled for fully static binaries.

## Hook Integration

tok does not install hooks for you. Wire it into your AI tool's command execution however you prefer. The `rewrite` subcommand helps:

```bash
# Check if a command should be rewritten
REWRITTEN=$(tok rewrite "git status --short")
if [ $? -eq 0 ]; then
  eval "$REWRITTEN"      # runs: tok git status --short
else
  git status --short     # not on whitelist, run directly
fi
```

Or configure your tool to prefix whitelisted commands with `tok`:

```bash
# Before: git diff HEAD~3
# After:  tok git diff HEAD~3
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `TOK_CONFIG_DIR` | `~/.config/tok` | Config directory |
| `TOK_TEE` | `1` | Set to `0` to disable tee output |
| `TOK_TEE_DIR` | `~/.local/share/tok/tee` | Tee file directory |

## Acknowledgments

tok is a Go port heavily influenced by [RTK (Rust Token Killer)](https://github.com/rtk-ai/rtk) by [Patrick Szymkowiak](https://github.com/rtk-ai). RTK pioneered the concept of a whitelist-based CLI proxy for reducing LLM token consumption. tok takes the same core ideas and reimplements them in Go with an embedded TOML filter DSL.

## Contributing

PRs welcome. Please include tests for new filters or features.

```bash
make test
```

## License

[MIT](LICENSE)
