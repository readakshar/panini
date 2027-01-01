// Devanagari UTF-8 -> Sanskrit Phoneme stream decoder.

package phonetics

import "slices"

// AccentOfRune is the accent a Vedic mark stands for, or AccentNone.
func AccentOfRune(r uint32) Accent {
	switch {
	case r == '\u0952':
		return AccentAnudatta
	case r == '\u0951':
		return AccentSvarita
	case r == '\uA8E1':
		return AccentSamaveda1
	case r == '\uA8E2':
		return AccentSamaveda2
	case r == '\uA8E3':
		return AccentSamaveda3
	case (r >= '\uA8E0' && r <= '\uA8F1') || (r >= '\u1CD0' && r <= '\u1CE8') || r == '\u1CF4' || (r >= '\u1CF8' && r <= '\u1CF9'):
		return AccentSamavedaOther
	}
	return AccentNone
}

func isVedicAnusvara(r uint32) bool {
	return r == 'ं' || (r >= '\u1CE9' && r <= '\u1CEF')
}

func isVedicCandrabindu(r uint32) bool {
	return r == 'ँ' || (r >= '\uA8F2' && r <= '\uA8F6')
}

func isVedicVisarga(r uint32) bool {
	switch r {
	case 'ः', '\u1CF2', '\u1CF3', '\u1CF5', '\u1CF6':
		return true
	}
	return false
}

// IsVedicNasalSign reports whether r is an anusvāra or candrabindu sign, Vedic ones included.
func IsVedicNasalSign(r uint32) bool {
	return isVedicAnusvara(r) || isVedicCandrabindu(r)
}

func isEditorialSkip(r uint32) bool {
	switch {
	case (r >= '०' && r <= '९') || (r >= '0' && r <= '9'):
		return true
	case r >= '\u2074' && r <= '\u2079', r >= '\uA8F8' && r <= '\uA8FC':
		return true
	}
	switch r {
	case '\u00B2', '\u00B3', '\u00B9', '\u2070',
		'॰', '.', ',', ';', ':', '!', '?', '-', '\u2013', '\u2014',
		'\'', '"', '\u2018', '\u2019', '\u201C', '\u201D', '\u2026',
		'(', ')', '[', ']', '{', '}', '*', '\u2020', '\u2021', '\u00B7', '\u2022',
		'\u200C', '\u200D', '\uFEFF':
		return true
	}
	return false
}

// DecodeDevanagari decodes Devanagari UTF-8 text (normalizing to NFC first) into an explicit Sanskrit
// phoneme stream. Consonants without trailing virama ('्') or vowel matra automatically receive their
// inherent 'a'.
func DecodeDevanagari(text string, out *[]Phoneme) {
	var nfcBuf []byte
	DecodeDevanagariNFC(NFCOf(text, &nfcBuf), out)
}

// DecodeDevanagariNFC is the fast path when the caller has already NFC-normalized nfcText (avoids
// redundant NFC passes).
func DecodeDevanagariNFC(nfcText string, out *[]Phoneme) {
	decodeDeva(nfcText, out, false)
}

// DecodeDevanagariRunes is DecodeDevanagariNFC of the text whose code points a caller has already
// read (PushRunes).
func DecodeDevanagariRunes(runes []uint32, out *[]Phoneme) {
	decodeRunes(runes, out, false)
}

// Pushes the vowel of a consonant with the accents written from rune i on; returns the rune after them.
func pushVowel(runes []uint32, v Varna, i int, out *[]Phoneme) int {
	acc := AccentNone
	next := i
	for next < len(runes) {
		a := AccentOfRune(runes[next])
		if a == AccentNone {
			break
		}
		acc = a
		next++
	}
	*out = append(*out, Phoneme{V: v, Accent: acc})
	return next
}

func decodeDeva(nfcText string, out *[]Phoneme, lossless bool) {
	var runes []uint32
	PushRunes(nfcText, &runes)
	decodeRunes(runes, out, lossless)
}

