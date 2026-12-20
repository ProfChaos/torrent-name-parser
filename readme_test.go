package torrentparser

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite the generated parts of README.md and docs/cli.svg")

const readmeExample = "blade.runner.2049.2017.2160p.uhd.bluray.x265-terminal.mkv"

// TestReadme checks that the example output in README.md and the image of the
// debug output are what the parser returns today. Run go test -run TestReadme -update to regenerate it.
func TestReadme(t *testing.T) {
	b, err := json.Marshal(Parse(readmeExample))
	if err != nil {
		t.Fatal(err)
	}
	blocks := map[string]string{
		"cli": "```json\n" + string(b) + "\n```",
	}

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	got := string(readme)
	want := got
	for name, block := range blocks {
		rx := regexp.MustCompile(fmt.Sprintf(`(?s)<!-- begin:%s -->\n.*?<!-- end:%s -->`, name, name))
		if !rx.MatchString(want) {
			t.Fatalf("README.md has no <!-- begin:%s --> block", name)
		}
		want = rx.ReplaceAllLiteralString(want, "<!-- begin:"+name+" -->\n"+block+"\n<!-- end:"+name+" -->")
	}

	checkGenerated(t, "README.md", got, want)

	// The time is fixed because it's different on every run
	var debug strings.Builder
	torrent, matches := ParseDetailed(readmeExample)
	writeDebug(&debug, readmeExample, torrent, matches, 90*time.Microsecond)

	svg, err := os.ReadFile("docs/cli.svg")
	if err != nil && !(*update && os.IsNotExist(err)) {
		t.Fatal(err)
	}
	checkGenerated(t, "docs/cli.svg", string(svg), ansiToSVG(debug.String()))
}

// checkGenerated reports an error when got, the content of file, isn't want.
// With -update it writes want to file instead.
func checkGenerated(t *testing.T, file, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	if *update {
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Errorf("%s is out of date; run go test -run TestReadme -update", file)
}
