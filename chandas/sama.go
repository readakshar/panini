// Samavṛtta: pādas of one length read from the catalog (vrtta_sama.go), as a verse, a half verse or a lone
// pāda, and their mixtures (Upajāti).

package chandas

import (
	"math/bits"
	"strings"
)

// NoRow is the row index of no metre, and SamaMax the longest pāda of the catalog.
const (
	NoRow   = -1
	SamaMax = 26
)

// Rows of pāda length `q`; with `core`, only the common classical metres of it.
func rowsOf(q int, core bool) (int, int) {
	if q > SamaMax {
		return 0, 0
	}
	a := SamaStart[q]
	if core {
		return a, a + SamaCore[q]
	}
	return a, SamaStart[q+1]
}

func rowName(row int) string {
	return RowField(Sama[row], 0, '|')
}

// RowGanas is the gaṇas of a row, found from its end: the name in front is the longest field.
func RowGanas(row int) string {
	r := Sama[row]
	b := len(r) - 1
	for r[b] != '|' {
		b--
	}
	a := b - 1
	for r[a] != '|' {
		a--
	}
	return r[a+1 : b]
}

// SamaRow is the catalog row a pāda belongs to, or NoRow.
func SamaRow(pada string, core bool) int {
	a, b := rowsOf(len(pada), core)
	for i := a; i < b; i++ {
		if GanaMatch(pada, RowGanas(i)) {
			return i
		}
	}
	return NoRow
}

// SynonymsOf is the other names of a metre, or "".
func SynonymsOf(name string) string {
	for _, s := range Synonyms {
		if strings.HasPrefix(s, name) && s[len(name)] == '|' {
			return s[len(name)+1:]
		}
	}
	return ""
}

// The Upajati family that holds every one of `rows`, or NoRow.
func familyOf(rows []int) int {
	for f := range Upajati {
		all := true
		for _, r := range rows {
			name := rowName(r)
			if name != RowField(Upajati[f], 0, '|') && name != RowField(Upajati[f], 1, '|') {
				all = false
			}
		}
		if all {
			return f
		}
	}
	return NoRow
}

// NameByRows names a text by the rows of its pādas: one metre, a declared family, or a mixture (not exact, for one
// pāda corrupted into another metre looks the same).
func NameByRows(m *MeterMatch, rows []int, kind MeterKind) {
	same := true
	for _, r := range rows {
		same = same && r == rows[0]
	}
	if same {
		name := rowName(rows[0])
		m.Name = name
		m.Mark(kind, true)
		m.Ganas = RowGanas(rows[0])
		m.Yati = RowField(Sama[rows[0]], 2, '|')
		m.Alt = SynonymsOf(name)
		return
	}
	f := familyOf(rows)
	m.Name = "Upajāti"
	mixed := kind
	if kind == MeterKindSama {
		mixed = MeterKindUpajatiMisra
		if f >= 0 {
			mixed = MeterKindUpajati
		}
	}
	m.Mark(mixed, f >= 0)
	if f >= 0 {
		m.Ganas = RowField(Upajati[f], 2, '|')
		m.Yati = RowField(Upajati[f], 3, '|')
		m.Alt = RowField(Upajati[f], 4, '|')
	}
}

// The one row that all `padas` equal parts of `pat` belong to, or NoRow.
func uniformRow(pat string, padas int) int {
	if len(pat)%padas != 0 || len(pat)/padas > SamaMax {
		return NoRow
	}
	q := len(pat) / padas
	row := SamaRow(pat[:q], false)
	if row < 0 {
		return NoRow
	}
	for p := 1; p < padas; p++ {
		if !GanaMatch(pat[p*q:(p+1)*q], RowGanas(row)) {
			return NoRow
		}
	}
	return row
}

// The other reading of a text named as `padas` pādas: a metre may be another one doubled (Bhujaṅgaprayāta is
// Somarājī twice), and Pramāṇikā and its double Pañcacāmara also scan as ślokas.
func otherReading(pat string, padas int) string {
	if len(pat)%16 == 0 && len(pat)/padas <= 16 && IsSloka(pat) {
		return "Anuṣṭubh / Śloka"
	}
	for _, c := range [...]int{4, 2, 1} {
		if c == padas {
			continue
		}
		row := uniformRow(pat, c)
		if row >= 0 {
			return rowName(row)
		}
	}
	return ""
}

