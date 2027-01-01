// Gerunds under an upasarga (7.1.37 samāse 'nañpūrve ktvo lyap: saṃbhūya, not *saṃbhūtvā). A word in -tvā that
// begins like an upasarga breaks the rule only if a gerund of a known root is left once the upasargas are off.

package lexicon

import "strings"

type GerundShape uint8

const (
	GerundShapeNone     GerundShape = iota // not a gerund in -tvā that begins like an upasarga
	GerundShapeSound                       // it only looks so: suptvā, an-uktvā, samyak + kṛtvā, the feminine nis-tattvā
	GerundShapePrefixed                    // upasargas and the gerund of a known root
	GerundShapeDoubtful                    // the remainder is no gerund the lexicon derives
)

const MaxGerundBytes = 14 // a longer token is several words run together (upādhyāyāc chrutvā)

// Whether `w` begins with the upasarga surface `u`. sū- is left out: su + u- is nominal, and sūdayitvā is the
// causative of sūd.
func isVerbalUpasarga(w string, u string) bool {
	return strings.HasPrefix(w, u) && u != "sU" && !isGati(u)
}

func (lx *Lexicon) beginsWithUpasarga(w string) bool {
	fb := int(w[0])
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if len(w) <= len(u)+2 || !isVerbalUpasarga(w, u) {
			continue
		}
		// One letter is weak evidence (ādityebhyas tvā); e- and o- hide ā with the root vowel.
		if len(u) > 1 || (u[0] == 'A' && len(w) <= 10) {
			return true
		}
	}
	return false
}

// Gerund of a root: a listed one, or root + -tvā, -itvā, -ayitvā.
func (lx *Lexicon) isSimpleGerund(w string) bool {
	if len(w) < 5 || (!strings.HasSuffix(w, "tvA") && !strings.HasSuffix(w, "wvA")) {
		return false
	}
	return lx.VerbForms.Has(w) || lx.IsStem(w) || lx.isKrt(w) || lx.isCausativeGerund(w)
}

// -ayitvā on the strengthened grade of a root (3.1.26 hetumati ca), whose initial an upasarga before it may have
// changed: vi-ṣādayitvā from sad (8.3.65), ut-thāpayitvā from sthā (8.4.61).
func (lx *Lexicon) isCausativeGerund(w string) bool {
	if len(w) < 9 || !strings.HasSuffix(w, "ayitvA") {
		return false
	}
	root := w[:len(w)-6]
	if lx.isDegradedRoot(root) {
		return true
	}
	if root[0] != 'z' && root[0] != 'T' {
		return false
	}
	var c []byte
	c = append(c, 's')
	c = append(c, func() string {
		if root[0] == 'z' {
			return root[1:]
		} else {
			return root
		}
	}()...)
	return lx.isDegradedRoot(string(c))
}

// `w` is one to `depth` upasargas in their sandhi shapes before a simple gerund.
func (lx *Lexicon) isPrefixedGerund(w string, depth int) bool {
	if len(w) < 6 {
		return false
	}
	var c []byte
	fb := int(w[0])
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if len(w) < len(u)+4 || !isVerbalUpasarga(w, u) {
			continue
		}
		rest := w[len(u):]
		vowels := UpaRestores[i]
		if len(vowels) == 0 || isYanSurface(u) {
			if lx.isSimpleGerund(rest) || (depth > 1 && lx.isPrefixedGerund(rest, depth-1)) {
				return true
			}
			continue
		}
		for _, v := range []byte(vowels) {
			if v == '+' { // hides a past-tense augment
				continue
			}
			c = c[:0]
			c = append(c, v)
			c = append(c, rest...)
			if lx.isSimpleGerund(string(c)) {
				return true
			}
		}
	}
	return false
}

// Nothing but upasargas.
func (lx *Lexicon) isUpasargaChain(w string, depth int) bool {
	if len(w) == 0 {
		return true
	}
	if depth == 0 {
		return false
	}
	fb := int(w[0])
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		if strings.HasPrefix(w, UpaSurfaces[i]) && lx.isUpasargaChain(w[len(UpaSurfaces[i]):], depth-1) {
			return true
		}
	}
	return false
}

// What stands before the longest simple gerund that ends `w`: nothing but upasargas (Prefixed), or a noun or
// adverb printed together with it (Sound: vidhivat kṛtvā, vyāsaṃ natvā). None if neither is found.
func (lx *Lexicon) beforeGerund(w string) GerundShape {
	var c []byte
	for k := 1; k < len(w)-4; k++ {
		if !lx.isSimpleGerund(w[k:]) {
			continue
		}
		left := w[:k]
		isChain := lx.isUpasargaChain(left, 3)
		if len(left) >= 3 && (left[k-1] == 'n' || left[k-1] == 'Y' || left[k-1] == 'N') {
			// -m assimilated to the gerund (8.4.58-59): vyāsan natvā, though vi-ā-san also spells upasargas.
			c = c[:0]
			c = append(c, left[:k-1]...)
			c = append(c, 'm')
			if (!isChain || len(left) >= 6) && lx.IsKnownForm(string(c)) {
				return GerundShapeSound
			}
		}
		if left == "su" { // 1.4.94 suḥ pūjāyām: no upasarga (sunutvā, having praised well)
			return GerundShapeSound
		}
		if isChain {
			return GerundShapePrefixed
		}
		if len(left) >= 3 && (lx.IsKnownForm(left) || lx.IsKnownPadaFinal(left)) {
			return GerundShapeSound
		}
	}
	return GerundShapeNone
}

func (lx *Lexicon) GerundShape(w string) GerundShape {
	if (!strings.HasSuffix(w, "tvA") && !strings.HasSuffix(w, "wvA")) || len(w) > MaxGerundBytes {
		return GerundShapeNone
	}
	// -s or -n + the pronoun tvā (ādityebhyas tvā).
	if strings.HasSuffix(w, "stvA") || strings.HasSuffix(w, "ntvA") || !lx.beginsWithUpasarga(w) {
		return GerundShapeNone
	}
	if lx.VerbForms.Has(w) {
		return GerundShapeSound
	}
	bare := afterNegative(w)
	if len(bare) > 0 && lx.isSimpleGerund(bare) {
		return GerundShapeSound
	}
	if strings.HasSuffix(w, "tattvA") || strings.HasSuffix(w, "sattvA") {
		return GerundShapeSound
	}
	// A noun in -t + the pronoun tvā: vidyut tvā.
	if strings.HasSuffix(w, "ttvA") && lx.IsStem(w[:len(w)-3]) {
		return GerundShapeSound
	}
	before := lx.beforeGerund(w)
	if before != GerundShapeNone {
		return before
	}
	if lx.isPrefixedGerund(w, 3) { // the upasarga has run into the root vowel: prāptvā
		return GerundShapePrefixed
	}
	if lx.isKrt(w) {
		return GerundShapeSound
	} else {
		return GerundShapeDoubtful
	}
}
