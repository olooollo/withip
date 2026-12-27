package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type process struct {
	Dir            string
	Env            []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

type system struct {
	process
	Home        string
	ReadFile    func(string) ([]byte, error)
	Transport   http.RoundTripper
	Interactive bool
	// Terminal operations on stderr.
	Frame func(string)
	Clear func()
	// Direct executable invocation. The adapter resolves bare names on PATH.
	Launch func(context.Context, []string, process) (int, error)
}

// run receives arguments after the wrapper name.
func run(args []string, sys system) int {
	if len(args) == 0 {
		fmt.Fprintln(sys.Stderr, "Usage: withip command [args...]")
		return 1
	}
	if sys.Home == "" {
		fmt.Fprintln(sys.Stderr, "Cannot locate ~/.withip.conf: HOME is unset")
		return 1
	}
	path := filepath.Join(sys.Home, ".withip.conf")
	data, err := sys.ReadFile(path)
	if err != nil {
		fmt.Fprintf(sys.Stderr, "Cannot read %s: %v\n", path, err)
		return 1
	}
	pattern := strings.TrimSpace(string(data))
	if pattern == "" || strings.Contains(pattern, "\n") {
		fmt.Fprintf(sys.Stderr, "%s requires exactly one nonempty regexp line\n", path)
		return 1
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		fmt.Fprintf(sys.Stderr, "Invalid regexp in %s: %v\n", path, err)
		return 1
	}
	address, err := lookup(sys)
	if err != nil {
		fmt.Fprintf(sys.Stderr, "IP lookup failed: %v\n", err)
		return 1
	}
	if !re.MatchString(address) {
		fmt.Fprintf(sys.Stderr, "IP mismatch\n  Expected regexp  %s\n  Actual IP        %s\n", pattern, address)
		return 1
	}
	status, err := sys.Launch(context.Background(), args, sys.process)
	if err != nil {
		fmt.Fprintf(sys.Stderr, "Cannot launch %s: %v\n", args[0], err)
		return 1
	}
	return status
}

func lookup(sys system) (string, error) {
	stop := progress(sys)
	defer stop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://ifconfig.me/ip", nil)
	if err != nil {
		return "", err
	}
	resp, err := sys.Transport.RoundTrip(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	address := strings.TrimSpace(string(body))
	if net.ParseIP(address) == nil {
		return "", fmt.Errorf("expected a single IP address")
	}
	return address, nil
}

func progress(sys system) func() {
	const label = "Checking IP…"
	if !sys.Interactive {
		fmt.Fprintln(sys.Stderr, label)
		return func() {}
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		frames := []rune("◰◳◲◱")
		for i := 0; ; i++ {
			sys.Frame(string(frames[i%len(frames)]) + " " + label)
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
		}
	}()
	return func() { close(stop); <-done; sys.Clear() }
}
