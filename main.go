package main

import (
	"log"
	"os"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"
	"github.com/mitasych/obsidian-cli-mcp/internal/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer("obsidian-mcp", "0.1.0")

	runner := &cli.Runner{
		BinaryPath: getEnvOr("OBSIDIAN_PATH", "obsidian"),
	}

	tools.RegisterAll(s, runner)

	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnvOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
