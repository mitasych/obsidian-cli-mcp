# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [0.1.0-alpha] - 2026-07-19 Aleksandr Mitasov <mitasych@gmail.com>

### Fixed
- Tool calls no longer hang until the MCP host times out when Obsidian is launched cold.
  Stdout/stderr are now captured via temp files instead of `bytes.Buffer`, so `cmd.Run()`
  returns as soon as the CLI process exits — even though the detached Electron child
  inherits and holds the inherited file descriptors open for its entire lifetime.

### Added
- `OBSIDIAN_TIMEOUT` environment variable to configure the per-command CLI timeout.
  Accepts a Go duration string (`45s`, `2m`) or a bare number of seconds (`60`).
  Defaults to 30 s when unset or invalid.

### Changed
- MCP server config key renamed from `obsidian` to `obsidian-cli-mcp` in README examples.
- `.mcp.json` added to `.gitignore` to prevent accidental secret commits.
