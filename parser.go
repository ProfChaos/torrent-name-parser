package torrentparser

import (
	"slices"
)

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
	Source           Source      `json:"source"`
	Codec            Codec       `json:"codec"`
	Audio            Audio       `json:"audio"`
	Channels         string      `json:"channels"` // the audio channel layout, like 5.1
	Atmos            bool        `json:"atmos"`
	Group            string      `json:"group"`
	Seasons          []int       `json:"seasons"`
	Episodes         []int       `json:"episodes"`
	Languages        []string    `json:"languages"`
	Hdr              bool        `json:"hdr"`
	HdrTypes         []string    `json:"hdrTypes"`
	ColorDepth       string      `json:"colorDepth"`
	Date             string      `json:"date"`
}

// Parse parses a torrent name.
func Parse(name string) Torrent {
	torrent, _ := ParseDetailed(name)
	return torrent
}

// ParseDetailed parses a torrent name and also returns the matches the
// result was built from, ordered by their position in the name.
func ParseDetailed(name string) (Torrent, []Match) {
	matches := toMatches(resolve(name, collect(newInput(name))))
	return build(matches), matches
}

// ParseName parses a torrent name. The error is always nil.
//
// Deprecated: Use Parse.
func ParseName(name string) (Torrent, error) {
	return Parse(name), nil
}

// build fills a Torrent from the resolved matches.
func build(matches []Match) Torrent {
	var torrent Torrent

	for _, m := range matches {
		switch m.Field {
		case FieldContainer:
			torrent.Container = m.Value.(string)
		case FieldExtended:
			torrent.Extended = true
		case FieldRepack:
			torrent.Repack = true
		case FieldProper:
			torrent.Proper = true
		case FieldConvert:
			torrent.Convert = true
		case FieldResolution:
			if r := Resolution(m.Value.(string)); r.Verify() {
				torrent.Resolution = r
			}
		case FieldDate:
			torrent.Date = m.Value.(string)
		case FieldYear:
			torrent.Year = m.Value.(int)
		case FieldGroup:
			torrent.Group = m.Value.(string)
		case FieldHardcoded:
			torrent.Hardcoded = true
		case FieldRemastered:
			torrent.Remastered = true
		case FieldRegion:
			torrent.Region = m.Value.(string)
		case FieldSource:
			torrent.Source = m.Value.(Source)
		case FieldCodec:
			torrent.Codec = m.Value.(Codec)
		case FieldAudio:
			torrent.Audio = m.Value.(Audio)
		case FieldChannels:
			torrent.Channels = m.Value.(string)
		case FieldAtmos:
			torrent.Atmos = true
		case FieldSeasons:
			torrent.Seasons = m.Value.([]int)
		case FieldEpisodes:
			torrent.Episodes = m.Value.([]int)
		case FieldUnrated:
			torrent.Unrated = true
		case FieldHdr:
			torrent.Hdr = true
			if hdrType := m.Value.(string); hdrType != "HDR" && !slices.Contains(torrent.HdrTypes, hdrType) {
				torrent.HdrTypes = append(torrent.HdrTypes, hdrType)
			}
		case FieldColorDepth:
			torrent.ColorDepth = m.Value.(string)
		case FieldLanguages:
			if language := m.Value.(string); !slices.Contains(torrent.Languages, language) {
				torrent.Languages = append(torrent.Languages, language)
			}
		case FieldTitle:
			torrent.Title = m.Value.(string)
		case FieldAlternativeTitle:
			torrent.AlternativeTitle = m.Value.(string)
		}
	}

	if len(torrent.Episodes) > 0 || torrent.Date != "" || len(torrent.Seasons) > 0 {
		torrent.ContentType = TV
	} else {
		torrent.ContentType = Movie
	}

	return torrent
}
