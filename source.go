package torrentparser

import (
	"regexp"
)

var (
	sources = newLookup(func() map[string]any {
		m := map[string]any{
			"cam": SourceCam, "hdcam": SourceHDCam, "hd cam": SourceHDCam,
			"dvdscr": SourceDVDScr, "vhsscr": SourceVHSScr, "tc": SourceTelecine, "r5": SourceR5, "hdtv": SourceHDTV,
			"ahdtv":  SourceHDTV,
			"bluray": SourceBluRay, "blu ray": SourceBluRay, "bd": SourceBluRay,
			"web": SourceWEB, "webdl": SourceWEBDL, "web dl": SourceWEBDL,
			"bdmux": SourceBDMux, "brmux": SourceBRMux, "dlmux": SourceDLMux, "webmux": SourceWEBMux,
			"hd tvrip": SourceHDTVRip, "hd tv rip": SourceHDTVRip,
		}
		for rip, source := range map[string]Source{
			"br": SourceBRRip, "bd": SourceBDRip, "dvd": SourceDVDRip, "ppv": SourcePPVRip,
			"web": SourceWEBRip, "hd": SourceHDRip, "tv": SourceTVRip, "hdtv": SourceHDTVRip,
		} {
			m[rip+"rip"] = source
			m[rip+" rip"] = source
		}
		return m
	}())

	telesync = newLookup(func() map[string]any {
		m := map[string]any{}
		for _, ts := range []string{"ts", "tsync", "teles", "telesync"} {
			m[ts] = SourceTelesync
			m["hd"+ts] = SourceTelesync
			m["hd "+ts] = SourceTelesync
		}
		return m
	}())

	// DVD isn't required to be a word of its own, as in DVDR or HDDVD
	sourceDvd = regexp.MustCompile(`(?i)(DVD)(?:R[0-9])?`)

	// BDRemux sets two fields, so each rule claims its own part of the word
	sourceBDRemux = regexp.MustCompile(`(?i)(?:^|[\W_])(BD)Remux(?:[\W_]|$)`)
	remuxTag      = regexp.MustCompile(`(?i)(?:^|[\W_]|BD|DVD|UHD)(Remux)(?:[\W_]|$)`)
)

var remuxRules = []rule{needs(constRule(FieldRemux, remuxTag, true), "remux")}

var sourceRules = []rule{
	lookupRule(FieldSource, sources),
	needs(constRule(FieldSource, sourceBDRemux, SourceBluRay), "bdremux"),
	lookupRule(FieldSource, telesync),
	needs(constRule(FieldSource, sourceDvd, SourceDVD), "dvd"),
}
