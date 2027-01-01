// Verses a syllable or two away from a classical metre: scribal or OCR faults, located by pāda and syllable,
// and the "prahre vā" licence, which excuses a guru before pr or hr.

package chandas

import "github.com/readakshar/panini/phonetics"

const maxFaults = 2 // in a verse, and at most one in a pāda

// How a verse of four pādas fits a metre: where each pāda starts, and the index of its fault or -1.
type nearFit struct {
	faults  int
	start   [4]int
	fault   [4]int
	resized bool // some pāda is a syllable long or short
}

// Four equal pādas, each against the nearer of two rows, which `rows` gets.
func fitRows(pat string, r1, r2 int, rows []int) nearFit {
	var f nearFit
	q := len(pat) / 4
	for p := range 4 {
		pada := pat[p*q : (p+1)*q]
		bad, at := GanaMismatches(pada, RowGanas(r1))
		rows[p] = r1
		if r2 != r1 && bad > 0 {
			bad2, at2 := GanaMismatches(pada, RowGanas(r2))
			if bad2 < bad {
				bad = bad2
				at = at2
				rows[p] = r2
			}
		}
		f.start[p] = p * q
		f.fault[p] = at
		if bad > 1 {
			f.faults += maxFaults + 1
		} else {
			f.faults += bad
		}
	}
	return f
}

// The nearest metre for four equal pādas, the common ones first, then the declared mixtures; its rows go to
// `rows`. False if every one is too far.
func nearestSama(pat string, core bool, best *nearFit, rows []int) bool {
	best.faults = maxFaults + 1
	if len(pat)%4 != 0 {
		return false
	}
	a, b := rowsOf(len(pat)/4, core)
	var tried [4]int
	for i := a; i < b; i++ {
		// A row, and the row it mixes with; most have none.
		for _, partner := range [...]int{i, partnerOf(i, a, b)} {
			if partner < 0 {
				continue
			}
			f := fitRows(pat, i, partner, tried[:])
			if f.faults >= best.faults {
				continue
			}
			*best = f
			copy(rows[:4], tried[:])
		}
	}
	return best.faults <= maxFaults
}

// The row among a..b that row `i` heads a declared mixture with, or NoRow.
func partnerOf(i, a, b int) int {
	for f := range Upajati {
		if rowName(i) != RowField(Upajati[f], 0, '|') {
			continue
		}
		for j := a; j < b; j++ {
			if rowName(j) == RowField(Upajati[f], 1, '|') {
				return j
			}
		}
	}
	return NoRow
}

// Whether `c` may stand at syllable `i` of a Triṣṭubh (`q` 11) or Jagatī (12) pāda of the Upajāti class.
func fitsUpajati(c byte, i, q int) bool {
	if i >= 1 && i <= len(TristubhTail) {
		return c == TristubhTail[i-1]
	}
	return i == 0 || i == q-1 || c == 'L'
}

// Faults of a pāda against length `q` of the Upajāti class, and the first: wrong weights, or one syllable too
// many or too few with all others right.
func upajatiFaults(p string, q int) (int, int) {
	if len(p) < q-1 || len(p) > q+1 {
		return maxFaults + 1, -1
	}
	bad := 0
	first := -1
	shift := len(p) - q
	for i := 0; i < len(p); i++ {
		// Once the odd syllable is passed, the rest is compared one place off.
		want := i
		if shift != 0 && first >= 0 {
			want = i - shift
		}
		if want < q && fitsUpajati(p[i], want, q) {
			continue
		}
		if first < 0 {
			first = i
			// A missing syllable: this one already belongs to the next place.
			if shift < 0 && !fitsUpajati(p[i], i+1, q) {
				bad++
			}
		} else {
			bad++
		}
		if shift == 0 && first == i {
			bad++
		}
	}
	if shift != 0 {
		bad++
		if first < 0 {
			first = len(p) - 1
		}
	}
	return bad, first
}

