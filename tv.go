package torrentparser

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	// Some of these more complex regexes are adapted from https://github.com/TheBeastLT/parse-torrent-title
	// Season ranges (ie, S01-S03) - must have two capture groups to denote the start and end of the range
	seasonRange1 = regexp.MustCompile(`(?i)(?:complete\W|(?:seasons|series)?\W|\W|^)(?:s(\d{1,2})[, +/\\&-]+)+s(\d{1,2})\b`)
	seasonRange2 = regexp.MustCompile(`(?i)(?:(?:\bthe\W)?\bcomplete\W)?(?:seasons?|[Сс]езони?|temporadas?)[. ]?[-:]?[. ]?[([]?(?:(?:(\d{1,2})[., /\\&-]+)+(\d{1,2})\b)[)\]]?`)
	seasonRange3 = regexp.MustCompile(`(?i)(?:(?:\bthe\W)?\bcomplete\W)?\bseasons?\b[. -]?S?(\d{1,2})[. -]?(?:to|thru|and|\+|:)[. -]?(?:s?)(\d{1,2})\b`) // two capture groups

	// Season list matches a substring list of seasons (ie, 1,2,3,4,5)
	seasonList = regexp.MustCompile(`(?i)(?:(?:\bthe\W)?\bcomplete\W)?(?:seasons?|[Сс]езони?|temporadas?)[. ]?[-:]?[. ]?[([]?((?:\d{1,2}[., /\\&]+)+\d{1,2}\b)[)\]]?`)

	seasonGeneral  = regexp.MustCompile(`(?i)(?:^|[\W_])S([0-9]{1,2})(?:[. _]?E[0-9]{1,2})?`)
	seasonSaison   = regexp.MustCompile(`(?i)(?:\(?Saison|Season)[. _-]?([0-9]{1,2})`)
	seasonX        = regexp.MustCompile(`(?i)(?:^|\D)([0-9]{1,2})x[0-9]{1,2}(?:\D|$)`)
	episodeGeneral = regexp.MustCompile(`(?i)S[0-9]{1,2}[. _]?E([0-9]{1,3})`)
	episodePlural  = regexp.MustCompile(`(?i)(?:\beps|[ée]pisodes)[. _-]?([0-9]{1,3})`)
	episodeSeason  = regexp.MustCompile(`(?i)\(Season \d+\) ([0-9]{1,3})(?:[-~][0-9]{1,3})?\s`)
	episodeEpisode = regexp.MustCompile(`(?i)[ée]p(?:isode)?[. _-]?([0-9]{1,3})`)
	episodeAnime   = regexp.MustCompile(`(?i)- ([0-9]{1,3})(?: ?[-~] ?[0-9]{1,3})? (?:\[|\()`)
	episodeX       = regexp.MustCompile(`(?i)[0-9]{1,2}x([0-9]{1,2})`)

	// What may follow an episode number to add another one. The groups are the
	// season, if it's repeated, and the episode.
	nextE      = regexp.MustCompile(`(?i)^[ ._&+,~-]*(?:S([0-9]{1,2})[. _]?)?EP?([0-9]{1,3})(?:\D|$)`)   // E01E02, E01-E02, E01-S01E02
	nextNumber = regexp.MustCompile(`(?i)^()[-~]([0-9]{1,3})(?:[\W_]|$)`)                                // E01-02
	nextAnime  = regexp.MustCompile(`(?i)^() ?[-~] ?([0-9]{1,3}) (?:\[|\()`)                             // - 01 ~ 02 [
	nextX      = regexp.MustCompile(`(?i)^(?:[ ._]?[-&+][ ._]?([0-9]{1,2}))?x([0-9]{1,2})(?:[\W_x]|$)`)  // 1x01x02, 1x01-1x02
	nextPlural = regexp.MustCompile(`(?i)^()[. _]*(?:[-~&+,]|to|thru|and)[. _]*([0-9]{1,3})(?:[\W_]|$)`) // Episodes 1 to 10

	firstNumber    = regexp.MustCompile(`[0-9]+`)
	rangeSeparator = regexp.MustCompile(`(?i)[-~]|to|thru`)

	seasonWords = []string{"season", "saison", "temporada", "сезон"}

	seasonListSeparators = strings.NewReplacer(
		",", "|",
		".", "|",
		" ", "|",
		"/", "|",
		"\\", "|",
		"&", "|",
	)
)

