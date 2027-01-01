// Spellings of 19th-century print that hide an otherwise regular word from the lexicon.

package lexicon

// Undoes 19th-century doubling after r (8.4.46 aco rahābhyāṃ dve: धर्म्म, अर्द्ध, निर्ज्जित). False if there is none.
func UndoubleRepha(w string, out *[]byte) bool {
	*out = (*out)[:0]
	changed := false
	i := 0
	for i < len(w) {
		*out = append(*out, w[i])
		if w[i] == 'r' && i+2 < len(w) && isSlpCons(w[i+1]) {
			a := w[i+1]
			b := w[i+2]
			if a == b || (aspirateOf(a) == b && b != 0) {
				changed = true
				i += 2
				continue
			}
		}
		i += 1
	}
	return changed
}

func HasDoubledYa(w string) bool {
	for i := 2; i < len(w); i++ {
		if w[i] == 'y' && w[i-1] == 'y' && w[i-2] == 'r' {
			return true
		}
	}
	return false
}

func aspirateOf(c byte) byte {
	switch c {
	case 'k':
		return 'K'
	case 'g':
		return 'G'
	case 'c':
		return 'C'
	case 'j':
		return 'J'
	case 'w':
		return 'W'
	case 'q':
		return 'Q'
	case 't':
		return 'T'
	case 'd':
		return 'D'
	case 'p':
		return 'P'
	case 'b':
		return 'B'
	default:
		return 0
	}
}

func DropFirst(w *[]byte) {
	for i := 1; i < len(*w); i++ {
		(*w)[i-1] = (*w)[i]
	}
	*w = (*w)[:len(*w)-1]
}

// The sandhi final of the pada before, printed at the head of this one (र्द्रक्ष्यसि, श्चकित, स्तत्परं after
// a line break): r, or a sibilant/c homorganic with the next consonant, cannot begin a word there.
func HasCarriedSandhi(w string) bool {
	if len(w) < 5 || !isSlpCons(w[1]) {
		return false
	}
	switch w[0] {
	case 'r':
		return true
	case 'S', 'c':
		return w[1] == 'c' || w[1] == 'C'
	case 's':
		return w[1] == 't' || w[1] == 'T'
	case 'z':
		return w[1] == 'w' || w[1] == 'W'
	default:
		return false
	}
}

func classNasal(c byte) byte {
	switch c {
	case 'k', 'K', 'g', 'G':
		return 'N'
	case 'c', 'C', 'j', 'J':
		return 'Y'
	case 'w', 'W', 'q', 'Q':
		return 'R'
	case 't', 'T', 'd', 'D':
		return 'n'
	case 'p', 'P', 'b', 'B':
		return 'm'
	default:
		return 0
	}
}

// Anusvāra vs. homorganic nasal (8.4.58-59): writes `w` with every pre-stop nasal flipped (M -> class nasal, class nasal -> M); false if none.
func swapNasals(w string, out *[]byte) bool {
	*out = (*out)[:0]
	changed := false
	for i := 0; i < len(w); i++ {
		c := w[i]
		var nxt byte
		if i+1 < len(w) {
			nxt = w[i+1]
		} else {
			nxt = 0
		}
		cn := classNasal(nxt)
		if cn != 0 && c == 'M' {
			*out = append(*out, cn)
			changed = true
		} else if cn != 0 && c == cn {
			*out = append(*out, 'M')
			changed = true
		} else {
			*out = append(*out, c)
		}
	}
	return changed
}

const MaxBaSites = 5 // letters v of one word that may stand for b, which bounds its spellings at 31

// How many letters of `w` may stand for b in a Bengali print, or 0 if they are too many to try together.
func BaSites(w string) int {
	n := 0
	for i := 0; i < len(w); i++ {
		if w[i] == 'v' {
			n += 1
		}
	}
	if n <= MaxBaSites {
		return n
	} else {
		return 0
	}
}

// Bengali presses print one letter for v and b (--print=bengali: वाह्य for bāhya, शव्द for śabda). Writes `w` with b
// for each v whose bit is set in `sites`, the first v being bit 0.
func PrintBaForVa(w string, sites int, out *[]byte) {
	*out = (*out)[:0]
	*out = append(*out, w...)
	k := 0
	for i := 0; i < len(w); i++ {
		if w[i] != 'v' {
			continue
		}
		if (sites>>k)&1 == 1 {
			(*out)[i] = 'b'
		}
		k += 1
	}
}
