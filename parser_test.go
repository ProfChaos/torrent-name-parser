package torrentparser

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Checked here so that the package itself doesn't import database/sql.
var (
	_ sql.Scanner   = (*Torrent)(nil)
	_ driver.Valuer = Torrent{}
)

func TestContentType(t *testing.T) {
	tests := []struct {
		is     ContentType
		string string
		json   string
	}{
		{is: Movie, string: "Movie", json: `"movie"`},
		{is: TV, string: "TV", json: `"tv"`},
		{is: Unknown, string: "Unknown", json: `"unknown"`},
	}
	for _, tt := range tests {
		t.Run(tt.string, func(t *testing.T) {
			if got := tt.is.String(); got != tt.string {
				t.Errorf("String() = %q, want %q", got, tt.string)
			}

			b, err := json.Marshal(tt.is)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tt.json {
				t.Errorf("json.Marshal() = %s, want %s", b, tt.json)
			}

			var got ContentType
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if got != tt.is {
				t.Errorf("json.Unmarshal(%s) = %v, want %v", b, got, tt.is)
			}
		})
	}
}

func TestContentTypeRejectsUnknownValues(t *testing.T) {
	for _, bad := range []string{`"series"`, `1`} {
		var got ContentType
		if err := json.Unmarshal([]byte(bad), &got); err == nil {
			t.Errorf("json.Unmarshal(%s) = nil, want error", bad)
		}
	}
}

func TestTorrentScanAndValue(t *testing.T) {
	var torrent Torrent

	jsonStr := `{"title":"Pirates of the Caribbean Dead Mans Chest","alternativeTitle":"","contentType":"tv","year":0,"resolution":"4k","extended":false,"unrated":false,"proper":false,"repack":false,"convert":false,"hardcoded":false,"retail":false,"remastered":false,"remux":false,"region":"","container":"mkv","source":"web-dl","codec":"hevc","audio":"dts-hd","channels":"","atmos":false,"group":"WATCHER","seasons":null,"episodes":null,"languages":null,"hdr":true,"hdrTypes":null,"colorDepth":"","date":""}`

	err := torrent.Scan(jsonStr)
	if err != nil {
		t.Error(err)
	}
	if torrent.Title != "Pirates of the Caribbean Dead Mans Chest" {
		t.Error("Title not parsed")
	}

	str, err := torrent.Value()
	if err != nil {
		t.Error(err)
	}
	if !cmp.Equal(jsonStr, str) {
		t.Errorf("diff -want +got: %s", cmp.Diff(jsonStr, str))
	}

	err = torrent.Scan([]byte(`{"title":"Rogue One A Star Wars Story","contentType":"movie","year":2016,"resolution":"1080p","container":"mkv","source":"bluray","codec":"x264","audio":"dts","group":"D-Z0N3"}`))
	if err != nil {
		t.Error(err)
	}
	if torrent.Title != "Rogue One A Star Wars Story" || torrent.ContentType != Movie {
		t.Errorf("Scan of bytes = %+v", torrent)
	}

	err = torrent.Scan(1000)
	if err == nil {
		t.Error("Expected error")
	}
}

func TestParseNameIsParse(t *testing.T) {
	name := "The.Bear.S03E01.1080p.WEB.H264-SuccessfulCrab"
	got, err := ParseName(name)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(Parse(name), got); diff != "" {
		t.Errorf("diff -Parse +ParseName: %s", diff)
	}
}

func TestScanReplaces(t *testing.T) {
	torrent := Parse("Show.S01E01.1080p.WEB.H264-GRP")
	if err := torrent.Scan(`{"title":"Other"}`); err != nil {
		t.Fatal(err)
	}
	want := Torrent{Title: "Other"}
	if diff := cmp.Diff(want, torrent); diff != "" {
		t.Errorf("diff -want +got: %s", diff)
	}

	for _, bad := range []any{nil, 1000, `{"title":"Half","year":"x"}`} {
		if err := torrent.Scan(bad); err == nil {
			t.Errorf("Scan(%v) = nil, want error", bad)
		}
		if diff := cmp.Diff(want, torrent); diff != "" {
			t.Errorf("Scan(%v) changed the torrent, diff -want +got: %s", bad, diff)
		}
	}
}

func TestScanNullable(t *testing.T) {
	var torrent sql.Null[Torrent]
	if err := torrent.Scan(nil); err != nil || torrent.Valid {
		t.Errorf("Scan(nil) = %v, Valid = %v, want no error and false", err, torrent.Valid)
	}
	if err := torrent.Scan(`{"title":"Other"}`); err != nil {
		t.Fatal(err)
	}
	if !torrent.Valid || torrent.V.Title != "Other" {
		t.Errorf("Scan = %+v, want a valid torrent", torrent)
	}
}

func TestNothingFoundIsUnknown(t *testing.T) {
	for _, name := range []string{"", "..."} {
		if diff := cmp.Diff(Torrent{ContentType: Unknown}, Parse(name)); diff != "" {
			t.Errorf("Parse(%q) diff -want +got: %s", name, diff)
		}
	}
}

