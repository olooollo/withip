package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const ip = "203.0.113.7"
const config = "/virtual/home/.withip.conf"

type fixture struct {
	system
	out, err                  bytes.Buffer
	reads, requests, launches int
	pattern, body             string
	fileErr                   error
	respond                   transport
	child                     func(context.Context, []string, process) (int, error)
}

func setup(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{pattern: `^203\.0\.113\.7$`, body: ip}
	f.Home = "/virtual/home"
	f.process = process{"/virtual/project", []string{"PATH=/virtual/bin", "VALUE=a b"}, strings.NewReader("input"), &f.out, &f.err}
	f.ReadFile = func(path string) ([]byte, error) {
		f.reads++
		if path != config {
			t.Errorf("read %q, want %q", path, config)
		}
		if f.fileErr != nil {
			return nil, f.fileErr
		}
		return []byte(f.pattern), nil
	}
	f.Transport = transport(func(r *http.Request) (*http.Response, error) {
		f.requests++
		if f.reads == 0 {
			t.Error("lookup before configuration")
		}
		if r.Method != "GET" || r.URL.String() != "https://ifconfig.me/ip" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		if f.respond != nil {
			return f.respond(r)
		}
		return response(200, f.body), nil
	})
	f.Frame = func(string) { t.Error("unexpected frame") }
	f.Clear = func() { t.Error("unexpected clear") }
	f.Launch = func(ctx context.Context, args []string, p process) (int, error) {
		f.launches++
		if f.requests != 1 {
			t.Errorf("launch after %d requests", f.requests)
		}
		if f.child != nil {
			return f.child(ctx, args, p)
		}
		return 0, nil
	}
	return f
}

func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Status: fmt.Sprintf("%d %s", code, http.StatusText(code)), Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

