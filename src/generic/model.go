package generic

import "reflect"

func GetScanPointers(dest interface{}) []interface{} {
	destValue := reflect.ValueOf(dest).Elem()
	numFields := destValue.NumField()

	scanPtrs := make([]interface{}, numFields)
	for i := 0; i < numFields; i++ {
		scanPtrs[i] = destValue.Field(i).Addr().Interface()
	}

	return scanPtrs
}
