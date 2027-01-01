// Lossless transliteration encoders (`panini convert`): pair with DecodeDevanagariText,
// DecodeIASTText and DecodeSLP1Text so that deva -> iast/slp1 -> deva reproduces the NFC
// source. Letters go through the analysis encoders; whitespace runes, punctuation, digits and
// Vedic marks (carried as VarnaUnknown literals) are written here.
//
// Mark conventions: Rigvedic svarita U+0951 / anudatta U+0952 become `^` / `\` in SLP1 and
// U+030D / U+0332 in IAST (U+0331 would compose with n, r, l... into other letters); Samaveda svaras
// and other Vedic signs, which have no Roman form, are kept verbatim, as are digits (editions mix
// ASCII and Devanagari verse numbers).

package phonetics

// DecodeDevanagariText is lossless decoding for transliteration (`panini convert`): every whitespace
// rune, digit, punctuation mark, stray sign and Vedic accent/svara mark is kept, in order, as its own
// phoneme (marks and literals as VarnaUnknown carrying the source rune in Raw).
func DecodeDevanagariText(text string, out *[]Phoneme) {
	var nfcBuf []byte
	decodeDeva(NFCOf(text, &nfcBuf), out, true)
}

// IsVedicMark reports a Vedic sign carried verbatim in lossless mode: accents, Samaveda svaras, Vedic
// extensions.
func IsVedicMark(r uint32) bool {
	return (r >= '\u0951' && r <= '\u0954') || (r >= '\u1CD0' && r <= '\u1CFF') || (r >= '\uA8E0' && r <= '\uA8FF')
}

// AfterConsonant reports whether the last letter in out, looking back over carried Vedic marks, is a
// consonant.
func AfterConsonant(out *[]Phoneme) bool {
	s := *out
	k := len(s) - 1
	for k >= 0 && s[k].V == VarnaUnknown && IsVedicMark(s[k].Raw) {
		k--
	}
	return k >= 0 && IsConsonant(s[k].V)
}

func pushMarks(runes []uint32, from int, out *[]Phoneme) int {
	k := from
	for k < len(runes) && IsVedicMark(runes[k]) {
		*out = append(*out, Phoneme{V: VarnaUnknown, Raw: runes[k]})
		k++
	}
	return k
}

// Whether IAST writes this stop's aspirate as stop + h (so stop + ह needs a separator).
func hasAspirate(v Varna) bool {
	switch v {
	case VarnaKa, VarnaGa, VarnaCa, VarnaJa, VarnaTa, VarnaDa, VarnaTta, VarnaDda, VarnaPa, VarnaBa:
		return true
	}
	return false
}

func isLiteral(v Varna) bool {
	return v == VarnaSpace || v == VarnaUnknown || v == VarnaDanda || v == VarnaDoubleDanda
}

// Whether seq[k] is a consonant carrying a nukta (lossless decoding keeps it as the next literal).
func hasNukta(seq []Phoneme, k int) bool {
	return IsConsonant(seq[k].V) && k+1 < len(seq) && seq[k+1].V == VarnaUnknown && seq[k+1].Raw == 0x093C
}

func putSpace(p Phoneme, out *[]byte) {
	if p.Raw == '\n' || p.Raw == '\t' || p.Raw == '\r' {
		*out = append(*out, byte(p.Raw))
	} else {
		*out = append(*out, ' ')
	}
}

func putRomanLiteral(r uint32, slp bool, out *[]byte) {
	switch r {
	case 0:
	case SeparatorRaw:
		*out = append(*out, ':')
	case 0x0951:
		if slp {
			*out = append(*out, '^')
		} else {
			appendRune(out, 0x030D)
		}
	case 0x0952:
		if slp {
			*out = append(*out, '\\')
		} else {
			appendRune(out, 0x0332)
		}
	default:
		appendRune(out, rune(r))
	}
}

func encodeRomanText(seq []Phoneme, slp bool, out *[]byte) {
	for i, p := range seq {
		switch {
		case p.V == VarnaSpace:
			putSpace(p, out)
		case p.V == VarnaDanda:
			*out = append(*out, '|')
		case p.V == VarnaDoubleDanda:
			*out = append(*out, "||"...)
		case p.V == VarnaUnknown:
			putRomanLiteral(p.Raw, slp, out)
		case !slp && i > 0 && seq[i-1].V == VarnaA && (p.V == VarnaI || p.V == VarnaU):
			// Vowel hiatus (प्रउग): `aï`/`aü`, so it does not read back as the diphthong ai/au.
			if p.V == VarnaI {
				*out = append(*out, "ï"...)
			} else {
				*out = append(*out, "ü"...)
			}
		case slp:
			EncodeSLP1(seq[i:i+1], out)
		default:
			EncodeIAST(seq[i:i+1], out)
		}
	}
}

// EncodeIASTText is the lossless IAST encoder.
func EncodeIASTText(seq []Phoneme, out *[]byte) {
	encodeRomanText(seq, false, out)
}

// EncodeSLP1Text is the lossless SLP1 encoder.
func EncodeSLP1Text(seq []Phoneme, out *[]byte) {
	encodeRomanText(seq, true, out)
}

// EncodeDevanagariText is lossless Devanagari encoding: letter runs through EncodeDevanagari, literals
// verbatim, whitespace rune for rune, and a standalone o + candrabindu as ॐ.
func EncodeDevanagariText(seq []Phoneme, out *[]byte) {
	i := 0
	for i < len(seq) {
		p := seq[i]
		if p.V == VarnaSpace {
			putSpace(p, out)
			i++
			continue
		}
		if p.V == VarnaUnknown {
			if p.Raw != 0 && p.Raw != SeparatorRaw {
				appendRune(out, rune(p.Raw))
			}
			i++
			continue
		}
		if p.V == VarnaDanda || p.V == VarnaDoubleDanda {
			EncodeDevanagari(seq[i:i+1], out)
			i++
			continue
		}
		// Nukta consonant (ड़): consonant + nukta, then its vowel sign or virama.
		if hasNukta(seq, i) {
			var syl []byte
			pair := []Phoneme{p}
			hasV := i+2 < len(seq) && IsVowel(seq[i+2].V)
			if hasV {
				pair = append(pair, seq[i+2])
			}
			EncodeDevanagari(pair, &syl)
			*out = append(*out, syl[0:3]...)
			appendRune(out, 0x093C)
			*out = append(*out, syl[3:]...)
			if hasV {
				i += 3
			} else {
				i += 2
			}
			continue
		}
		j := i
		for j < len(seq) && !isLiteral(seq[j].V) && !hasNukta(seq, j) {
			j++
		}
		if j == i {
			j = i + 1
		}
		if j-i == 2 && seq[i].V == VarnaO && seq[i+1].V == VarnaCandrabindu {
			appendRune(out, 'ॐ')
		} else {
			EncodeDevanagari(seq[i:j], out)
		}
		i = j
	}
}
