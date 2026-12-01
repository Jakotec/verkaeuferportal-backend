package database

import (
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

func GetCondition(conditions map[string]interface{}) (string, []interface{}) {
	if len(conditions) == 0 {
		return "", nil
	}

	var whereClauses []string
	var args []interface{}
	paramIndex := 1

	for col, val := range conditions {
		column := col
		operator := "="

		switch {
		case strings.HasSuffix(col, " LIKE"):
			column = strings.TrimSuffix(col, " LIKE")
			operator = "LIKE"

		case strings.HasSuffix(col, " >="):
			column = strings.TrimSuffix(col, " >=")
			operator = ">="

		case strings.HasSuffix(col, " <="):
			column = strings.TrimSuffix(col, " <=")
			operator = "<="

		case strings.HasSuffix(col, " >"):
			column = strings.TrimSuffix(col, " >")
			operator = ">"

		case strings.HasSuffix(col, " <"):
			column = strings.TrimSuffix(col, " <")
			operator = "<"

		case strings.HasSuffix(col, " <>"):
			column = strings.TrimSuffix(col, " <>")
			operator = "<>"

		case strings.HasSuffix(col, " IS NOT"):
			column = strings.TrimSuffix(col, " IS NOT")
			operator = "IS NOT"

		case strings.HasSuffix(col, " IS"):
			column = strings.TrimSuffix(col, " IS")
			operator = "IS"
		}

		switch v := val.(type) {

		case string:

			paramName := fmt.Sprintf("c%d", paramIndex)
			placeholder := "@" + paramName

			if operator == "LIKE" {
				whereClauses = append(whereClauses, fmt.Sprintf("%s LIKE %s", column, placeholder))
				args = append(args, sql.Named(paramName, "%"+v+"%"))
			} else {
				whereClauses = append(whereClauses, fmt.Sprintf("%s %s %s", column, operator, placeholder))
				args = append(args, sql.Named(paramName, v))
			}

			paramIndex++

		case bool:

			boolVal := 0
			if v {
				boolVal = 1
			}

			paramName := fmt.Sprintf("c%d", paramIndex)
			whereClauses = append(whereClauses, fmt.Sprintf("%s %s @%s", column, operator, paramName))
			args = append(args, sql.Named(paramName, boolVal))
			paramIndex++

		case int, int64, float64:

			paramName := fmt.Sprintf("c%d", paramIndex)
			whereClauses = append(whereClauses, fmt.Sprintf("%s %s @%s", column, operator, paramName))
			args = append(args, sql.Named(paramName, v))
			paramIndex++

		case time.Time:

			paramName := fmt.Sprintf("c%d", paramIndex)
			whereClauses = append(whereClauses, fmt.Sprintf("%s %s @%s", column, operator, paramName))
			args = append(args, sql.Named(paramName, v.Format("2006-01-02 15:04:05")))
			paramIndex++

		case nil:

			if operator == "IS" || operator == "IS NOT" {
				whereClauses = append(whereClauses, fmt.Sprintf("%s %s NULL", column, operator))
			} else {
				slog.Warn("Nil value without IS operator", "column", col)
			}

		default:

			slog.Warn("unsupported type for column", "column", col)
		}
	}

	return strings.Join(whereClauses, " AND "), args
}