func TestFieldKindString(t *testing.T) {
	for f := range FieldKind(len(fieldNames)) {
		if f.String() == "" {
			t.Errorf("FieldKind %d has no name", int(f))
		}
	}
	for f, want := range map[FieldKind]string{
		FieldTitle:                 "title",
		-1:                         "FieldKind(-1)",
		FieldKind(len(fieldNames)): fmt.Sprintf("FieldKind(%d)", len(fieldNames)),
	} {
		if got := f.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}

func TestDebugParser(t *testing.T) {
	var b strings.Builder
	if err := DebugParser(&b, "Show.Name.S01E02.1080p.WEB.H264-GRP"); err != nil {
		t.Fatal(err)
	}
	got := ansiCode.ReplaceAllString(b.String(), "")
	for _, want := range []string{"Show.Name.S01E02.1080p.WEB.H264-GRP", "MATCHES", "RESULT", "Show Name", "1080p"} {
		if !strings.Contains(got, want) {
			t.Errorf("DebugParser() = %s\nwant it to contain %q", got, want)
		}
	}

	if err := DebugParser(failingWriter{}, "Show"); !errors.Is(err, errWrite) {
		t.Errorf("DebugParser() = %v, want %v", err, errWrite)
	}
}

var errWrite = errors.New("write failed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

var benchCorpus = []string{
	"The Simpsons S28E21 720p HDTV x264-AVS",
	"breaking.bad.s01e01.720p.bluray.x264-reward",
	"Star.Wars.Episode.IX.The.Rise.of.Skywalker.2019.2160p.WEB-DL.DDP5.1.Atmos.HEVC-BLUTONiUM.mkv",
	"Friends.Complete.Series.S01-S10.720p.BluRay.2CH.x265.HEVC-PSA",
	"Gold 2016 1080p BluRay DTS-HD MA 5 1 x264-HDH",
	"Rain Man 1988 REMASTERED 1080p BRRip x264 AAC-m2g",
	"Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
	"Detroit.2017.BDRip.MD.GERMAN.x264-SPECTRE",
	"Black Lagoon (Seasons 1-2 + OVAs) (BD 1080p)(HEVC x265 10bit)(Dual-Audio)(Eng-Subs)-Judas[TGx]",
	"The Simpsons - Complete Seasons S01 to S28 (1080p, 720p, DVDRip)",
	"doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
	"Annabelle.2014.1080p.PROPER.HC.WEBRip.x264.AAC.2.0-RARBG",
	"UFC 187 PPV 720P HDTV X264-KYR",
	"[BlurayDesuYo] Shingeki no Kyojin (Season 3) 38 (BD 1920x1080 10bit FLAC) [619BE7E0].mkv",
	"Dune.Part.Two.2024.2160p.WEB-DL.DDP5.1.Atmos.DV.HDR10.H.265-FLUX",
	"Oppenheimer.2023.2160p.UHD.BluRay.REMUX.HDR10.HEVC.TrueHD.7.1.Atmos-FGT",
	"The.Bear.S03E01.1080p.WEB.H264-SuccessfulCrab",
	"Shogun.2024.S01E05.2160p.DSNP.WEB-DL.DDP5.1.AV1-GRP",
	"The.Dark.Knight.2008.1080p.BluRay.REMUX.VC-1.DTS-HD.MA.5.1-GRP",
	"Pulp Fiction 1994 DVDRip XviD AC3-GRP",
	"The.Daily.Show.2024.03.14.720p.WEB.h264-EDITH",
	"Blade.Runner.2049.2017.EXTENDED.UNRATED.1080p.BluRay.x264-TERMINAL",
}

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_ = Parse(benchCorpus[i%len(benchCorpus)])
	}
}

// FuzzParse checks that parsing never panics, that the matches are ordered,
// within the name and don't overlap, and that a title match covers exactly
// the title.
func FuzzParse(f *testing.F) {
	for _, c := range readCorpus(f) {
		f.Add(c.Name)
	}
	for _, name := range benchCorpus {
		f.Add(name)
	}

	f.Fuzz(func(t *testing.T, name string) {
		_, matches := ParseDetailed(name)
		end := 0
		for _, m := range matches {
			if m.Start < end || m.End < m.Start || m.End > len(name) {
				t.Fatalf("match %v %d-%d is out of order or bounds after %d in %q (len %d)", m.Field, m.Start, m.End, end, name, len(name))
			}
			end = m.End

			if m.Field == FieldTitle || m.Field == FieldAlternativeTitle {
				text := name[m.Start:m.End]
				if strings.TrimLeft(text, titleTrimLeft) != text || strings.TrimRight(text, titleTrimRight) != text {
					t.Fatalf("%v match %q in %q includes separators around the title", m.Field, text, name)
				}
				if cleanTitle(text) != m.Value {
					t.Fatalf("%v match %q in %q cleans to %q, but the value is %q", m.Field, text, name, cleanTitle(text), m.Value)
				}
			}
		}
	})
}
