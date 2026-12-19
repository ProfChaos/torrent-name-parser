package torrentparser

import "testing"

func TestParser_GetAudio(t *testing.T) {

	tests := []struct {
		name     string
		want     Audio
		channels string
		atmos    bool
	}{
		{
			name: "Nocturnal Animals 2016 VFF 1080p BluRay DTS HEVC-HD2",
			want: AudioDTS,
		},
		{
			name:     "Gold 2016 1080p BluRay DTS-HD MA 5 1 x264-HDH",
			want:     AudioDTSHD,
			channels: "5.1",
		},
		{
			name: "Rain Man 1988 REMASTERED 1080p BRRip x264 AAC-m2g",
			want: AudioAAC,
		},
		{
			name:     "The Vet Life S02E01 Dunk-A-Doctor 1080p ANPL WEB-DL AAC2 0 H 264-RTN",
			want:     AudioAAC,
			channels: "2.0",
		},
		{
			name:     "Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
			want:     AudioDD,
			channels: "5.1",
		},
		{
			name: "A Dog's Purpose 2016 BDRip 720p X265 Ac3-GANJAMAN",
			want: AudioAC3,
		},
		{
			name: "Retroactive 1997 BluRay 1080p AC-3 HEVC-d3g",
			want: AudioAC3,
		},
		{
			name: "Detroit.2017.BDRip.MD.GERMAN.x264-SPECTRE",
			want: AudioMD,
		},
		{
			name:     "Dune.Part.Two.2024.2160p.WEB-DL.DDP5.1.Atmos.DV.HDR10.H.265-FLUX",
			want:     AudioDDPlus,
			channels: "5.1",
			atmos:    true,
		},
		{
			name:     "Oppenheimer.2023.2160p.UHD.BluRay.REMUX.HDR10.HEVC.TrueHD.7.1.Atmos-FGT",
			want:     AudioTrueHD,
			channels: "7.1",
			atmos:    true,
		},
		{
			name: "The.Movie.2019.1080p.DDR.WEB-DL-GRP",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Parse(tt.name)
			if p.Audio != tt.want {
				t.Errorf("Audio = %q, want %q", p.Audio, tt.want)
			}
			if p.Channels != tt.channels {
				t.Errorf("Channels = %q, want %q", p.Channels, tt.channels)
			}
			if p.Atmos != tt.atmos {
				t.Errorf("Atmos = %v, want %v", p.Atmos, tt.atmos)
			}
		})
	}
}
