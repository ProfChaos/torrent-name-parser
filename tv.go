package torrentparser

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	// Some of these more complex regexes are adapted from https://github.com/TheBeastLT/parse-torrent-title
	// Several seasons, as a list, a range or a mix of both. The one capture group
	// runs from the first season number to the last.
	seasonsS      = regexp.MustCompile(`(?i)(?:complete\W|(?:seasons|series)?\W|\W|^)s((?:\d{1,2}[, +/\\&-]+s)+\d{1,2})\b`)                                                // S01-S03
	seasonsWord   = regexp.MustCompile(`(?i)(?:(?:\bthe\W)?\bcomplete\W)?(?:seasons?|[Сс]езони?|temporadas?)[. ]?[-:]?[. ]?[([]?((?:\d{1,2}[., /\\&-]+)+\d{1,2})\b[)\]]?`) // Season 1, 2 & 3
	seasonsJoined = regexp.MustCompile(`(?i)(?:(?:\bthe\W)?\bcomplete\W)?\bseasons?\b[. -]?S?(\d{1,2}(?:[. -]?(?:to|thru|and|\+|:)[. -]?s?\d{1,2})+)\b`)                   // Season 1 to 3

	seasonGeneral = regexp.MustCompile(`(?i)(?:^|[\W_])S([0-9]{1,2})(?:[. _]?E[0-9]{1,2})?`)
	seasonSaison  = regexp.MustCompile(`(?i)(?:\(?Saison|Season)[. _-]?([0-9]{1,2})`)
	// The number must be a word of its own, unlike in Complete.Series.4K
	seasonSeries   = regexp.MustCompile(`(?i)\b(?:Series|Seizoen)[. _-]?([0-9]{1,2})(?:[\W_]|$)`)
	seasonsSeries  = regexp.MustCompile(`(?i)\b(?:Series|Seizoen(?:en)?)[. _]?((?:[0-9]{1,2} ?[,&-] ?)+[0-9]{1,2})\b`)
	seasonX        = regexp.MustCompile(`(?i)(?:^|\D)([0-9]{1,2})x[0-9]{1,2}(?:\D|$)`)
	episodeGeneral = regexp.MustCompile(`(?i)S[0-9]{1,2}[. _]?E([0-9]{1,4})`)
	episodePlural  = regexp.MustCompile(`(?i)(?:\beps|[ée]pisodes)[. _-]?([0-9]{1,4})`)
	episodeSeason  = regexp.MustCompile(`(?i)\(Season \d+\) ([0-9]{1,4})(?:[-~][0-9]{1,4})?\s`)
	// The word can't follow a letter, as in Keep.12, but it can follow a season,
	// as in S01Ep05. \b only knows ASCII, so é needs a check of its own.
	episodeEpisode = regexp.MustCompile(`(?i)(?:\be|(?:[0-9]+|_)e|(?:^|[^\pL])é)p(?:isode)?[. _-]?([0-9]{1,4})`)
	// Numbers from 1900 are more likely a year or title, as in Blade Runner - 2049
	episodeAnime = regexp.MustCompile(`(?i)- ([0-9]{1,3}|1[0-8][0-9]{2})(?: ?[-~] ?[0-9]{1,4})? (?:\[|\()`)
	episodeE     = regexp.MustCompile(`(?i)(?:^|[\W_])E([0-9]{2,4})(?:[\W_]|$)`) // E01 without a season
	episodeRange = regexp.MustCompile(`[(\[]([0-9]{2,3})[-~][0-9]{2,3}[)\]]`)    // (01-12)
	episodeX     = regexp.MustCompile(`(?i)(?:^|\D)[0-9]{1,2}x([0-9]{1,2})(?:\D|$)`)

	// What may follow an episode number to add another one. The groups are the
	// season, if it's repeated, and the episode.
	nextE      = regexp.MustCompile(`(?i)^[ ._&+,~-]*(?:S([0-9]{1,2})[. _]?)?EP?([0-9]{1,4})(?:\D|$)`)   // E01E02, E01-E02, E01-S01E02
	nextNumber = regexp.MustCompile(`(?i)^()[-~]([0-9]{1,4})(?:[\W_]|$)`)                                // E01-02
	nextAnime  = regexp.MustCompile(`(?i)^() ?[-~] ?([0-9]{1,4}) (?:\[|\()`)                             // - 01 ~ 02 [
	nextX      = regexp.MustCompile(`(?i)^(?:[ ._]?[-&+][ ._]?([0-9]{1,2}))?x([0-9]{1,2})(?:[\W_x]|$)`)  // 1x01x02, 1x01-1x02
	nextPlural = regexp.MustCompile(`(?i)^()[. _]*(?:[-~&+,]|to|thru|and)[. _]*([0-9]{1,4})(?:[\W_]|$)`) // Episodes 1 to 10

	number         = regexp.MustCompile(`[0-9]+`)
	rangeSeparator = regexp.MustCompile(`(?i)[-~:]|to|thru`)
)

