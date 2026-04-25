package main

import (
	"fmt"
	"os"

	"mysql-mcp-server-go/internal/config"
	"mysql-mcp-server-go/internal/database"
	"mysql-mcp-server-go/internal/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	db, err := database.NewMySQL(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mysql error: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	s := server.NewMCPServer(
		"mysql-mcp-server-go",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	tools.RegisterMySQLExecuteTool(s, db, cfg)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
