# MySQL MCP Server (Go)

基于 Go 语言实现的 MySQL MCP（Model Context Protocol）服务器。

## 功能特性

- 通过 MCP 协议执行 SQL 查询和命令
- 支持参数化查询
- 可配置只读模式，防止误写操作
- 连接池和超时管理

## 安装

```bash
go build -o mysql-mcp-server-go ./cmd/mysql-mcp-server-go
```

## 配置

在工作目录下创建 `.env` 文件（或设置环境变量）：

```env
# MySQL 连接配置
MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_password
MYSQL_DATABASE=your_database

# 服务选项
ALLOW_WRITE=true
MYSQL_MULTIPLE_STATEMENTS=false
MYSQL_MAX_OPEN_CONNS=5
MYSQL_QUERY_TIMEOUT_SECONDS=30
```

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `MYSQL_HOST` | MySQL 服务器地址 | `127.0.0.1` |
| `MYSQL_PORT` | MySQL 服务器端口 | `3306` |
| `MYSQL_USER` | MySQL 用户名（必填） | - |
| `MYSQL_PASSWORD` | MySQL 密码（必填） | - |
| `MYSQL_DATABASE` | 数据库名称（必填） | - |
| `ALLOW_WRITE` | 是否允许写操作 | `false` |
| `MYSQL_MULTIPLE_STATEMENTS` | 是否允许多语句执行 | `false` |
| `MYSQL_MAX_OPEN_CONNS` | 最大连接数 | `5` |
| `MYSQL_QUERY_TIMEOUT_SECONDS` | 查询超时时间（秒） | `30` |

## 使用方法

### 集成 Claude Desktop

在 Claude Desktop 配置文件（`claude_desktop_config.json`）中添加：

```json
{
  "mcpServers": {
    "mysql": {
      "command": "/path/to/mysql-mcp-server-go",
      "env": {
        "MYSQL_HOST": "127.0.0.1",
        "MYSQL_PORT": "3306",
        "MYSQL_USER": "root",
        "MYSQL_PASSWORD": "your_password",
        "MYSQL_DATABASE": "your_database",
        "ALLOW_WRITE": "true"
      }
    }
  }
}
```

### MCP 工具：mysql_execute

执行 MySQL SQL 命令。

**参数：**
- `sql`（字符串，必填）：要执行的 SQL 命令，支持 `?` 占位符
- `params`（数组，可选）：位置参数，例如 `[1, "name"]`
- `mode`（字符串，可选）：执行模式 - `auto`、`query` 或 `exec`，默认为 `auto`

**示例：**

```json
{
  "sql": "SELECT * FROM users WHERE id = ?",
  "params": [1]
}
```

## 安全说明

- 默认以只读模式运行（`ALLOW_WRITE=false`）
- 写操作（INSERT、UPDATE、DELETE、DROP 等）在未启用 `ALLOW_WRITE=true` 时会被拦截
- 请使用参数化查询防止 SQL 注入

## 许可证

[MIT License](LICENSE)
