// The spelling in which the lattice reads a token of the Veda. The editions write a few sounds with letters of their own,
// which no table has and which stand for nothing but the common spelling: a token is read, and shown, in that one.
//
//   - 'numatiḥ for anumatiḥ, where the a- ran into the word before the token (6.1.109);
//   - ṣu, ṣma, ṇaḥ for su, sma, naḥ, behind an i, u or r of the word before the token (8.3.105-107, 8.4.27);
//   - acha and gachati for accha and gacchati (6.1.73 che ca), as the Ṛgveda is printed;
//   - an anusvāra before a sibilant, h or a semivowel, in the token or after it, as a nasal vowel: adṛm̐hat, tam̐; or as a nasal semivowel, whose sign
//     stands behind its vowel: savvam̐tsaraḥ (8.4.58).

package lexicon

const NasalSign byte = '~'

func isNasalizedSemivowel(w string, i int) bool {
	return i+3 < len(w) && (w[i] == 'v' || w[i] == 'y' || w[i] == 'l') && w[i+1] == w[i] && isSlpVowel(w[i+2]) && w[i+3] == NasalSign
}

// Whether the first letter of `w` is no dental: only ṣaṣ and its kin begin so (6.1.64 dhātvādeḥ ṣaḥ saḥ).
func beginsInCerebral(w string) bool {
	return w[0] == 'z' && len(w) >= 3 && (w[1] == 'a' || w[1] == 'o') && (w[2] == 'w' || w[2] == 'q' || w[2] == 'z' || w[2] == 'R' || w[2] == 'L')
}

// Writes that spelling of `w` to `out` and returns true, or returns false where it is the one `w` has.
func RespellVeda(w string, out *[]byte) bool {
	*out = (*out)[:0]
	changed := false
	i := 0
	for i < len(w) {
		c := w[i]
		var next byte
		if i+1 < len(w) {
			next = w[i+1]
		} else {
			next = 0
		}
		if i == 0 && c == '\'' && len(w) > 2 && isSlpCons(next) {
			*out = append(*out, 'a')
			changed = true
		} else if i == 0 && isCerebralized(w) && !beginsInCerebral(w) {
			restoreDental(w[0:2], out)
			changed = true
			i = 2
			continue
		} else if i > 0 && c == '\'' && isSlpShortVowel(w[i-1]) && isSlpCons(next) {
			changed = true // a mark of accent
		} else if i > 0 && c == 'C' && (w[i-1] == 'a' || w[i-1] == 'i' || w[i-1] == 'u' || w[i-1] == 'f') {
			*out = append(*out, "cC"...)
			changed = true
		} else if i > 0 && c == NasalSign && next != 'l' && (next == 0 && isSlpShortVowel(w[i-1]) || isSlpCons(next) && (next != 'r' || w[i-1] == 'a')) {
			*out = append(*out, 'M')
			changed = true
		} else if i > 0 && isSlpVowel(w[i-1]) && isNasalizedSemivowel(w, i) {
			*out = append(*out, 'M')
			*out = append(*out, w[i+1:i+3]...)
			i += 4
			changed = true
			continue
		} else {
			*out = append(*out, c)
		}
		i += 1
	}
	return changed
}
