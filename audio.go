package torrentparser

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	audioTags = newLookup(map[string]any{
		"md": AudioMD, "mp3": AudioMP3, "flac": AudioFLAC, "dts": AudioDTS, "dts hd": AudioDTSHD, "dtshd": AudioDTSHD,
		"truehd": AudioTrueHD, "dual audio": AudioDualAudio,
	})
	audioAc3 = newLookup(words(AudioAC3, "ac3", "ac 3"))

	// Dolby Digital is usually written together with its channel layout, as
	// in DDP5.1, so it can't be a word of its own
	audioDolbyDigital = regexp.MustCompile(`(?i)\b(?:DD\+|DDP|DD-EX|DD)`)
	audioAac          = regexp.MustCompile(`(?i)\bAAC`)

	// These are usually words of their own, but not in FLAC2.0 or TrueHD7.1
	audioFlac   = regexp.MustCompile(`(?i)\b(FLAC)[0-9]`)
	audioTrueHD = regexp.MustCompile(`(?i)\b(TrueHD)[0-9]`)
	audioDtsHD  = regexp.MustCompile(`(?i)\b(DTS-?HD)[0-9]`)
	audioDts    = regexp.MustCompile(`(?i)\b(DTS)[0-9]`)

	// DDPA is Dolby Digital Plus with Atmos, so each rule claims its own part
	audioDDPA = regexp.MustCompile(`(?i)\b(DDP)A(?:\PL|$)`)
	atmosDDPA = regexp.MustCompile(`(?i)\bDDP(A)(?:\PL|$)`)

	// A layout without its separator, as in DD51
	channelsJoined = regexp.MustCompile(`(?i)\b(?:DDPA?|DD|AAC|DTS|FLAC)(51|71)\b`)
)

var audioRules = []rule{
	lookupRule(FieldAudio, audioTags),
	lookupRule(FieldAudio, audioAc3),
	needs(constRule(FieldAudio, audioFlac, AudioFLAC), "flac"),
	needs(constRule(FieldAudio, audioTrueHD, AudioTrueHD), "truehd"),
	needs(constRule(FieldAudio, audioDtsHD, AudioDTSHD), "dtshd", "dts-hd"),
	needs(constRule(FieldAudio, audioDts, AudioDTS), "dts"),
	needs(constRule(FieldAudio, audioDDPA, AudioDDPlus), "ddpa"),
	needs(nameRule(FieldAudio, func(name string) []candidate {
		candidates := beforeChannels(name, regexMatches(name, audioDolbyDigital))
		for i := range candidates {
			switch strings.ToUpper(candidates[i].value.(string)) {
			case "DD+", "DDP":
				candidates[i].value = AudioDDPlus
			case "DD-EX":
				candidates[i].value = AudioDDEX
			default:
				candidates[i].value = AudioDD
			}
		}
		return candidates
	}), "dd"),
	needs(nameRule(FieldAudio, func(name string) []candidate {
		candidates := beforeChannels(name, regexMatches(name, audioAac))
		for i := range candidates {
			candidates[i].value = AudioAAC
		}
		return candidates
	}), "aac"),
}

// beforeChannels keeps the candidates that end a word or are followed by a
// channel layout, so DD5.1 matches but DDR doesn't.
func beforeChannels(name string, candidates []candidate) []candidate {
	return slices.DeleteFunc(candidates, func(c candidate) bool {
		next, _ := utf8.DecodeRuneInString(name[c.match.end:])
		return unicode.IsLetter(next)
	})
}

var channelRules = []rule{
	{field: FieldChannels, collect: channels},
	needs(stringRule(FieldChannels, channelsJoined, func(s string) string { return s[:1] + "." + s[1:] }), "51", "71"),
}

var atmosRules = []rule{
	flagRule(FieldAtmos, "atmos"),
	needs(constRule(FieldAtmos, atmosDDPA, true), "ddpa"),
}

// channelCodecs are the audio words a channel layout can follow, so 5.1 in
// DDP5.1 or DTS-HD.MA.5.1 is a layout but 1.1 in Movie.Part.1.1 isn't.
var channelCodecs = words(true,
	"aac", "ac3", "eac3", "dd", "ddp", "ddpa", "ex", "dts", "dtshd", "hd", "ma", "truehd", "atmos",
	"flac", "opus", "pcm", "lpcm", "mp3",
)

// channels finds audio channel layouts like 5.1 in DDP5.1, AAC2.0 or MA 5 1.
// The digit before the separator may end a codec token, as in DDP5, or be a
// token of its own right after a codec, as in AAC.2.0.
func channels(in input) []candidate {
	var candidates []candidate
	for i := 1; i < len(in.tokens); i++ {
		prev, t := in.tokens[i-1], in.tokens[i]
		if t.start-prev.end != 1 || (t.text != "0" && t.text != "1") {
			continue
		}
		if sep := in.name[prev.end]; sep != '.' && sep != ' ' {
			continue
		}
		main := prev.text[len(prev.text)-1]
		if !strings.ContainsRune("12567", rune(main)) {
			continue
		}
		codec := strings.TrimSuffix(prev.text[:len(prev.text)-1], "+")
		if codec == "" && i >= 2 && prev.start-in.tokens[i-2].end <= 1 {
			codec = strings.TrimSuffix(in.tokens[i-2].text, "+")
		}
		if channelCodecs[codec] == nil {
			continue
		}
		s := span{prev.end - 1, t.end}
		candidates = append(candidates, candidate{value: string(main) + "." + t.text, claim: s, match: s})
	}
	return candidates
}
