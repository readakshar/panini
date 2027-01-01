// Gaṇa formulae (`ttjgg`) matched in place against a scanned pāda ("GGLGGLLGLGG"): nothing is expanded or
// allocated. The last syllable of a pāda is anceps, so it never counts against a formula.

package chandas

func ganaWeights(c byte) string {
	switch c {
	case 'm':
		return "GGG"
	case 'y':
		return "LGG"
	case 'r':
		return "GLG"
	case 's':
		return "LLG"
	case 't':
		return "GGL"
	case 'j':
		return "LGL"
	case 'b':
		return "GLL"
	case 'n':
		return "LLL"
	case 'g':
		return "G"
	case 'l':
		return "L"
	}
	return ""
}

// GanaLen is the number of syllables of a formula.
func GanaLen(formula string) int {
	n := 0
	for i := 0; i < len(formula); i++ {
		n += len(ganaWeights(formula[i]))
	}
	return n
}

// GanaMatch reports whether `pada` has the length and the weights of `formula`.
func GanaMatch(pada, formula string) bool {
	at := 0
	for i := 0; i < len(formula); i++ {
		w := ganaWeights(formula[i])
		if at+len(w) > len(pada) {
			return false
		}
		for k := 0; k < len(w); k++ {
			if pada[at+k] != w[k] && at+k+1 < len(pada) {
				return false
			}
		}
		at += len(w)
	}
	return at == len(pada)
}

// GanaMismatches counts how many syllables of `pada` differ from `formula` (of the same length), and gives the index
// of the first.
func GanaMismatches(pada, formula string) (int, int) {
	bad := 0
	first := -1
	at := 0
	for i := 0; i < len(formula); i++ {
		w := ganaWeights(formula[i])
		for k := 0; k < len(w); k++ {
			if at+k+1 < len(pada) && pada[at+k] != w[k] {
				if bad == 0 {
					first = at + k
				}
				bad++
			}
		}
		at += len(w)
	}
	return bad, first
}

// MatraCount is the mātrās of a pāda or half verse; its last syllable counts as guru.
func MatraCount(s string) int {
	m := 0
	for i := 0; i < len(s); i++ {
		if s[i] == 'G' || i+1 == len(s) {
			m += 2
		} else {
			m++
		}
	}
	return m
}

// RowField is field `k` of a catalog row whose fields `sep` divides ('|' in the catalogs).
func RowField(row string, k int, sep byte) string {
	a := 0
	left := k
	for i := 0; i < len(row); i++ {
		if row[i] != sep {
			continue
		}
		if left == 0 {
			return row[a:i]
		}
		left--
		a = i + 1
	}
	if left == 0 {
		return row[a:]
	}
	return ""
}
