package sqlutil

import (
	"regexp"
	"strings"
)

var firstWordPattern = regexp.MustCompile(`(?i)^([a-z]+)`)

func NormalizeSQL(sql string) string {
	value := strings.TrimSpace(sql)

	for strings.HasPrefix(value, "/*") {
		end := strings.Index(value, "*/")
		if end == -1 {
			break
		}
		value = strings.TrimSpace(value[end+2:])
	}

	for strings.HasPrefix(value, "--") {
		end := strings.Index(value, "\n")
		if end == -1 {
			return ""
		}
		value = strings.TrimSpace(value[end+1:])
	}

	return value
}

func Command(sql string) string {
	normalized := strings.ToLower(NormalizeSQL(sql))
	match := firstWordPattern.FindStringSubmatch(normalized)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func IsQueryCommand(sql string) bool {
	switch Command(sql) {
	case "select", "show", "describe", "desc", "explain", "with":
		return true
	default:
		return false
	}
}

func IsWriteOrDangerousCommand(sql string) bool {
	switch Command(sql) {
	case
		"insert",
		"update",
		"delete",
		"replace",
		"create",
		"alter",
		"drop",
		"truncate",
		"grant",
		"revoke",
		"call",
		"set",
		"load",
		"rename",
		"lock",
		"unlock",
		"start",
		"begin",
		"commit",
		"rollback":
		return true
	default:
		return false
	}
}
