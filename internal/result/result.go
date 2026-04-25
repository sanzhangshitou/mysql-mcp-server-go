package result

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type QueryResult struct {
	Type    string           `json:"type"`
	Count   int              `json:"count"`
	Columns []string         `json:"columns"`
	Rows    []map[string]any `json:"rows"`
}

type ExecResult struct {
	Type         string `json:"type"`
	RowsAffected int64  `json:"rowsAffected"`
	LastInsertID int64  `json:"lastInsertId"`
}

func ToJSON(value any) string {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error":"failed to marshal result: %s"}`, err.Error())
	}
	return string(data)
}

func RowsToResult(rows *sql.Rows) (QueryResult, error) {
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return QueryResult{}, err
	}

	resultRows := make([]map[string]any, 0)

	for rows.Next() {
		rawValues := make([]any, len(columns))
		scanTargets := make([]any, len(columns))

		for i := range rawValues {
			scanTargets[i] = &rawValues[i]
		}

		if err := rows.Scan(scanTargets...); err != nil {
			return QueryResult{}, err
		}

		row := make(map[string]any, len(columns))

		for i, column := range columns {
			row[column] = normalizeValue(rawValues[i])
		}

		resultRows = append(resultRows, row)
	}

	if err := rows.Err(); err != nil {
		return QueryResult{}, err
	}

	return QueryResult{
		Type:    "rows",
		Count:   len(resultRows),
		Columns: columns,
		Rows:    resultRows,
	}, nil
}

func ExecToResult(execResult sql.Result) ExecResult {
	rowsAffected, _ := execResult.RowsAffected()
	lastInsertID, _ := execResult.LastInsertId()

	return ExecResult{
		Type:         "result",
		RowsAffected: rowsAffected,
		LastInsertID: lastInsertID,
	}
}

func normalizeValue(value any) any {
	switch v := value.(type) {
	case nil:
		return nil
	case []byte:
		return string(v)
	case time.Time:
		return v.Format(time.RFC3339Nano)
	default:
		return v
	}
}
