# withip unit coverage

[Approved behavior](user-spec.md) maps to [run_test.go](../../run_test.go). The unit owns the decisions from argv through process dispatch and exit status. The fake system supplies external effects only. Go 1.25 or newer is needed for the virtual clock in testing/synctest.

| Spec and acceptance result | Test cases | Observable contract |
|---|---|---|
| 1 · Invalid local input | TestMissingCommand | Usage on stderr, failure, no reads, requests or launches |
| 2 · Invalid local input | TestConfigFailure/{missing,unreadable,empty,blank,multiple,invalid Go regexp} | Correct home path, file path and cause for I/O errors, explanation for bad content, no request or launch |
| 2, 5 · Valid configuration | TestMatch/exact | Trim lines, ignore blanks, accept one anchored pattern and trimmed address |
| 3 · One lookup | All lookup scenarios via setup and check | GET to the exact HTTPS endpoint after configuration, exactly one request even on failure |
| 3 · Fail closed | TestLookupFailure/{redirect,error status,other success,transport,read} | No redirect follow or retry, require 200, reject incomplete reads even after valid IP bytes |
| 3 · Validate response | TestLookupFailure/{empty,blank,malformed,bad IPv6,HTML,two lines,two inline,CIDR} | Reject invalid or multiple addresses even with a permissive regexp |
| 3 · Five seconds total | TestDeadline/{headers,body} | Request stalls immediately or after three virtual seconds of header latency. Both terminate at five seconds |
| 5 · Match | TestMatch/{substring,prefix,IPv6,original IPv6} | Partial matches work, original trimmed IPv6 spelling survives validation |
| 5 · Mismatch | TestMismatch | Anchored near miss blocks launch and reports aligned labeled pattern and IP |
| 4 · Interactive progress | TestProgress/{success,lookup failure,mismatch} | Visible frame changes in each of two consecutive virtual seconds while the request is pending, cleared before launch or diagnostics |
| 4 · Redirected progress | TestProgress/redirected and fixture.check | One plain line during lookup, no terminal operations, stdout reserved for child |
| 6 · Transparent execution | TestLaunch/{name,absolute,relative} | Single direct argv including literal metacharacters and empty arguments, environment and directory, stdin echo, separate outputs, exits 0, 23 and 255, child context live after seven virtual seconds |
| 6 · Execution errors | TestLaunchFailure/{missing,denied} | Named error and failure when the direct launcher reports lookup or start failure |

All blocked cases require a nonzero process status and empty stdout. Pre-launch failures require zero launches. Lookup failures also require a diagnostic after progress.

## Verification baseline

With only the [stub](../../run.go), go test ./... compiled and exited 1 on Go 1.27.1 darwin/arm64. All 37 leaf cases failed. The stub returns an invalid status of -1 without performing any operations. No production behavior has been verified yet.

## Additional verification when implementation exists

- Build smoke checks should run go build -o withip . for macOS and Linux and verify the README instructions.
- Filesystem integration should use an isolated home and check home resolution and actual permission errors.
- HTTP integration should use a controlled local service to check real cancellation, body stalls, transport retries and redirects.
- PTY tests should verify stderr detection independent of stdout, spinning box appearance, line erasure and diagnostic alignment in terminal columns.
- Process integration should use a helper on both targets to check PATH resolution, direct execution without shell expansion, inherited descriptors, environment, cwd, exit status, long runtime and signal behavior compared with direct invocation.
