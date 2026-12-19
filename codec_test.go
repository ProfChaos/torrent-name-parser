package torrentparser

import "testing"

func TestParser_GetCodec(t *testing.T) {
	tests := []struct {
		name string
		want Codec
	}{
		{
			name: "The Simpsons S28E21 720p HDTV x264-AVS",
			want: "x264",
		},
		{
			name: "doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
			want: "x264",
		},
		{
			name: "Movie.2019.1080p.BluRay.H.264-GRP",
			want: "h264",
		},
		{
			name: "Movie.2023.2160p.WEB-DL.DDP5.1.H.265-GRP",
			want: "h265",
		},
		{
			name: "Movie.2024.2160p.WEB-DL.H.266-GRP",
			want: "h266",
		},
		{
			name: "Movie.2024.2160p.WEB-DL.VVC-GRP",
			want: "vvc",
		},
		{
			name: "Movie.2023.2160p.WEB-DL.AV1-GRP",
			want: "av1",
		},
		{
			name: "Movie.2022.1080p.WEB-DL.VP9-GRP",
			want: "vp9",
		},
		{
			name: "Movie.2008.1080p.BluRay.REMUX.VC-1.DTS-HD.MA.5.1-GRP",
			want: "vc1",
		},
		{
			name: "Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
			want: "mpeg2",
		},
		{
			name: "Movie 2001 DVDRip MPEG-4-GRP",
			want: "mpeg4",
		},
		{
			name: "Movie 2001 DVDRip DivX-GRP",
			want: "divx",
		},
		{
			name: "Movie 2001 DVDRip DviX-GRP",
			want: CodecDivX, // misspelling of divx
		},
		{
			name: "Movie 2001 DVDRip XviD-GRP",
			want: "xvid",
		},
		{
			name: "Black Lagoon (Seasons 1-2 + OVAs) (BD 1080p)(HEVC x265 10bit)(Dual-Audio)(Eng-Subs)-Judas[TGx]",
			want: "hevc",
		},
		{
			name: "Movie.2019.Avcast.1080p.WEB-DL-GRP",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParseName(tt.name)
			if got := p.Codec; got != tt.want {
				t.Errorf("Parser.GetCodec() = %v, want %v", got, tt.want)
			}
		})
	}
}
