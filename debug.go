package torrentparser

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiRed   = "\033[31m"
)

// 256-color palette cycled through so neighbouring matches are easy to tell apart
var debugPalette = []int{39, 170, 214, 78, 204, 45, 221, 141}

func debugColor(i int) string {
	return fmt.Sprintf("\033[38;5;%dm", debugPalette[i%len(debugPalette)])
}

// DebugParser parses name and prints which part of the name each attribute
// matched, followed by the parsed result.
func DebugParser(name string) {
	p := &parser{Name: name, MatchedIndicies: map[string]index{}, LowestIndex: len(name)}

	start := time.Now()
	torrent, err := p.Parse()
	elapsed := time.Since(start)

	indices := slices.SortedFunc(maps.Values(p.MatchedIndicies), func(a, b index) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.Name, b.Name))
	})

	fields := debugFields(torrent)

	width := 0
	for _, idx := range indices {
		width = max(width, len(idx.Name))
	}
	for _, f := range fields {
		width = max(width, len(f[0]))
	}

	// Overview: the full name with every match colored
	var b strings.Builder
	cursor := 0
	for i, idx := range indices {
		if idx.Start < cursor {
			continue
		}
		b.WriteString(name[cursor:idx.Start])
		b.WriteString(ansiBold + debugColor(i) + name[idx.Start:idx.End] + ansiReset)
		cursor = idx.End
	}
	b.WriteString(name[cursor:])

	fmt.Println()
	fmt.Println("  " + b.String())
	fmt.Printf("  %s%s%s %s· %s · %d matches%s\n", ansiBold, torrent.ContentType, ansiReset, ansiDim, elapsed, len(indices), ansiReset)
	if err != nil {
		fmt.Printf("  %serror: %s%s\n", ansiRed, err, ansiReset)
	}

	// Matches: one row per match, the rest of the regex match colored without bold
	fmt.Printf("\n  %sMATCHES%s\n", ansiDim, ansiReset)
	for i, idx := range indices {
		color := debugColor(i)
		fmt.Printf("  %s%-*s%s  %s%s%s%s%s%s%s%s%s%s%s%s%s%s%s  %s%d-%d%s\n",
			color, width, idx.Name, ansiReset,
			ansiDim, name[:idx.MatchStart], ansiReset,
			color, name[idx.MatchStart:idx.Start], ansiReset,
			ansiBold+color, name[idx.Start:idx.End], ansiReset,
			color, name[idx.End:idx.MatchEnd], ansiReset,
			ansiDim, name[idx.MatchEnd:], ansiReset,
			color, idx.Start, idx.End, ansiReset,
		)
	}

	// Result: every non-empty field of the parsed torrent
	fmt.Printf("\n  %sRESULT%s\n", ansiDim, ansiReset)
	for _, f := range fields {
		fmt.Printf("  %s%-*s%s  %s\n", ansiBold, width, f[0], ansiReset, f[1])
	}
	fmt.Println()
}

// debugFields returns the json name and formatted value of every field in t
// that has been set, in struct order.
func debugFields(t Torrent) [][2]string {
	v := reflect.ValueOf(t)
	fields := make([][2]string, 0, v.NumField())
	for i := range v.NumField() {
		field := v.Field(i)
		if field.IsZero() || (field.Kind() == reflect.Int && field.Int() < 0) {
			continue
		}
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		fields = append(fields, [2]string{name, fmt.Sprint(field.Interface())})
	}
	return fields
}
