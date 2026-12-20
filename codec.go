package torrentparser

import "regexp"

var codecs = newLookup(map[string]any{
	"dvix": CodecDivX, "divx": CodecDivX, "xvid": CodecXviD,
	"avc": CodecAVC, "hevc": CodecHEVC, "vvc": CodecVVC, "av1": CodecAV1, "vp8": CodecVP8, "vp9": CodecVP9,

	// Codecs that are also written with a separator, as in H.264 or VC-1
	"mpeg2": CodecMPEG2, "mpeg 2": CodecMPEG2,
	"mpeg4": CodecMPEG4, "mpeg 4": CodecMPEG4,
	"vc1": CodecVC1, "vc 1": CodecVC1,
	"x264": CodecX264, "x 264": CodecX264,
	"x265": CodecX265, "x 265": CodecX265,
	"x266": CodecX266, "x 266": CodecX266,
	"h264": CodecH264, "h 264": CodecH264,
	"h265": CodecH265, "h 265": CodecH265,
	"h266": CodecH266, "h 266": CodecH266,
})

// X264Hi10 sets two fields, so each rule claims its own part of the word
var (
	codecHi10      = regexp.MustCompile(`(?i)\b(x264)Hi10P?\b`)
	colorDepthHi10 = regexp.MustCompile(`(?i)\bx264(Hi10P?)\b`)
)

var codecRules = []rule{
	lookupRule(FieldCodec, codecs),
	needs(constRule(FieldCodec, codecHi10, CodecX264), "x264hi10"),
}