// All wrappers must leave stdout exclusively to the child.
func (f *fixture) check(t *testing.T, args []string, status, requests, launches int, stdout string) string {
	t.Helper()
	got := run(args, f.system)
	if status == -1 {
		if got <= 0 || got > 255 {
			t.Errorf("expected nonzero exit, got %d", got)
		}
	} else if got != status {
		t.Errorf("exit %d, want %d", got, status)
	}
	if f.requests != requests || f.launches != launches {
		t.Errorf("requests/launches %d/%d, want %d/%d", f.requests, f.launches, requests, launches)
	}
	if f.out.String() != stdout {
		t.Errorf("stdout %q, want %q", f.out.String(), stdout)
	}
	msg := f.err.String()
	if !f.Interactive {
		if regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`).MatchString(msg) {
			t.Errorf("control characters in %q", msg)
		}
		if requests > 0 {
			line, rest, ok := strings.Cut(msg, "\n")
			if !ok || !regexp.MustCompile(`^Checking IP(…|\.\.\.)$`).MatchString(line) || strings.Contains(rest, "Checking IP") {
				t.Errorf("want one plain status line first, got %q", msg)
			}
			msg = rest
		} else if strings.Contains(msg, "Checking IP") {
			t.Errorf("premature progress %q", msg)
		}
	}
	return msg
}

func require(t *testing.T, msg, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?i)" + pattern).MatchString(msg) {
		t.Errorf("stderr %q does not match %q", msg, pattern)
	}
}

func TestMissingCommand(t *testing.T) {
	f := setup(t)
	msg := f.check(t, nil, -1, 0, 0, "")
	require(t, msg, `usage.*withip.*(command|cmd|program|executable)`)
	if f.reads != 0 {
		t.Error("configuration read without command")
	}
}

func TestConfigFailure(t *testing.T) {
	for _, c := range []struct {
		name, input string
		err         error
		reason      string
	}{
		{"missing", "", fs.ErrNotExist, "does not exist|not found|no such"},
		{"unreadable", "", fs.ErrPermission, "permission|denied"},
		{"empty", "", nil, "empty|missing|required|exactly one|no .*pattern"},
		{"blank", " \t\r\n \n", nil, "empty|blank|missing|required|exactly one|no .*pattern"},
		{"multiple", ".*\n \n.*", nil, "multiple|exactly one|more than one|single|only one"},
		{"invalid Go regexp", "(?=203)", nil, "regexp|regex|expression|syntax|unsupported"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.pattern = c.input
			f.fileErr = c.err
			msg := f.check(t, []string{"tool"}, -1, 0, 0, "")
			require(t, msg, c.reason)
			if f.reads == 0 {
				t.Error("configuration never read")
			}
			if c.err != nil {
				require(t, msg, `(/virtual/home|~)/\.withip\.conf`)
			}
		})
	}
}

func TestMatch(t *testing.T) {
	for _, c := range []struct{ name, pattern, address string }{
		{"exact", " \n\t ^203\\.0\\.113\\.7$ \r\n\n", " \t" + ip + "\r\n"},
		{"substring", `0\.11`, ip},
		{"prefix", `^203\.0\.`, ip},
		{"IPv6", "db8::", "2001:db8::1"},
		{"original IPv6", "^2001:0DB8:0000::A$", " \n2001:0DB8:0000::A\t"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.pattern = c.pattern
			f.body = c.address
			if msg := f.check(t, []string{"tool"}, 0, 1, 1, ""); msg != "" {
				t.Errorf("extra stderr %q", msg)
			}
		})
	}
}

func TestMismatch(t *testing.T) {
	f := setup(t)
	pattern := `^203\.0\.113\.7$`
	f.pattern = "  " + pattern + " \n"
	f.body = " 203.0.113.70\n"
	msg := f.check(t, []string{"tool"}, -1, 1, 0, "")
	expected := regexp.MustCompile(`(?im)^([^\n]*(?:expected|regexp|pattern)[^\n]*)` + regexp.QuoteMeta(pattern) + `[ \t]*$`).FindStringSubmatch(msg)
	actual := regexp.MustCompile(`(?im)^([^\n]*(?:actual|observed|ip)[^\n]*)203\.0\.113\.70[ \t]*$`).FindStringSubmatch(msg)
	if expected == nil || actual == nil || len(expected[1]) != len(actual[1]) {
		t.Errorf("want aligned labeled mismatch values, got %q", msg)
	}
}

type reader func([]byte) (int, error)

func (r reader) Read(b []byte) (int, error) { return r(b) }

func TestLookupFailure(t *testing.T) {
	for _, c := range []struct {
		name         string
		code         int
		body, reason string
	}{
		{"redirect", 302, ip, "302|redirect|status"},
		{"error status", 503, ip, "503|status|unavailable"},
		{"other success", 201, ip, "201|status|created"},
		{"transport", 0, "", "transport|lookup|request|connect|offline|network"},
		{"read", 200, ip, "read|truncated|EOF|body"},
		{"empty", 200, "", ""},
		{"blank", 200, " \r\n", ""},
		{"malformed", 200, "256.1.1.1", ""},
		{"bad IPv6", 200, "2001:::1", ""},
		{"HTML", 200, "<p>" + ip + "</p>", ""},
		{"two lines", 200, ip + "\n::1", ""},
		{"two inline", 200, ip + " 198.51.100.1", ""},
		{"CIDR", 200, ip + "/32", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.pattern = ".*"
			f.respond = func(req *http.Request) (*http.Response, error) {
				if c.code == 0 {
					return nil, errors.New("offline")
				}
				res := response(c.code, c.body)
				if c.code == 302 {
					res.Header.Set("Location", "https://example.invalid/next")
				}
				if c.name == "read" {
					res.Body = io.NopCloser(io.MultiReader(res.Body, reader(func([]byte) (int, error) { return 0, io.ErrUnexpectedEOF })))
				}
				return res, nil
			}
			msg := f.check(t, []string{"tool"}, -1, 1, 0, "")
			if c.reason == "" {
				require(t, msg, "invalid|malformed|empty|expected|not .*ip|single|multiple|parse|bad response")
			} else {
				require(t, msg, c.reason)
			}
		})
	}
}

func stall(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(9 * time.Second):
		return errors.New("test watchdog")
	}
}

func TestDeadline(t *testing.T) {
	for _, phase := range []string{"headers", "body"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := setup(t)
				f.respond = func(req *http.Request) (*http.Response, error) {
					if phase == "headers" {
						return nil, stall(req.Context())
					}
					time.Sleep(3 * time.Second)
					res := response(200, "")
					res.Body = io.NopCloser(reader(func([]byte) (int, error) { return 0, stall(req.Context()) }))
					return res, nil
				}
				start := time.Now()
				msg := f.check(t, []string{"tool"}, -1, 1, 0, "")
				require(t, msg, "timeout|timed out|deadline")
				if elapsed := time.Since(start); elapsed != 5*time.Second {
					t.Errorf("lookup took %s", elapsed)
				}
			})
		})
	}
}

func TestProgress(t *testing.T) {
	for _, scenario := range []string{"success", "lookup failure", "mismatch", "redirected"} {
		t.Run(scenario, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := setup(t)
				f.Interactive = scenario != "redirected"
				active := false
				lastFrame := ""
				changes := 0
				if f.Interactive {
					f.Frame = func(frame string) {
						active = true
						require(t, frame, `Checking IP(…|\.\.\.)`)
						if lastFrame != "" && frame != lastFrame {
							changes++
						}
						lastFrame = frame
					}
					f.Clear = func() {
						if f.err.Len() != 0 || f.launches != 0 {
							t.Error("progress cleared too late")
						}
						active = false
					}
				}
				f.respond = func(req *http.Request) (*http.Response, error) {
					synctest.Wait()
					for second := 1; second <= 2; second++ {
						before := changes
						time.Sleep(time.Second)
						synctest.Wait()
						if f.Interactive && (!active || changes == before) {
							t.Errorf("expected visible animation to advance during lookup second %d", second)
						}
					}
					if !f.Interactive && !strings.Contains(f.err.String(), "Checking IP") {
						t.Error("no status during lookup")
					}
					if scenario == "lookup failure" {
						return nil, errors.New("offline")
					}
					if scenario == "mismatch" {
						return response(200, "::1"), nil
					}
					return response(200, ip), nil
				}
				f.child = func(context.Context, []string, process) (int, error) {
					if active {
						t.Error("progress visible at launch")
					}
					return 0, nil
				}
				if scenario == "success" || scenario == "redirected" {
					if msg := f.check(t, []string{"tool"}, 0, 1, 1, ""); msg != "" {
						t.Errorf("extra stderr %q", msg)
					}
				} else {
					msg := f.check(t, []string{"tool"}, -1, 1, 0, "")
					require(t, msg, "offline|lookup|request|connect|mismatch|::1|network")
				}
				if active {
					t.Error("progress left visible")
				}
			})
		})
	}
}

func TestLaunch(t *testing.T) {
	for _, c := range []struct {
		name, cmd string
		status    int
	}{
		{"name", "tool", 0}, {"absolute", "/virtual/my tool", 23}, {"relative", "./tool", 255},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := setup(t)
				want := []string{c.cmd, "-x", "--flag=value", "two words", "", `$HOME; * | $(echo hi) >out "quoted"`, ""}
				env := slices.Clone(f.Env)
				f.child = func(ctx context.Context, args []string, p process) (int, error) {
					if !slices.Equal(args, want) {
						t.Errorf("direct argv %q, want %q", args, want)
					}
					if p.Dir != f.Dir || !slices.Equal(p.Env, env) {
						t.Errorf("unexpected cwd/env %q %q", p.Dir, p.Env)
					}
					time.Sleep(7 * time.Second)
					if ctx.Err() != nil {
						t.Errorf("child canceled: %v", ctx.Err())
					}
					if p.Stdin == nil || p.Stdout == nil || p.Stderr == nil {
						t.Error("missing streams")
						return 1, nil
					}
					if _, err := io.Copy(p.Stdout, p.Stdin); err != nil {
						t.Error(err)
					}
					fmt.Fprint(p.Stderr, "child error")
					return c.status, nil
				}
				if msg := f.check(t, slices.Clone(want), c.status, 1, 1, "input"); msg != "child error" {
					t.Errorf("child stderr %q", msg)
				}
			})
		})
	}
}

func TestLaunchFailure(t *testing.T) {
	for _, c := range []struct {
		name, cmd string
		err       error
	}{
		{"missing", "absent-tool", fs.ErrNotExist}, {"denied", "./blocked", fs.ErrPermission},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.child = func(context.Context, []string, process) (int, error) { return 0, c.err }
			msg := f.check(t, []string{c.cmd}, -1, 1, 1, "")
			require(t, msg, regexp.QuoteMeta(c.cmd))
			require(t, msg, "error|failed|cannot|denied|not found|does not exist|no such|permission|unable|could not")
		})
	}
}
