package tools

import (
	"strings"
	"testing"
)

func TestTagsList_Default(t *testing.T) {
	mock := &mockExecutor{output: `[{"tag":"project","count":5}]`}
	handler := tagsListHandler(mock)

	result, err := callTool(handler, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "format=json") {
		t.Errorf("should always pass format=json: %v", mock.lastArgs)
	}
}

func TestTagsList_WithOptions(t *testing.T) {
	mock := &mockExecutor{output: "[]"}
	handler := tagsListHandler(mock)

	result, err := callTool(handler, map[string]any{
		"file":   "My Note",
		"counts": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "file=My Note") {
		t.Errorf("missing file: %v", mock.lastArgs)
	}
	if !strings.Contains(joined, "counts") {
		t.Errorf("missing counts: %v", mock.lastArgs)
	}
}