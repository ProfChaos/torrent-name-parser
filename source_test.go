package torrentparser

import "testing"

func TestParser_GetSource(t *testing.T) {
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
			desc: "bdremux extracted",
			name: "Pitch.Perfect.2.2015.REPACK.1080p.BDRemux.DTS.x264-VietHD.mkv",
			want: "bdremux",
		},
		{
			desc: "remux extracted",
			name: "Pitch.Perfect.2.2015.REPACK.1080p.REMUX.DTS.x264-VietHD.mkv",
			want: "remux",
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
			p, _ := ParseName(tt.name)
			if got := p.Source; got != tt.want {
				t.Errorf("Parser.GetSource() = %v, want %v", got, tt.want)
			}
		})
	}
}
