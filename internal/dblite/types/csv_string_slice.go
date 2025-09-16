package types

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type CSVStringSlice []string

func (b *CSVStringSlice) Scan(value interface{}) error {
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("expected string, got %T", value)
	}

	*b = strings.Split(str, ",")

	return nil
}

// Value implements the driver.Valuer interface, converting BoolInt to an int
func (b CSVStringSlice) Value() (driver.Value, error) {
	return strings.Join(b, ","), nil
}
