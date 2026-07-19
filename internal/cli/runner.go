package cli

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const DefaultTimeout = 30 * time.Second

// ensureDisplayEnv adds essential display environment variables that Electron
// needs on Linux. MCP hosts like Claude Desktop pass a minimal environment
// (HOME, PATH, etc.) without DISPLAY or XDG_RUNTIME_DIR, causing Obsidian's
// Electron process to segfault.
func ensureDisplayEnv(environ []string) []string {
	has := make(map[string]bool)
	for _, env := range environ {
		if k, _, ok := strings.Cut(env, "="); ok {
			has[k] = true
		}
	}

	defaults := map[string]string{
		"DISPLAY":              ":0",
		"XDG_RUNTIME_DIR":     fmt.Sprintf("/run/user/%d", os.Getuid()),
		"DBUS_SESSION_BUS_ADDRESS": fmt.Sprintf("unix:path=/run/user/%d/bus", os.Getuid()),
	}

	for k, v := range defaults {
		if !has[k] {
			environ = append(environ, k+"="+v)
		}
	}
	return environ
}

// Executor runs Obsidian CLI commands and returns their output.
type Executor interface {
	Run(ctx context.Context, args ...string) (string, error)
}

// Runner implements Executor by calling the obsidian binary via exec.Command.
type Runner struct {
	BinaryPath string
	Timeout    time.Duration
}

func (r *Runner) timeout() time.Duration {
	if r.Timeout > 0 {
		return r.Timeout
	}
	return DefaultTimeout
}

func (r *Runner) binaryPath() string {
	if r.BinaryPath != "" {
		return r.BinaryPath
	}
	return "obsidian"
}

func (r *Runner) Run(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()

	cmd := exec.CommandContext(ctx, r.binaryPath(), args...)

	cmd.Env = ensureDisplayEnv(os.Environ())

	// Open /dev/null for stdin so the Obsidian Electron process doesn't
	// inherit the MCP JSON-RPC pipe, which causes segfaults.
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		return "", fmt.Errorf("obsidian cli: failed to open %s: %w", os.DevNull, err)
	}
	defer devNull.Close()

	cmd.Stdin = devNull

	// Start in a new session (equivalent to setsid) so the Electron process
	// is fully detached from the parent's controlling terminal.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	// Capture stdout/stderr via real temp files instead of bytes.Buffer.
	// The obsidian CLI launches Obsidian as a detached Electron process
	// (Setsid), which inherits our stdout/stderr fds. With a bytes.Buffer,
	// os/exec wires those through internal pipes and cmd.Run() blocks until
	// EVERY holder of the write end closes it — including Obsidian, which
	// keeps the fd open for its entire lifetime. That hangs the tool call
	// until the MCP host gives up ("server timed out"), and the context
	// deadline does not help because killing the already-exited CLI process
	// does not stop the copy goroutine. A plain *os.File has no copy
	// goroutine, so Run() returns as soon as the CLI process itself exits.
	stdoutFile, err := os.CreateTemp("", "obsidian-mcp-out-*")
	if err != nil {
		return "", fmt.Errorf("obsidian cli: create stdout temp file: %w", err)
	}
	defer os.Remove(stdoutFile.Name())
	defer stdoutFile.Close()

	stderrFile, err := os.CreateTemp("", "obsidian-mcp-err-*")
	if err != nil {
		return "", fmt.Errorf("obsidian cli: create stderr temp file: %w", err)
	}
	defer os.Remove(stderrFile.Name())
	defer stderrFile.Close()

	cmd.Stdout = stdoutFile
	cmd.Stderr = stderrFile

	err = cmd.Run()

	outBytes, outReadErr := os.ReadFile(stdoutFile.Name())
	errBytes, errReadErr := os.ReadFile(stderrFile.Name())
	if outReadErr != nil || errReadErr != nil {
		log.Printf("warning: failed to read temp output files: out=%v err=%v", outReadErr, errReadErr)
	}
	output := strings.TrimSpace(string(outBytes))
	errOutput := strings.TrimSpace(string(errBytes))

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("obsidian cli: command timed out after %s", r.timeout())
		}
		msg := output
		if msg == "" {
			msg = errOutput
		}
		return "", fmt.Errorf("obsidian cli: %w — %s", err, msg)
	}

	return output, nil
}
