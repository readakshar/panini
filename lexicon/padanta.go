// Pada-final sandhi restoration for words printed separately after external sandhi
// (GRETIL-style `ity uktvā`, `tatas te`, `rājann iti`, `vo`), so the verifier can look up the
// pausa form: yaṇ (6.1.77) -y/-v -> -i/-u, ayādi (6.1.78) -āv -> -au, visarga as -s/-ś/-ṣ/-r/-o
// (8.3.34, 8.2.66, 6.1.114) -> -ḥ, jaśtva/ścutva/nasal assimilation (8.2.39, 8.4.40, 8.4.45) -> -t,
// ṅamuṭ doubling (8.3.32) -nn -> -n, and chatva (8.4.63) initial ch- -> ś-.

package lexicon

// The letters of SLP1 are 'A'..'z', a bit each: a test of one is a shift, with no branch to mispredict.
const SlpVowels uint64 = 0x120826201208262

const SlpConsonants uint64 = 0x6df7d9c029f4c9c

func isIn(set uint64, c byte) bool {
	return c>>6 == 1 && (set>>(uint64(c&63)))&1 == 1
}

func isSlpCons(c byte) bool {
	return isIn(SlpConsonants, c)
}

func isSlpVowel(c byte) bool {
	return isIn(SlpVowels, c)
}

func isSlpShortVowel(c byte) bool {
	return c == 'a' || c == 'i' || c == 'u' || c == 'f'
}

// Vowel hiatus or ḥ/ṃ before a vowel inside one word (sandhi always resolves these); such
// strings are never accepted by the analytic (non-attested) paths.
func HasHiatus(w string) bool {
	opens := uint64(0x12082620120a362) // the vowels, H and M
	found := uint64(0)
	before := uint64(0)
	for _, c := range []byte(w) {
		var letter uint64
		if c>>6 == 1 {
			letter = 1
		} else {
			letter = 0
		}
		bit := uint64(c & 63)
		found = found | (before & (SlpVowels >> bit) & letter)
		before = (opens >> bit) & letter
	}
	return found&1 == 1
}

func cand(out *[]byte, ends *[]int, head string, tail string) {
	*out = append(*out, head...)
	*out = append(*out, tail...)
	*ends = append(*ends, len(*out))
}

// Appends the final-restored variants of `w` (not `w` itself).
func finalCandidates(w string, out *[]byte, ends *[]int) {
	n := len(w)
	if n < 2 {
		return
	}
	l := w[n-1]
	p := w[n-2]
	h1 := w[0 : n-1]
	h2 := w[0 : n-2]
	switch l {
	case 'y':
		if isSlpCons(p) {
			cand(out, ends, h1, "i")
			cand(out, ends, h1, "I")
		} else if p == 'A' {
			cand(out, ends, h2, "E")
		} else if p == 'a' {
			cand(out, ends, h2, "e")
		}
	case 'v':
		if isSlpCons(p) {
			cand(out, ends, h1, "u")
			cand(out, ends, h1, "U")
		} else if p == 'A' {
			cand(out, ends, h2, "O")
		} else if p == 'a' {
			cand(out, ends, h2, "o")
		}
	case 'r':
		cand(out, ends, h1, "H")
	case 's', 'S', 'z':
		if p == 'M' {
			cand(out, ends, h2, "n") // tāṃs, rājaṃs, tasmiṃś (8.3.7)
		} else {
			cand(out, ends, h1, "H")
		}
	case 'd', 'c', 'j', 'l':
		cand(out, ends, h1, "t")
	case 'q':
		cand(out, ends, h1, "w")
	case 'g':
		cand(out, ends, h1, "k")
	case 'b':
		cand(out, ends, h1, "p")
	case 'n':
		if p == 'n' {
			cand(out, ends, h1, "")
		} else if p != 'e' {
			// Not -en: a verb in -et written -en alone (dhyāyen) is a misprint of it, since in print the
			// assimilated -n stands joined to the nasal that causes it.
			cand(out, ends, h1, "t")
		}
	case 'Y':
		cand(out, ends, h1, "n")
	case 'N':
		cand(out, ends, h1, "k")
	case 'R':
		if p == 'R' {
			cand(out, ends, h1, "")
		}
	case 'M':
		cand(out, ends, h1, "m")
	case 'o':
		cand(out, ends, h1, "aH")
	case 'A':
		cand(out, ends, w, "H")
	case 'a':
		if n >= 3 {
			cand(out, ends, w, "H")
			cand(out, ends, h1, "e")
		}
	default:
	}
}

// Writes the pausa-form candidates of a separately printed SLP1 pada into `out`, each candidate
// ending at the offset recorded in `ends`.
func PadantaCandidates(w string, out *[]byte, ends *[]int) {
	*out = (*out)[:0]
	*ends = (*ends)[:0]
	finalCandidates(w, out, ends)
	if len(w) > 2 && w[0] == 'C' && w[1] != 'C' {
		// tac chrutvā: initial ch- from ś- after a stop (8.4.63 śaś cho 'ṭi)
		var sForm []byte
		sForm = append(sForm, 'S')
		sForm = append(sForm, w[1:]...)
		sf := string(sForm)
		cand(out, ends, sf, "")
		finalCandidates(sf, out, ends)
	}
}
