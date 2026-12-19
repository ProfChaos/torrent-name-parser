package torrentparser

import (
	"regexp"
)

var (
	colorDepthBit  = regexp.MustCompile(`(?i)(?:^|[\W_])((?:8|10|12)[-. ]?bits?)(?:[\W_]|$)`)
	colorDepthHi10 = regexp.MustCompile(`(?i)(?:^|[\W_])(hi10p?)(?:[\W_]|$)`)
)

func (p *parser) GetColorDepth() string {
	colorDepth := p.FindString("color-depth", colorDepthBit, FindStringOptions{
		Handler: func(str string) string {
			return removeNonDigits.ReplaceAllString(str, "") + "-bit"
		},
	})
	if colorDepth != "" {
		return colorDepth
	}
	return p.FindString("color-depth", colorDepthHi10, FindStringOptions{Value: "10-bit"})
}
