package types

import (
	"database/sql/driver"
	"fmt"
)

type Bool bool

func (b *Bool) Scan(value interface{}) error {
	i, ok := value.(int64) // SQLite returns INT as int64
	if !ok {
		return fmt.Errorf("expected int64, got %T", value)
	}
	*b = i != 0
	return nil
}

// Value implements the driver.Valuer interface, converting BoolInt to an int
func (b Bool) Value() (driver.Value, error) {
	return b.AsInt(), nil
}

func (b Bool) AsInt() int {
	if b {
		return 1
	}

	return 0
}

func (b Bool) AsBool() bool {
	return bool(b)
}
