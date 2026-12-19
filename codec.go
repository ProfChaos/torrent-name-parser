package torrentparser

import (
	"regexp"
	"strings"
)

var (
	codecGeneral = regexp.MustCompile(`(?i)(?:^|[\W_])(dvix|divx|xvid|mpeg-?[24]|vc-?1|[xh][-. ]?26[456]|avc|hevc|vvc|av1|vp[89])(?:[\W_]|$)`)

	codecRemove = strings.NewReplacer(" ", "", ".", "", "-", "")
)

func (p *parser) GetCodec() string {
	return p.FindString("codec", codecGeneral, FindStringOptions{
		Handler: func(str string) string {
			return strings.ToLower(codecRemove.Replace(str))
		},
	})
}
