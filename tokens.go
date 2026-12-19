package torrentparser

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// input is a name split into tokens once, before any rule runs.
type input struct {
	name   string
	tokens []token
}

// token is a run of letters and digits, with a trailing + kept so tags like
// HDR10+ stay whole. A + joining two words, as in DV+HDR, is a separator, and
// so is everything else between tokens.
type token struct {
	text       string // lower case
	start, end int    // byte offsets in the name
}

func newInput(name string) input {
	return input{name: name, tokens: tokenize(name)}
}

func tokenize(name string) []token {
	var tokens []token
	start := -1
	for i, r := range name {
		isWord := unicode.IsLetter(r) || unicode.IsDigit(r)
		switch {
		case isWord && start < 0:
			start = i
		case !isWord && start >= 0:
			end := i
			if r == '+' && !isWordStart(name[i+1:]) {
				end += utf8.RuneLen(r)
			}
			tokens = append(tokens, token{text: strings.ToLower(name[start:end]), start: start, end: end})
			start = -1
		}
	}
	if start >= 0 {
		tokens = append(tokens, token{text: strings.ToLower(name[start:]), start: start, end: len(name)})
	}
	return tokens
}

// isWordStart reports whether s starts with a letter or digit.
func isWordStart(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return s != "" && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

// lookup finds tags made of one or more tokens, such as x264, WEB-DL or
// Dolby.Vision. The tokens of a tag may be separated by at most one character.
type lookup struct {
	words   map[string]any // tokens joined by a space, to the value of the match
	longest int            // most tokens in one entry
}

// newLookup builds a lookup from entries keyed by their tokens joined by
// spaces. A nil value means the value is the matched text in lower case.
func newLookup(words map[string]any) lookup {
	l := lookup{words: words}
	for key := range words {
		l.longest = max(l.longest, strings.Count(key, " ")+1)
	}
	return l
}

// words builds lookup entries that all have the same value.
func words(value any, keys ...string) map[string]any {
	m := make(map[string]any, len(keys))
	for _, k := range keys {
		m[k] = value
	}
	return m
}

func (l lookup) find(in input) []candidate {
	var candidates []candidate
	var key []byte
	for i := 0; i < len(in.tokens); {
		var n int
		n, key = l.match(in.tokens[i:], key)
		if n == 0 {
			i++
			continue
		}
		s := span{in.tokens[i].start, in.tokens[i+n-1].end}
		value := l.words[string(key)]
		if value == nil {
			value = strings.ToLower(in.name[s.Start:s.End])
		}
		candidates = append(candidates, candidate{value: value, spans: []span{s}, match: s})
		i += n
	}
	return candidates
}

// match returns how many tokens at the start of tokens form the longest
// entry, or 0 if none do. The entry's key is built in buf, which is returned
// for reuse.
func (l lookup) match(tokens []token, buf []byte) (int, []byte) {
	// Only tokens separated by at most one character can form an entry
	n := 1
	for n < min(l.longest, len(tokens)) && tokens[n].start-tokens[n-1].end <= 1 {
		n++
	}
	for ; n > 0; n-- {
		buf = buf[:0]
		for j, t := range tokens[:n] {
			if j > 0 {
				buf = append(buf, ' ')
			}
			buf = append(buf, t.text...)
		}
		if _, ok := l.words[string(buf)]; ok {
			return n, buf
		}
	}
	return 0, buf
}

// lookupRule reports every tag of l in the name.
func lookupRule(f FieldKind, l lookup) rule {
	return rule{field: f, collect: l.find}
}
