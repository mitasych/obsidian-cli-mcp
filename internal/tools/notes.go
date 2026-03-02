package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func noteReadHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fileOrPath := request.GetString("fileOrPath", "")
		if fileOrPath == "" {
			return mcp.NewToolResultError("either 'file' or 'path' is required"), nil
		}

		args := []string{"read", "file=" + fileOrPath}
		out, err := exec.Run(ctx, args...)

		notFoundErr := fmt.Sprintf("File \"%s\" not found", fileOrPath)
		if err != nil && strings.Contains(err.Error(), notFoundErr) {
			args = []string{"read", "path=" + fileOrPath}
			out, err = exec.Run(ctx, args...)
		}

		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}

func noteCreateHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name := request.GetString("name", "")
		if name == "" {
			return mcp.NewToolResultError("'name' is required"), nil
		}

		args := []string{"create", "name=" + name}

		if v := request.GetString("path", ""); v != "" {
			args = append(args, "path="+v)
		}
		if v := request.GetString("content", ""); v != "" {
			args = append(args, "content="+v)
		}
		if v := request.GetString("template", ""); v != "" {
			args = append(args, "template="+v)
		}
		if request.GetBool("overwrite", false) {
			args = append(args, "overwrite")
		}

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}

func noteAppendHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		content := request.GetString("content", "")
		if content == "" {
			return mcp.NewToolResultError("'content' is required"), nil
		}

		args := []string{"append"}
		if v := request.GetString("path", ""); v != "" {
			args = append(args, "path="+v)
		} else if v := request.GetString("file", ""); v != "" {
			args = append(args, "file="+v)
		} else {
			return mcp.NewToolResultError("either 'file' or 'path' is required"), nil
		}
		args = append(args, "content="+content)

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}

func notePrependHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		content := request.GetString("content", "")
		if content == "" {
			return mcp.NewToolResultError("'content' is required"), nil
		}

		args := []string{"prepend"}
		if v := request.GetString("path", ""); v != "" {
			args = append(args, "path="+v)
		} else if v := request.GetString("file", ""); v != "" {
			args = append(args, "file="+v)
		} else {
			return mcp.NewToolResultError("either 'file' or 'path' is required"), nil
		}
		args = append(args, "content="+content)

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}
