// 8.4.1-2 raṣābhyāṃ no ṇaḥ samānapade, aṭkupvāṅnumvyavāye 'pi: an ending has ṇ for n only after r, ṛ or ṣ in the
// stem, with nothing but vowels, y v h, gutturals, labials and ṃ between (rāmeṇa, but devena).

package lexicon

// What may stand between the r or ṣ and the n.
func letsNatvaPass(c byte) bool {
	if isSlpVowel(c) {
		return true
	}
	switch c {
	case 'k', 'K', 'g', 'G', 'N', 'p', 'P', 'b', 'B', 'm', 'y', 'v', 'h', 'M':
		return true
	default:
		return false
	}
}

// Whether `head`, what stands before an ending, turns the n of that ending into ṇ.
func causesNatva(head string) bool {
	i := len(head)
	for i > 0 {
		i -= 1
		switch head[i] {
		case 'f', 'F', 'r', 'z':
			return true
		default:
			if !letsNatvaPass(head[i]) {
				return false
			}
		}
	}
	return false
}

// Whether the declension ending `e` of `w` has the ṇ its stem calls for, if it has one. Every ṇ of SUP_ENDS is
// its second letter. The cases of a stem in -man that drop its a (6.4.134 allopo 'naḥ: nāmn-ā) have a vowel before
// the m (6.4.137 na saṃyogād vamantāt: karmaṇ-ā).
func natvaHolds(w string, e string) bool {
	if len(e) > 2 && e[0] == 'm' && e[1] == 'n' {
		return isSlpVowel(w[len(w)-len(e)-1])
	}
	return len(e) < 3 || e[1] != 'R' || e[0] == 'F' || causesNatva(w[0:len(w)-len(e)])
}
