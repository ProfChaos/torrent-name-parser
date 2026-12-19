package torrentparser

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	audioTags = newLookup(map[string]any{
		"md": AudioMD, "mp3": AudioMP3, "flac": AudioFLAC, "dts": AudioDTS, "dts hd": AudioDTSHD,
		"truehd": AudioTrueHD, "dual audio": AudioDualAudio,
	})
	audioAc3 = newLookup(words(AudioAC3, "ac3", "ac 3"))

	// Dolby Digital is usually written together with its channel layout, as
	// in DDP5.1, so it can't be a word of its own
	audioDolbyDigital = regexp.MustCompile(`(?i)\b(?:DD\+|DDP|DD-EX|DD)`)
	audioAac          = regexp.MustCompile(`(?i)\bAAC`)
)

var audioRules = []rule{
	lookupRule(FieldAudio, audioTags),
	lookupRule(FieldAudio, audioAc3),
	nameRule(FieldAudio, func(name string) []candidate {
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
	}),
	nameRule(FieldAudio, func(name string) []candidate {
		candidates := beforeChannels(name, regexMatches(name, audioAac))
		for i := range candidates {
			candidates[i].value = AudioAAC
		}
		return candidates
	}),
}

// beforeChannels keeps the candidates that end a word or are followed by a
// channel layout, so DD5.1 matches but DDR doesn't.
func beforeChannels(name string, candidates []candidate) []candidate {
	kept := candidates[:0]
	for _, c := range candidates {
		next, _ := utf8.DecodeRuneInString(name[c.match.End:])
		if c.match.End == len(name) || !unicode.IsLetter(next) {
			kept = append(kept, c)
		}
	}
	return kept
}

var channelRules = []rule{{field: FieldChannels, collect: channels}}

var atmosRules = []rule{flagRule(FieldAtmos, "atmos")}

// channelCodecs are the audio words a channel layout can follow, so 5.1 in
// DDP5.1 or DTS-HD.MA.5.1 is a layout but 1.1 in Movie.Part.1.1 isn't.
var channelCodecs = words(true,
	"aac", "ac3", "eac3", "dd", "ddp", "dts", "hd", "ma", "truehd", "atmos",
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
		candidates = append(candidates, candidate{value: string(main) + "." + t.text, spans: []span{s}, match: s})
	}
	return candidates
}
