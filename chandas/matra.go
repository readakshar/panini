// Mātrā metres, read on the danda-delimited halves of a verse: the Āryā family, the Vaitālīya family and the
// Mātrāsamaka class. A total of mātrās is not evidence (any Triṣṭubh half has about thirty): each reading needs
// the gaṇa structure the treatises prescribe. The last syllable of a half counts as guru.

package chandas

// Four-mātrā gaṇas as weights read into bits after a leading 1 (guru 1, laghu 0).
const (
	lgl  = 0b1010
	llll = 0b10000
)

// The four-mātrā gaṇa of `h` that starts at syllable `i`, and the syllable after it; gaṇa 0 where a guru
// straddles its end or the half stops short.
func nextGana(h string, i int) (int, int) {
	code := 1
	matras := 0
	j := i
	for j < len(h) && matras < 4 {
		guru := h[j] == 'G' || j+1 == len(h)
		code *= 2
		if guru {
			code++
			matras += 2
		} else {
			matras++
		}
		j++
	}
	if matras != 4 {
		code = 0
	}
	return code, j
}

// Reads `count` gaṇas of an Āryā half from its beginning: no odd one is LGL, and the sixth is LGL or LLLL.
// Returns the syllable after them, or -1.
func aryaGanas(h string, count int) int {
	at := 0
	for k := range count {
		g, next := nextGana(h, at)
		if g == 0 || (k%2 == 0 && g == lgl) || (k == 5 && g != lgl && g != llll) {
			return -1
		}
		at = next
	}
	return at
}

// 30 mātrās: seven gaṇas and a guru.
func isAryaLong(h string) bool {
	return aryaGanas(h, 7) == len(h)-1
}

// 27 mātrās: five gaṇas, a laghu for the sixth, one gaṇa and a guru.
func isAryaShort(h string) bool {
	at := aryaGanas(h, 5)
	if at < 0 || at+1 >= len(h) || h[at] != 'L' {
		return false
	}
	g, next := nextGana(h, at+1)
	return g != 0 && g != lgl && next == len(h)-1
}

// 32 mātrās: the first half of an Āryā and one more guru (Chandomañjarī 6.21 ante 'dhikaguru).
func isAryagitiHalf(h string) bool {
	at := aryaGanas(h, 7)
	return at >= 0 && at == len(h)-2 && h[at] == 'G'
}

func endsWithWeights(pada, tail string) bool {
	if len(pada) <= len(tail) {
		return false
	}
	a := len(pada) - len(tail)
	for k := 0; k < len(tail)-1; k++ {
		if pada[a+k] != tail[k] {
			return false
		}
	}
	return true
}

// Where the opening of a Vaitālīya pāda, all before its cadence, lets an even mātrā join the next one in a guru: 0
// if nowhere, 2 or 4 for the second or fourth mātrā alone, else -1.
func joinedMatra(opening string) int {
	matras := 0
	joined := 0
	for k := 0; k < len(opening); k++ {
		if opening[k] == 'G' && matras%2 == 1 {
			if joined != 0 || matras > 3 {
				return -1
			}
			joined = matras + 1
		}
		if opening[k] == 'G' {
			matras += 2
		} else {
			matras++
		}
	}
	return joined
}

var vaitaliya = [...]string{"Vaitālīya", "Dakṣiṇāntikā", "Udīcyavṛtti", "Prācyavṛtti", "Pravṛttaka", "Aupacchandasika", "Āpātalikā"}

// Index into vaitaliya of a pair of openings, or -1. No even mātrā joins the next, and the eight mātrās of the even
// pāda are not all laghus (Chandomañjarī 6.23); the varieties of Vṛttaratnākara 2.15-18 prescribe the join.
func variety(odd, even string) int {
	if len(even) == 8 {
		return -1
	}
	a := joinedMatra(odd)
	b := joinedMatra(even)
	if a == 0 {
		switch b {
		case 0:
			return 0
		case 4:
			return 3
		}
		return -1
	}
	if a != 2 {
		return -1
	}
	switch b {
	case 2:
		return 1
	case 0:
		return 2
	case 4:
		return 4
	}
	return -1
}

