package torrentparser

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Parsing runs in three phases:
//
//  1. collect: every rule reports all of its candidate matches. Nothing is
//     claimed yet, so a rule can be tested on its own.
//  2. resolve: overlapping candidates are settled in one place, by priority.
//  3. build: the Torrent is filled from the candidates that survived.

// span is the part name[start:end] of a name.
type span struct{ start, end int }

func (s span) overlaps(o span) bool { return s.start < o.end && o.start < s.end }

// candidate is one possible match reported by a rule.
type candidate struct {
	field    FieldKind
	priority int // index of the rule that reported it, lower wins
	value    any
	claim    span // the part of the name the match claims
	match    span // the whole match, including any context the rule required
}

func (c candidate) overlaps(o candidate) bool { return c.claim.overlaps(o.claim) }

// rule reports candidates for one field. Rules for the same field are tried
// in table order, so a later rule acts as a fallback for an earlier one.
type rule struct {
	field   FieldKind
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
	retailRules,
	remuxRules,
	regionRules,
	sourceRules,
	codecRules,
	audioRules,
	seasonRules,
	episodeRules,
	channelRules,
	atmosRules,
	unratedRules,
	hdrRules,
	colorDepthRules,
	languageRules,
)

// collect runs every rule against the name and appends the candidates to dst.
func collect(dst []candidate, in input) []candidate {
	for priority, r := range rules {
		for _, c := range r.collect(in) {
			c.field = r.field
			c.priority = priority
			dst = append(dst, c)
		}
	}
	return dst
}

// resolve picks the candidates that make up the result. Candidates are
// visited by priority; one is accepted when its field still needs a value and
// it does not overlap anything accepted before it. Then the title is found,
// which removes the matches that are part of it.
func resolve(name string, candidates []candidate) []candidate {
	return findTitle(name, resolveOverlaps(candidates))
}

// resolveOverlaps returns the accepted candidates. It reuses the memory of
// candidates, which can't be used afterwards.
func resolveOverlaps(candidates []candidate) []candidate {
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		return cmp.Compare(a.priority, b.priority)
	})

	accepted := candidates[:0]
	var filled [len(fieldNames)]bool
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

func find(matches []candidate, f FieldKind) (candidate, bool) {
	i := slices.IndexFunc(matches, func(c candidate) bool { return c.field == f })
	if i < 0 {
		return candidate{}, false
	}
	return matches[i], true
}

// Helpers for building rules from regular expressions.

// regexMatches returns a candidate for every match of rx in name. A candidate
// claims the first capture group, or the whole match when rx has no groups,
// and its value is the claimed text. Matches without the group are skipped.
func regexMatches(name string, rx *regexp.Regexp) []candidate {
	locs := rx.FindAllStringSubmatchIndex(name, -1)
	candidates := make([]candidate, 0, len(locs))
	for _, loc := range locs {
		match := span{loc[0], loc[1]}
		claim := match
		if len(loc) > 2 {
			claim = span{loc[2], loc[3]}
		}
		if claim.start < 0 {
			continue
		}
		candidates = append(candidates, candidate{value: name[claim.start:claim.end], claim: claim, match: match})
	}
	return candidates
}

// nameRule is a rule that works on the raw name rather than its tokens.
func nameRule(f FieldKind, collect func(name string) []candidate) rule {
	return rule{field: f, collect: func(in input) []candidate { return collect(in.name) }}
}

// stringRule reports every match of rx, with normalize applied to its text.
func stringRule(f FieldKind, rx *regexp.Regexp, normalize func(string) string) rule {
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
func constRule(f FieldKind, rx *regexp.Regexp, value any) rule {
	return rule{field: f, collect: func(in input) []candidate {
		candidates := regexMatches(in.name, rx)
		for i := range candidates {
			candidates[i].value = value
		}
		return candidates
	}}
}

// needs skips r for names that contain none of words, which are in lower case.
// Searching for a word is much faster than running a regex that requires it.
func needs(r rule, words ...string) rule {
	collect := r.collect
	r.collect = func(in input) []candidate {
		if !slices.ContainsFunc(words, func(word string) bool { return strings.Contains(in.lower, word) }) {
			return nil
		}
		return collect(in)
	}
	return r
}

// flagRule reports the tags in words as a true value for f.
func flagRule(f FieldKind, keys ...string) rule {
	return lookupRule(f, newLookup(words(true, keys...)))
}
