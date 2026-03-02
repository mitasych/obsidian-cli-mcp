package tools

import (
	"strings"
	"testing"
)

func TestFilesList_NoParams(t *testing.T) {
	mock := &mockExecutor{output: "file1.md\nfile2.md"}
	handler := filesListHandler(mock)

	result, err := callTool(handler, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}
	if mock.lastArgs[0] != "files" {
		t.Errorf("expected 'files' command, got %v", mock.lastArgs)
	}
}

func TestFilesList_WithFolder(t *testing.T) {
	mock := &mockExecutor{output: "note.md"}
	handler := filesListHandler(mock)

	result, err := callTool(handler, map[string]any{"folder": "projects", "ext": ".md"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "folder=projects") {
		t.Errorf("missing folder arg: %v", mock.lastArgs)
	}
	if !strings.Contains(joined, "ext=.md") {
		t.Errorf("missing ext arg: %v", mock.lastArgs)
	}
}

func TestFilesList_Total(t *testing.T) {
	mock := &mockExecutor{output: "42"}
	handler := filesListHandler(mock)

	result, err := callTool(handler, map[string]any{"total": true})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "total") {
		t.Errorf("missing total flag: %v", mock.lastArgs)
	}
}