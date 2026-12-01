package database

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"verkaeuferportal-backend/src/generic"
)

type Execer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

type QueryRower interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

func Insert(db QueryRower, tableName string, columns []string, values []interface{}) (int, string, error) {

	placeholders := make([]string, len(columns))
	for i := range columns {
		placeholders[i] = fmt.Sprintf("@p%d", i+1)
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) OUTPUT Inserted.id, Inserted.idPublic VALUES (%s)",
		tableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	var newID int
	var idPublic string

	err := db.QueryRow(query, values...).Scan(&newID, &idPublic)
	if err != nil {
		return -1, "", fmt.Errorf("failed to insert into table %s: %w", tableName, err)
	}

	return newID, idPublic, nil
}

func Update(exec Execer, tableName string, columns []string, values []interface{}, whereClause string, whereArgs ...interface{}) (int64, error) {
	if whereClause == "" {
		return 0, fmt.Errorf("no conditions provided")
	}

	setStatements := make([]string, len(columns))
	for i, col := range columns {
		setStatements[i] = fmt.Sprintf("%s = @p%d", col, i+1)
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s", tableName, strings.Join(setStatements, ", "), whereClause)
	args := append(values, whereArgs...)

	result, err := exec.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to update entity in table %s: %w", tableName, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("error getting rows affected: %w", err)
	}

	return rowsAffected, nil
}

func Count(db *sql.DB, tableName string, whereClause string, args ...interface{}) (int64, error) {
	if whereClause == "" {
		return 0, fmt.Errorf("no conditions provided")
	}

	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", tableName, whereClause)

	var count int64
	err := db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count entities in table %s: %w", tableName, err)
	}

	return count, nil
}

func Max(db *sql.DB, tableName string, field string, whereClause string, args ...interface{}) (int64, error) {
	if whereClause == "" {
		return 0, fmt.Errorf("no conditions provided")
	}

	query := fmt.Sprintf("SELECT COALESCE(MAX(%s), 0) FROM %s WHERE %s", field, tableName, whereClause)

	var max int64
	err := db.QueryRow(query, args...).Scan(&max)
	if err != nil {
		return 0, fmt.Errorf("failed to get max value in table %s: %w", tableName, err)
	}

	return max, nil
}

func Sum(db *sql.DB, tableName string, field string, whereClause string, args ...interface{}) (int64, error) {
	if whereClause == "" {
		return 0, fmt.Errorf("no conditions provided")
	}

	query := fmt.Sprintf("SELECT COALESCE(SUM(%s), 0) FROM %s WHERE %s", field, tableName, whereClause)

	var sum int64
	err := db.QueryRow(query, args...).Scan(&sum)
	if err != nil {
		return 0, fmt.Errorf("failed to get sum value in table %s: %w", tableName, err)
	}

	return sum, nil
}

func Select(db *sql.DB, tableName string, columns []string, dest []interface{}, whereClause string, args ...interface{}) error {
	if whereClause == "" {
		return fmt.Errorf("no conditions provided")
	}

	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s", strings.Join(columns, ", "), tableName, whereClause)

	row := db.QueryRow(query, args...)
	err := row.Scan(dest...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return fmt.Errorf("failed to scan entity from table %s: %w", tableName, err)
	}

	return nil
}

func SelectRows(db *sql.DB, tableName string, columns []string, dest interface{}, whereClause string, orderBy string, limit int, offset int, withTotalCount bool, args ...interface{}) (int64, error) {
	var totalCount int64

	selectColumns := strings.Join(columns, ", ")
	if withTotalCount {
		selectColumns += ", COUNT(*) OVER() AS total_count"
	}

	query := fmt.Sprintf("SELECT %s FROM %s", selectColumns, tableName)

	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	if orderBy != "" {
		query += " ORDER BY " + orderBy
	}

	if limit > 0 {
		query += fmt.Sprintf(" OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, limit)
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to execute query on table %s: %w", tableName, err)
	}
	defer rows.Close()

	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr || destValue.Elem().Kind() != reflect.Slice {
		return 0, fmt.Errorf("dest must be a pointer to a slice")
	}

	destSlice := destValue.Elem()
	elemType := destSlice.Type().Elem()

	for rows.Next() {
		elem := reflect.New(elemType).Interface()
		pointers := generic.GetScanPointers(elem)

		if withTotalCount {
			var rowTotalCount int64
			pointers = append(pointers, &rowTotalCount)

			if err := rows.Scan(pointers...); err != nil {
				return 0, fmt.Errorf("failed to scan row from table %s: %w", tableName, err)
			}

			totalCount = rowTotalCount
		} else {
			if err := rows.Scan(pointers...); err != nil {
				return 0, fmt.Errorf("failed to scan row from table %s: %w", tableName, err)
			}
		}

		destSlice.Set(reflect.Append(destSlice, reflect.ValueOf(elem).Elem()))
	}

	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("error iterating rows for table %s: %w", tableName, err)
	}

	return totalCount, nil
}

func Delete(exec Execer, tableName string, whereClause string, args ...interface{}) (int64, error) {
	if whereClause == "" {
		return 0, fmt.Errorf("no conditions provided")
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE %s", tableName, whereClause)

	result, err := exec.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("error deleting entity from table %s: %w", tableName, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("error getting rows affected: %w", err)
	}

	return rowsAffected, nil
}
