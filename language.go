package torrentparser

var languages = newLookup(func() map[string]any {
	m := words(nil,
		"rus", "russian", "nl", "dutch", "flemish", "ger", "german",
		"dubbed", "fr", "french", "truefrench", "subfrench",
		"vf", "vff", "vfi", "vf2", "vost", "vostf", "vostfr", "vosta",
		"multi", "multilang", "ita", "italian", "eng", "english",
		"spa", "spanish", "esp", "latino", "castellano",
		"jap", "japanese", "jpn", "kor", "korean", "hindi",
		"chinese", "mandarin", "cantonese", "portuguese", "ptbr",
		"polish", "pl", "swe", "swedish", "danish", "norwegian", "finnish",
		"ukr", "ukrainian", "turkish", "arabic", "hebrew", "thai", "vietnamese",
	)
	m["multi vf2"] = "multi-vf2"
	m["pt br"] = "pt-br"
	return m
}())

var languageRules = []rule{lookupRule(fieldLanguages, languages)}
