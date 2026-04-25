package tools

import (
	"context"
	"database/sql"
	"strings"

	"mysql-mcp-server-go/internal/config"
	"mysql-mcp-server-go/internal/result"
	"mysql-mcp-server-go/internal/sqlutil"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterMySQLExecuteTool(s *server.MCPServer, db *sql.DB, cfg config.Config) {
	tool := mcp.NewTool(
		"mysql_execute",
		mcp.WithDescription("Execute a MySQL SQL command. Write commands require ALLOW_WRITE=true."),
		mcp.WithString(
			"sql",
			mcp.Required(),
			mcp.Description("SQL command to execute. Use ? placeholders for parameters."),
		),
		mcp.WithArray(
			"params",
			mcp.Description("Optional positional parameters, for example [1, \"name\"]."),
		),
		mcp.WithString(
			"mode",
			mcp.Description("Execution mode: auto, query, or exec. Default is auto."),
			mcp.Enum("auto", "query", "exec"),
		),
	)

	s.AddTool(tool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		sqlText, err := request.RequireString("sql")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		sqlText = strings.TrimSpace(sqlText)
		if sqlText == "" {
			return mcp.NewToolResultError("sql is required"), nil
		}

		args := request.GetArguments()

		params := make([]any, 0)
		if rawParams, ok := args["params"]; ok {
			parsedParams, ok := rawParams.([]any)
			if !ok {
				return mcp.NewToolResultError("params must be an array"), nil
			}
			params = parsedParams
		}

		mode := "auto"
		if rawMode, ok := args["mode"].(string); ok && rawMode != "" {
			mode = rawMode
		}

		command := sqlutil.Command(sqlText)
		isWrite := sqlutil.IsWriteOrDangerousCommand(sqlText)

		if !cfg.AllowWrite && isWrite {
			return mcp.NewToolResultError(result.ToJSON(map[string]any{
				"rejected": true,
				"reason":   "Write or dangerous SQL command rejected. Set ALLOW_WRITE=true to allow it.",
				"command":  command,
				"sql":      sqlText,
			})), nil
		}

		timeoutCtx, cancel := context.WithTimeout(ctx, cfg.QueryTimeout)
		defer cancel()

		switch mode {
		case "query":
			return executeQuery(timeoutCtx, db, command, sqlText, params)
		case "exec":
			return executeExec(timeoutCtx, db, command, sqlText, params)
		default:
			if sqlutil.IsQueryCommand(sqlText) {
				return executeQuery(timeoutCtx, db, command, sqlText, params)
			}
			return executeExec(timeoutCtx, db, command, sqlText, params)
		}
	})
}

func executeQuery(
	ctx context.Context,
	db *sql.DB,
	command string,
	sqlText string,
	params []any,
) (*mcp.CallToolResult, error) {
	rows, err := db.QueryContext(ctx, sqlText, params...)
	if err != nil {
		return mcp.NewToolResultError(result.ToJSON(map[string]any{
			"error":  err.Error(),
			"sql":    sqlText,
			"params": params,
		})), nil
	}

	queryResult, err := result.RowsToResult(rows)
	if err != nil {
		return mcp.NewToolResultError(result.ToJSON(map[string]any{
			"error":  err.Error(),
			"sql":    sqlText,
			"params": params,
		})), nil
	}

	return mcp.NewToolResultText(result.ToJSON(map[string]any{
		"command": command,
		"sql":     sqlText,
		"params":  params,
		"result":  queryResult,
	})), nil
}

func executeExec(
	ctx context.Context,
	db *sql.DB,
	command string,
	sqlText string,
	params []any,
) (*mcp.CallToolResult, error) {
	execResult, err := db.ExecContext(ctx, sqlText, params...)
	if err != nil {
		return mcp.NewToolResultError(result.ToJSON(map[string]any{
			"error":  err.Error(),
			"sql":    sqlText,
			"params": params,
		})), nil
	}

	return mcp.NewToolResultText(result.ToJSON(map[string]any{
		"command": command,
		"sql":     sqlText,
		"params":  params,
		"result":  result.ExecToResult(execResult),
	})), nil
}
