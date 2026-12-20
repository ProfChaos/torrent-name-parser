package torrentparser

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
	"strings"
	"time"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
)

// 256-color palette cycled through so neighbouring matches are easy to tell apart
var debugPalette = []int{39, 170, 214, 78, 204, 45, 221, 141}

func debugColor(i int) string {
	return fmt.Sprintf("\033[38;5;%dm", debugPalette[i%len(debugPalette)])
}

// DebugParser parses name and writes to w which part of the name each
// attribute matched, followed by the parsed result. The output is colored with
// ANSI escape codes.
func DebugParser(w io.Writer, name string) error {
	start := time.Now()
	torrent, matches := ParseDetailed(name)
	elapsed := time.Since(start)

	var b bytes.Buffer
	writeDebug(&b, name, torrent, matches, elapsed)
	_, err := b.WriteTo(w)
	return err
}

// writeDebug writes the output of DebugParser to w, which must not fail.
func writeDebug(w io.Writer, name string, torrent Torrent, matches []Match, elapsed time.Duration) {
	fields := debugFields(torrent)

	width := 0
	for _, m := range matches {
		width = max(width, len(m.Field.String()))
	}
	for _, f := range fields {
		width = max(width, len(f[0]))
	}

	// Overview: the full name with every match colored
	var b strings.Builder
	cursor := 0
	for i, m := range matches {
		if m.Start < cursor {
			continue
		}
		b.WriteString(name[cursor:m.Start])
		b.WriteString(ansiBold + debugColor(i) + name[m.Start:m.End] + ansiReset)
		cursor = m.End
	}
	b.WriteString(name[cursor:])

	fmt.Fprintln(w)
	fmt.Fprintln(w, "  "+b.String())
	fmt.Fprintf(w, "  %s%s%s %s· %s · %d matches%s\n", ansiBold, torrent.ContentType, ansiReset, ansiDim, elapsed, len(matches), ansiReset)

	// Matches: one row per match, with the rest of the name dimmed
	fmt.Fprintf(w, "\n  %sMATCHES%s\n", ansiDim, ansiReset)
	for i, m := range matches {
		color := debugColor(i)
		fmt.Fprintf(w, "  %s%-*s%s  %s%s%s%s%s%s%s%s%s  %s%d-%d%s\n",
			color, width, m.Field, ansiReset,
			ansiDim, name[:m.Start], ansiReset,
			ansiBold+color, name[m.Start:m.End], ansiReset,
			ansiDim, name[m.End:], ansiReset,
			color, m.Start, m.End, ansiReset,
		)
	}

	// Result: every non-empty field of the parsed torrent
	fmt.Fprintf(w, "\n  %sRESULT%s\n", ansiDim, ansiReset)
	for _, f := range fields {
		fmt.Fprintf(w, "  %s%-*s%s  %s\n", ansiBold, width, f[0], ansiReset, f[1])
	}
	fmt.Fprintln(w)
}

// debugFields returns the json name and formatted value of every field in t
// that has been set, in struct order.
func debugFields(t Torrent) [][2]string {
	v := reflect.ValueOf(t)
	fields := make([][2]string, 0, v.NumField())
	for i := range v.NumField() {
		field := v.Field(i)
		if field.IsZero() {
			continue
		}
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		fields = append(fields, [2]string{name, fmt.Sprint(field.Interface())})
	}
	return fields
}
