// Verbal-stem tests shared by the ending classifier: is a base (word minus personal ending) a
// known dhātu stem once its upasargas and past-tense augment are taken off?

package lexicon

import "strings"

// Vowel-initial remainder of a yaṇ-changed upasarga keeps its own vowel (aBy-agacCat), so those
// surfaces strip to the rest unchanged.
func isYanSurface(u string) bool {
	l := u[len(u)-1]
	return len(u) >= 2 && (l == 'y' || l == 'v')
}

// Verb base under up to `depth` upasargas (Bav, anuBav, samupagacC).
func (lx *Lexicon) isPrefixedVerbBase(b string, depth int) bool {
	if len(b) < 2 {
		return false
	}
	if lx.isVerbBase(b) {
		return true
	}
	if depth == 0 {
		return false
	}
	var c []byte
	fb := int(b[0])
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if len(b) < len(u)+2 || !strings.HasPrefix(b, u) || !upasargaJoins(u, b[len(u):]) {
			continue
		}
		rest := b[len(u):]
		rs := UpaRestores[i]
		if len(rs) == 0 || isYanSurface(u) {
			if lx.isPrefixedVerbBase(rest, depth-1) {
				return true
			}
		} else if rs[0] != '+' {
			for k := 0; k < len(rs); k++ {
				c = c[:0]
				c = append(c, rs[k])
				c = append(c, rest...)
				if lx.isVerbBase(string(c)) {
					return true
				}
			}
		}
	}
	return false
}

// Augmented verb base, with the augment at the front or after upasargas (6.4.71 luṅlaṅlṛṅkṣv aḍ
// udāttaḥ): agacC, upAgacC (upa + a), pratyagacC, EcC (A + icC).
func (lx *Lexicon) isAugmentedBase(b string, depth int) bool {
	if len(b) < 3 {
		return false
	}
	var c []byte
	f := b[0]
	if f == 'a' && lx.isVerbBase(b[1:]) {
		return true
	}
	var alts string
	if f == 'A' {
		alts = "aA"
	} else if f == 'E' {
		alts = "iIe"
	} else if f == 'O' {
		alts = "uUo"
	} else {
		alts = ""
	}
	for k := 0; k < len(alts); k++ {
		c = c[:0]
		c = append(c, alts[k])
		c = append(c, b[1:]...)
		if lx.isVerbBase(string(c)) {
			return true
		}
	}
	if depth == 0 {
		return false
	}
	fb := int(f)
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if len(b) < len(u)+2 || !strings.HasPrefix(b, u) || !upasargaJoins(u, b[len(u):]) {
			continue
		}
		rest := b[len(u):]
		rs := UpaRestores[i]
		if len(rs) > 0 && rs[0] == '+' {
			if lx.isVerbBase(rest) {
				return true
			}
		} else if len(rs) == 0 || isYanSurface(u) {
			if lx.isAugmentedBase(rest, depth-1) {
				return true
			}
		}
	}
	return false
}

// The remainder of `w` after 0..depth upasargas is one of `list`.
func (lx *Lexicon) isPrefixedMember(w string, list []string, depth int) bool {
	for i := 0; i < len(list); i++ {
		if w == list[i] {
			return true
		}
	}
	if depth == 0 || len(w) < 4 {
		return false
	}
	fb := int(w[0])
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if len(w) <= len(u)+2 || !strings.HasPrefix(w, u) {
			continue
		}
		if len(UpaRestores[i]) == 0 || isYanSurface(u) {
			if lx.isPrefixedMember(w[len(u):], list, depth-1) {
				return true
			}
		}
	}
	return false
}

func isVoiceless(c byte) bool {
	switch c {
	case 'k', 'K', 'c', 'C', 'w', 'W', 't', 'T', 'p', 'P', 'S', 'z', 's':
		return true
	default:
		return false
	}
}

// Whether `rest` begins with the upasarga ni, and not with nis: behind pra it is ṇi (8.4.17 ner gadanadapatapada-), so that
// pranitiṣṭhati is a misprint of prati-.
func beginsWithNi(rest string) bool {
	if len(rest) < 5 || rest[0] != 'n' || rest[1] != 'i' {
		return false
	}
	switch rest[2] {
	case 'r', 'n':
		return false
	case 'S':
		return rest[3] != 'c' && rest[3] != 'C'
	case 's':
		return rest[3] != 't'
	case 'z':
		return rest[3] != 'k' && rest[3] != 'p' && rest[3] != 'P'
	default:
		return true
	}
}

// Whether an upasarga ending in a consonant has the final its sandhi with `rest` gives it (8.2.66, 8.3.15, 8.3.34,
// 8.3.41, 8.4.55): nir- and dur- before vowels and voiced sounds, nis- niś- niṣ- before voiceless ones; ut- before
// voiceless, ud- before voiced.
func upasargaJoins(u string, rest string) bool {
	if !gatiJoins(u, rest) || (u == "pra" && beginsWithNi(rest)) {
		return false
	}
	voiceless := isVoiceless(rest[0])
	switch u[len(u)-1] {
	case 'r':
		return !voiceless && rest[0] != 'r'
	case 's':
		return voiceless
	case 'S':
		return rest[0] == 'c' || rest[0] == 'C' || rest[0] == 'S'
	case 'z':
		return voiceless
	case 't':
		return voiceless
	case 'd':
		return !voiceless
	case 'c':
		return rest[0] == 'c' || rest[0] == 'C'
	case 'j':
		return rest[0] == 'j' || rest[0] == 'J'
	case 'l':
		return rest[0] == 'l'
	default:
		return true
	}
}
