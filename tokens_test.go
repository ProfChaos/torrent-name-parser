package torrentparser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		want []token
	}{
		{name: "", want: []token{}},
		{name: "...", want: []token{}},
		{
			name: "Show_Name.S01E01-GRP",
			want: []token{{"show", 0, 4}, {"name", 5, 9}, {"s01e01", 10, 16}, {"grp", 17, 20}},
		},
		{
			name: "HDR10+ DD+",
			want: []token{{"hdr10+", 0, 6}, {"dd+", 7, 10}},
		},
		{
			name: "Utøya 22",
			want: []token{{"utøya", 0, 6}, {"22", 7, 9}},
		},
		{
			// The Kelvin sign is three bytes, but k in lower case is one
			name: "\u212A.WEB",
			want: []token{{"k", 0, 3}, {"web", 4, 7}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newInput(tt.name).tokens
			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(token{})); diff != "" {
				t.Errorf("tokenize() diff -want +got: %s", diff)
			}
		})
	}
}

func TestLookup(t *testing.T) {
	l := newLookup(map[string]any{"web": nil, "web dl": nil, "h 264": "h264", "dolby vision": "DV"})

	tests := []struct {
		name string
		want []any
	}{
		{name: "Show.WEB-DL.H.264", want: []any{"web-dl", "h264"}},
		{name: "Show.WEB.x264", want: []any{"web"}},
		{name: "Dolby.Vision", want: []any{"DV"}},
		{name: "Dolby - Vision", want: nil}, // too far apart to be one tag
		{name: "Webcam", want: nil},         // only whole tokens match
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []any
			for _, c := range l.find(newInput(tt.name)) {
				got = append(got, c.value)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("lookup.find() diff -want +got: %s", diff)
			}
		})
	}
}
