package torrentparser

import (
	"regexp"
)

var (
	sources = newLookup(func() map[string]any {
		m := words(nil,
			"cam", "hdcam", "hd cam", "dvdscr", "vhsscr", "tc", "hdtv", "r5",
			"bluray", "blu ray", "web", "webdl", "web dl", "hd tvrip", "hd tv rip",
			"dlmux", "webmux", "bdmux", "brmux", "bdremux", "remux",
		)
		for _, rip := range []string{"br", "bd", "dvd", "ppv", "web", "hd", "tv", "hdtv"} {
			m[rip+"rip"] = nil
			m[rip+" rip"] = nil
		}
		return m
	}())

	telesync = newLookup(func() map[string]any {
		m := map[string]any{}
		for _, ts := range []string{"ts", "tsync", "teles", "telesync"} {
			m[ts] = "telesync"
			m["hd"+ts] = "telesync"
			m["hd "+ts] = "telesync"
		}
		return m
	}())

	// DVD isn't required to be a word of its own, as in DVDR or HDDVD
	sourceDvd = regexp.MustCompile(`(?i)(DVD)(?:R[0-9])?`)
)

var sourceRules = []rule{
	lookupRule(fieldSource, sources),
	lookupRule(fieldSource, telesync),
	constRule(fieldSource, sourceDvd, "dvd"),
}
