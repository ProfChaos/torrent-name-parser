package torrentparser

import (
	"regexp"
	"slices"
	"strings"
)

var (
	resolutionX       = regexp.MustCompile(`(?i)[0-9]{3,4}x([0-9]{3,4})`)
	resolutionGeneral = regexp.MustCompile(`(?i)[0-9]{3,4}[pi]`)

	resolutionNames = newLookup(map[string]any{"4k": string(Resolution4k), "8k": string(Resolution8k)})
)

// Resolution is the video resolution, named by its height.
type Resolution string

const (
	Resolution480p    Resolution = "480p"
	Resolution576p    Resolution = "576p"
	Resolution720p    Resolution = "720p"
	Resolution1080i   Resolution = "1080i"
	Resolution1080p   Resolution = "1080p"
	Resolution4k      Resolution = "2160p"
	Resolution8k      Resolution = "4320p"
	ResolutionUnknown Resolution = ""
)

// Valid reports whether r is one of the Resolution constants other than
// ResolutionUnknown.
func (r Resolution) Valid() bool {
	switch r {
	case Resolution480p, Resolution576p, Resolution720p, Resolution1080i, Resolution1080p, Resolution4k, Resolution8k:
		return true
	default:
		return false
	}
}

var (
	resolutionXRule       = stringRule(FieldResolution, resolutionX, func(s string) string { return s + "p" })
	resolutionGeneralRule = stringRule(FieldResolution, resolutionGeneral, strings.ToLower)
)

// Supported resolutions are tried first. The others still get a match, which
// keeps them out of the title, but build leaves them out of the Torrent.
var resolutionRules = []rule{
	onlySupported(resolutionXRule),
	onlySupported(resolutionGeneralRule),
	lookupRule(FieldResolution, resolutionNames),
	resolutionXRule,
	resolutionGeneralRule,
}

// onlySupported drops the candidates of r that aren't a supported Resolution.
func onlySupported(r rule) rule {
	collect := r.collect
	r.collect = func(in input) []candidate {
		return slices.DeleteFunc(collect(in), func(c candidate) bool {
			return !Resolution(c.value.(string)).Valid()
		})
	}
	return r
}
