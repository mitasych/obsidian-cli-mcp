package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunner_Run_Success(t *testing.T) {
	r := &Runner{BinaryPath: "echo"}
	out, err := r.Run(context.Background(), "hello", "world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "hello world" {
		t.Errorf("got %q, want %q", out, "hello world")
	}
}

func TestRunner_Run_TrimsWhitespace(t *testing.T) {
	r := &Runner{BinaryPath: "echo"}
	out, err := r.Run(context.Background(), "  trimmed  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "trimmed" {
		t.Errorf("got %q, want trimmed output", out)
	}
}

func TestRunner_Run_CommandNotFound(t *testing.T) {
	r := &Runner{BinaryPath: "nonexistent_binary_xyz"}
	_, err := r.Run(context.Background(), "arg1")
	if err == nil {
		t.Fatal("expected error for nonexistent binary")
	}
	if !strings.Contains(err.Error(), "obsidian cli:") {
		t.Errorf("error should be wrapped with 'obsidian cli:' prefix, got: %v", err)
	}
}

func TestRunner_Run_Timeout(t *testing.T) {
	r := &Runner{
		BinaryPath: "sleep",
		Timeout:    100 * time.Millisecond,
	}
	_, err := r.Run(context.Background(), "10")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout message, got: %v", err)
	}
}

func TestRunner_Run_NonZeroExit(t *testing.T) {
	r := &Runner{BinaryPath: "false"}
	_, err := r.Run(context.Background())
	if err == nil {
		t.Fatal("expected error for non-zero exit")
	}
	if !strings.Contains(err.Error(), "obsidian cli:") {
		t.Errorf("error should be wrapped, got: %v", err)
	}
}

func TestRunner_Run_StderrInErrorMessage(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "fail-with-stderr.sh")
	body := "#!/bin/sh\necho 'something went wrong' >&2\nexit 1\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	r := &Runner{BinaryPath: script}
	_, err := r.Run(context.Background())
	if err == nil {
		t.Fatal("expected error for non-zero exit")
	}
	if !strings.Contains(err.Error(), "something went wrong") {
		t.Errorf("error should include stderr output, got: %v", err)
	}
}

// TestRunner_Run_DetachedChildDoesNotBlock is a regression test for the MCP
// timeout bug: the obsidian CLI launches Obsidian as a detached process
// (Setsid) that inherits the command's stdout/stderr fds and keeps them open
// for its whole lifetime. Run() must return as soon as the CLI process itself
// exits — not block until the detached child closes the inherited fds.
func TestRunner_Run_DetachedChildDoesNotBlock(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("setsid not available on this platform")
	}

	dir := t.TempDir()
	script := filepath.Join(dir, "fake-obsidian.sh")
	// Emit output, then spawn a detached child that inherits stdout/stderr and
	// holds them open for 5s, then exit immediately.
	// The 0.05s sleep gives the setsid child time to start and inherit the
	// stdout/stderr fds before the parent script exits. Without it, the child
	// might not yet hold the fds and the test would pass for the wrong reason.
	body := "#!/bin/sh\necho detached-ok\nsetsid sh -c 'sleep 5' &\nsleep 0.05\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	r := &Runner{BinaryPath: script, Timeout: 30 * time.Second}
	start := time.Now()
	out, err := r.Run(context.Background())
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "detached-ok" {
		t.Errorf("got %q, want %q", out, "detached-ok")
	}
	if elapsed > 2*time.Second {
		t.Errorf("Run blocked on detached child: took %v (want < 2s)", elapsed)
	}
}

func TestRunner_Defaults(t *testing.T) {
	r := &Runner{}
	if r.binaryPath() != "obsidian" {
		t.Errorf("default binary path should be 'obsidian', got %q", r.binaryPath())
	}
	if r.timeout() != DefaultTimeout {
		t.Errorf("default timeout should be %v, got %v", DefaultTimeout, r.timeout())
	}
}