func decodeRunes(runes []uint32, out *[]Phoneme, lossless bool) {
	*out = slices.Grow(*out, len(runes)*2)
	push := func(v Varna, raw uint32) {
		*out = append(*out, Phoneme{V: v, Raw: raw})
	}

	i := 0
	for i < len(runes) {
		r := runes[i]
		// Whitespace
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if lossless || (len(*out) > 0 && (*out)[len(*out)-1].V != VarnaSpace) {
				push(VarnaSpace, r)
			}
			i++
			continue
		}
		if lossless && IsVedicMark(r) {
			i = pushMarks(runes, i, out)
			continue
		}
		// Everything but the plain letters (अ..ह): dandas, avagraha and the nasal and visarga signs.
		if r < 0x0904 || r > 0x0939 {
			if r == '।' {
				push(VarnaDanda, r)
				i++
				continue
			}
			if r == '॥' {
				push(VarnaDoubleDanda, r)
				i++
				continue
			}
			if r == 'ऽ' {
				push(VarnaAvagraha, r)
				i++
				continue
			}
			if r == '\uA8F7' {
				push(VarnaAvagraha, r)
				push(VarnaCandrabindu, 0)
				i++
				continue
			}
			if r == 'ॐ' || r == '\uA8FD' {
				push(VarnaO, r)
				push(VarnaCandrabindu, 0)
				i++
				continue
			}
			if isVedicAnusvara(r) {
				push(VarnaAnusvara, r)
				i++
				continue
			}
			if isVedicVisarga(r) {
				push(VarnaVisarga, r)
				i++
				continue
			}
			if isVedicCandrabindu(r) {
				push(VarnaCandrabindu, r)
				i++
				continue
			}
		}

		// Independent vowel
		iv := VarnaUnknown
		if !(r >= 'क' && r <= 'ह') {
			iv = indepVowel(r)
		}
		if iv != VarnaUnknown {
			if lossless {
				push(iv, r)
				i = pushMarks(runes, i+1, out)
				continue
			}
			acc := AccentNone
			next := i + 1
			for next < len(runes) {
				a := AccentOfRune(runes[next])
				if a == AccentNone {
					break
				}
				acc = a
				next++
			}
			*out = append(*out, Phoneme{V: iv, Accent: acc, Raw: r})
			i = next
			continue
		}

		// Consonant (+ optional nukta + optional virama/matra + optional Vedic accent)
		cv := consonantOf(r)
		if cv == VarnaUnknown && !lossless {
			// Edition letters (Marathi-style eyelash ra ऱ, ऩ, ऴ) read as r, n, ḻ for analysis.
			switch r {
			case '\u0931':
				cv = VarnaRa
			case '\u0929':
				cv = VarnaNa
			case '\u0934':
				cv = VarnaLla
			}
		}
		if cv != VarnaUnknown {
			push(cv, r)
			next := i + 1
			if next < len(runes) && runes[next] == '\u093C' {
				if lossless {
					push(VarnaUnknown, 0x093C)
				}
				next++ // skip nukta
			}
			if next < len(runes) && runes[next] == '्' {
				next++ // explicit halanta -> no inherent 'a'
				// क्लृप्त: 19th-century print for कॢप्त, k and the vowel ḷ. Only after k: लृ is a consonant in लृट्.
				if !lossless && r == 'क' && next+1 < len(runes) && runes[next] == 'ल' && runes[next+1] == 'ृ' {
					i = pushVowel(runes, VarnaL, next+2, out)
					continue
				}
				if lossless {
					i = pushMarks(runes, next, out)
					if i < len(runes) && (indepVowel(runes[i]) != VarnaUnknown || (consonantOf(runes[i]) == VarnaHa && hasAspirate(cv))) {
						push(VarnaUnknown, SeparatorRaw)
					}
					continue
				}
				// Consume any accent placed on a halanta cluster
				for next < len(runes) && AccentOfRune(runes[next]) != AccentNone {
					next++
				}
				i = next
				continue
			}
			vAfter := VarnaA
			if next < len(runes) {
				if mv := matraVowel(runes[next]); mv != VarnaUnknown {
					vAfter = mv
					next++
				}
			}
			if lossless {
				push(vAfter, 0)
				i = pushMarks(runes, next, out)
				continue
			}
			i = pushVowel(runes, vAfter, next, out)
			continue
		}

		// Attach stray combining accent to previous vowel if present
		if strayAcc := AccentOfRune(r); strayAcc != AccentNone {
			if n := len(*out); n > 0 && IsVowel((*out)[n-1].V) {
				(*out)[n-1].Accent = strayAcc
			}
			i++
			continue
		}

		// Devanagari digits / editorial marks (skip quietly if digit or punctuation)
		if isEditorialSkip(r) {
			if lossless {
				push(VarnaUnknown, r)
			}
			i++
			continue
		}

		// Stray Devanagari vowel mātrā or virama already diagnosed by Prātiśākhya (orphan-matra,
		// double-matra, accent-before-matra, orphan-halanta) — do not double-report as foreign char.
		if matraVowel(r) != VarnaUnknown || r == '्' || r == '\u093C' {
			if lossless {
				push(VarnaUnknown, r)
			}
			i++
			continue
		}

		push(VarnaUnknown, r)
		i++
	}
}
