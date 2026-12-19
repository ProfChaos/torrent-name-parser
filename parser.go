package torrentparser

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"slices"
)

type ContentType int64

const (
	TV ContentType = iota
	Movie
	Unknown
)

func (c ContentType) String() string {
	switch c {
	case TV:
		return "TV"
	case Movie:
		return "Movie"
	default:
		return "Unknown"
	}
}

type Torrent struct {
	Title            string      `json:"title"`
	AlternativeTitle string      `json:"alternativeTitle"`
	ContentType      ContentType `json:"contentType"`
	Year             int         `json:"year"`
	Resolution       Resolution  `json:"resolution"`
	Extended         bool        `json:"extended"`
	Unrated          bool        `json:"unrated"`
	Proper           bool        `json:"proper"`
	Repack           bool        `json:"repack"`
	Convert          bool        `json:"convert"`
	Hardcoded        bool        `json:"hardcoded"`
	Retail           bool        `json:"retail"`
	Remastered       bool        `json:"remastered"`
	Region           string      `json:"region"`
	Container        string      `json:"container"`
	Source           string      `json:"source"`
	Codec            string      `json:"codec"`
	Audio            string      `json:"audio"`
	Group            string      `json:"group"`
	Season           int         `json:"season"`
	Seasons          []int       `json:"seasons"`
	Episode          int         `json:"episode"`
	Languages        []string    `json:"languages"`
	Hdr              bool        `json:"hdr"`
	HdrTypes         []string    `json:"hdrTypes"`
	ColorDepth       string      `json:"colorDepth"`
	Date             string      `json:"date"`
}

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

	return string(b), err
}

func ParseName(name string) (Torrent, error) {
	torrent, _ := parse(name)
	return torrent, nil
}

// parse returns the parsed torrent and the matches it was built from.
func parse(name string) (Torrent, []candidate) {
	matches := resolve(name, collect(newInput(name)))
	return build(name, matches), matches
}

// build fills a Torrent from the resolved matches.
func build(name string, matches []candidate) Torrent {
	torrent := Torrent{Season: -1}

	for _, m := range matches {
		switch m.field {
		case fieldContainer:
			torrent.Container = m.value.(string)
		case fieldExtended:
			torrent.Extended = true
		case fieldRepack:
			torrent.Repack = true
		case fieldProper:
			torrent.Proper = true
		case fieldConvert:
			torrent.Convert = true
		case fieldResolution:
			if r := Resolution(m.value.(string)); r.Verify() {
				torrent.Resolution = r
			}
		case fieldDate:
			torrent.Date = m.value.(string)
		case fieldYear:
			torrent.Year = m.value.(int)
		case fieldGroup:
			torrent.Group = m.value.(string)
		case fieldHardcoded:
			torrent.Hardcoded = true
		case fieldRemastered:
			torrent.Remastered = true
		case fieldRegion:
			torrent.Region = m.value.(string)
		case fieldSource:
			torrent.Source = m.value.(string)
		case fieldCodec:
			torrent.Codec = m.value.(string)
		case fieldAudio:
			torrent.Audio = m.value.(string)
		case fieldSeasons:
			torrent.Seasons = m.value.([]int)
			if len(torrent.Seasons) == 1 {
				torrent.Season = torrent.Seasons[0]
			}
		case fieldEpisode:
			torrent.Episode = m.value.(int)
		case fieldUnrated:
			torrent.Unrated = true
		case fieldHdr:
			torrent.Hdr = true
			if hdrType := m.value.(string); hdrType != "HDR" && !slices.Contains(torrent.HdrTypes, hdrType) {
				torrent.HdrTypes = append(torrent.HdrTypes, hdrType)
			}
		case fieldColorDepth:
			torrent.ColorDepth = m.value.(string)
		case fieldLanguages:
			if language := m.value.(string); !slices.Contains(torrent.Languages, language) {
				torrent.Languages = append(torrent.Languages, language)
			}
		case fieldTitle:
			torrent.Title, torrent.AlternativeTitle = cleanTitle(m.value.(string))
		}
	}

	if torrent.Episode > 0 || torrent.Date != "" || torrent.Season > -1 {
		torrent.ContentType = TV
	} else {
		torrent.ContentType = Movie
	}

	return torrent
}
