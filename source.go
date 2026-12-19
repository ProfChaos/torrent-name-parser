package torrentparser

import (
	"regexp"
	"strings"
)

var (
	sourceGeneral  = regexp.MustCompile(`(?i)\b(?:(?:HD-?)?CAM|(?:DVD|VHS)scr|TC|HDTV|R5|Blu-?ray|WEB-?(?:DL)?|(?:BR|BD|DVD|PPV|WEB|HD|(?:HD-?)?TV)-?Rip|(?:DL|WEB|BD|BR|BDRE|RE)MUX)\b`)
	sourceTelesync = regexp.MustCompile(`(?i)\b(?:HD-?)?T(?:ELE)?S(?:YNC)?\b`)
	sourceDvd      = regexp.MustCompile(`(?i)(DVD)(?:R[0-9])?`)
)

var sourceRules = []rule{
	stringRule(fieldSource, sourceGeneral, strings.ToLower),
	constRule(fieldSource, sourceTelesync, "telesync"),
	constRule(fieldSource, sourceDvd, "dvd"),
}
