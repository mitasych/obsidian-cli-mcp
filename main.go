package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/mitasych/obsidian-cli-mcp/internal/cli"
	"github.com/mitasych/obsidian-cli-mcp/internal/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer("obsidian-mcp", "0.1.0")

	runner := &cli.Runner{
		BinaryPath: getEnvOr("OBSIDIAN_PATH", "obsidian"),
		Timeout:    parseTimeoutEnv("OBSIDIAN_TIMEOUT"),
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

// parseTimeoutEnv reads a per-command timeout from the given env var. It accepts
// a Go duration string ("45s", "2m") or a bare number of seconds ("60"). It
// returns 0 when the var is unset or invalid, so Runner falls back to its
// default timeout. Warnings go to stderr, which is safe for the stdio transport.
func parseTimeoutEnv(key string) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return 0
	}
	if d, err := time.ParseDuration(v); err == nil {
		if d <= 0 {
			log.Printf("warning: %s=%q is not positive; using default timeout", key, v)
			return 0
		}
		return d
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs <= 0 {
			log.Printf("warning: %s=%q is not positive; using default timeout", key, v)
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	log.Printf("warning: %s=%q is not a valid duration; using default timeout", key, v)
	return 0
}
