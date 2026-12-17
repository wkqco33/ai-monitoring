# AGENTS.md — Project Development Guide

Rules for AI agents (and developers) working in this repository. Follow this guide
whenever you change code or add features.

## Project Overview

- **ai-monitoring**: AI-based PC health anomaly detection and analysis tool (Go).
- **Core packages**: `cmd` (CLI), `monitor` (status collection), `analyzer` (LLM analysis),
  `notifier` (notifications), `config` (configuration), `logger` (logging), `service`
  (systemd service management).
- **Main dependencies**: `github.com/wkqco33/LLM_client_go` (LLM client),
  `github.com/wkqco33/wcli` (CLI framework).

## Required Development Workflow (TDD)

This project follows **TDD (test-driven development)**.

1. **Write a failing test first.** Start features and bug fixes with test code.
2. Write the **minimal implementation** to make the test pass.
3. Refactor and confirm **all tests still pass**.

Before finishing a change, run all of the following and make sure they pass:

```bash
task test   # go test ./...
task fmt    # gofmt
task vet    # go vet
```

Do not commit if any test command fails.

## Code Style Rules

- Always keep Go's standard `gofmt` formatting; run `task fmt` to format automatically.
- Import order: standard library → external → local packages (grouped top to bottom).
  `gofmt`/`goimports` handles this.
- Leave no `go vet` warnings.

## Comment Rules

- Comments in **English**, used to explain **why**, not to restate what the code does.
- Remove comments that repeat the code, agent thinking/commentary, and leftover TODO notes.
- Use idiomatic Go doc comments (starting with the package/function/type name).

## Testing Guidelines

- Write unit tests for core logic (`analyzer`, `monitor`, `config`, `notifier`).
- Tests must be **deterministic** and must not depend on external state such as host
  environment variables.
  - Example: `config` tests clear `PCAM_*` environment variables before running.
- Keep external systems (LLM API, OS notifications) testable via mocks or boundary-separated
  functions.

## Commit Rules

- Commit messages briefly summarize the change as a Korean summary with an English
  Conventional Commits prefix (e.g. `fix(monitor): ...`).
- Each commit is one logical unit of change.
- Do not commit build artifacts (binaries), secrets, or local configuration.

## Prohibitions

- Do not commit build artifacts (e.g. the `pcam` binary), `.env`, or real API keys/tokens.
- The `bin_name` in `ppm.json` is used as the release binary name by
  `.github/workflows/release.yml`; if you change it, keep it consistent with the release
  artifact name.
