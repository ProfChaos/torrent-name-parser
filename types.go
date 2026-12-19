package torrentparser

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ContentType int64

const (
	TV ContentType = iota
	Movie
	Unknown
)

func (c ContentType) String() string {
	switch c {
	case TV:
		return "TV"
	case Movie:
		return "Movie"
	default:
		return "Unknown"
	}
}

// MarshalText encodes c as "tv", "movie" or "unknown".
func (c ContentType) MarshalText() ([]byte, error) {
	return []byte(strings.ToLower(c.String())), nil
}

func (c *ContentType) UnmarshalText(b []byte) error {
	switch strings.ToLower(string(b)) {
	case "tv":
		*c = TV
	case "movie":
		*c = Movie
	case "unknown":
		*c = Unknown
	default:
		return fmt.Errorf("unknown content type %q", b)
	}
	return nil
}

// UnmarshalJSON accepts the text form and the numbers older versions wrote.
func (c *ContentType) UnmarshalJSON(b []byte) error {
	var n int64
	if err := json.Unmarshal(b, &n); err == nil {
		if n < int64(TV) || n > int64(Unknown) {
			return fmt.Errorf("unknown content type %d", n)
		}
		*c = ContentType(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	return c.UnmarshalText([]byte(s))
}

// Source is where the video was taken from.
type Source string

const (
	SourceCam      Source = "cam"
	SourceHDCam    Source = "hdcam"
	SourceTelesync Source = "telesync"
	SourceTelecine Source = "tc"
	SourceDVDScr   Source = "dvdscr"
	SourceVHSScr   Source = "vhsscr"
	SourceR5       Source = "r5"
	SourceHDTV     Source = "hdtv"
	SourceBluRay   Source = "bluray"
	SourceWEB      Source = "web"
	SourceWEBDL    Source = "web-dl"
	SourceWEBRip   Source = "webrip"
	SourceBRRip    Source = "brrip"
	SourceBDRip    Source = "bdrip"
	SourceDVDRip   Source = "dvdrip"
	SourcePPVRip   Source = "ppvrip"
	SourceHDRip    Source = "hdrip"
	SourceTVRip    Source = "tvrip"
	SourceHDTVRip  Source = "hdtvrip"
	SourceRemux    Source = "remux"
	SourceBDRemux  Source = "bdremux"
	SourceBDMux    Source = "bdmux"
	SourceBRMux    Source = "brmux"
	SourceDLMux    Source = "dlmux"
	SourceWEBMux   Source = "webmux"
	SourceDVD      Source = "dvd"
)

// Codec is the video codec.
type Codec string

const (
	CodecDivX  Codec = "divx"
	CodecXviD  Codec = "xvid"
	CodecMPEG2 Codec = "mpeg2"
	CodecMPEG4 Codec = "mpeg4"
	CodecVC1   Codec = "vc1"
	CodecX264  Codec = "x264"
	CodecX265  Codec = "x265"
	CodecX266  Codec = "x266"
	CodecH264  Codec = "h264"
	CodecH265  Codec = "h265"
	CodecH266  Codec = "h266"
	CodecAVC   Codec = "avc"
	CodecHEVC  Codec = "hevc"
	CodecVVC   Codec = "vvc"
	CodecAV1   Codec = "av1"
	CodecVP8   Codec = "vp8"
	CodecVP9   Codec = "vp9"
)

// Audio is the audio codec. The channel layout and Atmos are separate fields
// of Torrent.
type Audio string

const (
	AudioMD        Audio = "md"
	AudioMP3       Audio = "mp3"
	AudioFLAC      Audio = "flac"
	AudioDTS       Audio = "dts"
	AudioDTSHD     Audio = "dts-hd"
	AudioTrueHD    Audio = "truehd"
	AudioDualAudio Audio = "dual-audio"
	AudioAC3       Audio = "ac3"
	AudioAAC       Audio = "aac"
	AudioDD        Audio = "dd"
	AudioDDPlus    Audio = "dd+"
	AudioDDEX      Audio = "dd-ex"
)
