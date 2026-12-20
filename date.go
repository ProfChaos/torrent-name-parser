package torrentparser

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	dateDate = regexp.MustCompile(`(?:^|[\W_])((?:19|20)\d{2}[-. _](?:0[1-9]|1[0-2])[-. _](?:0[1-9]|[12]\d|3[01]))(?:[\W_]|$)`)
	dateYear = regexp.MustCompile(`(?i)(?:\[|\(|\b)((?:19|20)\d{2})(?:\]|\)|\b)`)

	dateYearUnderscore = regexp.MustCompile(`(?:^|_)(?:\d{4}_)*((?:19|20)\d{2})(?:_|$)`)

	dateSeparators = strings.NewReplacer(".", "-", " ", "-", "_", "-")
)

var dateRules = []rule{
	stringRule(FieldDate, dateDate, dateSeparators.Replace),
}

var yearRules = []rule{
	// The last year wins, so a year in the title like Blade.Runner.2049.2017 is skipped
	nameRule(FieldYear, func(name string) []candidate {
		return lastFirst(numbers(regexMatches(name, dateYear)))
	}),
	// \b doesn't split on underscores, so fall back to the last year in a run like _2049_2017_
	nameRule(FieldYear, func(name string) []candidate {
		candidates := numbers(regexMatches(name, dateYearUnderscore))
		// Only the year itself is matched, so the earlier years in the run stay part of the title
		for i := range candidates {
			candidates[i].match = candidates[i].spans[0]
		}
		return lastFirst(candidates)
	}),
}

// numbers converts each candidate's value to an int, dropping those that aren't numbers.
func numbers(candidates []candidate) []candidate {
	kept := candidates[:0]
	for _, c := range candidates {
		n, err := strconv.Atoi(c.value.(string))
		if err != nil {
			continue
		}
		c.value = n
		kept = append(kept, c)
	}
	return kept
}

func lastFirst(candidates []candidate) []candidate {
	slices.Reverse(candidates)
	return candidates
}
