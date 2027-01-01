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
	groupEndHD        = regexp.MustCompile(`(?i)-((\w+)-HD)(?:\.\w+)?$`)
	groupStart        = regexp.MustCompile(`(?i)^(\w+)-`)
	groupBracketStart = regexp.MustCompile(`(?i)^\[([^\]]+)\]`)

	groupEndTags = map[string]bool{"dl": true, "rip": true, "ray": true, "hd": true, "audio": true, "subs": true}
)

var groupRules = []rule{
	needs(stringRule(FieldGroup, groupDZon3, nil), "d-z0n3"),
	needs(nameRule(FieldGroup, groupsEndingInHD), "-hd"),
	unlessInRange(unlessEndsWithTag(nameRule(FieldGroup, func(name string) []candidate {
		return withoutClosingBracket(regexMatches(name, groupEnd))
	}))),
	unlessInRange(unlessEndsWithTag(nameRule(FieldGroup, func(name string) []candidate {
		return unlessTitleContinues(name, regexMatches(name, groupStart))
	}))),
	stringRule(FieldGroup, groupBracketStart, nil),
}

// groupsEndingInHD finds groups like FTW-HD. The HD of a tag like DTS-HD or
// x264-HD isn't part of a group.
func groupsEndingInHD(name string) []candidate {
	loc := groupEndHD.FindStringSubmatchIndex(name)
	if loc == nil {
		return nil
	}
	word := strings.ToLower(name[loc[4]:loc[5]])
	for _, tags := range []map[string]any{codecs.words, sources.words, audioTags.words, channelCodecs} {
		if _, ok := tags[word]; ok {
			return nil
		}
	}
	if groupEndTags[word] {
		return nil
	}
	return []candidate{{value: name[loc[2]:loc[3]], claim: span{loc[2], loc[3]}, match: span{loc[0], loc[1]}}}
}

// withoutClosingBracket removes a closing bracket from the end of groups that
// don't open it, as in (1080p English - HONE). It keeps the one in de[42].
func withoutClosingBracket(candidates []candidate) []candidate {
	kept := candidates[:0]
	for _, c := range candidates {
		group := trimClosingBracket(c.value.(string))
		if group == "" {
			continue
		}
		c.value = group
		c.claim.end = c.claim.start + len(group)
		kept = append(kept, c)
	}
	return kept
}

func trimClosingBracket(s string) string {
	if strings.ContainsAny(s, "([") {
		return s
	}
	return strings.TrimRight(s, ")]")
}

// unlessInRange drops group candidates of r that are part of a list or range of
// seasons or episodes, like the S03 in Show.S01-S03.mkv or the E02 in
// Show.S01E01-E02.mkv.
func unlessInRange(r rule) rule {
	collect := r.collect
	r.collect = func(in input) []candidate {
		return slices.DeleteFunc(collect(in), func(c candidate) bool {
			// Looking for ranges is slow, and most groups don't end in a digit
			last := in.name[c.claim.end-1]
			return last >= '0' && last <= '9' &&
				(inMultiple(seasonRules, in, c.claim) || inMultiple(episodeRules, in, c.claim))
		})
	}
	return r
}

// unlessTitleContinues drops group candidates followed by a capital letter.
// Groups at the start are written like blow-action.point, all lower case, so
// a capital after the hyphen means a hyphenated title like Spider-Man.
func unlessTitleContinues(name string, candidates []candidate) []candidate {
	return slices.DeleteFunc(candidates, func(c candidate) bool {
		next, _ := utf8.DecodeRuneInString(name[c.match.end:])
		return unicode.IsUpper(next)
	})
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
	return loc != nil && groupEndTags[strings.ToLower(trimClosingBracket(name[loc[2]:loc[3]]))]
}
