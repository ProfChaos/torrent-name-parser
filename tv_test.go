package torrentparser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSingleSeason(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{
			name: "The Simpsons S28E21 720p HDTV x264-AVS",
			want: 28,
		},
		{
			name: "breaking.bad.s01e01.720p.bluray.x264-reward",
			want: 1,
		},
		{
			name: "Dragon Ball Super S01 E23 French 1080p HDTV H264-Kesni",
			want: 1,
		},
		{
			name: "Doctor.Who.2005.8x11.Dark.Water.720p.HDTV.x264-FoV",
			want: 8,
		},
		{
			name: " Orange Is The New Black Season 5 Episodes 1-10 INCOMPLETE (LEAKED)",
			want: 5,
		},
		{
			name: "[BlurayDesuYo] Shingeki no Kyojin (Season 3) 38 (BD 1920x1080 10bit FLAC) [619BE7E0].mkv",
			want: 3,
		},
		{
			name: "S01E05.720p.HDTV.x264-GRP",
			want: 1,
		},
		{
			name: "show_name_s02e01_720p_hdtv_x264-grp",
			want: 2,
		},
		{
			name: "FakeShow.S01.1080p.BluRay.REMUX.AVC.DTS-HD.MA.5.1-NOGRP",
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if len(p.Seasons) != 1 || p.Seasons[0] != tt.want {
				t.Errorf("Seasons = %v, want [%v]", p.Seasons, tt.want)
			}
		})
	}
}

func TestSeasonsWithoutEpisodes(t *testing.T) {
	tests := []struct {
		name string
		want []int
	}{
		{
			name: "Hero Mask S1 + S2 + Extras [npz][US BD REMUX, 1080p]",
			want: []int{1, 2},
		},
		{
			name: "Attack.on.Titan.S01.S02.S03.1080p.Blu-Ray.Remux.Dual-Audio.TrueHD",
			want: []int{1, 2, 3},
		},
		{
			name: "New.Game.S02.CR.WEB-DL.AAC2.0.x264-HorribleSubs",
			want: []int{2},
		},
		{
			name: "Black Hollywood: 'They've Gotta Have Us' S01 complete (BBC, 2018) (1280x720p HD, 50fps, soft Eng subs)",
			want: []int{1},
		},
		{
			name: "New.Girl.S07.Season.7.Complete.1080p.NF.WEB.x264-maximersk [mrsktv]",
			want: []int{7},
		},
		{
			name: "Justified - Season 1 to 6 - Mp4 x264 AC3 1080p",
			want: []int{1, 2, 3, 4, 5, 6},
		},
		{
			name: "The Simpsons - Complete Seasons S01 to S28 (1080p, 720p, DVDRip)",
			want: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28},
		},
		{
			name: "Friends.Complete.Series.S01-S10.720p.BluRay.2CH.x265.HEVC-PSA",
			want: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			name: "Homeland.Season.1-4.Complete.720p.HDTV.X264-MRSK",
			want: []int{1, 2, 3, 4},
		},
		{
			name: "Black Lagoon (Seasons 1-2 + OVAs) (BD 1080p)(HEVC x265 10bit)(Dual-Audio)(Eng-Subs)-Judas[TGx]",
			want: []int{1, 2},
		},
		{
			name: "Game Of Thrones Complete Season 1,2,3,4,5,6,7 406p mkv + Subs",
			want: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			name: "Futurama Season 1 2 3 4 5 6 7 + 4 Movies - threesixtyp",
			want: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			name: "Breaking Bad Complete Season 1 , 2 , 3, 4 ,5 ,1080p HEVC",
			want: []int{1, 2, 3, 4, 5},
		},
		{
			name: "True Blood Season 1, 2, 3, 4, 5 & 6 + Extras BDRip TSV",
			want: []int{1, 2, 3, 4, 5, 6},
		},
		{
			name: "The Simpsons Season 20 21 22 23 24 25 26 27 - threesixtyp",
			want: []int{20, 21, 22, 23, 24, 25, 26, 27},
		},
		{
			name: "Perdidos: Lost: Castellano: Temporadas 1 2 3 4 5 6 (Serie Com",
			want: []int{1, 2, 3, 4, 5, 6},
		},
		{
			name: "The Boondocks Season 1, 2 & 3",
			want: []int{1, 2, 3},
		},
		{name: "Show S01-S02-S03 1080p", want: []int{1, 2, 3}},
		{name: "Show S01, S02, S03 1080p", want: []int{1, 2, 3}},
		{name: "Show S01, S03 1080p", want: []int{1, 3}},
		{name: "Show S01 & S03 1080p", want: []int{1, 3}},
		{name: "Show S01, S03-S05 1080p", want: []int{1, 3, 4, 5}},
		{name: "Show Season 1-2-3 1080p", want: []int{1, 2, 3}},
		{name: "Show Seasons 1, 3-5 1080p", want: []int{1, 3, 4, 5}},
		{name: "Show Season 1 and 3 1080p", want: []int{1, 3}},
		{name: "Show Season 1 + 2 + 3 1080p", want: []int{1, 2, 3}},
		{name: "Show Season 1, 2 - 1 1080p", want: []int{1, 2}},
		{name: "Show S03-S01 1080p", want: []int{3, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if !cmp.Equal(tt.want, p.Seasons) {
				t.Errorf("diff -want +got: %s", cmp.Diff(tt.want, p.Seasons))
			}
			if len(p.Episodes) != 0 {
				t.Errorf("Episodes = %v, want none", p.Episodes)
			}
		})
	}
}

