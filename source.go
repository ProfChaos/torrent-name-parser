package torrentparser

import (
	"regexp"
)

var (
	sources = newLookup(func() map[string]any {
		m := map[string]any{
			"cam": SourceCam, "hdcam": SourceHDCam, "hd cam": SourceHDCam,
			"dvdscr": SourceDVDScr, "vhsscr": SourceVHSScr, "tc": SourceTelecine, "r5": SourceR5, "hdtv": SourceHDTV,
			"bluray": SourceBluRay, "blu ray": SourceBluRay,
			"web": SourceWEB, "webdl": SourceWEBDL, "web dl": SourceWEBDL,
			"remux": SourceRemux, "bdremux": SourceBDRemux,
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
)

var sourceRules = []rule{
	lookupRule(FieldSource, sources),
	lookupRule(FieldSource, telesync),
	constRule(FieldSource, sourceDvd, SourceDVD),
}
