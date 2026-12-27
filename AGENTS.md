# Project: withip

> A Go CLI that runs a command only when the current public IP matches a configured regular expression.

---

## How This Project Works

**Context:** Load the `project-knowledge` skill before changing, debugging,
or explaining how this project works, including its code, configuration,
skills, agents, or pipelines.

**Default branch:** `dev`

**Backlog:** `./backlog.md`

**Documentation:** `./README.md`

## Development

- Language: Go 1.25 or newer
- Platforms: macOS and Linux
- Dependencies: Go standard library only
- Build: `go build -o withip .`
- Test: `go test ./...`

## Project Structure

- `main.go` — CLI entry point and operating system integration.
- `run.go` — Configuration parsing, public IP lookup, matching, and command execution logic.
- `run_test.go` — Automated tests.

## Core Behavior

- Read a regular expression from `~/.withip.conf`.
- Fetch the public IP from `https://ifconfig.me/ip` with a five-second timeout.
- Block command execution on configuration errors, lookup failures, or IP mismatches.
- Execute the command directly and preserve its exit status.
- Write diagnostics to stderr.

## Library Documentation

Always use Context7 MCP for code generation, setup, configuration,
and library/API documentation. Automatically resolve the library ID
and retrieve relevant documentation without requiring an explicit request.
