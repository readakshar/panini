// Śloka (Anuṣṭubh): any number of half verses of sixteen syllables, syllables 13-15 of each laghu, guru, laghu.

package chandas

const half = 16

func isAnustubhHemistich(h string) bool {
	return len(h) == half && h[12] == 'L' && h[13] == 'G' && h[14] == 'L'
}

// IsSloka reports whether all of `pat` is sound half verses.
func IsSloka(pat string) bool {
	if len(pat) == 0 || len(pat)%half != 0 {
		return false
	}
	for k := range len(pat) / half {
		if !isAnustubhHemistich(pat[k*half : (k+1)*half]) {
			return false
		}
	}
	return true
}

var oddSlokas = [...]string{
	"Anuṣṭubh / Śloka (5 half-verses)", "Anuṣṭubh / Śloka (7 half-verses)", "Anuṣṭubh / Śloka (9 half-verses)",
	"Anuṣṭubh / Śloka (11 half-verses)", "Anuṣṭubh / Śloka (13 half-verses)", "Anuṣṭubh / Śloka (15 half-verses)",
}

func nameSloka(m *MeterMatch, halves int, exact bool) {
	var name string
	switch halves {
	case 1:
		name = "Anuṣṭubh (hemistich)"
	case 2:
		name = "Anuṣṭubh / Śloka"
	case 3:
		name = "Anuṣṭubh / Śloka (6 pādas)"
	default:
		if halves%2 == 1 && halves <= 15 {
			name = oddSlokas[(halves-5)/2]
		} else {
			name = "Anuṣṭubh / Śloka (multi-verse)"
		}
	}
	m.Name = name
	m.Mark(MeterKindSloka, exact)
	m.ExpectedSyllables = halves * half
}

// MatchSloka names sound half verses.
func MatchSloka(m *MeterMatch, pat string) bool {
	if !IsSloka(pat) {
		return false
	}
	nameSloka(m, len(pat)/half, true)
	return true
}

// Notes the fault of half verse `k`, whose weights are `h`: the first wrong syllable of its cadence, or where
// the length is off, the pāda alone (the second if its cadence is broken, else the first).
func noteDefect(m *MeterMatch, h string, k int) {
	if len(h) == half {
		for i := 12; i < 15; i++ {
			want := byte('L')
			if i == 13 {
				want = 'G'
			}
			if h[i] != want {
				m.Defects = append(m.Defects, MeterDefect{Pada: 2*k + 2, Syllable: i - 7})
				return
			}
		}
		return
	}
	e := len(h)
	cadence := e >= 4 && h[e-4] == 'L' && h[e-3] == 'G' && h[e-2] == 'L'
	pada := 2*k + 2
	if cadence {
		pada = 2*k + 1
	}
	m.Defects = append(m.Defects, MeterDefect{Pada: pada})
}

// MatchSlokaNear reads three half verses or more between dandas, each within a syllable of its length and at most one
// in three defective: a śloka with a fault, whatever the total happens to equal.
func MatchSlokaNear(m *MeterMatch, pat string, segs []int) bool {
	bad := 0
	at := 0
	for _, s := range segs {
		if s < half-1 || s > half+1 {
			return false
		}
		if !isAnustubhHemistich(pat[at : at+s]) {
			bad++
		}
		at += s
	}
	if len(segs) < 3 || bad*3 > len(segs) {
		return false
	}
	nameSloka(m, len(segs), false)
	NoteSlokaDefects(m, pat, segs)
	return true
}

// MatchSlokaLength names a half verse or verse by its length alone.
func MatchSlokaLength(m *MeterMatch, pat string) bool {
	if len(pat) != half && len(pat) != 2*half {
		return false
	}
	nameSloka(m, len(pat)/half, false)
	return true
}

// NoteSlokaDefects fills in the defects of an inexact śloka from its danda segments, or its halves where they say
// nothing.
func NoteSlokaDefects(m *MeterMatch, pat string, segs []int) {
	bySegs := len(segs) > 0
	for _, s := range segs {
		bySegs = bySegs && s >= half-1 && s <= half+1
	}
	if !bySegs && len(pat)%half != 0 {
		return
	}
	at := 0
	n := len(pat) / half
	if bySegs {
		n = len(segs)
	}
	for k := range n {
		end := at + half
		if bySegs {
			end = at + segs[k]
		}
		if !isAnustubhHemistich(pat[at:end]) {
			noteDefect(m, pat[at:end], k)
		}
		at = end
	}
}
