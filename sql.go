package torrentparser

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Scan reads a Torrent stored as JSON.
//
// Deprecated: Use sqltorrent.Torrent, which keeps database/sql out of this package.
func (t *Torrent) Scan(value any) error {
	switch v := value.(type) {
	case string:
		return json.Unmarshal([]byte(v), t)
	case []byte:
		return json.Unmarshal(v, t)
	}
	return fmt.Errorf("unsupported type: %T", value)
}

// Value stores t as JSON.
//
// Deprecated: Use sqltorrent.Torrent, which keeps database/sql out of this package.
func (t Torrent) Value() (driver.Value, error) {
	b, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}
