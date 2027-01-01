// IAST <-> Sanskrit Phoneme codec. The encoder is in iast_encode.go.

package phonetics

// NormalizeNFC appends the NFC form of any Devanagari/IAST text to out.
func NormalizeNFC(text string, out *[]byte) {
	*out = appendNFC(text, *out)
}

func lowerIAST(r uint32) uint32 {
	if r >= 'A' && r <= 'Z' {
		return r + 32
	}
	switch r {
	case 'Ā':
		return 'ā'
	case 'Ī':
		return 'ī'
	case 'Ū':
		return 'ū'
	case 'Ṛ':
		return 'ṛ'
	case 'Ṝ':
		return 'ṝ'
	case 'Ḷ':
		return 'ḷ'
	case 'Ḹ':
		return 'ḹ'
	case 'Ṅ':
		return 'ṅ'
	case 'Ñ':
		return 'ñ'
	case 'Ṭ':
		return 'ṭ'
	case 'Ḍ':
		return 'ḍ'
	case 'Ṇ':
		return 'ṇ'
	case 'Ś':
		return 'ś'
	case 'Ṣ':
		return 'ṣ'
	case 'Ṃ':
		return 'ṃ'
	case 'Ṁ':
		return 'ṁ'
	case 'Ḥ':
		return 'ḥ'
	}
	return r
}

func isCombiningDiacritic(r uint32) bool { return r >= 0x0300 && r <= 0x036F }

func hasCandrabinduMark(runes []uint32, from int) bool {
	for j := from; j < len(runes) && isCombiningDiacritic(runes[j]); j++ {
		if runes[j] == 0x0310 {
			return true
		}
	}
	return false
}

// DecodeIAST decodes IAST Romanized Sanskrit UTF-8 (NFC-normalized, case-insensitive) into a Phoneme
// stream.
func DecodeIAST(text string, out *[]Phoneme) {
	decodeIAST(text, out, false)
}

// DecodeIASTText is lossless IAST decoding for transliteration: keeps whitespace runes, digits and
// punctuation, and reads what EncodeIASTText writes: U+030D svarita, U+0332 (or U+0331) anudatta, `:`
// separator.
func DecodeIASTText(text string, out *[]Phoneme) {
	decodeIAST(text, out, true)
}

func decodeIAST(text string, out *[]Phoneme, lossless bool) {
	nfc := string(appendNFC(text, nil))

	var runes []uint32
	for _, r := range nfc {
		runes = append(runes, lowerIAST(uint32(r)))
	}
	push := func(v Varna, raw uint32) {
		*out = append(*out, Phoneme{V: v, Raw: raw})
	}
	markOf := func(r uint32) uint32 {
		if r == 0x030D {
			return 0x0951
		}
		return 0x0952
	}
	isMark := func(r uint32) bool { return r == 0x030D || r == 0x0331 || r == 0x0332 }

	i := 0
	for i < len(runes) {
		r := runes[i]
		nxt := uint32(0)
		if i+1 < len(runes) {
			nxt = runes[i+1]
		}

		// Whitespace
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if lossless || (len(*out) > 0 && (*out)[len(*out)-1].V != VarnaSpace) {
				push(VarnaSpace, r)
			}
			i++
			continue
		}
		// Dandas
		if r == '|' {
			if nxt == '|' {
				push(VarnaDoubleDanda, r)
				i += 2
			} else {
				push(VarnaDanda, r)
				i++
			}
			continue
		}
		// Candrabindu: m + U+0310 (m̐), as EncodeIAST writes it; NFC may have moved an
		// anudatta mark (U+0331, class 220) in front of the U+0310 (class 230).
		if r == 'm' && hasCandrabinduMark(runes, i+1) {
			push(VarnaCandrabindu, r)
			j := i + 1
			for j < len(runes) && isCombiningDiacritic(runes[j]) {
				if lossless && isMark(runes[j]) {
					push(VarnaUnknown, markOf(runes[j]))
				}
				j++
			}
			i = j
			continue
		}
		if lossless && isMark(r) {
			push(VarnaUnknown, markOf(r))
			i++
			continue
		}
		if lossless && r == ':' && AfterConsonant(out) {
			push(VarnaUnknown, SeparatorRaw)
			i++
			continue
		}
		// Diphthongs (ai, au) and aspirated stop digraphs (kh, gh, ch, jh, ṭh, ḍh, th, dh, ph, bh)
		if r == 'a' && nxt == 'i' {
			push(VarnaAi, r)
			i += 2
			continue
		}
		if r == 'a' && nxt == 'u' {
			push(VarnaAu, r)
			i += 2
			continue
		}
		if nxt == 'h' {
			if asp := iastAspirate(r); asp != VarnaUnknown {
				push(asp, r)
				i += 2
				continue
			}
		}
		// Single-rune IAST mappings
		if v := iastSingle(r); v != VarnaUnknown {
			push(v, r)
		} else if lossless || !isEditorialSkip(r) {
			push(VarnaUnknown, r)
		}
		i++
	}
}
