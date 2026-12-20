package torrentparser

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// input is a name split into tokens once, before any rule runs.
type input struct {
	name   string
	lower  string // name in lower case; its byte offsets can differ from name's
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
	lower := strings.ToLower(name)
	return input{name: name, lower: lower, tokens: tokenize(name, lower)}
}

// tokenize splits name into tokens. lower is name in lower case.
func tokenize(name, lower string) []token {
	// Changing the case of ASCII keeps the offsets, so tokens can share the
	// memory of lower. Other letters can change length.
	ascii := isASCII(name)
	text := func(start, end int) string {
		if ascii {
			return lower[start:end]
		}
		return strings.ToLower(name[start:end])
	}

	// Tokens and their separators are about five bytes long on average
	tokens := make([]token, 0, len(name)/5+1)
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
			tokens = append(tokens, token{text: text(start, end), start: start, end: end})
			start = -1
		}
	}
	if start >= 0 {
		tokens = append(tokens, token{text: text(start, len(name)), start: start, end: len(name)})
	}
	return tokens
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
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
	// Longer than any entry, so the key usually stays on the stack
	key := make([]byte, 0, 64)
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
			value = strings.ToLower(in.name[s.start:s.end])
		}
		candidates = append(candidates, candidate{value: value, claim: s, match: s})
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
