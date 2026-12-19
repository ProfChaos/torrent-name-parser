package torrentparser

import "testing"

func TestParser_GetColorDepth(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "[BlurayDesuYo] Shingeki no Kyojin (Season 3) 38 (BD 1920x1080 10bit FLAC) [619BE7E0].mkv",
			want: "10-bit",
		},
		{
			name: "Movie.2020.2160p.UHD.BluRay.x265.10-bit.HDR.DTS-HD.MA.5.1-GRP",
			want: "10-bit",
		},
		{
			name: "Movie 2020 1080p BluRay x265 10 bit AAC-GRP",
			want: "10-bit",
		},
		{
			name: "Movie.2020.1080p.BluRay.10bits.x265-GRP",
			want: "10-bit",
		},
		{
			name: "Movie_2020_1080p_BluRay_x265_10bit-GRP",
			want: "10-bit",
		},
		{
			name: "[Group] Anime Title - 01 [BD 1080p Hi10P FLAC].mkv",
			want: "10-bit",
		},
		{
			name: "Movie.2020.1080p.WEB-DL.x264.8bit-GRP",
			want: "8-bit",
		},
		{
			name: "Movie.2020.2160p.UHD.BluRay.DV.12bit.HEVC-GRP",
			want: "12-bit",
		},
		{
			name: "Movie.2020.2160p.WEB-DL.HDR10.x265-GRP",
			want: "",
		},
		{
			name: "Movie.2020.1080p.WEB-DL.18bit.x264-GRP",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.ColorDepth; got != tt.want {
				t.Errorf("Parser.GetColorDepth() = %v, want %v", got, tt.want)
			}
		})
	}
}
