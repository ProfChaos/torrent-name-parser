package torrentparser

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Scan replaces t with a Torrent stored as JSON. It implements sql.Scanner.
// NULL is an error; scan a nullable column into a sql.Null[Torrent]. When Scan
// fails, t is unchanged.
func (t *Torrent) Scan(value any) error {
	var b []byte
	switch v := value.(type) {
	case string:
		b = []byte(v)
	case []byte:
		b = v
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}

	var scanned Torrent
	if err := json.Unmarshal(b, &scanned); err != nil {
		return err
	}
	*t = scanned
	return nil
}

// Value stores t as JSON. It implements driver.Valuer.
func (t Torrent) Value() (driver.Value, error) {
	b, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}