// Whether the danda segments are two or four equal parts.
func equalParts(segs []int) bool {
	if len(segs) != 2 && len(segs) != 4 {
		return false
	}
	for _, s := range segs {
		if s != segs[0] {
			return false
		}
	}
	return true
}

// Reads `pat` as len(rows) equal pādas of the catalog.
func readPadas(pat string, core bool, rows []int) bool {
	q := len(pat) / len(rows)
	if len(pat) == 0 || len(pat)%len(rows) != 0 || q > SamaMax {
		return false
	}
	for p := range rows {
		rows[p] = SamaRow(pat[p*q:(p+1)*q], core)
		if rows[p] < 0 {
			return false
		}
	}
	return true
}

// Whether pādas of `rows` make a metre: one row, a declared family, or with `loose` any mixture. Pādas under
// eleven syllables mix in every śloka, and there no mixture counts.
func isMetre(rows []int, q int, loose bool) bool {
	same := true
	for _, r := range rows {
		same = same && r == rows[0]
	}
	return same || (q >= 11 && (loose || familyOf(rows) >= 0))
}

// MatchSamaVerse reads four equal pādas; with `loose`, also of undeclared mixtures. Under 32 syllables that needs
// dandas between equal parts: prose of a line also falls into four tiny pādas. Vedic text keeps to the common metres
// at the lengths of its own pādas.
func MatchSamaVerse(m *MeterMatch, pat string, segs []int, vedic, loose bool) bool {
	q := len(pat) / 4
	if len(pat) < 32 && !equalParts(segs) {
		return false
	}
	var rows [4]int
	if !readPadas(pat, vedic && q <= 12, rows[:]) || !isMetre(rows[:], q, loose) {
		return false
	}
	NameByRows(m, rows[:], MeterKindSama)
	if m.Alt == "" {
		// Indravajrā and Upendravajrā in strict turn are also an ardhasama metre.
		if m.Kind == MeterKindSama {
			m.Alt = otherReading(pat, 4)
		} else {
			m.Alt = ArdhasamaName(pat)
		}
	}
	return true
}

// MatchSamaFragment reads a half verse of two pādas or a lone pāda. Such a fragment is named if it is long enough to
// be evidence (fourteen fixed syllables) or one of the common metres; in text known to be verse, from eight syllables.
func MatchSamaFragment(m *MeterMatch, pat string, padas int, opts MeterOpts, loose bool) bool {
	q := len(pat) / padas
	core := opts.Vedic || (len(pat)-padas < 14 && !(opts.Verse && q >= 8))
	var rows [2]int
	if !readPadas(pat, core, rows[:padas]) || !isMetre(rows[:padas], q, loose) {
		return false
	}
	NameByRows(m, rows[:padas], MeterKindFragment)
	if m.Exact && m.Alt == "" && rows[0] == rows[padas-1] {
		m.Alt = otherReading(pat, padas)
	}
	return true
}

// TristubhTail is the weights shared by Indravajrā, Upendravajrā, Vaṃśastha and Indravaṃśā after their free first
// syllable; the two Jagatī metres add a laghu and the final.
const TristubhTail = "GLGGLLGLG"

func isTristubhJagati(p string) bool {
	if len(p) < 11 || len(p) > 12 || (len(p) == 12 && p[10] != 'L') {
		return false
	}
	return p[1:1+len(TristubhTail)] == TristubhTail
}

// MatchMixedUpajati reads four pādas of 11 and 12 syllables from those four metres, in any order.
func MatchMixedUpajati(m *MeterMatch, pat string) bool {
	if len(pat) < 45 || len(pat) > 47 {
		return false
	}
	for mix := range 16 {
		if bits.OnesCount(uint(mix)) != len(pat)-44 {
			continue
		}
		at := 0
		for p := range 4 {
			end := at + 11 + (mix >> p & 1)
			if !isTristubhJagati(pat[at:end]) {
				break
			}
			at = end
		}
		if at != len(pat) {
			continue
		}
		m.Name = "Upajāti (Triṣṭubh-Jagatī)"
		m.Mark(MeterKindUpajati, true)
		return true
	}
	return false
}
