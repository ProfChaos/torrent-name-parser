package torrentparser

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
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
	unlessEpisodes(unlessEndsWithTag(stringRule(FieldGroup, groupEnd, nil))),
	unlessEpisodes(unlessEndsWithTag(nameRule(FieldGroup, func(name string) []candidate {
		return unlessTitleContinues(name, regexMatches(name, groupStart))
	}))),
	stringRule(FieldGroup, groupBracketStart, nil),
}

// unlessEpisodes drops group candidates of r that are part of an episode
// range, like the E02 in Show.S01E01-E02.mkv.
func unlessEpisodes(r rule) rule {
	collect := r.collect
	r.collect = func(in input) []candidate {
		return slices.DeleteFunc(collect(in), func(c candidate) bool {
			// Looking for episodes is slow, and most groups don't end in a digit
			last := in.name[c.spans[0].End-1]
			return last >= '0' && last <= '9' && inMultipleEpisodes(in, c.spans[0])
		})
	}
	return r
}

// unlessTitleContinues drops group candidates followed by a capital letter.
// Groups at the start are written like blow-action.point, all lower case, so
// a capital after the hyphen means a hyphenated title like Spider-Man.
func unlessTitleContinues(name string, candidates []candidate) []candidate {
	kept := candidates[:0]
	for _, c := range candidates {
		next, _ := utf8.DecodeRuneInString(name[c.match.End:])
		if !unicode.IsUpper(next) {
			kept = append(kept, c)
		}
	}
	return kept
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
