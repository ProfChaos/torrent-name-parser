package torrentparser

import (
	"regexp"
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

var languageRules = []rule{{
	field: fieldLanguages,
	collect: func(name string) []candidate {
		var candidates []candidate
		for _, loc := range languageWord.FindAllStringIndex(name, -1) {
			word := strings.ToLower(name[loc[0]:loc[1]])
			if languages[word] {
				s := span{loc[0], loc[1]}
				candidates = append(candidates, candidate{value: word, spans: []span{s}, match: s})
			}
		}
		return candidates
	},
}}
