package torrentparser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParser_GetTitle(t *testing.T) {

	tests := []struct {
		name             string
		title            string
		alternativeTitle string
	}{
		{
			name:  "[HorribleSubs] Boruto - Naruto Next Generations - 85 [720p].mkv",
			title: "Boruto - Naruto Next Generations",
		},
		{
			name:  "doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
			title: "doctor who 2005",
		},
		{
			name:  "show_name_s01e01_720p_hdtv_x264-grp",
			title: "show name",
		},
		{
			name:  "S01E05.720p.HDTV.x264-GRP",
			title: "",
		},
		{
			name:  "Black Lagoon (Seasons 1-2 + OVAs) (BD 1080p)(HEVC x265 10bit)(Dual-Audio)(Eng-Subs)-Judas[TGx]",
			title: "Black Lagoon",
		},
		{
			name:  "movie_2019_1080p_bluray_x264-grp",
			title: "movie",
		},
		{
			name:  "blade_runner_2049_2017_1080p_bluray_x264-grp",
			title: "blade runner 2049",
		},
		{
			name:  "American.Dad.S17E17.720p.WEBRip.x264-BAE.mkv",
			title: "American Dad",
		},
		{
			name:             "En.Affare.AKA.An.Affair.2018.1080p.BluRay.x264-HANDJOB.mkv",
			title:            "En Affare",
			alternativeTitle: "An Affair",
		},
		{
			name:             "Utøya 22. juli AKA U - 22 july [2018].mp4",
			title:            "Utøya 22 juli",
			alternativeTitle: "U - 22 july",
		},
		{
			name:  "The Wizard of Oz (1939) (2160p BluRay AI x265 HEVC 10bit DDP 5.1 Joy) [UTR]",
			title: "The Wizard of Oz",
		},
		{
			name:  "Black.Panther.Wakanda.Forever.2022.2160p.UHD.BluRay.x265-SURCODE.mkv",
			title: "Black Panther Wakanda Forever",
		},
		{
			// A year right after the group starts the title
			name:  "[Grp] 2001.A.Space.Odyssey.mkv",
			title: "2001 A Space Odyssey",
		},
		{
			name:  "Grp-2012.720p.mkv",
			title: "2012",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if !cmp.Equal(tt.title, p.Title) {
				t.Errorf("diff -want +got: %s", cmp.Diff(tt.title, p.Title))
			}
			if !cmp.Equal(tt.alternativeTitle, p.AlternativeTitle) {
				t.Errorf("diff -want +got: %s", cmp.Diff(tt.alternativeTitle, p.AlternativeTitle))
			}
		})
	}
}
