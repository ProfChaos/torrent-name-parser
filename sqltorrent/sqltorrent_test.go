package sqltorrent

import (
	"testing"

	torrentparser "github.com/ProfChaos/torrent-name-parser"
	"github.com/google/go-cmp/cmp"
)

func TestRoundTrip(t *testing.T) {
	want := Torrent(torrentparser.Parse("Friends.Complete.Series.S01-S10.720p.BluRay.2CH.x265.HEVC-PSA"))

	value, err := want.Value()
	if err != nil {
		t.Fatal(err)
	}

	var got Torrent
	if err := got.Scan(value); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("diff -want +got: %s", diff)
	}
}

func TestScanOldJSON(t *testing.T) {
	// Written by an older version: contentType as a number and a season field
	var got Torrent
	err := got.Scan([]byte(`{"title":"Rogue One A Star Wars Story","contentType":1,"year":2016,"season":-1,"source":"bluray"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := Torrent{Title: "Rogue One A Star Wars Story", ContentType: torrentparser.Movie, Year: 2016, Source: torrentparser.SourceBluRay}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("diff -want +got: %s", diff)
	}
}

func TestScanUnsupported(t *testing.T) {
	var got Torrent
	if err := got.Scan(1000); err == nil {
		t.Error("Scan(1000) = nil, want error")
	}
}
