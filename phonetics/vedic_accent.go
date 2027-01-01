// Vedic accent state machines (Ṛgveda, Weber Vājasaneyi Saṃhitā, Benfey Sāmaveda)
// for deriving Aufrecht-style Roman IAST accents (acute = udātta, grave = independent svarita).

package phonetics

import (
	"fmt"
	"slices"
)

// Derived syllable accents.
const (
	VaccNone  uint8 = 0
	VaccAcute uint8 = 1
	VaccGrave uint8 = 2
)

type vedicSyl struct {
	endIdx     int   // rune index right after this syllable's vowel in the clean runes
	flags      uint8 // bit 0: anudatta, bit 1: svarita, bit 2: yajur_svarita (1CD6), bit 3: yajur_aggravated (1CD5)
	kampa      bool
	hasYanConj bool // true if onset has C + virama + य/व (for optional Pāṇini 8.2.4 kṣaipra svarita recovery)
	svStart    int  // slice into the sv marks buffer (ASCII '1','2','3','u','k','r')
	svLen      int
	accent     uint8 // VaccNone / VaccAcute / VaccGrave
}

func isRigTone(r uint32) bool {
	return r == '\u0952' || r == '\u0951' || r == '\u1CD6' || r == '\u1CD5'
}

// The flag bit of a Rigveda / Yajurveda tone mark.
func rigFlag(r uint32) uint8 {
	switch r {
	case '\u0952':
		return 1
	case '\u0951':
		return 2
	case '\u1CD6':
		return 4
	case '\u1CD5':
		return 8
	}
	return 0
}

func samavedaChar(r uint32) byte {
	switch r {
	case '\uA8E1':
		return '1'
	case '\uA8E2':
		return '2'
	case '\uA8E3':
		return '3'
	case '\uA8EB':
		return 'u'
	case '\uA8EC':
		return 'k'
	case '\uA8EF':
		return 'r'
	}
	return 0
}

func isSamavedaAny(r uint32) bool {
	return r >= '\uA8E0' && r <= '\uA8F1'
}

func isAnyVedicMark(r uint32) bool {
	if r == '\u1CF5' || r == '\u1CF6' {
		return false
	}
	return (r >= '\u0951' && r <= '\u0954') || (r >= '\u1CD0' && r <= '\u1CF9') || (r >= '\uA8E0' && r <= '\uA8F1')
}

func isSyllableRuneForPluta(r uint32) bool {
	return (r >= '\u0900' && r <= '\u0963') || (r >= '\u0971' && r <= '\u097F') || (r >= '\u1CD0' && r <= '\u1CFF') || (r >= '\uA8E0' && r <= '\uA8FF')
}

func isDevaVowelLetter(r uint32) bool {
	return (r >= '\u0904' && r <= '\u0914') || r == '\u0950' || r == '\u0960' || r == '\u0961' || (r >= '\u0972' && r <= '\u0977')
}

func isDevaConsLetter(r uint32) bool {
	return (r >= '\u0915' && r <= '\u0939') || (r >= '\u0958' && r <= '\u095F') || (r >= '\u0978' && r <= '\u097F')
}

func isDevaVowelSign(r uint32) bool {
	return r == '\u093A' || r == '\u093B' || (r >= '\u093E' && r <= '\u094C') || r == '\u094E' || r == '\u094F' || (r >= '\u0955' && r <= '\u0957') || r == '\u0962' || r == '\u0963'
}

func isVedicNasalVariant(r uint32) bool {
	return (r >= '\u1CE9' && r <= '\u1CEC') || (r >= '\u1CEE' && r <= '\u1CF1') || r == '\uA8F2' || r == '\uA8F3'
}

func deriveRigvedaAccents(syls []vedicSyl, resolveYan bool) {
	// state: 0 = low (start or after anudātta), 1 = high (after udātta), 2 = pracaya (after svarita)
	state := 0
	for i := range syls {
		f := syls[i].flags
		hasAnu := f&1 != 0
		hasSva := f&2 != 0
		hasYsv := f&4 != 0
		hasYag := f&8 != 0
		switch {
		case syls[i].kampa || (hasAnu && hasSva && f&12 == 0) || hasYag:
			syls[i].accent = VaccGrave
			state = 0
		case hasYsv:
			syls[i].accent = VaccGrave
			state = 2
		case hasSva:
			if state == 1 {
				// Dependent svarita after udātta, UNLESS optional Pāṇini 8.2.4 yaṇ-sandhi recovery is enabled
				if resolveYan && syls[i].hasYanConj {
					syls[i].accent = VaccGrave
				} else {
					syls[i].accent = VaccNone
				}
			} else {
				syls[i].accent = VaccGrave
			}
			state = 2
		case hasAnu:
			state = 0
		case state == 0 || state == 1:
			syls[i].accent = VaccAcute
			state = 1
		}
	}
}

// Token codes for Sāmaveda notation: 1="1", 2="2", 3="2u", 4="2r", 5="3", 6="3k", 7="12r"
func parseSamavedaTokens(s []byte, out *[]uint8) bool {
	*out = (*out)[:0]
	i := 0
	for i < len(s) {
		var next byte
		if i+1 < len(s) {
			next = s[i+1]
		}
		switch s[i] {
		case '1':
			if i+2 < len(s) && s[i+1] == '2' && s[i+2] == 'r' {
				*out = append(*out, 7)
				i += 3
			} else {
				*out = append(*out, 1)
				i++
			}
		case '2':
			switch next {
			case 'u':
				*out = append(*out, 3)
				i += 2
			case 'r':
				*out = append(*out, 4)
				i += 2
			default:
				*out = append(*out, 2)
				i++
			}
		case '3':
			if next == 'k' {
				*out = append(*out, 6)
				i += 2
			} else {
				*out = append(*out, 5)
				i++
			}
		default:
			return false
		}
	}
	return true
}

