# Code Research: withip utility

## Entry Points

- No application source files or command entry points exist yet. The repository currently contains only the project initialization scaffold and active planning artifacts.
- The README scaffold mentions a future `src/` directory, but that directory does not exist and is not an implemented convention.

## Data Layer

- No database, persistent application store, schemas, or migrations exist.
- The requested configuration is a user-local `~/.withip.conf` file. No current project code reads it, and its precise file format is not established by existing files.

## Similar Features

- No similar CLI utility, network client, process launcher, spinner, or regex configuration implementation exists in the repository.
- The project has no established Go package layout or reusable app utilities yet.

## Integration Points

- This is net-new root-level command-line functionality; no existing application module or service is available to extend.
- The user-described behavior has two external/runtime boundaries: an HTTP request to `ifconfig.me` and execution of the command supplied after `withip`. No current implementation handles either boundary.
- The repository does not yet contain a `go.mod`, Go source, or build targets. The installed environment reports Go `go1.27.1 darwin/arm64`.

## Existing Tests

- No test files, test framework configuration, CI workflow, or test commands exist in the repository.
- There are no representative test signatures or fixtures to reuse.

## Shared Utilities

- No application-level helpers or shared libraries exist.
- Project initialization installs `.githooks/pre-commit` and `.githooks/pre-push`; the pre-commit hook runs the Claude-to-Codex sync guard. These hooks are repository maintenance tooling, not CLI runtime utilities.

## Potential Problems

- The source repository is still an initialization scaffold: `README.md` and `CLAUDE.md` contain project-name and description placeholders, and no Go implementation conventions have been established.
- The current project has no existing behavior that specifies the utility's outcomes for network errors, invalid or empty configuration, command-not-found, or command exit status. These remain product requirements to resolve during the interview.
- The requested command forwarding crosses an OS process boundary, but there is no existing process-launching pattern or shell-invocation policy in code.

## Constraints & Infrastructure

- `AGENTS.md` says the default branch is `dev`, the backlog is `./backlog.md`, and project behavior should be understood through the `project-knowledge` skill. The live checkout observed during research is on `main`.
- `README.md` describes a spec-driven workflow with feature work under `work/` and an implementation stage after the user spec is approved.
- `.gitignore` ignores common dependency/build output directories and temporary files. It does not currently list Go-specific build outputs.
- There is no CI configuration, release pipeline, packaging setup, or deployment target in the repository.
- Go is available locally as `go1.27.1 darwin/arm64`; no repository Go version or module is declared.

## External Libraries

- No third-party library is selected or currently present. The requested network call and process execution can be implemented with Go's standard library if that remains the chosen approach; the repository contains no dependency decision to preserve.
- `ifconfig.me` is the service named in the user request. No endpoint path, response format, timeout, proxy behavior, or fallback service is defined in current code.
