// Package sqltorrent stores a parsed torrent in a database column as JSON.
package sqltorrent

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	torrentparser "github.com/ProfChaos/torrent-name-parser"
)

// Torrent is a torrentparser.Torrent that implements sql.Scanner and
// driver.Valuer. Convert with sqltorrent.Torrent(t) and torrentparser.Torrent(t).
type Torrent torrentparser.Torrent

func (t *Torrent) Scan(value any) error {
	switch v := value.(type) {
	case string:
		return json.Unmarshal([]byte(v), t)
	case []byte:
		return json.Unmarshal(v, t)
	}
	return fmt.Errorf("unsupported type: %T", value)
}

func (t Torrent) Value() (driver.Value, error) {
	b, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}
