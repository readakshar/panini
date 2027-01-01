// Aufrecht-style Roman IAST transliteration for Classical & Vedic Sanskrit
// (Ṛgveda, Weber Vājasaneyi Saṃhitā, Benfey Sāmaveda) with precomposed Mukta-safe NFC vowels.
// The letter tables are in vedic_letters.go.

package phonetics

import (
	"fmt"
	"slices"
)

func isYogavaha(r uint32) bool { return r >= '\u0901' && r <= '\u0903' }

func romanizeSegment(segRunes []uint32, resolveYan bool, out *[]byte, err *[]byte) bool {
	hasRig := slices.ContainsFunc(segRunes, isRigTone)
	hasSv := slices.ContainsFunc(segRunes, isSamavedaAny)
	hasAbbrev := slices.Contains(segRunes, '\u0970')
	fail := func(msg string) bool {
		*err = append(*err, msg...)
		return false
	}
	if hasRig && hasSv {
		return fail("Rigveda and Sāmaveda accent marks together")
	}

	var clean []uint32
	var syls []vedicSyl
	var svBuf []byte

	// Track whether the previous rune in the current syllable cluster was virama (for yaṇ conjunct detection)
	afterVirama := false
	i := 0
	for i < len(segRunes) {
		r := segRunes[i]
		// Collect Vedic tone marks on the preceding syllable
		if hasRig || hasSv {
			if isRigTone(r) {
				if len(syls) == 0 {
					return fail("Vedic accent before any vowel")
				}
				syls[len(syls)-1].flags |= rigFlag(r)
				i++
				continue
			}
			if svc := samavedaChar(r); svc != 0 {
				if len(syls) == 0 {
					return fail("Vedic accent before any vowel")
				}
				syl := &syls[len(syls)-1]
				if syl.svLen == 0 {
					syl.svStart = len(svBuf)
				}
				svBuf = append(svBuf, svc)
				syl.svLen++
				i++
				continue
			}
			// Notation / kampa digit check (including yogavāha ँ/ं/ः between digit and tone marks)
			isDevaDigit := r >= '०' && r <= '९'
			yogEnd := i + 1
			for yogEnd < len(segRunes) && isYogavaha(segRunes[yogEnd]) {
				yogEnd++
			}
			nextHasMark := yogEnd < len(segRunes) && isAnyVedicMark(segRunes[yogEnd])
			isNotDigit := isDevaDigit && (nextHasMark || ((r >= '१' && r <= '३') && i > 0 && isSyllableRuneForPluta(segRunes[i-1])))
			prevHasSv1 := false
			if hasSv && len(syls) > 0 {
				lastSyl := syls[len(syls)-1]
				for si := lastSyl.svStart; si < lastSyl.svStart+lastSyl.svLen; si++ {
					if svBuf[si] == '1' {
						prevHasSv1 = true
					}
				}
			}
			if isNotDigit && (nextHasMark || (hasSv && !prevHasSv1)) {
				if len(syls) == 0 {
					return fail("Kampa numeral before any vowel")
				}
				syls[len(syls)-1].kampa = true
				i++
				for i < len(segRunes) && isYogavaha(segRunes[i]) {
					clean = append(clean, segRunes[i])
					i++
				}
				for i < len(segRunes) && (segRunes[i] == '\u0952' || segRunes[i] == '\u0951' || samavedaChar(segRunes[i]) != 0) {
					i++
				}
				continue
			}
			if isAnyVedicMark(r) {
				*err = fmt.Appendf(*err, "Vedic mark U+%04X has no Roman form yet", r)
				return false
			}
		}
		clean = append(clean, r)
		i++
		if isDevaConsLetter(r) {
			isYanConj := afterVirama && (r == 'य' || r == 'व')
			if i < len(segRunes) && segRunes[i] == '\u093C' {
				clean = append(clean, segRunes[i])
				i++
			}
			if i < len(segRunes) && segRunes[i] == '्' {
				clean = append(clean, '्')
				i++
				afterVirama = true
				continue
			}
			if i < len(segRunes) && isDevaVowelSign(segRunes[i]) {
				clean = append(clean, segRunes[i])
				i++
			}
			syls = append(syls, vedicSyl{endIdx: len(clean), hasYanConj: isYanConj})
			afterVirama = false
		} else if isDevaVowelLetter(r) {
			syls = append(syls, vedicSyl{endIdx: len(clean)})
			afterVirama = false
		} else {
			afterVirama = false
		}
	}

	strayAnudatta := false
	if hasRig && len(syls) > 0 {
		// Check Bhagavatam 5.5.3 stray-mark rule: only mark in segment is an anudātta on the last syllable
		last := syls[len(syls)-1]
		onlyLastAnu := !hasAbbrev && last.flags == 1 && !last.kampa
		if onlyLastAnu {
			for _, s := range syls[:len(syls)-1] {
				if s.flags != 0 || s.kampa {
					onlyLastAnu = false
					break
				}
			}
		}
		if onlyLastAnu {
			strayAnudatta = true
		} else {
			deriveRigvedaAccents(syls, resolveYan)
		}
	} else if hasSv && len(syls) > 0 {
		if !deriveSamavedaAccents(syls, svBuf, err) {
			return false
		}
	}

	emitRoman(clean, syls, strayAnudatta, out)
	return true
}

