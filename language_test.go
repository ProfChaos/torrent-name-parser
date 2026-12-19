package torrentparser

import (
	"slices"
	"testing"
)

func TestParser_GetLanguages(t *testing.T) {
	tests := []struct {
		name      string
		want      []string
		wantTitle string
	}{
		{
			name:      "Maman, j'ai raté l'avion 1990 VFI 1080p BluRay DTS x265-HTG",
			want:      []string{"vfi"},
			wantTitle: "Maman, j'ai raté l'avion",
		},
		{
			name:      "Movie.2019.VF.1080p.WEB.x264-GRP",
			want:      []string{"vf"},
			wantTitle: "Movie",
		},
		{
			name:      "Movie.2019.SPANISH.1080p.WEB-DL.x264-GRP",
			want:      []string{"spanish"},
			wantTitle: "Movie",
		},
		{
			name:      "Movie.2019.1080p.WEB-DL.English.Japanese.x264-GRP",
			want:      []string{"english", "japanese"},
			wantTitle: "Movie",
		},
		{
			name:      "Show.S01E01.1080p.WEB.KOREAN.x264-GRP",
			want:      []string{"korean"},
			wantTitle: "Show",
		},
		{
			name:      "Movie.2019.ITA.ENG.1080p.BluRay.ITA.x264-GRP",
			want:      []string{"ita", "eng"},
			wantTitle: "Movie",
		},
		{
			name:      "The French Connection 1971 1080p BluRay x264-GRP",
			want:      nil,
			wantTitle: "The French Connection",
		},
		{
			name:      "The.Danish.Girl.2015.1080p.BluRay.x264-GRP",
			want:      nil,
			wantTitle: "The Danish Girl",
		},
		{
			name:      "The.Italian.Job.2003.ITALIAN.1080p.BluRay.x264-GRP",
			want:      []string{"italian"},
			wantTitle: "The Italian Job",
		},
		{
			name:      "show_name_s01e01_720p_web_eng_x264-grp",
			want:      []string{"eng"},
			wantTitle: "show name",
		},
		{
			name:      "Movie.2019.MULTi-VF2.PT-BR.1080p.WEB.x264-GRP",
			want:      []string{"multi-vf2", "pt-br"},
			wantTitle: "Movie",
		},
		{
			name:      "Movie.2019.ENG-VF2.FRENCH-BR.1080p.WEB.x264-GRP",
			want:      []string{"eng", "vf2", "french"},
			wantTitle: "Movie",
		},
		{
			name:      "Movie.FRENCH.1080p.WEB.x264-GRP",
			want:      []string{"french"},
			wantTitle: "Movie",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if !slices.Equal(p.Languages, tt.want) {
				t.Errorf("Parser.GetLanguages() = %v, want %v", p.Languages, tt.want)
			}
			if p.Title != tt.wantTitle {
				t.Errorf("Parser.GetTitles() = %v, want %v", p.Title, tt.wantTitle)
			}
		})
	}
}
