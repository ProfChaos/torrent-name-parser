package torrentparser

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// corpusCase is one line of testdata/corpus.jsonl: the name plus the fields
// Parse should return for it. Fields left out are expected to be empty.
type corpusCase struct {
	Name string `json:"name"`
	Torrent
}

func readCorpus(t testing.TB) []corpusCase {
	t.Helper()
	f, err := os.Open("testdata/corpus.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var cases []corpusCase
	scanner := bufio.NewScanner(f)
	for line := 1; scanner.Scan(); line++ {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		var c corpusCase
		if err := json.Unmarshal(scanner.Bytes(), &c); err != nil {
			t.Fatalf("testdata/corpus.jsonl:%d: %v", line, err)
		}
		cases = append(cases, c)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return cases
}

func TestCorpus(t *testing.T) {
	for _, c := range readCorpus(t) {
		t.Run(c.Name, func(t *testing.T) {
			if diff := cmp.Diff(c.Torrent, Parse(c.Name)); diff != "" {
				t.Errorf("diff -want +got: %s", diff)
			}
		})
	}
}
