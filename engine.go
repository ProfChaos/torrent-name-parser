package torrentparser

import (
	"cmp"
	"regexp"
	"slices"
)

// Parsing runs in three phases:
//
//  1. collect: every rule reports all of its candidate matches. Nothing is
//     claimed yet, so a rule can be tested on its own.
//  2. resolve: overlapping candidates are settled in one place, by priority.
//  3. build: the Torrent is filled from the candidates that survived.

// field is the attribute of a Torrent that a match sets.
type field int

const (
	fieldContainer field = iota
	fieldExtended
	fieldRepack
	fieldProper
	fieldConvert
	fieldResolution
	fieldDate
	fieldYear
	fieldGroup
	fieldHardcoded
	fieldRemastered
	fieldRegion
	fieldSource
	fieldCodec
	fieldAudio
	fieldSeasons
	fieldEpisode
	fieldUnrated
	fieldHdr
	fieldColorDepth
	fieldLanguages
	fieldTitle // found from the other matches by findTitle, not by a rule
)

var fieldNames = [...]string{
	fieldContainer:  "container",
	fieldExtended:   "extended",
	fieldRepack:     "repack",
	fieldProper:     "proper",
	fieldConvert:    "convert",
	fieldResolution: "resolution",
	fieldDate:       "date",
	fieldYear:       "year",
	fieldGroup:      "group",
	fieldHardcoded:  "hardcoded",
	fieldRemastered: "remastered",
	fieldRegion:     "region",
	fieldSource:     "source",
	fieldCodec:      "codec",
	fieldAudio:      "audio",
	fieldSeasons:    "seasons",
	fieldEpisode:    "episode",
	fieldUnrated:    "unrated",
	fieldHdr:        "hdr",
	fieldColorDepth: "colorDepth",
	fieldLanguages:  "languages",
	fieldTitle:      "title",
}

func (f field) String() string { return fieldNames[f] }

// multiValued fields accept every non-overlapping match instead of only the first.
func (f field) multiValued() bool {
	return f == fieldHdr || f == fieldLanguages
}

type span struct{ Start, End int }

func (s span) overlaps(o span) bool { return s.Start < o.End && o.Start < s.End }

// candidate is one possible match reported by a rule.
type candidate struct {
	field    field
	priority int // index of the rule that reported it, lower wins
	value    any
	spans    []span // the parts of the name the match claims
	match    span   // the whole match, including any context the rule required
}

func (c candidate) overlaps(o candidate) bool {
	for _, a := range c.spans {
		for _, b := range o.spans {
			if a.overlaps(b) {
				return true
			}
		}
	}
	return false
}

// rule reports candidates for one field. Rules for the same field are tried
// in table order, so a later rule acts as a fallback for an earlier one.
type rule struct {
	field   field
	collect func(in input) []candidate
}

// rules lists every rule in priority order: when two candidates overlap, the
// one from the rule listed first wins.
var rules = slices.Concat(
	containerRules,
	extendedRules,
	repackRules,
	properRules,
	convertRules,
	resolutionRules,
	dateRules,
	yearRules,
	groupRules,
	hardcodedRules,
	remasteredRules,
	regionRules,
	sourceRules,
	codecRules,
	audioRules,
	seasonRules,
	episodeRules,
	unratedRules,
	hdrRules,
	colorDepthRules,
	languageRules,
)

// collect runs every rule against the name.
func collect(in input) []candidate {
	var candidates []candidate
	for priority, r := range rules {
		for _, c := range r.collect(in) {
			c.field = r.field
			c.priority = priority
			candidates = append(candidates, c)
		}
	}
	return candidates
}

// resolve picks the candidates that make up the result. Candidates are
// visited by priority; one is accepted when its field still needs a value and
// it does not overlap anything accepted before it. Then the title is found,
// which removes the matches that are part of it.
func resolve(name string, candidates []candidate) []candidate {
	return findTitle(name, resolveOverlaps(candidates))
}

func resolveOverlaps(candidates []candidate) []candidate {
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		return cmp.Compare(a.priority, b.priority)
	})

	var accepted []candidate
	filled := map[field]bool{}
	for _, c := range candidates {
		if filled[c.field] && !c.field.multiValued() {
			continue
		}
		if slices.ContainsFunc(accepted, c.overlaps) {
			continue
		}
		accepted = append(accepted, c)
		filled[c.field] = true
	}
	return accepted
}

func find(matches []candidate, f field) (candidate, bool) {
	i := slices.IndexFunc(matches, func(c candidate) bool { return c.field == f })
	if i < 0 {
		return candidate{}, false
	}
	return matches[i], true
}

// Helpers for building rules from regular expressions.

// regexMatches returns a candidate for every match of rx in name. A candidate
// claims the capture groups that took part in the match, or the whole match
// when rx has no groups. Its value is the text of the last claimed span.
func regexMatches(name string, rx *regexp.Regexp) []candidate {
	locs := rx.FindAllStringSubmatchIndex(name, -1)
	candidates := make([]candidate, 0, len(locs))
	for _, loc := range locs {
		c := candidate{match: span{loc[0], loc[1]}}
		if len(loc) == 2 {
			c.spans = []span{c.match}
		}
		for i := 2; i < len(loc); i += 2 {
			if loc[i] >= 0 {
				c.spans = append(c.spans, span{loc[i], loc[i+1]})
			}
		}
		if len(c.spans) == 0 {
			continue
		}
		last := c.spans[len(c.spans)-1]
		c.value = name[last.Start:last.End]
		candidates = append(candidates, c)
	}
	return candidates
}

// nameRule is a rule that works on the raw name rather than its tokens.
func nameRule(f field, collect func(name string) []candidate) rule {
	return rule{field: f, collect: func(in input) []candidate { return collect(in.name) }}
}

// stringRule reports every match of rx, with normalize applied to its text.
func stringRule(f field, rx *regexp.Regexp, normalize func(string) string) rule {
	return rule{field: f, collect: func(in input) []candidate {
		candidates := regexMatches(in.name, rx)
		if normalize != nil {
			for i := range candidates {
				candidates[i].value = normalize(candidates[i].value.(string))
			}
		}
		return candidates
	}}
}

// constRule reports every match of rx with the same value.
func constRule(f field, rx *regexp.Regexp, value any) rule {
	return rule{field: f, collect: func(in input) []candidate {
		candidates := regexMatches(in.name, rx)
		for i := range candidates {
			candidates[i].value = value
		}
		return candidates
	}}
}

// flagRule reports the tags in words as a true value for f.
func flagRule(f field, keys ...string) rule {
	return lookupRule(f, newLookup(words(true, keys...)))
}
