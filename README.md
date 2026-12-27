# withip

Run a command only when the public IP reported by ifconfig.me matches a Go regular expression.

Build on macOS or Linux with Go 1.25 or newer.

```sh
go build -o withip .
```

Create `~/.withip.conf` with one nonempty line. Replace the example address with yours. Matches can be partial, so use anchors and escape dots for an exact match.

```text
^203\.0\.113\.7$
```

Prefix a command and its arguments with `./withip`.

```sh
./withip git fetch origin
```

The check takes up to five seconds. A failed check or mismatch blocks execution and prints a diagnostic to stderr. The command runs directly and keeps its own exit status.

The check only measures the route to https://ifconfig.me/ip at that moment. Proxies, split routing, or later network changes can give the command a different route.
