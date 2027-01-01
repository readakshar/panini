// SLP1 <-> Sanskrit Phoneme codec. SLP1 (1 ASCII byte per Sanskrit phoneme!) is ideal for compact
// lexicon tables and debugging. The encoder is in slp1_encode.go.

package phonetics

import "unicode/utf8"

// DecodeSLP1 appends the phonemes of s, byte by byte, to out.
func DecodeSLP1(s string, out *[]Phoneme) {
	i := 0
	for i < len(s) {
		c := s[i]
		var v Varna
		switch c {
		case ' ', '\t', '\n':
			v = VarnaSpace
		case '|':
			if i+1 < len(s) && s[i+1] == '|' {
				v = VarnaDoubleDanda
				i++
			} else {
				v = VarnaDanda
			}
		default:
			v = slp1Single(c)
		}
		*out = append(*out, Phoneme{V: v, Raw: uint32(c)})
		i++
	}
}

// DecodeSLP1Text is lossless SLP1 decoding for transliteration: whitespace kept rune for rune, `^`/`\`
// read as the Devanagari svarita/anudatta marks, and any other byte or UTF-8 rune kept as a literal.
func DecodeSLP1Text(s string, out *[]Phoneme) {
	i := 0
	for i < len(s) {
		c := s[i]
		if c >= 0x80 {
			r, n := utf8.DecodeRuneInString(s[i:])
			*out = append(*out, Phoneme{V: VarnaUnknown, Raw: uint32(r)})
			i += max(n, 1)
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			*out = append(*out, Phoneme{V: VarnaSpace, Raw: uint32(c)})
			i++
			continue
		}
		if c == '^' || c == '\\' {
			mark := uint32(0x0952)
			if c == '^' {
				mark = 0x0951
			}
			*out = append(*out, Phoneme{V: VarnaUnknown, Raw: mark})
			i++
			continue
		}
		if c == ':' && AfterConsonant(out) {
			*out = append(*out, Phoneme{V: VarnaUnknown, Raw: SeparatorRaw})
			i++
			continue
		}
		at := len(*out)
		DecodeSLP1(s[i:i+1], out)
		if i+1 < len(s) && c == '|' && s[i+1] == '|' {
			(*out)[at].V = VarnaDoubleDanda
			i++
		}
		i++
	}
}

// DevanagariToSLP1 converts Devanagari UTF-8 to SLP1 ASCII (used heavily by lexicon & morphology).
func DevanagariToSLP1(text string, out *[]byte) {
	var seq []Phoneme
	DecodeDevanagari(text, &seq)
	EncodeSLP1(seq, out)
}
