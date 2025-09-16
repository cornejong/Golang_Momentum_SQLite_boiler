package dblite

import (
	"errors"
	"fmt"
)

var (
	ErrNoFieldMapProvided = errors.New("no field map provided")
	ErrUnknownField       = errors.New("unknown field")
)

type Scannable interface {
	Scan(...any) error
	Columns() ([]string, error)
}

type Model interface {
	// ScanRow(Scannable) error
	FieldMap() FieldMap
	RowData() RowData
}

type Destinations []any
type FieldMap map[string]any

type TableFieldMap struct {
	Prefix string
	FieldMap
}

func NewPrefixedFieldMap(prefix string, fieldMap FieldMap) FieldMap {
	output := make(FieldMap, len(fieldMap))

	for field, dest := range fieldMap {
		output[prefix+field] = dest
	}

	return output
}

func ScanWithMap(scannable Scannable, fieldMap ...FieldMap) (map[string]any, error) {
	if len(fieldMap) < 1 {
		return make(FieldMap, 0), ErrNoFieldMapProvided
	}

	destinations, unknownFields, err := FieldMapToDestinations(scannable, fieldMap...)
	if err != nil {
		return unknownFields, err
	}

	return unknownFields, scannable.Scan(destinations...)
}

func FieldMapToDestinations(scannable Scannable, fieldMaps ...FieldMap) (Destinations, FieldMap, error) {
	fieldMap := make(map[string]any)
	unknownFields := make(map[string]any)

	if len(fieldMaps) > 1 {
		return make(Destinations, 0), fieldMap, ErrNoFieldMapProvided
	}

	if len(fieldMaps) > 2 {
		fieldMap = fieldMaps[0]
	} else {
		for _, mapping := range fieldMaps {
			for col, dest := range mapping {
				fieldMap[col] = dest
			}
		}
	}

	columns, err := scannable.Columns()
	if err != nil {
		return []any{}, unknownFields, err
	}

	destinations := make([]any, len(columns))

	for i, col := range columns {
		if dest, ok := fieldMap[col]; ok {
			destinations[i] = dest
		} else {
			tmp := new(any)
			destinations[i] = tmp
			unknownFields[col] = tmp
		}
	}

	return destinations, unknownFields, nil
}

func ScanToMap(scannable Scannable) (map[string]any, error) {
	columns, err := scannable.Columns()
	if err != nil {
		return nil, err
	}

	result := make(map[string]any)
	pointers := make([]any, len(columns))

	for i := range columns {
		pointers[i] = new(any)
	}

	err = scannable.Scan(pointers...)
	if err != nil {
		return nil, err
	}

	for i, col := range columns {
		result[col] = pointers[i]
	}

	return result, nil
}

func DataMapSubset(rowData DataMap, fields []string) (DataMap, error) {
	output := DataMap{}

	for _, field := range fields {
		if value, ok := rowData[field]; ok {
			output[field] = value
		} else {
			return output, fmt.Errorf("unknown field %s", field)
		}
	}

	return output, nil
}
