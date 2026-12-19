package torrentparser

import (
	"regexp"
	"slices"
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

func (p *parser) GetUnrated() bool {
	return p.FindBoolean("unrated", unratedGeneral)
}

func (p *parser) GetRemastered() bool {
	return p.FindBoolean("remaster", remasterGeneral)
}

func (p *parser) GetHardcoded() bool {
	return p.FindBoolean("hardcoded", hardcodedGeneral)
}

func (p *parser) GetRegion() string {
	return p.FindString("region", regionGeneral, FindStringOptions{})
}

func (p *parser) GetContainer() string {
	return p.FindString("container", containerGeneral, FindStringOptions{Handler: strings.ToLower})
}

func (p *parser) Hdr() ([]string, bool) {
	matches := p.FindStrings("hdr", hdrGeneral, FindStringsOptions{})
	if len(matches) == 0 {
		return nil, false
	}

	var types []string
	for _, match := range matches {
		hdrType := normalizeHdr(match)
		if hdrType != "HDR" && !slices.Contains(types, hdrType) {
			types = append(types, hdrType)
		}
	}
	return types, true
}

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

func (p *parser) Repack() bool {
	return p.FindBoolean("repack", repackGeneral)
}

func (p *parser) Extended() bool {
	return p.FindBoolean("extended", extendedGeneral)
}

func (p *parser) Proper() bool {
	return p.FindBoolean("proper", properGeneral)
}

func (p *parser) Convert() bool {
	return p.FindBoolean("convert", convertGeneral)
}
