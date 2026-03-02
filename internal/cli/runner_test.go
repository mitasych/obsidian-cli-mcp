package cli

import (
	"context"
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

func TestRunner_Defaults(t *testing.T) {
	r := &Runner{}
	if r.binaryPath() != "obsidian" {
		t.Errorf("default binary path should be 'obsidian', got %q", r.binaryPath())
	}
	if r.timeout() != DefaultTimeout {
		t.Errorf("default timeout should be %v, got %v", DefaultTimeout, r.timeout())
	}
}