// Emits Roman IAST from the clean runes + derived syllable accents.
func emitRoman(clean []uint32, syls []vedicSyl, strayAnudatta bool, out *[]byte) {
	sPtr := 0
	c := 0
	// The accent of the syllable that ends at c, if the next one does.
	take := func() uint8 {
		if sPtr < len(syls) && syls[sPtr].endIdx == c {
			acc := syls[sPtr].accent
			sPtr++
			return acc
		}
		return VaccNone
	}
	hiatusNext := func() bool { return c < len(clean) && (clean[c] == 'इ' || clean[c] == 'उ') }
	for c < len(clean) {
		r := clean[c]
		if isDevaConsLetter(r) {
			hasNuktaSign := false
			c++
			if c < len(clean) && clean[c] == '\u093C' {
				hasNuktaSign = true
				c++
			}
			emitConsIAST(r, hasNuktaSign, out)
			if c < len(clean) && clean[c] == '्' {
				c++
				continue
			}
			v := VarnaA
			extraMatra := uint32(0)
			if c < len(clean) && isDevaVowelSign(clean[c]) {
				mr := clean[c]
				v = matraVowel(mr)
				if v == VarnaUnknown {
					extraMatra = mr
				}
				c++
			}
			acc := take()
			if extraMatra != 0 {
				switch extraMatra {
				case '\u0946':
					*out = append(*out, "è"...)
				case '\u094A':
					*out = append(*out, "ò"...)
				case '\u0945':
					*out = append(*out, "ê"...)
				case '\u0949':
					*out = append(*out, "ô"...)
				default:
					appendRune(out, rune(extraMatra))
				}
			} else {
				emitAccentedVowel(v, acc, out)
				if v == VarnaA && hiatusNext() {
					*out = append(*out, '-')
				}
			}
			if strayAnudatta && sPtr == len(syls) && c == len(clean) {
				appendRune(out, '\u0952')
			}
			continue
		}
		if isDevaVowelLetter(r) {
			c++
			acc := take()
			switch r {
			case 'ॐ':
				emitAccentedVowel(VarnaO, acc, out)
				*out = append(*out, "ṃ"...)
			case '\u090E':
				*out = append(*out, "è"...)
			case '\u0912':
				*out = append(*out, "ò"...)
			case '\u090D':
				*out = append(*out, "ê"...)
			case '\u0911':
				*out = append(*out, "ô"...)
			default:
				emitAccentedVowel(indepVowel(r), acc, out)
				if r == 'अ' && hiatusNext() {
					*out = append(*out, '-')
				}
			}
			continue
		}
		c++
		switch {
		case r == 'ं' || r == 'ँ':
			*out = append(*out, "ṃ"...)
		case r == 'ः':
			*out = append(*out, "ḥ"...)
		case r == 'ऽ':
			*out = append(*out, '\'')
		case r == '\u1CF5':
			*out = append(*out, "ẖ"...)
		case r == '\u1CF6':
			*out = append(*out, "ḫ"...)
		case r == '\u0970':
			*out = append(*out, "…"...)
		case r >= '०' && r <= '९':
			*out = append(*out, byte(r-'०')+'0')
		case r == '्' || r == '\u093C':
			// Malformed input: a virama or nukta with no consonant before it carries no sound.
		case isDevaVowelSign(r):
			// Orphan mātrā (no consonant before it): read it as its independent vowel.
			if mv := matraVowel(r); mv != VarnaUnknown {
				emitAccentedVowel(mv, VaccNone, out)
			}
		default:
			appendRune(out, rune(r))
		}
	}
}

// RomanizeSanskritIAST converts Devanagari Sanskrit/Vedic UTF-8 to Aufrecht-style Roman IAST, appending to
// out. When resolveYan is true, it also resolves Pāṇini 8.2.4 kṣaipra/yaṇ independent svaritas after udātta.
// On failure it returns false with the message appended to err (out holds what was written before).
func RomanizeSanskritIAST(text string, resolveYan bool, out *[]byte, err *[]byte) bool {
	var nfcBuf []byte

	// Pre-pass: normalize Vedic anusvāra variants and edition-only letters (see roman_prepass.go).
	var normRunes []uint32
	PrepassRomanRunes(NFCOf(text, &nfcBuf), &normRunes)

	segStart := 0
	p := 0
	for p <= len(normRunes) {
		atEnd := p == len(normRunes)
		isBound := !atEnd && (normRunes[p] == '।' || normRunes[p] == '॥' || normRunes[p] == '|' || normRunes[p] == '\n')
		if atEnd || isBound {
			if p > segStart {
				if !romanizeSegment(normRunes[segStart:p], resolveYan, out, err) {
					return false
				}
			}
			if isBound {
				br := normRunes[p]
				if br == '|' {
					if p+1 < len(normRunes) && normRunes[p+1] == '|' {
						appendRune(out, '॥')
						p += 2
						segStart = p
						continue
					}
					appendRune(out, '।')
				} else {
					appendRune(out, rune(br))
				}
			}
			segStart = p + 1
		}
		p++
	}
	return true
}
