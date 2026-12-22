# Changelog

All notable changes to this project are documented here.

## [Unreleased]

### Added

- Validate monitoring intervals, thresholds, cooldowns, and LLM providers before startup.
- Support `start --azure-key-file` so API keys do not need to appear in the process list.
- Stop the monitoring loop when its command context is cancelled.

### Changed

- Change the default Ollama model to `deepseek-v4.1-flash:1214-cloud` (previously `llama3`).
- `config show` redacts API keys and tokens.
- Diagnostic logs are written to stderr; command results remain on stdout.
- Configuration load failures are reported instead of being silently ignored.

### Security

- `config set` rejects unsafe threshold and interval values.
