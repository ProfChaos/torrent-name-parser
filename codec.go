package torrentparser

var codecs = newLookup(func() map[string]any {
	m := map[string]any{
		"dvix": CodecDivX, "divx": CodecDivX, "xvid": CodecXviD,
		"avc": CodecAVC, "hevc": CodecHEVC, "vvc": CodecVVC, "av1": CodecAV1, "vp8": CodecVP8, "vp9": CodecVP9,
	}
	// Codecs that are also written with a separator, as in H.264 or VC-1
	for _, parts := range [][2]string{
		{"mpeg", "2"}, {"mpeg", "4"}, {"vc", "1"},
		{"x", "264"}, {"x", "265"}, {"x", "266"},
		{"h", "264"}, {"h", "265"}, {"h", "266"},
	} {
		codec := Codec(parts[0] + parts[1])
		m[parts[0]+parts[1]] = codec
		m[parts[0]+" "+parts[1]] = codec
	}
	return m
}())

var codecRules = []rule{lookupRule(FieldCodec, codecs)}
