package torrentparser

var colorDepths = newLookup(func() map[string]any {
	m := words("10-bit", "hi10", "hi10p")
	for _, depth := range []string{"8", "10", "12"} {
		for _, bit := range []string{"bit", "bits"} {
			m[depth+bit] = depth + "-bit"
			m[depth+" "+bit] = depth + "-bit"
		}
	}
	return m
}())

var colorDepthRules = []rule{
	lookupRule(FieldColorDepth, colorDepths),
	needs(constRule(FieldColorDepth, colorDepthHi10, "10-bit"), "x264hi10"),
}
