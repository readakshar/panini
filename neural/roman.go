// IAST is an explicit adapter to the pinned raw Devanagari/SLP1 codec.
// ASCII defaults to SLP1: plain ASCII IAST is intrinsically ambiguous with SLP1.

package neural

import (
	"unicode"

	"github.com/readakshar/panini/phonetics"
)

func isIAST(text string) bool {
	for _, c := range text {
		if (c >= 0xc0 && c <= 0x24f) || (c >= 0x300 && c <= 0x36f) || (c >= 0x1e00 && c <= 0x1eff) {
			return true
		}
	}
	return false
}

func hasDevanagari(text string) bool {
	for _, c := range text {
		if c >= 0x900 && c <= 0x97f {
			return true
		}
	}
	return false
}

// EncodeVerse encodes text. source is "auto" (or ""), "iast", or anything else for the raw Devanagari/SLP1 codec.
func EncodeVerse(text, source string) Verse {
	auto := source == "auto" || source == ""
	if auto && hasDevanagari(text) {
		return encodeRaw(text)
	}
	if source == "iast" || (auto && isIAST(text)) {
		return encodeIAST(text)
	}
	return encodeRaw(text)
}

func encodeIAST(text string) Verse {
	chars, starts := runesOf(text)
	var out Verse
	var seq []phonetics.Phoneme
	var deva []byte
	i := 0
	for i < len(chars) {
		end := i + 1
		c := unicode.ToLower(chars[i])
		if end < len(chars) {
			next := unicode.ToLower(chars[end])
			if (c == 'a' && (next == 'i' || next == 'u')) || (next == 'h' && lookup(c, "kgcjṭḍtdpb", "1234567890") != 0) {
				end++
			}
		}
		for end < len(chars) && chars[end] >= 0x300 && chars[end] <= 0x36f {
			end++
		}
		seq, deva = seq[:0], deva[:0]
		phonetics.DecodeIASTText(text[starts[i]:starts[end]], &seq)
		phonetics.EncodeDevanagariText(seq, &deva)
		part := encodeRaw(string(deva))
		for j := range part.IDs {
			out.SLP = append(out.SLP, part.SLP[j])
			out.IDs = append(out.IDs, part.IDs[j])
			out.Acc = append(out.Acc, part.Acc[j])
			out.Offsets = append(out.Offsets, Offset{Begin: starts[i], End: starts[end], CPBegin: i, CPEnd: end})
		}
		i = end
	}
	return out
}

// SanskritText is text in Devanagari, which the symbolic compiler consumes. Only opt-in neural CLI callers use
// this adapter; existing command behavior is unchanged without a model.
func SanskritText(text string) []byte {
	if hasDevanagari(text) {
		return []byte(text)
	}
	var out []byte
	var seq []phonetics.Phoneme
	if isIAST(text) {
		phonetics.DecodeIASTText(text, &seq)
	} else {
		phonetics.DecodeSLP1Text(text, &seq)
	}
	phonetics.EncodeDevanagariText(seq, &out)
	return out
}
