package torrentparser

import (
	"regexp"
	"strings"
)

var (
	audioTags = newLookup(words(nil, "md", "mp3", "flac", "dts", "dts hd", "truehd", "dual audio"))
	audioAc3  = newLookup(words("ac3", "ac3", "ac 3"))

	// Dolby Digital and AAC carry a channel layout like 5.1 or 2.0, so they stay patterns
	audioDolbyDigital = regexp.MustCompile(`(?i)\bDD(?:-EX|\+)?(?:\d[. ]\d)?(?:.+Atmos)?\b`)
	audioAac          = regexp.MustCompile(`(?i)\bAAC(?:[. ]?2[. ]0)?\b`)

	atmosRx = regexp.MustCompile(`(?i).atmos`)
)

var audioRules = []rule{
	lookupRule(fieldAudio, audioTags),
	lookupRule(fieldAudio, audioAc3),
	stringRule(fieldAudio, audioDolbyDigital, func(s string) string {
		return atmosRx.ReplaceAllString(strings.ReplaceAll(s, " ", "."), " Atmos")
	}),
	constRule(fieldAudio, audioAac, "aac"),
}
