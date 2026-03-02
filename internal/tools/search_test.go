package tools

import (
	"strings"
	"testing"
)

func TestVaultSearch_Basic(t *testing.T) {
	mock := &mockExecutor{output: `[{"file":"test.md","matches":1}]`}
	handler := vaultSearchHandler(mock)

	result, err := callTool(handler, map[string]any{"query": "meeting"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "query=meeting") {
		t.Errorf("missing query arg: %v", mock.lastArgs)
	}
	if !strings.Contains(joined, "format=json") {
		t.Errorf("should always pass format=json: %v", mock.lastArgs)
	}
}

func TestVaultSearch_WithOptions(t *testing.T) {
	mock := &mockExecutor{output: "[]"}
	handler := vaultSearchHandler(mock)

	result, err := callTool(handler, map[string]any{
		"query": "test",
		"path":  "notes/",
		"limit": 5,
		"case":  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	for _, want := range []string{"path=notes/", "limit=5", "case"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in args: %v", want, mock.lastArgs)
		}
	}
}

func TestVaultSearch_MissingQuery(t *testing.T) {
	mock := &mockExecutor{}
	handler := vaultSearchHandler(mock)

	result, err := callTool(handler, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing query")
	}
}
