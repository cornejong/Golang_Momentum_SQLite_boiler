package dblite

type RowData interface {
	FormatForInsert() (fields []string, placeholders []string, values []any)
	FormatForUpdate() (fields []string, values []any)
}

type DataMap map[string]any

func (data DataMap) FormatForInsert() (fields []string, placeholders []string, values []any) {
	for field, value := range data {
		fields = append(fields, field)
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}

	return fields, placeholders, values
}

func (data DataMap) FormatForUpdate() (fields []string, values []any) {
	for field, value := range data {
		fields = append(fields, field+" = ?")
		values = append(values, value)
	}

	return fields, values
}
