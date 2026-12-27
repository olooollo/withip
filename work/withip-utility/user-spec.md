---
# Creation date (YYYY-MM-DD)
created: 2026-12-27

# Status: draft | approved
status: approved

# Work type: feature | bug | refactoring
type: feature
---

# User-spec: withip-utility

> **Executor instruction.** If the project has Project Knowledge, first read its main `SKILL.md`,
> then only the materials it routes to for this task. Read `decisions.md` if it exists. Work from
> the root of the project this spec belongs to. Implement the entire user-spec. Use the execution
> skills appropriate to the work.

## What We Are Building

`withip` is a small Go utility for macOS and Linux. It runs a command only when the public IP reported by ifconfig.me matches the user's configured regular expression.

## Why

Someone who switches between networks can forget to connect to a work VPN. Prefixing a command with `withip` makes the public IP check automatic before each launch.

## How It Should Work

Run `withip some-command [-some-command-flags] [some-command-args]`. Reserve stdout for the command. Send wrapper messages to stderr and exit nonzero whenever execution is blocked.

1. With no command, print usage and stop before reading configuration or contacting the service.
2. Read `~/.withip.conf`. Trim surrounding whitespace from each line and ignore blank lines. Require exactly one remaining line that compiles as a Go regexp. For missing or unreadable files, report the path and cause. For empty, multiline (multiple nonempty lines), or malformed input, explain the configuration error. Stop before lookup in each case.
3. Issue one GET to `https://ifconfig.me/ip` with a five-second deadline including reading the body. Never follow redirects or retry. Require HTTP 200 and a single IPv4 or IPv6 address after trimming surrounding whitespace. On timeout, transport or read error, unexpected status, or invalid body, explain the failure and stop.
4. During lookup animate a small npm-style spinning box beside `Checking IP…` on interactive stderr. Clear it before any diagnostic or command output. With redirected stderr emit one plain status line without animation or terminal controls.
5. Apply Go `regexp.MatchString` semantics to the trimmed address as returned. A substring match suffices. On mismatch, stop and display the configured expression and observed IP on aligned, labeled lines, for example

```text
IP mismatch
  Expected regexp  ^203\.0\.113\.
  Actual IP        198.51.100.7
```

6. On match, launch the executable directly once by name on PATH or supplied path. Preserve argument boundaries, flags, environment, working directory and all three standard streams. Use no implicit shell. Report lookup or launch errors with the command name and exit nonzero. Once launched, preserve the command's exact exit status and normal signal behavior. The lookup deadline never limits command runtime.

## Scope and Constraints

Include a root Go module and README instructions for building with `go build -o withip .`, creating the config and invoking the binary. Exclude Windows, packaged releases, alternate providers, VPN management and continuous monitoring.

## Risks

- The observed IP describes the route to ifconfig.me at check time. Document that proxies, split routing or later network changes can give the command a different route.
- Broad expressions can allow unintended addresses. Show `^203\.0\.113\.7$` in the README as an exact-address example with escaped dots and anchors.

## Accepted Decisions

- Keep one regexp and allow substring matches so users can express prefixes or anchor the whole address.
- Fail closed on uncertainty. One bounded attempt limits the delay when the service is unavailable.
- Keep animation on interactive stderr so pipelines receive only command output on stdout.

## Acceptance and Verification

| Result | How to verify |
|--------|---------------|
| Source build works on both targets | Build for macOS and Linux using the documented command with the corresponding Go target. |
| Invalid local input stops immediately | Use a temporary home, counting HTTP stub and marker command. Omit the command or use missing, unreadable, blank, malformed and two-pattern files. Expect usage or the relevant error, nonzero status, zero requests and no marker. |
| Lookup fails closed | Stub a redirect, HTTP error, transport or body failure, HTML, multiple addresses and a stalled response. Expect one attempt, diagnostic, nonzero status and no marker. Confirm the stall ends around five seconds. |
| Matching respects the user's pattern | Supply whitespace and blank lines around one pattern. Exercise a substring match, IPv6 match and anchored mismatch with trimmed responses. Only matches create the marker. Check both mismatch labels and values. |
| Execution is transparent | Run a helper by name and path with flags, spaces, empty and shell-special arguments. Check literal argv, environment, directory, stdin echo, separate streams and exits 0 and 23. Interrupt a running helper and compare with direct invocation. Try a missing executable and expect an error and nonzero status. |
| Progress stays readable | Delay a stub response in a pseudo-terminal and observe changing frames and cleanup on success and failure. Redirect stderr and check one plain status line, readable errors and no control sequences. |