// Ranges and lists are tried before single seasons.
var seasonRules = []rule{
	nameRule(FieldSeasons, needsSeasonWord(seasonListCandidates)),
	nameRule(FieldSeasons, seasonRangeCandidates(seasonRange1)),
	nameRule(FieldSeasons, needsSeasonWord(seasonRangeCandidates(seasonRange2))),
	nameRule(FieldSeasons, needsSeasonWord(seasonRangeCandidates(seasonRange3))),
	nameRule(FieldSeasons, seasonNumbers(seasonGeneral)),
	nameRule(FieldSeasons, needsSeasonWord(seasonNumbers(seasonSaison))),
	nameRule(FieldSeasons, seasonNumbers(seasonX)),
}

var episodeRules = []rule{
	nameRule(FieldEpisodes, episodeNumbers(episodeGeneral, nextE, nextNumber)),
	nameRule(FieldEpisodes, episodeNumbers(episodePlural, nextPlural)),
	nameRule(FieldEpisodes, episodeNumbers(episodeEpisode, nextE, nextNumber)),
	nameRule(FieldEpisodes, episodeNumbers(episodeSeason, nextNumber)),
	nameRule(FieldEpisodes, episodeNumbers(episodeAnime, nextAnime)),
	nameRule(FieldEpisodes, episodeNumbers(episodeX, nextX, nextNumber)),
}

// needsSeasonWord skips collect for names without a season word. Most names
// have none, and the regexes that require one are slow.
func needsSeasonWord(collect func(string) []candidate) func(string) []candidate {
	return func(name string) []candidate {
		lower := strings.ToLower(name)
		if !slices.ContainsFunc(seasonWords, func(word string) bool { return strings.Contains(lower, word) }) {
			return nil
		}
		return collect(name)
	}
}

func seasonListCandidates(name string) []candidate {
	candidates := regexMatches(name, seasonList)
	kept := candidates[:0]
	for _, c := range candidates {
		if seasons := potentialSeasonListToInts(c.value.(string)); seasons != nil {
			c.value = seasons
			kept = append(kept, c)
		}
	}
	return kept
}

// seasonRangeCandidates reports matches of rx, which has a group for the
// first and last season, as the seasons in between.
func seasonRangeCandidates(rx *regexp.Regexp) func(string) []candidate {
	return func(name string) []candidate {
		candidates := regexMatches(name, rx)
		kept := candidates[:0]
		for _, c := range candidates {
			if len(c.spans) != 2 {
				continue
			}
			first, err1 := strconv.Atoi(name[c.spans[0].Start:c.spans[0].End])
			last, err2 := strconv.Atoi(name[c.spans[1].Start:c.spans[1].End])
			if err1 != nil || err2 != nil || last <= first {
				continue
			}
			c.value = intRange(first, last)
			kept = append(kept, c)
		}
		return kept
	}
}

// seasonNumbers reports the first run of matches of rx as a single
// candidate, so S01.S02.S03 gives the seasons [1 2 3].
func seasonNumbers(rx *regexp.Regexp) func(string) []candidate {
	return func(name string) []candidate {
		matches := regexMatches(name, rx)
		if len(matches) == 0 {
			return nil
		}
		var combined candidate
		var seasons []int
		for i, m := range matches {
			if i > 0 && !onlySeparators(name[combined.spans[len(combined.spans)-1].End:m.spans[0].Start]) {
				break
			}
			n, err := strconv.Atoi(m.value.(string))
			if err != nil {
				return nil
			}
			seasons = append(seasons, n)
			combined.spans = append(combined.spans, m.spans...)
			combined.match = span{matches[0].match.Start, m.match.End}
		}
		combined.value = seasons
		return []candidate{combined}
	}
}