// Ranges and lists are tried before single seasons.
var seasonRules = []rule{
	needs(nameRule(FieldSeasons, multipleSeasons(seasonsWord)), "season", "temporada", "сезон"),
	nameRule(FieldSeasons, multipleSeasons(seasonsS)),
	needs(nameRule(FieldSeasons, multipleSeasons(seasonsJoined)), "season"),
	needs(nameRule(FieldSeasons, multipleSeasons(seasonsSeries)), "series", "seizoen"),
	nameRule(FieldSeasons, seasonNumbers(seasonGeneral)),
	needs(nameRule(FieldSeasons, seasonNumbers(seasonSaison)), "season", "saison"),
	needs(nameRule(FieldSeasons, seasonNumbers(seasonSeries)), "series", "seizoen"),
	nameRule(FieldSeasons, seasonNumbers(seasonX)),
}

var episodeRules = []rule{
	nameRule(FieldEpisodes, episodeNumbers(episodeGeneral, nextE, nextNumber)),
	needs(nameRule(FieldEpisodes, episodeNumbers(episodePlural, nextPlural)), "eps", "episodes", "épisodes"),
	needs(nameRule(FieldEpisodes, episodeNumbers(episodeEpisode, nextE, nextNumber)), "ep", "ép"),
	needs(nameRule(FieldEpisodes, episodeNumbers(episodeSeason, nextNumber)), "(season"),
	needs(nameRule(FieldEpisodes, episodeNumbers(episodeAnime, nextAnime)), "- "),
	nameRule(FieldEpisodes, episodeNumbers(episodeX, nextX, nextNumber)),
	needs(nameRule(FieldEpisodes, episodeNumbers(episodeE, nextE, nextNumber)), "e0", "e1", "e2", "e3", "e4", "e5", "e6", "e7", "e8", "e9"),
	needs(nameRule(FieldEpisodes, func(name string) []candidate {
		// Numbers that don't go up aren't a range
		return slices.DeleteFunc(episodeNumbers(episodeRange, nextNumber)(name), func(c candidate) bool {
			return len(c.value.([]int)) < 2
		})
	}), "(", "["),
}

// multipleSeasons reports matches of rx, which has one group that runs from
// the first season number to the last, as the seasons they stand for.
func multipleSeasons(rx *regexp.Regexp) func(string) []candidate {
	return func(name string) []candidate {
		candidates := regexMatches(name, rx)
		kept := candidates[:0]
		for _, c := range candidates {
			seasons, end := expandSeasons(c.value.(string))
			if len(seasons) < 2 {
				continue
			}
			c.value = seasons
			c.claim.end = c.claim.start + end
			kept = append(kept, c)
		}
		return kept
	}
}

// expandSeasons returns the seasons in text and the offset where the last one
// ends. The separator decides between a list and a range, so 1, 3-5 gives
// [1 3 4 5]. It stops at a range that doesn't go up.
func expandSeasons(text string) (seasons []int, end int) {
	for _, loc := range number.FindAllStringIndex(text, -1) {
		n, err := strconv.Atoi(text[loc[0]:loc[1]])
		if err != nil {
			break
		}
		if len(seasons) > 0 && rangeSeparator.MatchString(text[end:loc[0]]) {
			last := seasons[len(seasons)-1]
			if n <= last {
				break
			}
			seasons = append(seasons, intRange(last+1, n)...)
		} else {
			seasons = append(seasons, n)
		}
		end = loc[1]
	}
	return seasons, end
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
			if i > 0 && !onlySeparators(name[combined.claim.end:m.claim.start]) {
				break
			}
			n, err := strconv.Atoi(m.value.(string))
			if err != nil {
				return nil
			}
			seasons = append(seasons, n)
			combined.claim = span{matches[0].claim.start, m.claim.end}
			combined.match = span{matches[0].match.start, m.match.end}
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
	claimed := c.claim

	for {
		loc := firstMatch(name[claimed.end:], next)
		if loc == nil {
			break
		}
		rest := name[claimed.end:]
		if loc[2] >= 0 && loc[2] < loc[3] && !sameNumber(number.FindString(name[c.match.start:]), rest[loc[2]:loc[3]]) {
			break
		}
		n, err := strconv.Atoi(rest[loc[4]:loc[5]])
		if err != nil || n <= last {
			break
		}
		// Without an E, four digits after a low episode are more likely a year
		// or resolution, as in S01E05-2019
		if n >= 1000 && last < 1000 && !strings.ContainsAny(rest[:loc[4]], "eE") {
			break
		}
		if rangeSeparator.MatchString(rest[:loc[4]]) {
			episodes = append(episodes, intRange(last+1, n)...)
		} else {
			episodes = append(episodes, n)
		}
		last = n
		claimed.end += loc[5]
	}

	c.value = episodes
	c.claim = claimed
	c.match.end = max(c.match.end, claimed.end)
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

// inMultiple reports whether s overlaps a match of several numbers by one of
// rules, which are seasonRules or episodeRules.
func inMultiple(rules []rule, in input, s span) bool {
	for _, r := range rules {
		for _, c := range r.collect(in) {
			if len(c.value.([]int)) > 1 && c.claim.overlaps(s) {
				return true
			}
		}
	}
	return false
}

// intRange returns a slice of integers from s to e inclusive.
func intRange(s, e int) []int {
	r := make([]int, 0, max(e-s+1, 0))
	for i := s; i <= e; i++ {
		r = append(r, i)
	}
	return r
}