// The end of a season range at the end of the name isn't the group.
func TestSeasonRangeOrGroup(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  []int
		group string
	}{
		{name: "Quillhaven.S01-S03", title: "Quillhaven", want: []int{1, 2, 3}},
		{name: "Quillhaven.S01-S03.mkv", title: "Quillhaven", want: []int{1, 2, 3}},
		{name: "Quillhaven.S01-S03.1080p.mkv", title: "Quillhaven", want: []int{1, 2, 3}},
		{name: "Quillhaven (S01-S03)", title: "Quillhaven", want: []int{1, 2, 3}},
		{name: "Quillhaven.Season.1-3.mkv", title: "Quillhaven", want: []int{1, 2, 3}},
		{name: "Quillhaven.S01-S03-QH7.mkv", title: "Quillhaven", want: []int{1, 2, 3}, group: "QH7"},
		{name: "Quillhaven.S01-QH7.mkv", title: "Quillhaven", want: []int{1}, group: "QH7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if p.Title != tt.title {
				t.Errorf("Title = %q, want %q", p.Title, tt.title)
			}
			if p.ContentType != TV {
				t.Errorf("ContentType = %v, want %v", p.ContentType, TV)
			}
			if diff := cmp.Diff(tt.want, p.Seasons); diff != "" {
				t.Errorf("Seasons diff -want +got: %s", diff)
			}
			if p.Group != tt.group {
				t.Errorf("Group = %q, want %q", p.Group, tt.group)
			}
		})
	}
}

func TestSingleEpisode(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{
			name: "The Simpsons S28E21 720p HDTV x264-AVS",
			want: 21,
		},
		{
			name: "One.Piece.S01E100.1080p.WEB.x264-GRP",
			want: 100,
		},
		{
			name: "Show.S01E05.720p.HDTV.x264-GRP",
			want: 5,
		},

		{
			name: "breaking.bad.s01e01.720p.bluray.x264-reward",
			want: 1,
		},

		{
			name: "Dragon Ball Super S01 E23 French 1080p HDTV H264-Kesni",
			want: 23,
		},

		{
			name: "Doctor.Who.2005.8x11.Dark.Water.720p.HDTV.x264-FoV",
			want: 11,
		},

		{
			name: " Anubis saison 01 episode 38 tvrip FR",
			want: 38,
		},

		{
			name: " Le Monde Incroyable de Gumball - Saison 5 Ep 14 - L'extérieur",
			want: 14,
		},
		{
			name: "[BlurayDesuYo] Shingeki no Kyojin (Season 3) 38 (BD 1920x1080 10bit FLAC) [619BE7E0].mkv",
			want: 38,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if len(p.Episodes) != 1 || p.Episodes[0] != tt.want {
				t.Errorf("Episodes = %v, want [%v]", p.Episodes, tt.want)
			}
		})
	}
}

