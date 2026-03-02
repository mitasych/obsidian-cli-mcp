package tools

import (
	"strings"
	"testing"
)

func TestPropertySet_Basic(t *testing.T) {
	mock := &mockExecutor{output: "OK"}
	handler := propertySetHandler(mock)

	result, err := callTool(handler, map[string]any{
		"name":  "status",
		"value": "done",
		"file":  "My Note",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "property:set") {
		t.Errorf("expected property:set command: %v", mock.lastArgs)
	}
	if !strings.Contains(joined, "name=status") {
		t.Errorf("missing name: %v", mock.lastArgs)
	}
	if !strings.Contains(joined, "value=done") {
		t.Errorf("missing value: %v", mock.lastArgs)
	}
}

func TestPropertySet_WithType(t *testing.T) {
	mock := &mockExecutor{output: "OK"}
	handler := propertySetHandler(mock)

	result, err := callTool(handler, map[string]any{
		"name":  "count",
		"value": "5",
		"type":  "number",
		"path":  "notes/test.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatal("unexpected error")
	}

	joined := strings.Join(mock.lastArgs, " ")
	if !strings.Contains(joined, "type=number") {
		t.Errorf("missing type: %v", mock.lastArgs)
	}
}

func TestPropertySet_MissingName(t *testing.T) {
	mock := &mockExecutor{}
	handler := propertySetHandler(mock)

	result, err := callTool(handler, map[string]any{"value": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing name")
	}
}

func TestPropertySet_MissingValue(t *testing.T) {
	mock := &mockExecutor{}
	handler := propertySetHandler(mock)

	result, err := callTool(handler, map[string]any{"name": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("expected error for missing value")
	}
}