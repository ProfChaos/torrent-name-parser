package torrentparser

import (
	"regexp"
	"strings"
)

var (
	unratedGeneral   = regexp.MustCompile(`(?i)\b(?:unrated|uncensored)\b`)
	remasterGeneral  = regexp.MustCompile(`(?i)\bRemaster(?:ed)?\b`)
	hardcodedGeneral = regexp.MustCompile(`(?i)\b(?:HC|HARDCODED)\b`)
	regionGeneral    = regexp.MustCompile(`(?i)\bdvd(R[0-9])\b`)
	containerGeneral = regexp.MustCompile(`(?i)\.(mkv|avi|mp4|m4v|m2ts|webm|wmv|mov|mpe?g|flv|ogm)$`)
	hdrGeneral       = regexp.MustCompile(`(?i)\b(?:hdr10\+|(?:hdr10plus|hdr10|hdr|hlg|dv|dovi|dolby[. ]?vision)\b)`)
	repackGeneral    = regexp.MustCompile(`(?i)\b(?:repack|rerip)\b`)
	extendedGeneral  = regexp.MustCompile(`(?i)\bextended\b`)
	properGeneral    = regexp.MustCompile(`(?i)\bproper\b`)
	convertGeneral   = regexp.MustCompile(`(?i)\bconvert\b`)
)

var (
	unratedRules    = []rule{boolRule(fieldUnrated, unratedGeneral)}
	remasteredRules = []rule{boolRule(fieldRemastered, remasterGeneral)}
	hardcodedRules  = []rule{boolRule(fieldHardcoded, hardcodedGeneral)}
	regionRules     = []rule{stringRule(fieldRegion, regionGeneral, nil)}
	containerRules  = []rule{stringRule(fieldContainer, containerGeneral, strings.ToLower)}
	hdrRules        = []rule{stringRule(fieldHdr, hdrGeneral, normalizeHdr)}
	repackRules     = []rule{boolRule(fieldRepack, repackGeneral)}
	extendedRules   = []rule{boolRule(fieldExtended, extendedGeneral)}
	properRules     = []rule{boolRule(fieldProper, properGeneral)}
	convertRules    = []rule{boolRule(fieldConvert, convertGeneral)}
)

func normalizeHdr(s string) string {
	switch s = strings.ToUpper(s); s {
	case "DOVI", "DOLBYVISION", "DOLBY.VISION", "DOLBY VISION":
		return "DV"
	case "HDR10PLUS":
		return "HDR10+"
	default:
		return s
	}
}
