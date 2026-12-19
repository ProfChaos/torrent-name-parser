package torrentparser

import (
	"regexp"
	"strings"
)

var (
	audioGeneral      = regexp.MustCompile(`(?i)\b(?:MD|MP3|mp3|FLAC|DTS(?:-HD)?|TrueHD|Dual[- ]Audio)\b`)
	audioAc3          = regexp.MustCompile(`(?i)\bAC-?3(?:.5.1)?\b`)
	audioDolbyDigital = regexp.MustCompile(`(?i)\bDD(?:-EX|\+)?(?:\d[. ]\d)?(?:.+Atmos)?\b`)
	audioAac          = regexp.MustCompile(`(?i)\bAAC(?:[. ]?2[. ]0)?\b`)

	atmosRx = regexp.MustCompile(`(?i).atmos`)
)

var audioRules = []rule{
	stringRule(fieldAudio, audioGeneral, strings.ToLower),
	constRule(fieldAudio, audioAc3, "ac3"),
	stringRule(fieldAudio, audioDolbyDigital, func(s string) string {
		return atmosRx.ReplaceAllString(strings.ReplaceAll(s, " ", "."), " Atmos")
	}),
	constRule(fieldAudio, audioAac, "aac"),
}