// onlySeparators reports whether gap holds nothing but separators and the S
// of a season, as between the seasons of S01.S02.
func onlySeparators(gap string) bool {
	return strings.Trim(gap, " ._-+&,/\\sS") == ""
}

// episodeNumbers reports matches of rx, which has a group for the first
// episode, together with the episodes that follow it according to next.
func episodeNumbers(rx *regexp.Regexp, next ...*regexp.Regexp) func(string) []candidate {
	return func(name string) []candidate {
		candidates := numbers(regexMatches(name, rx))
		for i := range candidates {
			candidates[i] = addEpisodes(name, candidates[i], next)
		}
		return candidates
	}
}

// addEpisodes extends c, a match of a single episode, with the episodes
// after it. E01E03 is a list of two episodes and E01-E03 a range of three.
// It stops at a number that isn't higher than the last one and at an episode
// of another season, since the result can't tell which season that is in.
func addEpisodes(name string, c candidate, next []*regexp.Regexp) candidate {
	last := c.value.(int)
	episodes := []int{last}
	claimed := c.spans[0]

	for {
		loc := firstMatch(name[claimed.End:], next)
		if loc == nil {
			break
		}
		rest := name[claimed.End:]
		if loc[2] >= 0 && loc[2] < loc[3] && !sameNumber(firstNumber.FindString(name[c.match.Start:]), rest[loc[2]:loc[3]]) {
			break
		}
		n, err := strconv.Atoi(rest[loc[4]:loc[5]])
		if err != nil || n <= last {
			break
		}
		if rangeSeparator.MatchString(rest[:loc[4]]) {
			episodes = append(episodes, intRange(last+1, n)...)
		} else {
			episodes = append(episodes, n)
		}
		last = n
		claimed.End += loc[5]
	}

	c.value = episodes
	c.spans = []span{claimed}
	c.match.End = max(c.match.End, claimed.End)
	return c
}

// firstMatch returns the submatch indexes of the first of rxs that matches s.
func firstMatch(s string, rxs []*regexp.Regexp) []int {
	for _, rx := range rxs {
		if loc := rx.FindStringSubmatchIndex(s); loc != nil {
			return loc
		}
	}
	return nil
}

// sameNumber reports whether a and b are equal apart from leading zeros.
func sameNumber(a, b string) bool {
	return strings.TrimLeft(a, "0") == strings.TrimLeft(b, "0")
}

// inMultipleEpisodes reports whether s overlaps a match of several episodes.
func inMultipleEpisodes(in input, s span) bool {
	for _, r := range episodeRules {
		for _, c := range r.collect(in) {
			if len(c.value.([]int)) > 1 && c.spans[0].overlaps(s) {
				return true
			}
		}
	}
	return false
}

// potentialSeasonListToInts attempts to parse a season list separated by an unknown
// delimiter into a slice of ints.
// All expected delimiters are replaced with a pipe, then the string is split on the pipe
// to normalize inconsistent use of delimiters (ie, 1, 2 & 3).
func potentialSeasonListToInts(l string) []int {
	seasonParts := strings.Split(seasonListSeparators.Replace(l), "|")
	seasons := make([]int, 0)
	for _, seasonPart := range seasonParts {
		if seasonPart == "" {
			continue
		}
		season, err := strconv.Atoi(seasonPart)
		if err != nil {
			return nil
		}
		seasons = append(seasons, season)
	}
	return seasons
}

// intRange returns a slice of integers from s to e inclusive.
func intRange(s, e int) []int {
	r := make([]int, 0, max(e-s+1, 0))
	for i := s; i <= e; i++ {
		r = append(r, i)
	}
	return r
}
