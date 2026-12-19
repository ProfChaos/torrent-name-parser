package torrentparser

import (
	"slices"
	"testing"
)

func TestParser_GetUnrated(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{
			name: "Identity.Thief.2013.Vostfr.UNRATED.BluRay.720p.DTS.x264-Nenuko",
			want: true,
		},
		{
			name: "Charlie.les.filles.lui.disent.merci.2007.UNCENSORED.TRUEFRENCH.DVDRiP.AC3.Libe",
			want: true,
		},
		{
			name: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Unrated; got != tt.want {
				t.Errorf("Parser.GetUnrated() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParser_Repack(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{
			name: "Ascension.2021.REPACK.1080p.AMZN.WEB-DL.DDP5.1.H.264-WELP.mkv",
			want: true,
		},
		{
			name: "Asterix.Le.Secret.de.la.Potion.Magique.2018.FRENCH.1080p.BluRay.DTS.x264-Ulysse.mp4",
			want: false,
		},
		{
			name: "The.Tomorrow.War.2021.repack.HDR.2160p.WEB.H265-NAISU.mp4",
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Repack; got != tt.want {
				t.Errorf("Parser.Repack() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParser_Extended(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{
			name: "Night School 2018 Extended 1080p BluRay DD+7.1 x264-DON.mkv",
			want: true,
		},
		{
			name: "Asterix.Le.Secret.de.la.Potion.Magique.2018.FRENCH.1080p.BluRay.DTS.x264-Ulysse.mp4",
			want: false,
		},
		{
			name: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Extended; got != tt.want {
				t.Errorf("Parser.Extended() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParser_Hdr(t *testing.T) {
	tests := []struct {
		name      string
		wantHdr   bool
		wantTypes []string
	}{
		{
			name:    "The.Tomorrow.War.2021.repack.HDR.2160p.WEB.H265-NAISU.mp4",
			wantHdr: true,
		},
		{
			name:    "Movie.2019.2160p.WEB-DL.hdr.x265-GRP",
			wantHdr: true,
		},
		{
			name:      "Movie.2019.1080p.WEB-DL.hdr.DV.x265-GRP",
			wantHdr:   true,
			wantTypes: []string{"DV"},
		},
		{
			name:      "Ant-Man.and.the.Wasp.Quantumania.2023.2160p.MA.WEB-DL.DDP5.1.Atmos.DV.HDR10.H.265-CMRG.mkv",
			wantHdr:   true,
			wantTypes: []string{"DV", "HDR10"},
		},
		{
			name:      "Movie.2019.2160p.WEB-DL.HDR10+.x265-GRP",
			wantHdr:   true,
			wantTypes: []string{"HDR10+"},
		},
		{
			name:      "Movie.2019.2160p.WEB-DL.HDR10Plus.x265-GRP",
			wantHdr:   true,
			wantTypes: []string{"HDR10+"},
		},
		{
			name:      "Movie.2019.2160p.BluRay.DoVi.HDR10.x265-GRP",
			wantHdr:   true,
			wantTypes: []string{"DV", "HDR10"},
		},
		{
			name:      "Movie 2019 2160p BluRay Dolby Vision HEVC-GRP",
			wantHdr:   true,
			wantTypes: []string{"DV"},
		},
		{
			name:      "Planet.Earth.III.S01E01.2160p.iP.WEB-DL.HLG.H.265-GRP",
			wantHdr:   true,
			wantTypes: []string{"HLG"},
		},
		{
			name:    "Ghost In The Shell 2017 720p HC HDRip X264 AC3-EVO",
			wantHdr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if p.Hdr != tt.wantHdr {
				t.Errorf("Parser.Hdr() hdr = %v, want %v", p.Hdr, tt.wantHdr)
			}
			if !slices.Equal(p.HdrTypes, tt.wantTypes) {
				t.Errorf("Parser.Hdr() types = %v, want %v", p.HdrTypes, tt.wantTypes)
			}
		})
	}
}

func TestParser_GetContainer(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "Movie.2019.1080p.BluRay.x264-GRP.mkv",
			want: "mkv",
		},
		{
			name: "Movie.2019.1080p.BluRay.x264-GRP.MKV",
			want: "mkv",
		},
		{
			name: "Movie.2019.1080p.WEB-DL.x264-GRP.m4v",
			want: "m4v",
		},
		{
			name: "Movie.2019.1080p.BluRay.AVC-GRP.m2ts",
			want: "m2ts",
		},
		{
			name: "Movie.2019.1080p.WEB-DL.VP9-GRP.webm",
			want: "webm",
		},
		{
			name: "Movie.2023.1080p.HD.TS",
			want: "",
		},
		{
			name: "Movie.2019.1080p.BluRay.x264-GRP",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Container; got != tt.want {
				t.Errorf("Parser.GetContainer() = %v, want %v", got, tt.want)
			}
		})
	}
}
