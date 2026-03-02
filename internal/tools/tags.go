package tools

import (
	"context"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func tagsListHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := []string{"tags", "format=json"}

		if v := request.GetString("file", ""); v != "" {
			args = append(args, "file="+v)
		}
		if v := request.GetString("path", ""); v != "" {
			args = append(args, "path="+v)
		}
		if request.GetBool("counts", false) {
			args = append(args, "counts")
		}
		if request.GetBool("total", false) {
			args = append(args, "total")
		}

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}