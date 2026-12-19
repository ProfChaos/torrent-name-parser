package torrentparser

import (
	"regexp"
)

var (
	colorDepthBit  = regexp.MustCompile(`(?i)(?:^|[\W_])((?:8|10|12)[-. ]?bits?)(?:[\W_]|$)`)
	colorDepthHi10 = regexp.MustCompile(`(?i)(?:^|[\W_])(hi10p?)(?:[\W_]|$)`)

	removeNonDigits = regexp.MustCompile(`[^0-9]+`)
)

var colorDepthRules = []rule{
	stringRule(fieldColorDepth, colorDepthBit, func(s string) string {
		return removeNonDigits.ReplaceAllString(s, "") + "-bit"
	}),
	constRule(fieldColorDepth, colorDepthHi10, "10-bit"),
}
