package database

import (
	"database/sql"
	"fmt"
)

func UpdateCond(db *sql.DB, tableName string, columns []string, values []interface{}, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Update(db, tableName, columns, values, whereClause, args...)
}

func UpdateCondTx(tx *sql.Tx, tableName string, columns []string, values []interface{}, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Update(tx, tableName, columns, values, whereClause, args...)
}

func CountCond(db *sql.DB, tableName string, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Count(db, tableName, whereClause, args...)
}

func MaxCond(db *sql.DB, tableName string, field string, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Max(db, tableName, field, whereClause, args...)
}

func SumCond(db *sql.DB, tableName string, field string, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Sum(db, tableName, field, whereClause, args...)
}

func SelectCond(db *sql.DB, tableName string, columns []string, dest []interface{}, conditions map[string]interface{}) error {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return fmt.Errorf("no valid conditions provided")
	}

	return Select(db, tableName, columns, dest, whereClause, args...)
}

func SelectRowsCond(db *sql.DB, tableName string, columns []string, dest interface{}, conditions map[string]interface{}, orderBy string, limit int, offset int) error {
	whereClause, args := GetCondition(conditions)
	_, err := SelectRows(db, tableName, columns, dest, whereClause, orderBy, limit, offset, false, args...)
	return err
}

func SelectRowsCondWithTotalCount(db *sql.DB, tableName string, columns []string, dest interface{}, conditions map[string]interface{}, orderBy string, limit int, offset int) (int64, error) {
	whereClause, args := GetCondition(conditions)
	return SelectRows(db, tableName, columns, dest, whereClause, orderBy, limit, offset, true, args...)
}

func DeleteCond(db *sql.DB, tableName string, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Delete(db, tableName, whereClause, args...)
}

func DeleteCondTx(tx *sql.Tx, tableName string, conditions map[string]interface{}) (int64, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return 0, fmt.Errorf("no valid conditions provided")
	}

	return Delete(tx, tableName, whereClause, args...)
}

func LookupCond(db *sql.DB, tableName string, column string, conditions map[string]interface{}) (string, error) {
	whereClause, args := GetCondition(conditions)
	if whereClause == "" {
		return "", fmt.Errorf("no valid conditions provided")
	}

	var result sql.NullString
	err := Select(db, tableName, []string{column}, []interface{}{&result}, whereClause, args...)
	if err != nil {
		return "", fmt.Errorf("failed to lookup value from table %s: %v", tableName, err)
	}

	if result.Valid {
		return result.String, nil
	}
	return "", nil
}