func TestMultipleEpisodes(t *testing.T) {
	tests := []struct {
		name  string
		want  []int
		group string
	}{
		{name: "Show.S01E01E02.720p.HDTV.x264-GRP", want: []int{1, 2}, group: "GRP"},
		{name: "Show.S01E01E02E03.720p.HDTV.x264-GRP", want: []int{1, 2, 3}, group: "GRP"},
		{name: "Show.S01E01E03.720p.HDTV.x264-GRP", want: []int{1, 3}, group: "GRP"},
		{name: "Show.S01E01-E03.720p.HDTV.x264-GRP", want: []int{1, 2, 3}, group: "GRP"},
		{name: "Show.S01E01-E02-E03.720p.HDTV.x264-GRP", want: []int{1, 2, 3}, group: "GRP"},
		{name: "Show.S01E01-03.720p.HDTV.x264-GRP", want: []int{1, 2, 3}, group: "GRP"},
		{name: "show_s01e01-03_720p_hdtv_x264-grp", want: []int{1, 2, 3}, group: "grp"},
		{name: "Show.S01E01.E02.720p.HDTV.x264-GRP", want: []int{1, 2}, group: "GRP"},
		{name: "Show S01E01 & E02 720p", want: []int{1, 2}},
		{name: "Show S01E01 - E03 720p", want: []int{1, 2, 3}},
		{name: "Show.S01E01-S01E03.720p.HDTV.x264-GRP", want: []int{1, 2, 3}, group: "GRP"},
		{name: "Show.S01E09E10.720p", want: []int{9, 10}},
		{name: "Show.S01E99-E101.720p", want: []int{99, 100, 101}},
		{name: "Show.1x01-02.HDTV.x264-GRP", want: []int{1, 2}, group: "GRP"},
		{name: "Show.1x01-1x03.HDTV.x264-GRP", want: []int{1, 2, 3}, group: "GRP"},
		{name: "Show.1x01x02.HDTV.x264-GRP", want: []int{1, 2}, group: "GRP"},
		{name: "Show.Ep01-Ep03.720p", want: []int{1, 2, 3}},
		{name: " Orange Is The New Black Season 5 Episodes 1-10 INCOMPLETE (LEAKED)", want: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		{name: "Show Season 2 Episodes 1 to 3 720p", want: []int{1, 2, 3}},
		{name: "Show Season 2 Episodes 4, 5 & 7 720p", want: []int{4, 5, 7}},
		{name: "[Group] Show - 01-03 [720p].mkv", want: []int{1, 2, 3}, group: "Group"},
		{name: "[Group] Show - 01 ~ 03 (720p).mkv", want: []int{1, 2, 3}, group: "Group"},
		{name: "[Group] Show (Season 3) 01-03 (720p).mkv", want: []int{1, 2, 3}, group: "Group"},

		// The end of a range isn't a group
		{name: "Show.S01E01-E02.mkv", want: []int{1, 2}},
		{name: "Show.S01E01-02", want: []int{1, 2}},
		{name: "show.1x01-1x02.mkv", want: []int{1, 2}},
		{name: "s01e01-e02.720p.web.mkv", want: []int{1, 2}},

		// Numbers that aren't episodes
		{name: "Show.S01E05-720p.HDTV.x264-GRP", want: []int{5}, group: "GRP"},
		{name: "Show.S01E05-1080p.x264-GRP", want: []int{5}, group: "GRP"},
		{name: "Show.S01E05-10bit.x264-GRP", want: []int{5}, group: "GRP"},
		{name: "Show.S01E05.10.Things.720p", want: []int{5}},
		{name: "Show S01E05 - 10 Things 720p", want: []int{5}},
		{name: "Show.1x05.x264-GRP", want: []int{5}, group: "GRP"},
		{name: "Show.S01E05-E03.720p.x264-GRP", want: []int{5}, group: "GRP"},
		{name: "Show.S01E05-S02E10.720p.x264-GRP", want: []int{5}, group: "GRP"},
		{name: "Show.S01E05-GRP2", want: []int{5}, group: "GRP2"},
		{name: "Show.S01E05-2019.720p", want: []int{5}},
		{name: "Keep.12.Going.1080p.mkv", want: nil},
		{name: "Step.2.Something.1080p.mkv", want: nil},
		{name: "Blade Runner - 2049 (1080p)", want: nil},

		// The word episode after a season, an underscore or in French
		{name: "Show.S01Ep05.720p", want: []int{5}},
		{name: "Show.S01Ep05-S01Ep07.720p", want: []int{5, 6, 7}},
		{name: "show_ep05_720p", want: []int{5}},
		{name: "Show épisode 5 720p", want: []int{5}},

		// Four digits
		{name: "Show.S01E1015.1080p.mkv", want: []int{1015}},
		{name: "Show.S01E1015-E1017.1080p.mkv", want: []int{1015, 1016, 1017}},
		{name: "Show.S01E1015-1016.1080p.mkv", want: []int{1015, 1016}},
		{name: "Show.S01E999-E1001.1080p.mkv", want: []int{999, 1000, 1001}},
		{name: "Show.Episode.1015.1080p.mkv", want: []int{1015}},
		{name: "[Group] One Piece - 1015 (1080p) [ABCD].mkv", want: []int{1015}, group: "Group"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if diff := cmp.Diff(tt.want, p.Episodes); diff != "" {
				t.Errorf("Episodes diff -want +got: %s", diff)
			}
			if p.Group != tt.group {
				t.Errorf("Group = %q, want %q", p.Group, tt.group)
			}
		})
	}
}
