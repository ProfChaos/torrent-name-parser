package torrentparser

import (
	"testing"
)

func TestParser_GetDate(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "Stephen.Colbert.2023.02.15.Jim.Gaffigan.1080p.WEB.H264-JEBAITED.mkv",
			want: "2023-02-15",
		},
		{
			name: "Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
			want: "2017-05-03",
		},
		{
			name: "the_daily_show_2024_03_14_720p_web_h264-edith",
			want: "2024-03-14",
		},
		{
			name: "The.Daily.Show.2024-03-14.720p.WEB.h264-EDITH",
			want: "2024-03-14",
		},
		{
			name: "Show.2024.13.45.720p.HDTV.x264-GRP",
			want: "",
		},
		{
			name: "Movie.2019.1080p.10.20.WEB.x264-GRP",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Date; got != tt.want {
				t.Errorf("Parser.GetDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParser_GetYear(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{
			name: "Dawn.of.the.Planet.of.the.Apes.2014.HDRip.XViD-EVO",
			want: 2014,
		}, {
			name: "Hercules (2014) 1080p BrRip H264 - YIFY",
			want: 2014,
		}, {
			name: "One Shot [2014] DVDRip XViD-ViCKY",
			want: 2014,
		}, {
			name: "2012 2009 1080p BluRay x264 REPACK-METiS",
			want: 2009,
		}, {
			name: "movie_2019_1080p_bluray_x264-grp",
			want: 2019,
		}, {
			name: "blade_runner_2049_2017_1080p_bluray_x264-grp",
			want: 2017,
		}, {
			name: "show_name_s01e01_720p_hdtv_x264-grp",
			want: 0,
		}, {
			name: "[BlurayDesuYo] Shingeki no Kyojin (Season 3) 38 (BD 1920x1080 10bit FLAC) [619BE7E0].mkv",
			want: 0,
		}, {
			name: "Movie.2019.5555.1080p",
			want: 2019,
		}, {
			name: "movie_2019_5555_1080p",
			want: 2019,
		}, {
			name: "1492.Conquest.of.Paradise.1992.1080p",
			want: 1992,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Year; got != tt.want {
				t.Errorf("Parser.GetYear() = %v, want %v", got, tt.want)
			}
		})
	}
}
