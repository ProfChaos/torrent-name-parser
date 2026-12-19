package torrentparser

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	svgCharWidth  = 8.4
	svgLineHeight = 20
	svgPadding    = 12
)

var ansiCode = regexp.MustCompile("\033\\[([0-9;]*)m")

// ansiToSVG draws terminal output as an SVG image. It knows the codes
// writeDebug uses: reset, bold, dim and 256-color foregrounds.
func ansiToSVG(output string) string {
	lines := strings.Split(strings.Trim(output, "\n"), "\n")

	var body strings.Builder
	columns := 0
	for i, line := range lines {
		y := svgPadding + i*svgLineHeight + 15
		columns = max(columns, svgLine(&body, line, y))
	}

	// Two more columns on the right match the indent on the left
	width := 2*svgPadding + int(float64(columns+2)*svgCharWidth)
	height := 2*svgPadding + len(lines)*svgLineHeight
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<rect width="100%%" height="100%%" rx="8" fill="#1e1e2e"/>
<g font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, 'DejaVu Sans Mono', monospace" font-size="14" fill="#e4e4ef">
%s</g>
</svg>
`, width, height, width, height, body.String())
}

// svgLine writes one line of terminal output and returns its width in columns.
func svgLine(b *strings.Builder, line string, y int) int {
	column := 0
	attrs := ""
	write := func(text string) {
		trimmed := strings.TrimLeft(text, " ")
		start := column + len(text) - len(trimmed)
		column += utf8.RuneCountInString(text)

		trimmed = strings.TrimRight(trimmed, " ")
		if trimmed == "" {
			return
		}
		// Fonts differ in width, so textLength keeps the columns aligned
		fmt.Fprintf(b, `<text x="%.1f" y="%d" textLength="%.1f"%s>%s</text>`+"\n",
			svgPadding+float64(start)*svgCharWidth, y,
			float64(utf8.RuneCountInString(trimmed))*svgCharWidth, attrs, html.EscapeString(trimmed))
	}

	pos := 0
	for _, loc := range ansiCode.FindAllStringSubmatchIndex(line, -1) {
		write(line[pos:loc[0]])
		pos = loc[1]

		switch code := line[loc[2]:loc[3]]; code {
		case "0":
			attrs = ""
		case "1":
			attrs += ` font-weight="bold"`
		case "2":
			attrs += ` opacity="0.55"`
		default:
			n, err := strconv.Atoi(strings.TrimPrefix(code, "38;5;"))
			if err != nil {
				panic("unsupported ANSI code " + code)
			}
			attrs += fmt.Sprintf(` fill="%s"`, ansiHex(n))
		}
	}
	write(line[pos:])
	return column
}

// ansiHex returns the color of n in the 6x6x6 cube of the 256-color palette.
func ansiHex(n int) string {
	if n < 16 || n > 231 {
		panic(fmt.Sprintf("color %d is not in the color cube", n))
	}
	levels := [6]int{0, 95, 135, 175, 215, 255}
	n -= 16
	return fmt.Sprintf("#%02x%02x%02x", levels[n/36], levels[n/6%6], levels[n%6])
}

func TestAnsiToSVG(t *testing.T) {
	got := ansiToSVG("\n  " + ansiBold + "\033[38;5;39ma<b" + ansiReset + "  c\n")
	for _, want := range []string{
		`<text x="28.8" y="27" textLength="25.2" font-weight="bold" fill="#00afff">a&lt;b</text>`,
		`<text x="70.8" y="27" textLength="8.4">c</text>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ansiToSVG() = %s\nwant it to contain %s", got, want)
		}
	}
}