// The variety of an odd and an even pāda of the given mātrās, each closed by `tail`, or -1.
func vaitaliyaHalf(h, tail string, odd, even int) int {
	matras := 0
	for k := 0; k < len(h)-1; k++ {
		if h[k] == 'G' {
			matras += 2
		} else {
			matras++
		}
		// Mātrās of the pāda h[:k+1], whose last syllable counts as guru.
		m := matras
		if h[k] != 'G' {
			m = matras + 1
		}
		if m > odd {
			return -1
		}
		if m == odd && endsWithWeights(h[:k+1], tail) && endsWithWeights(h[k+1:], tail) && MatraCount(h[k+1:]) == even {
			return variety(h[:k+1-len(tail)], h[k+1:len(h)-len(tail)])
		}
	}
	return -1
}

// Index into vaitaliya of the metre of a half verse, or -1.
func vaitaliyaOf(h string) int {
	v := vaitaliyaHalf(h, "GLGLG", 14, 16)
	if v >= 0 {
		return v
	}
	if vaitaliyaHalf(h, "GLGLGG", 16, 18) == 0 {
		return 5
	}
	if vaitaliyaHalf(h, "GLLGG", 14, 16) == 0 {
		return 6
	}
	return -1
}

// Bounds in syllables on a half verse of these metres.
func isMatraLength(h string) bool {
	return len(h) >= 10 && len(h) <= 34
}

// MatchMatraVerse reads a verse of two halves, `a` and `b`.
func MatchMatraVerse(m *MeterMatch, a, b string) bool {
	if !isMatraLength(a) || !isMatraLength(b) {
		return false
	}
	v := vaitaliyaOf(a)
	if v >= 0 && vaitaliyaOf(b) == v {
		m.Name = vaitaliya[v]
		m.Mark(MeterKindMatra, true)
		return true
	}
	longA := isAryaLong(a)
	shortA := !longA && isAryaShort(a)
	if longA || shortA {
		longB := isAryaLong(b)
		if longB || isAryaShort(b) {
			var name string
			switch {
			case longA && longB:
				name = "Gīti"
			case longA:
				name = "Āryā"
			case longB:
				name = "Udgīti"
			default:
				name = "Upagīti"
			}
			m.Name = name
			m.Mark(MeterKindMatra, true)
			return true
		}
	}
	if isAryagitiHalf(a) && isAryagitiHalf(b) {
		m.Name = "Āryāgīti"
		m.Mark(MeterKindMatra, true)
		return true
	}
	return false
}

// MatchMatraHalf reads a half verse alone; only for text known to be verse.
func MatchMatraHalf(m *MeterMatch, h string) bool {
	if len(h) < 14 || !isMatraLength(h) {
		return false
	}
	v := vaitaliyaOf(h)
	name := ""
	switch {
	case v >= 0:
		name = vaitaliya[v]
	case isAryaLong(h):
		name = "Āryā (30 mātrā)"
	case isAryaShort(h):
		name = "Āryā (27 mātrā)"
	}
	if name == "" {
		return false
	}
	m.Name = name
	m.Mark(MeterKindFragment, true)
	return true
}

// Four caturmātrā gaṇas that make up the pāda starting at syllable `i` of `h`; the syllable after it, or -1.
func samakaPada(h string, i int) int {
	at := i
	for range 4 {
		g, next := nextGana(h, at)
		if g == 0 {
			return -1
		}
		at = next
	}
	return at
}

// MatchMatrasamaka reads four pādas of sixteen mātrās (Mātrāsamaka, Pādākulaka, Pajjhaṭikā) in two or four danda
// segments.
func MatchMatrasamaka(m *MeterMatch, pat string, segs []int) bool {
	if len(segs) != 2 && len(segs) != 4 {
		return false
	}
	from := 0
	for _, s := range segs {
		h := pat[from : from+s]
		at := 0
		for range 4 / len(segs) {
			at = samakaPada(h, at)
			if at < 0 {
				return false
			}
		}
		if at != len(h) {
			return false
		}
		from += s
	}
	m.Name = "Mātrāsamaka (4×16 mātrā)"
	m.Mark(MeterKindMatra, true)
	return true
}
