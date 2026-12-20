package torrentparser

import (
	"cmp"
	"fmt"
	"slices"
)

// FieldKind is the attribute of a Torrent that a Match sets.
type FieldKind int

const (
	FieldContainer FieldKind = iota
	FieldExtended
	FieldRepack
	FieldProper
	FieldConvert
	FieldResolution
	FieldDate
	FieldYear
	FieldGroup
	FieldHardcoded
	FieldRemastered
	FieldRetail
	FieldRemux
	FieldRegion
	FieldSource
	FieldCodec
	FieldAudio
	FieldChannels
	FieldAtmos
	FieldSeasons
	FieldEpisodes
	FieldUnrated
	FieldHDR
	FieldColorDepth
	FieldLanguages
	FieldTitle
	FieldAlternativeTitle
)

var fieldNames = [...]string{
	FieldContainer:  "container",
	FieldExtended:   "extended",
	FieldRepack:     "repack",
	FieldProper:     "proper",
	FieldConvert:    "convert",
	FieldResolution: "resolution",
	FieldDate:       "date",
	FieldYear:       "year",
	FieldGroup:      "group",
	FieldHardcoded:  "hardcoded",
	FieldRemastered: "remastered",
	FieldRetail:     "retail",
	FieldRemux:      "remux",
	FieldRegion:     "region",
	FieldSource:     "source",
	FieldCodec:      "codec",
	FieldAudio:      "audio",
	FieldChannels:   "channels",
	FieldAtmos:      "atmos",
	FieldSeasons:    "seasons",
	FieldEpisodes:   "episodes",
	FieldUnrated:    "unrated",
	FieldHDR:        "hdr",
	FieldColorDepth: "colorDepth",
	FieldLanguages:  "languages",
	FieldTitle:      "title",

	FieldAlternativeTitle: "alternativeTitle",
}

// String returns the field's JSON name in Torrent, or FieldKind(n) when f
// isn't one of the constants.
func (f FieldKind) String() string {
	if f < 0 || int(f) >= len(fieldNames) {
		return fmt.Sprintf("FieldKind(%d)", int(f))
	}
	return fieldNames[f]
}

// multiValued fields accept every non-overlapping match instead of only the first.
func (f FieldKind) multiValued() bool {
	return f == FieldHDR || f == FieldLanguages
}

// Match is a part of the name that set a field of the Torrent.
type Match struct {
	Field FieldKind
	// Start and End are byte offsets: the value was read from name[Start:End].
	Start, End int
	// Value is the parsed value: Source, Codec or Audio for those fields, an
	// int for FieldYear, []int for FieldSeasons and FieldEpisodes, true for
	// the flags and a string for the rest. A FieldResolution that fails
	// Resolution.Valid, like 800p, is left out of the Torrent.
	Value any
}

// toMatches converts resolved candidates to Matches, ordered by position.
func toMatches(candidates []candidate) []Match {
	matches := make([]Match, len(candidates))
	for i, c := range candidates {
		matches[i] = Match{Field: c.field, Start: c.claim.start, End: c.claim.end, Value: c.value}
	}
	slices.SortFunc(matches, func(a, b Match) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.Field, b.Field))
	})
	return matches
}
