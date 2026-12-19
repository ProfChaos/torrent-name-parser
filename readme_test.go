package torrentparser

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the generated parts of README.md")

const readmeExample = "blade.runner.2049.2017.2160p.uhd.bluray.x265-terminal.mkv"

// TestReadme checks that the example output in README.md is what the parser
// returns today. Run go test -run TestReadme -update to regenerate it.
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

	if got == want {
		return
	}
	if *update {
		if err := os.WriteFile("README.md", []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Error("README.md is out of date; run go test -run TestReadme -update")
}
