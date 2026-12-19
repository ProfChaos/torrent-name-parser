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

var groupRules = []rule{
	stringRule(FieldGroup, groupDZon3, nil),
	unlessEndsWithTag(stringRule(FieldGroup, groupEnd, nil)),
	unlessEndsWithTag(stringRule(FieldGroup, groupStart, nil)),
	stringRule(FieldGroup, groupBracketStart, nil),
}

// unlessEndsWithTag disables r for names ending in a tag like -DL or -Rip,
// which would otherwise be taken for the group.
func unlessEndsWithTag(r rule) rule {
	collect := r.collect
	r.collect = func(in input) []candidate {
		if endsWithTag(in.name) {
			return nil
		}
		return collect(in)
	}
	return r
}

func endsWithTag(name string) bool {
	loc := groupEnd.FindStringSubmatchIndex(name)
	return loc != nil && groupEndTags[strings.ToLower(name[loc[2]:loc[3]])]
}
