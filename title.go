package torrentparser

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var (
	akaTitle = regexp.MustCompile(`(?i)(?:\baka\b)(.+)`)

	titleSeparators = strings.NewReplacer(".", " ", "_", " ")
)

// findTitle finds the title in name and returns the matches with the title
// added. Matches that turn out to be part of the title are removed.
//
// The title starts after a group at the start of the name, as in
// [Group] Title, and ends at the first boundary: a year, date, season or
// episode. A name without a boundary ends the title at its first match.
func findTitle(name string, matches []candidate) []candidate {
	slices.SortStableFunc(matches, func(a, b candidate) int {
		return cmp.Compare(a.spans[0].Start, b.spans[0].Start)
	})

	start := 0
	if group, ok := find(matches, FieldGroup); ok && group.match.Start == 0 {
		start = group.match.End
	}

	boundary, hasBoundary := titleBoundary(name, start, matches)
	matches = slices.DeleteFunc(matches, func(c candidate) bool {
		pos := c.spans[0].Start
		if pos < start || (hasBoundary && pos >= boundary.spans[0].Start) {
			return false
		}
		// Numbers titleBoundary skipped over are part of the title, and so are
		// words like French in The.French.Connection.1971
		return isBoundary(c.field) || (hasBoundary && c.field == FieldLanguages)
	})
	if !hasBoundary {
		matches = dropTitleLanguages(name, start, matches)
	}

	end := len(name)
	for _, m := range matches {
		if m.spans[0].Start >= start {
			end = min(end, max(m.match.Start, start))
		}
	}
	if end <= start {
		return matches
	}

	// An alternative title follows AKA, as in En.Affare.AKA.An.Affair
	titleEnd := end
	if loc := akaTitle.FindStringSubmatchIndex(name[start:end]); loc != nil {
		titleEnd = start + loc[0]
		matches = appendTitle(matches, FieldAlternativeTitle, name, span{start + loc[2], end})
	}
	return appendTitle(matches, FieldTitle, name, span{start, titleEnd})
}

// dropTitleLanguages removes language matches that are words of a title
// without a boundary. A language is part of the title when more of the title
// follows it before the first other match, as in The.French.Dispatch.1080p,
// but not when only tags follow it, as in Movie.FRENCH.1080p.
func dropTitleLanguages(name string, start int, matches []candidate) []candidate {
	// End of the last stretch of unmatched words before the first match that
	// isn't a language
	wordsEnd := start
	pos := start
	for _, m := range matches {
		if m.spans[0].Start < start {
			continue
		}
		if hasWord(name[pos:max(pos, m.match.Start)]) {
			wordsEnd = m.match.Start
		}
		if m.field != FieldLanguages {
			pos = -1
			break
		}
		pos = max(pos, m.match.End)
	}
	if pos >= 0 && hasWord(name[pos:]) {
		wordsEnd = len(name)
	}

	return slices.DeleteFunc(matches, func(c candidate) bool {
		return c.field == FieldLanguages && c.spans[0].Start >= start && c.match.End <= wordsEnd
	})
}

func hasWord(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}

// appendTitle adds the cleaned text of s as a match for f, unless it's empty.
// The span is narrowed to the text cleanTitle keeps, so a title cut off by a
// match in brackets doesn't claim the opening bracket.
func appendTitle(matches []candidate, f FieldKind, name string, s span) []candidate {
	raw := name[s.Start:s.End]
	trimmed := strings.TrimLeft(raw, titleTrimLeft)
	s.Start += len(raw) - len(trimmed)
	trimmed = strings.TrimRight(trimmed, titleTrimRight)
	s.End = s.Start + len(trimmed)

	title := cleanTitle(trimmed)
	if title == "" {
		return matches
	}
	return append(matches, candidate{field: f, value: title, spans: []span{s}, match: s})
}

const (
	// Separators cleanTitle removes from the start of a title
	titleTrimLeft = " ._"
	// Separators and opening brackets cleanTitle removes from the end
	titleTrimRight = " ._-([{"
)

func isBoundary(f FieldKind) bool {
	return f == FieldYear || f == FieldDate || f == FieldSeasons || f == FieldEpisodes
}

// titleBoundary returns the match the title ends at, skipping the numbers
// that are more likely to be part of the title.
func titleBoundary(name string, start int, matches []candidate) (candidate, bool) {
	_, hasSeason := find(matches, FieldSeasons)
	for i, m := range matches {
		if !isBoundary(m.field) || m.spans[0].Start < start {
			continue
		}

		// A title can't be empty, so a year where it starts is part of it,
		// as in 2001.A.Space.Odyssey
		if m.field == FieldYear && strings.Trim(name[start:m.match.Start], " ._-[(") == "" {
			continue
		}

		// An episode without a season before the year is part of the title,
		// as in Star.Wars.Episode.7.The.Force.Awakens.2015
		if m.field == FieldEpisodes && !hasSeason && slices.ContainsFunc(matches[i+1:], func(c candidate) bool { return c.field == FieldYear }) {
			continue
		}

		return m, true
	}
	return candidate{}, false
}

// cleanTitle turns separators into single spaces.
func cleanTitle(raw string) string {
	title := strings.Join(strings.Fields(titleSeparators.Replace(raw)), " ")
	// A match inside brackets leaves the opening bracket at the end of the title
	return strings.TrimRight(title, titleTrimRight)
}
