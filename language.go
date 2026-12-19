package torrentparser

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	// Splitting the name into words and looking them up is much faster than one big regex alternation
	// Hyphenated tags are listed explicitly so pairs like ENG-VF2 still split into two words
	languageWord = regexp.MustCompile(`(?i)multi-vf2|pt-br|[a-z0-9]+`)

	languages = map[string]bool{
		"rus": true, "russian": true, "nl": true, "dutch": true, "flemish": true, "ger": true, "german": true,
		"dubbed": true, "fr": true, "french": true, "truefrench": true, "subfrench": true,
		"vf": true, "vff": true, "vfi": true, "vf2": true, "vost": true, "vostf": true, "vostfr": true, "vosta": true,
		"multi": true, "multilang": true, "multi-vf2": true, "ita": true, "italian": true, "eng": true, "english": true,
		"spa": true, "spanish": true, "esp": true, "latino": true, "castellano": true,
		"jap": true, "japanese": true, "jpn": true, "kor": true, "korean": true, "hindi": true,
		"chinese": true, "mandarin": true, "cantonese": true, "portuguese": true, "ptbr": true, "pt-br": true,
		"polish": true, "pl": true, "swe": true, "swedish": true, "danish": true, "norwegian": true, "finnish": true,
		"ukr": true, "ukrainian": true, "turkish": true, "arabic": true, "hebrew": true, "thai": true, "vietnamese": true,
	}
)

func (p *parser) GetLanguages() []string {
	titleEnd := p.titleEnd()

	var found []string
	for i, loc := range languageWord.FindAllStringIndex(p.Name, -1) {
		language := strings.ToLower(p.Name[loc[0]:loc[1]])
		if !languages[language] || loc[0] < titleEnd || p.MatchedRange(loc[0], loc[1]) {
			continue
		}
		p.AddMatchedIndex("languages"+strconv.Itoa(i), loc)
		p.setLowestIndex(loc[0])

		if !slices.Contains(found, language) {
			found = append(found, language)
		}
	}
	return found
}

func (p *parser) titleEnd() int {
	end := -1
	for _, r := range p.MatchedIndicies {
		if r.Name == "year" || r.Name == "date" || r.Name == "episode" || strings.HasPrefix(r.Name, "season") {
			if end == -1 || r.Start < end {
				end = r.Start
			}
		}
	}
	return max(end, 0)
}
