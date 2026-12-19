package torrentparser

import (
	"regexp"
	"strings"
)

var (
	resolutionX       = regexp.MustCompile(`(?i)[0-9]{3,4}x([0-9]{3,4})`)
	resolutionGeneral = regexp.MustCompile(`(?i)[0-9]{3,4}[pi]`)

	resolutionNames = newLookup(map[string]any{"4k": string(Resolution4k), "8k": string(Resolution8k)})
)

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

func (r Resolution) Verify() bool {
	switch r {
	case Resolution480p, Resolution576p, Resolution720p, Resolution1080i, Resolution1080p, Resolution4k, Resolution8k:
		return true
	default:
		return false
	}
}

var resolutionRules = []rule{
	stringRule(FieldResolution, resolutionX, func(s string) string { return strings.ToLower(s) + "p" }),
	stringRule(FieldResolution, resolutionGeneral, strings.ToLower),
	lookupRule(FieldResolution, resolutionNames),
}
