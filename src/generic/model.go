package generic

import (
	"database/sql"
	"reflect"
	"time"
)

func ToDTO(dbm interface{}, dto interface{}) {
	dbmValue := reflect.ValueOf(dbm).Elem()
	dtoValue := reflect.ValueOf(dto).Elem()

	for i := 0; i < dbmValue.NumField(); i++ {
		dbmField := dbmValue.Field(i)
		dtoField := dtoValue.FieldByName(dbmValue.Type().Field(i).Name)

		if dtoField.IsValid() && dtoField.CanSet() {
			switch value := dbmField.Interface().(type) {
			case sql.NullString:
				dtoField.SetString(value.String)
			case sql.NullTime:
				dtoField.SetString(ToTimeString(value))
			case time.Time:
				dtoField.SetString(value.Format(time.RFC3339))
			case string, int:
				dtoField.Set(dbmField)
			}
		}
	}
}

func ToTimeString(nt sql.NullTime) string {
	if nt.Valid {
		return nt.Time.Format(time.RFC3339)
	}
	return ""
}

func GetScanPointers(dest interface{}) []interface{} {
	destValue := reflect.ValueOf(dest).Elem()
	numFields := destValue.NumField()

	scanPtrs := make([]interface{}, numFields)
	for i := 0; i < numFields; i++ {
		scanPtrs[i] = destValue.Field(i).Addr().Interface()
	}

	return scanPtrs
}

func GetValues(dbm interface{}, columns []string) []interface{} {
	dbmValue := reflect.ValueOf(dbm).Elem()
	dbmType := dbmValue.Type()

	jsonToField := make(map[string]int)
	for i := 0; i < dbmType.NumField(); i++ {
		jsonTag := dbmType.Field(i).Tag.Get("json")
		if jsonTag != "" {
			jsonToField[jsonTag] = i
		}
	}

	values := make([]interface{}, len(columns))
	for i, col := range columns {
		fieldIndex, found := jsonToField[col]
		if !found {
			values[i] = nil
			continue
		}

		field := dbmValue.Field(fieldIndex)

		switch v := field.Interface().(type) {
		case sql.NullString:
			values[i] = v.String
			if !v.Valid {
				values[i] = nil
			}
		case sql.NullTime:
			if v.Valid {
				values[i] = v.Time
			} else {
				values[i] = nil
			}
		case time.Time:
			values[i] = v
		case sql.NullFloat64:
			if v.Valid {
				values[i] = v.Float64
			} else {
				values[i] = nil
			}
		default:
			values[i] = field.Interface()
		}
	}

	return values
}

func GetColumns(model interface{}) []string {
	modelType := reflect.TypeOf(model).Elem()
	columns := make([]string, 0, modelType.NumField())

	for i := 0; i < modelType.NumField(); i++ {
		columnName := modelType.Field(i).Tag.Get("json")
		if columnName != "" {
			columns = append(columns, columnName)
		}
	}

	return columns
}
