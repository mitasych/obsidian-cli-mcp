package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// mockExecutor records calls and returns a preset response.
type mockExecutor struct {
	lastArgs []string
	output   string
	err      error
}

func (m *mockExecutor) Run(_ context.Context, args ...string) (string, error) {
	m.lastArgs = args
	return m.output, m.err
}

func callTool(handler server.ToolHandlerFunc, params map[string]any) (*mcp.CallToolResult, error) {
	req := mcp.CallToolRequest{}
	req.Params.Arguments = params
	return handler(context.Background(), req)
}

func TestNoteRead_WithPath(t *testing.T) {
	mock := &mockExecutor{output: "# Hello\nWorld"}
	handler := noteReadHandler(mock)

	result, err := callTool(handler, map[string]any{"path": "notes/test.md"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("unexpected error result: %v", result.Content)
	}

	if mock.lastArgs[0] != "read" || mock.lastArgs[1] != "path=notes/test.md" {
		t.Errorf("unexpected args: %v", mock.lastArgs)
	}
}

func TestNoteRead_WithFile(t *testing.T) {
	mock := &mockExecutor{output: "content"}
	handler := noteReadHandler(mock)

	result, err := callTool(handler, map[string]any{"file": "My Note"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error result")
	}
	if mock.lastArgs[1] != "file=My Note" {
		t.Errorf("unexpected args: %v", mock.lastArgs)
	}
}

func TestNoteRead_MissingParams(t *testing.T) {
	mock := &mockExecutor{}
	handler := noteReadHandler(mock)

	result, err := callTool(handler, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing file/path")
	}
}

func TestNoteCreate_Basic(t *testing.T) {
	mock := &mockExecutor{output: "Created"}
	handler := noteCreateHandler(mock)

	result, err := callTool(handler, map[string]any{"name": "Test Note"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}
	if mock.lastArgs[0] != "create" || mock.lastArgs[1] != "name=Test Note" {
		t.Errorf("unexpected args: %v", mock.lastArgs)
	}
}

func TestNoteCreate_AllParams(t *testing.T) {
	mock := &mockExecutor{output: "Created"}
	handler := noteCreateHandler(mock)

	result, err := callTool(handler, map[string]any{
		"name":      "Test",
		"path":      "folder/subfolder",
		"content":   "Hello world",
		"template":  "Daily",
		"overwrite": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	for _, want := range []string{"name=Test", "path=folder/subfolder", "content=Hello world", "template=Daily", "overwrite"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q: %v", want, mock.lastArgs)
		}
	}
}

func TestNoteCreate_MissingName(t *testing.T) {
	mock := &mockExecutor{}
	handler := noteCreateHandler(mock)

	result, err := callTool(handler, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing name")
	}
}

func TestNoteAppend_Success(t *testing.T) {
	mock := &mockExecutor{output: "OK"}
	handler := noteAppendHandler(mock)

	result, err := callTool(handler, map[string]any{"file": "Note", "content": "new text"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}
	if mock.lastArgs[0] != "append" {
		t.Errorf("expected 'append' command, got %v", mock.lastArgs)
	}
}

func TestNoteAppend_MissingContent(t *testing.T) {
	mock := &mockExecutor{}
	handler := noteAppendHandler(mock)

	result, err := callTool(handler, map[string]any{"file": "Note"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing content")
	}
}

func TestNotePrepend_Success(t *testing.T) {
	mock := &mockExecutor{output: "OK"}
	handler := notePrependHandler(mock)

	result, err := callTool(handler, map[string]any{"path": "test.md", "content": "header"})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}
	if mock.lastArgs[0] != "prepend" {
		t.Errorf("expected 'prepend' command, got %v", mock.lastArgs)
	}
}
