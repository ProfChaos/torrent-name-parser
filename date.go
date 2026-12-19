package torrentparser

import (
	"regexp"
	"strings"
)

var (
	dateDate = regexp.MustCompile(`(?:^|[\W_])((?:19|20)\d{2}[-. _](?:0[1-9]|1[0-2])[-. _](?:0[1-9]|[12]\d|3[01]))(?:[\W_]|$)`)
	dateYear = regexp.MustCompile(`(?i)(?:\[|\(|\b)(\d{4})(?:\]|\)|\b)`)

	dateYearUnderscore = regexp.MustCompile(`(?:^|_)(?:\d{4}_)*(\d{4})(?:_|$)`)

	dateSeparators = strings.NewReplacer(".", "-", " ", "-", "_", "-")
)

func (p *parser) GetDate() string {
	return p.FindString("date", dateDate, FindStringOptions{
		Handler: func(s string) string {
			return dateSeparators.Replace(s)
		},
	})
}

func (p *parser) GetYear() int {
	year := p.FindLastNumber("year", dateYear, FindNumberOptions{
		Cleaner: func(str string) string {
			return removeNonDigits.ReplaceAllString(str, "")
		},
	})
	if year != 0 {
		return year
	}

	// \b doesn't split on underscores, so fall back to the last year in a run like _2049_2017_
	locs := dateYearUnderscore.FindAllStringSubmatchIndex(p.Name, -1)
	if len(locs) == 0 {
		return 0
	}
	// Only use the year group so the earlier years in the run stay part of the title
	return p.parseNumber("year", locs[len(locs)-1][2:4], FindNumberOptions{})
}
