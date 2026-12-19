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
	episodeSeason  = regexp.MustCompile(`(?i)\(Season \d+\) ([0-9]{1,3})\s`)
	episodeEpisode = regexp.MustCompile(`(?i)[ée]p(?:isode)?[. _-]?([0-9]{1,3})`)
	episodeAnime   = regexp.MustCompile(`(?i)- ([0-9]{1,3}) (?:\[|\()`)
	episodeX       = regexp.MustCompile(`(?i)[0-9]{1,2}x([0-9]{1,2})`)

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
	nameRule(FieldEpisode, episodeNumbers(episodeGeneral)),
	nameRule(FieldEpisode, episodeNumbers(episodeEpisode)),
	nameRule(FieldEpisode, episodeNumbers(episodeSeason)),
	nameRule(FieldEpisode, episodeNumbers(episodeAnime)),
	nameRule(FieldEpisode, episodeNumbers(episodeX)),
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

func episodeNumbers(rx *regexp.Regexp) func(string) []candidate {
	return func(name string) []candidate {
		return numbers(regexMatches(name, rx))
	}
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
