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
	unratedRules    = []rule{flagRule(FieldUnrated, "unrated", "uncensored")}
	remasteredRules = []rule{flagRule(FieldRemastered, "remaster", "remastered")}
	hardcodedRules  = []rule{flagRule(FieldHardcoded, "hc", "hardcoded")}
	repackRules     = []rule{flagRule(FieldRepack, "repack", "repack2", "repack3", "rerip")}
	extendedRules   = []rule{flagRule(FieldExtended, "extended", "ext cut")}
	properRules     = []rule{flagRule(FieldProper, "proper")}
	convertRules    = []rule{flagRule(FieldConvert, "convert")}
	retailRules     = []rule{flagRule(FieldRetail, "retail")}
	hdrRules        = []rule{lookupRule(FieldHDR, hdrTypes)}
	regionRules     = []rule{needs(stringRule(FieldRegion, regionGeneral, nil), "dvdr")}
	containerRules  = []rule{stringRule(FieldContainer, containerGeneral, strings.ToLower)}
)