// Four pādas of the Upajāti class, each within a syllable of 11 or 12, that respect the dandas. Returns the
// number of Jagatī pādas, or -1.
func fitUpajati(pat string, segs []int, best *nearFit) int {
	n := len(pat)
	best.faults = maxFaults + 1
	jagati := -1
	if n < 42 || n > 50 {
		return -1
	}
	for l1 := 10; l1 < 14; l1++ {
		for l2 := 10; l2 < 14; l2++ {
			if len(segs) == 2 && l1+l2 != segs[0] {
				continue
			}
			for l3 := 10; l3 < 14; l3++ {
				l4 := n - l1 - l2 - l3
				if l4 < 10 || l4 > 13 {
					continue
				}
				lens := [4]int{l1, l2, l3, l4}
				var f nearFit
				long := 0
				at := 0
				for p := range 4 {
					if len(segs) == 4 && segs[p] != lens[p] {
						f.faults = maxFaults + 1
					}
					if f.faults >= best.faults {
						break
					}
					pada := pat[at : at+lens[p]]
					b11, at11 := upajatiFaults(pada, 11)
					b12, at12 := upajatiFaults(pada, 12)
					isLong := b12 < b11 || (b12 == b11 && lens[p] >= 12)
					bad, fault, want := b11, at11, 11
					if isLong {
						bad, fault, want = b12, at12, 12
					}
					f.start[p] = at
					f.fault[p] = fault
					if bad > 1 {
						f.faults += maxFaults + 1
					} else {
						f.faults += bad
					}
					f.resized = f.resized || lens[p] != want
					if isLong {
						long++
					}
					at += lens[p]
				}
				if f.faults < best.faults {
					*best = f
					jagati = long
				}
			}
		}
	}
	return jagati
}

// Name of an Upajāti-class verse with `jagati` pādas of twelve syllables: the pure metre where every pāda
// begins alike.
func nameUpajati(m *MeterMatch, pat string, f *nearFit, jagati int) {
	if jagati != 0 && jagati != 4 {
		m.Name = "Upajāti (Triṣṭubh-Jagatī)"
		m.Mark(MeterKindUpajati, false)
		return
	}
	var rows [4]int
	q := 11
	if jagati == 4 {
		q = 12
	}
	base := SamaStart[q]
	for p := range 4 {
		// Rows 0 and 1 are Indravajrā, Upendravajrā; under 12, Vaṃśastha and Indravaṃśā.
		light := pat[f.start[p]] == 'L'
		rows[p] = base + 1
		if light == (jagati == 4) {
			rows[p] = base
		}
	}
	NameByRows(m, rows[:], MeterKindSama)
	m.Exact = false
}

// Records the faults of a named verse, or excuses them where all of them are gurus before pr or hr.
func settleFaults(m *MeterMatch, f *nearFit, seq []phonetics.Phoneme) {
	excused := !f.resized
	for p := range 4 {
		if f.fault[p] < 0 {
			continue
		}
		i := f.start[p] + f.fault[p]
		excused = excused && m.Pattern[i] == 'G' && IsPrahreGuru(seq, i)
	}
	for p := range 4 {
		if f.fault[p] < 0 {
			continue
		}
		if excused {
			m.Pattern[f.start[p]+f.fault[p]] = 'L'
		} else {
			m.Defects = append(m.Defects, MeterDefect{Pada: p + 1, Syllable: f.fault[p] + 1})
		}
	}
	m.Exact = excused
	if excused {
		m.Licenses = append(m.Licenses, "prahre")
	}
}

// MatchNear reads a verse near a samavṛtta or the Upajāti class. Vedic text is compared with the common metres of
// fourteen syllables and more only: at the lengths of its own pādas a near miss means nothing.
func MatchNear(m *MeterMatch, seq []phonetics.Phoneme, segs []int, vedic bool) bool {
	pat := string(m.Pattern)
	least := 42
	if vedic {
		least = 56
	}
	if len(pat) < least {
		return false
	}
	var mixed nearFit
	jagati := -1
	if !vedic {
		jagati = fitUpajati(pat, segs, &mixed)
	}
	var even nearFit
	var rows [4]int
	found := nearestSama(pat, vedic, &even, rows[:])
	if jagati >= 0 && (!found || mixed.faults <= even.faults) {
		nameUpajati(m, pat, &mixed, jagati)
		settleFaults(m, &mixed, seq)
		return true
	}
	if !found {
		return false
	}
	NameByRows(m, rows[:], MeterKindSama)
	settleFaults(m, &even, seq)
	return true
}
