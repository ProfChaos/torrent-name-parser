package torrentparser

import "testing"

func TestRemux(t *testing.T) {
	tests := []struct {
		name   string
		want   bool
		source Source
	}{
		{name: "Movie.2019.1080p.BluRay.REMUX.AVC-GRP", want: true, source: SourceBluRay},
		{name: "Movie.2019.2160p.Blu-ray.Remux.HEVC-GRP", want: true, source: SourceBluRay},
		{name: "Movie.2019.1080p.BDRemux.DTS.x264-GRP", want: true, source: SourceBluRay},
		{name: "Movie.2019.BD.Remux.1080p-GRP", want: true, source: SourceBluRay},
		{name: "movie_2019_1080p_bdremux_x264-grp", want: true, source: SourceBluRay},
		{name: "Movie.2019.DVD.REMUX-GRP", want: true, source: SourceDVD},
		{name: "Movie.2019.DVDRemux-GRP", want: true, source: SourceDVD},
		{name: "Movie.2019.1080p.REMUX.AVC-GRP", want: true, source: ""},
		{name: "Movie.2019.1080p.HEVC.REMUX", want: true, source: ""},
		{name: "Movie.2019.1080p.BluRay.x264-GRP", want: false, source: SourceBluRay},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if p.Remux != tt.want || p.Source != tt.source {
				t.Errorf("Remux, Source = %v, %q, want %v, %q", p.Remux, p.Source, tt.want, tt.source)
			}
		})
	}
}

func TestSource(t *testing.T) {
	tests := []struct {
		desc string
		name string
		want Source
	}{
		{
			desc: "Not tc from the word watchmen",
			name: "Watchmen.The.Ultimate.Cut.2009.1080p.BluRay.AC3.x264-CtrlHD.mkv",
			want: "bluray",
		},
		{
			desc: "Not tc from the word pitch",
			name: "Pitch.Perfect.2.2015.REPACK.1080p.BluRay.DTS.x264-VietHD.mkv",
			want: "bluray",
		},
		{
			desc: "BD without a suffix",
			name: "Nichijou (Coalgirls BD 1080p)",
			want: SourceBluRay,
		},
		{
			desc: "analog HDTV",
			name: "Gangs.Of.London.S01.1080p.AHDTV.DD2.0.x264-FaiLED",
			want: SourceHDTV,
		},
		{
			desc: "blu-ray extracted",
			name: "Pitch.Perfect.2.2015.REPACK.1080p.Blu-Ray.DTS.x264-VietHD.mkv",
			want: SourceBluRay,
		},
		{
			desc: "extract web",
			name: "Stephen.Colbert.2023.02.15.Jim.Gaffigan.1080p.WEB.H264-JEBAITED.mkv",
			want: "web",
		},
		{
			desc: "extract telesync",
			name: "Black.Adam.2022.1080p.TELESYNC.x264-iDiOTS.mkv",
			want: "telesync",
		},
		{
			desc: "underscores separate tags",
			name: "show_name_s01e01_720p_hdtv_x264-grp",
			want: "hdtv",
		},
		{
			desc: "underscores separate tags",
			name: "movie_2019_1080p_bluray_x264-grp",
			want: "bluray",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Parse(tt.name).Source; got != tt.want {
				t.Errorf("Source = %q, want %q", got, tt.want)
			}
		})
	}
}
