package torrentparser

var codecs = newLookup(func() map[string]any {
	m := words(nil, "dvix", "divx", "xvid", "avc", "hevc", "vvc", "av1", "vp8", "vp9")
	// Codecs that are also written with a separator, as in H.264 or VC-1
	for _, parts := range [][2]string{
		{"mpeg", "2"}, {"mpeg", "4"}, {"vc", "1"},
		{"x", "264"}, {"x", "265"}, {"x", "266"},
		{"h", "264"}, {"h", "265"}, {"h", "266"},
	} {
		m[parts[0]+parts[1]] = nil
		m[parts[0]+" "+parts[1]] = parts[0] + parts[1]
	}
	return m
}())

var codecRules = []rule{lookupRule(fieldCodec, codecs)}
