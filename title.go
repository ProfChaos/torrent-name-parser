package torrentparser

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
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

	end := len(name)
	for _, m := range matches {
		if m.spans[0].Start >= start {
			end = min(end, max(m.match.Start, start))
		}
	}
	if end <= start {
		return matches
	}

	s := span{start, end}
	return append(matches, candidate{field: FieldTitle, value: name[start:end], spans: []span{s}, match: s})
}

func isBoundary(f FieldKind) bool {
	return f == FieldYear || f == FieldDate || f == FieldSeasons || f == FieldEpisode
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
		if m.field == FieldEpisode && !hasSeason && slices.ContainsFunc(matches[i+1:], func(c candidate) bool { return c.field == FieldYear }) {
			continue
		}

		return m, true
	}
	return candidate{}, false
}

// cleanTitle turns the raw title into the title and alternative title.
func cleanTitle(raw string) (string, string) {
	title := strings.Join(strings.Fields(titleSeparators.Replace(raw)), " ")
	// A match inside brackets leaves the opening bracket at the end of the title
	title = strings.TrimRight(title, " -([{")

	loc := akaTitle.FindStringSubmatchIndex(title)
	if len(loc) > 3 {
		return strings.Trim(title[0:loc[0]], " "), strings.Trim(title[loc[2]:], " ")
	}

	return title, ""
}