func deriveSamavedaAccents(syls []vedicSyl, svBuf []byte, err *[]byte) bool {
	var firstTok, toks []uint8

	high := false
	last := -1

	for i := range syls {
		mstr := svBuf[syls[i].svStart : syls[i].svStart+syls[i].svLen]
		if !parseSamavedaTokens(mstr, &toks) {
			*err = fmt.Appendf(*err, "Sāmaveda notation '%s' has no Roman form yet", mstr)
			return false
		}
		ft := uint8(0)
		if len(toks) > 0 {
			ft = toks[0]
		}
		firstTok = append(firstTok, ft)

		switch {
		case syls[i].kampa:
			syls[i].accent = VaccGrave
			high = false
		case len(toks) == 0:
			if high {
				syls[i].accent = VaccAcute
			}
		case ft == 7:
			// 12r: Benfey's single-syllable Sāmaveda kampa (independent svarita)
			syls[i].accent = VaccGrave
			high = false
		case ft == 1 || ft == 3:
			// 1 or 2u
			syls[i].accent = VaccAcute
			high = true
		case ft == 2:
			// 2
			if high {
				syls[i].accent = VaccNone
			} else {
				syls[i].accent = VaccAcute
			}
			high = false
		case ft == 4:
			// 2r
			if i == 0 || (last >= 0 && firstTok[last] == 6) {
				syls[i].accent = VaccGrave
			} else if last >= 0 && syls[last].accent == VaccAcute {
				for u := last + 1; u < i; u++ {
					syls[u].accent = VaccAcute
				}
			}
			high = false
		default:
			// 3 or 3k
			high = false
		}
		for k := 1; k < len(toks); k++ {
			high = toks[k] == 1 || toks[k] == 3
		}
		if len(toks) > 0 || syls[i].kampa {
			last = i
		}
	}
	return true
}

// ExtractVedicPitches appends per-syllable Vedic pitch states for TTS conditioning & Reader Chanting
// Overlay: 0 = neutral/pracaya, 1 = udatta (high), 2 = svarita (falling), 3 = anudatta (low).
func ExtractVedicPitches(text string, resolveYan bool, out *[]byte) {
	var runes []uint32
	PushRunes(text, &runes)
	segStart := 0
	for p := 0; p <= len(runes); p++ {
		atEnd := p == len(runes)
		isBound := !atEnd && (runes[p] == '।' || runes[p] == '॥' || runes[p] == '|' || runes[p] == '\n')
		if atEnd || isBound {
			if p > segStart {
				extractSegPitches(runes[segStart:p], resolveYan, out)
			}
			segStart = p + 1
		}
	}
}

// The syllables of seg, a line of a text, with their marks and the accents these stand for. False where it has no
// marks, or those of two notations.
func deriveAccents(seg []uint32, resolveYan bool, out *[]vedicSyl) bool {
	hasRig := slices.ContainsFunc(seg, isRigTone)
	hasSv := slices.ContainsFunc(seg, isSamavedaAny)
	var svBuf []byte
	afterVirama := false
	i := 0
	for i < len(seg) {
		r := seg[i]
		if isRigTone(r) && len(*out) > 0 {
			(*out)[len(*out)-1].flags |= rigFlag(r)
			i++
			continue
		}
		if svc := samavedaChar(r); svc != 0 && len(*out) > 0 {
			syl := &(*out)[len(*out)-1]
			if syl.svLen == 0 {
				syl.svStart = len(svBuf)
			}
			svBuf = append(svBuf, svc)
			syl.svLen++
			i++
			continue
		}
		i++
		if isDevaConsLetter(r) {
			isYan := afterVirama && (r == 'य' || r == 'व')
			if i < len(seg) && seg[i] == '\u093C' {
				i++
			}
			if i < len(seg) && seg[i] == '्' {
				i++
				afterVirama = true
				continue
			}
			if i < len(seg) && isDevaVowelSign(seg[i]) {
				i++
			}
			*out = append(*out, vedicSyl{hasYanConj: isYan})
			afterVirama = false
		} else if isDevaVowelLetter(r) {
			*out = append(*out, vedicSyl{})
			afterVirama = false
		} else {
			afterVirama = false
		}
	}
	if hasRig == hasSv || len(*out) == 0 {
		return false
	}
	if hasRig {
		deriveRigvedaAccents(*out, resolveYan)
		return true
	}
	var err []byte
	return deriveSamavedaAccents(*out, svBuf, &err)
}

func extractSegPitches(seg []uint32, resolveYan bool, out *[]byte) {
	var syls []vedicSyl
	deriveAccents(seg, resolveYan, &syls)
	for _, s := range syls {
		switch {
		case s.accent == VaccAcute:
			*out = append(*out, 1)
		case s.accent == VaccGrave || s.flags&2 != 0:
			*out = append(*out, 2)
		case s.flags&1 != 0:
			*out = append(*out, 3)
		default:
			*out = append(*out, 0)
		}
	}
}
