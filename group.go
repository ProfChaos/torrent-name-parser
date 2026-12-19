package torrentparser

import (
	"regexp"
	"strings"
)

var (
	groupDZon3        = regexp.MustCompile(`(?i)D-Z0N3`)
	groupEnd          = regexp.MustCompile(`(?i)- ?([^\-. ]+)(?:\.\w+)?$`)
	groupStart        = regexp.MustCompile(`(?i)^(\w+)-`)
	groupBracketStart = regexp.MustCompile(`(?i)^\[([^\]]+)\]`)

	groupEndTags = map[string]bool{"dl": true, "rip": true, "ray": true, "hd": true, "audio": true, "subs": true}
)

func (p *parser) GetGroup() string {
	group := p.FindString("group", groupDZon3, FindStringOptions{})
	if group != "" {
		return group
	}

	if !p.endsWithTag() {
		group = p.FindString("group", groupEnd, FindStringOptions{})
		if group != "" {
			return group
		}

		group = p.FindString("group", groupStart, FindStringOptions{})
		if group != "" {
			return group
		}
	}

	return p.FindString("group", groupBracketStart, FindStringOptions{})
}

func (p *parser) endsWithTag() bool {
	loc := groupEnd.FindStringSubmatchIndex(p.Name)
	return loc != nil && groupEndTags[strings.ToLower(p.Name[loc[2]:loc[3]])]
}
