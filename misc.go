package torrentparser

import (
	"regexp"
	"strings"
)

var (
	regionGeneral    = regexp.MustCompile(`(?i)\bdvd(R[0-9])\b`)
	containerGeneral = regexp.MustCompile(`(?i)\.(mkv|avi|mp4|m4v|m2ts|webm|wmv|mov|mpe?g|flv|ogm)$`)

	hdrTypes = newLookup(map[string]any{
		"hdr": "HDR", "hdr10": "HDR10", "hdr10+": "HDR10+", "hdr10plus": "HDR10+", "hlg": "HLG",
		"dv": "DV", "dovi": "DV", "dolbyvision": "DV", "dolby vision": "DV",
	})
)

var (
	unratedRules    = []rule{flagRule(fieldUnrated, "unrated", "uncensored")}
	remasteredRules = []rule{flagRule(fieldRemastered, "remaster", "remastered")}
	hardcodedRules  = []rule{flagRule(fieldHardcoded, "hc", "hardcoded")}
	repackRules     = []rule{flagRule(fieldRepack, "repack", "rerip")}
	extendedRules   = []rule{flagRule(fieldExtended, "extended")}
	properRules     = []rule{flagRule(fieldProper, "proper")}
	convertRules    = []rule{flagRule(fieldConvert, "convert")}
	hdrRules        = []rule{lookupRule(fieldHdr, hdrTypes)}
	regionRules     = []rule{stringRule(fieldRegion, regionGeneral, nil)}
	containerRules  = []rule{stringRule(fieldContainer, containerGeneral, strings.ToLower)}
)
