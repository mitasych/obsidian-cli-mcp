package tools

import (
	"context"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func filesListHandler(exec cli.Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := []string{"files"}

		if v := request.GetString("folder", ""); v != "" {
			args = append(args, "folder="+v)
		}
		//if v := request.GetString("ext", ""); v != "" {
		//	args = append(args, "ext="+v)
		//}
		//if request.GetBool("total", false) {
		//	args = append(args, "total")
		//}

		out, err := exec.Run(ctx, args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}
