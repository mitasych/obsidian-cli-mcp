package tools

import (
	"context"
	"strconv"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func vaultSearchHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query := request.GetString("query", "")
		if query == "" {
			return mcp.NewToolResultError("'query' is required"), nil
		}

		args := []string{"search", "query=" + query, "format=json"}

		if v := request.GetString("path", ""); v != "" {
			args = append(args, "path="+v)
		}
		if v := request.GetInt("limit", 0); v > 0 {
			args = append(args, "limit="+strconv.Itoa(v))
		}
		if request.GetBool("case", false) {
			args = append(args, "case")
		}

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}
