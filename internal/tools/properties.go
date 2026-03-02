package tools

import (
	"context"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func propertySetHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name := request.GetString("name", "")
		if name == "" {
			return mcp.NewToolResultError("'name' is required"), nil
		}
		value := request.GetString("value", "")
		if value == "" {
			return mcp.NewToolResultError("'value' is required"), nil
		}

		args := []string{"property:set", "name=" + name, "value=" + value}

		if v := request.GetString("type", ""); v != "" {
			args = append(args, "type="+v)
		}
		if v := request.GetString("path", ""); v != "" {
			args = append(args, "path="+v)
		} else if v := request.GetString("file", ""); v != "" {
			args = append(args, "file="+v)
		}

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}
