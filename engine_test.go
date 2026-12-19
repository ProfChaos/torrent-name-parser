package torrentparser

import (
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSpanOverlaps(t *testing.T) {
	tests := []struct {
		a, b span
		want bool
	}{
		{a: span{1, 6}, b: span{3, 10}, want: true},  // b starts inside a
		{a: span{3, 10}, b: span{0, 6}, want: true},  // b ends inside a
		{a: span{0, 14}, b: span{6, 10}, want: true}, // a contains b
		{a: span{4, 10}, b: span{0, 14}, want: true}, // b contains a
		{a: span{0, 3}, b: span{3, 6}, want: false},  // adjacent
		{a: span{0, 3}, b: span{5, 6}, want: false},
	}
	for _, tt := range tests {
		if got := tt.a.overlaps(tt.b); got != tt.want {
			t.Errorf("%v.overlaps(%v) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
		if got := tt.b.overlaps(tt.a); got != tt.want {
			t.Errorf("%v.overlaps(%v) = %v, want %v", tt.b, tt.a, got, tt.want)
		}
	}
}

func TestResolve(t *testing.T) {
	c := func(f FieldKind, priority int, start, end int) candidate {
		s := span{start, end}
		return candidate{field: f, priority: priority, value: "x", spans: []span{s}, match: s}
	}

	tests := []struct {
		name       string
		candidates []candidate
		want       []candidate
	}{
		{
			name:       "overlapping candidate with lower priority loses",
			candidates: []candidate{c(FieldCodec, 1, 2, 6), c(FieldSource, 0, 0, 4)},
			want:       []candidate{c(FieldSource, 0, 0, 4)},
		},
		{
			name:       "single valued field keeps the first candidate",
			candidates: []candidate{c(FieldCodec, 0, 0, 2), c(FieldCodec, 0, 5, 7)},
			want:       []candidate{c(FieldCodec, 0, 0, 2)},
		},
		{
			name:       "multi valued field keeps every candidate",
			candidates: []candidate{c(FieldHdr, 0, 0, 2), c(FieldHdr, 0, 5, 7)},
			want:       []candidate{c(FieldHdr, 0, 0, 2), c(FieldHdr, 0, 5, 7)},
		},
		{
			name:       "fallback is used when the first candidate is taken",
			candidates: []candidate{c(FieldSource, 0, 0, 4), c(FieldCodec, 1, 0, 2), c(FieldCodec, 2, 5, 7)},
			want:       []candidate{c(FieldSource, 0, 0, 4), c(FieldCodec, 2, 5, 7)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveOverlaps(tt.candidates)
			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(candidate{}, span{})); diff != "" {
				t.Errorf("resolve() diff -want +got: %s", diff)
			}
		})
	}
}

func TestRegexMatches(t *testing.T) {
	tests := []struct {
		name string
		rx   *regexp.Regexp
		want []candidate
	}{
		{
			name: "b",
			rx:   regexp.MustCompile(`(a)?(b)`),
			want: []candidate{{value: "b", spans: []span{{0, 1}}, match: span{0, 1}}},
		},
		{
			name: "ab",
			rx:   regexp.MustCompile(`(a)?(b)`),
			want: []candidate{{value: "b", spans: []span{{0, 1}, {1, 2}}, match: span{0, 2}}},
		},
		{
			name: "b",
			rx:   regexp.MustCompile(`(a)?`),
			want: []candidate{},
		},
		{
			name: "a.b",
			rx:   regexp.MustCompile(`[ab]`),
			want: []candidate{
				{value: "a", spans: []span{{0, 1}}, match: span{0, 1}},
				{value: "b", spans: []span{{2, 3}}, match: span{2, 3}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.rx.String()+" "+tt.name, func(t *testing.T) {
			got := regexMatches(tt.name, tt.rx)
			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(candidate{}, span{})); diff != "" {
				t.Errorf("regexMatches() diff -want +got: %s", diff)
			}
		})
	}
}
