package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

func main() {
	var size [4]uint16
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stderr.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size)))
	// Use a fresh HTTP/1 connection to avoid transparent retries.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	sys := system{
		process:     process{Env: os.Environ(), Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr},
		Home:        os.Getenv("HOME"),
		ReadFile:    os.ReadFile,
		Transport:   &http.Transport{Proxy: http.ProxyFromEnvironment, Protocols: protocols},
		Interactive: errno == 0,
		Frame:       func(frame string) { fmt.Fprint(os.Stderr, "\r", frame) },
		Clear:       func() { fmt.Fprint(os.Stderr, "\r\033[2K") },
		Launch:      launch,
	}
	os.Exit(run(os.Args[1:], sys))
}

func launch(_ context.Context, args []string, p process) (int, error) {
	path, err := exec.LookPath(args[0])
	if err != nil {
		return 1, err
	}
	// Replace withip in place, retaining the current directory and open descriptors.
	return 1, syscall.Exec(path, args, p.Env)
}
