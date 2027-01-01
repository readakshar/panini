// Metres of unlike pādas with fixed weights: ardhasama (odd and even pādas differ), viṣama (all four differ)
// and the Padacaturūrdhva family.

package chandas

// Whether `pat` is `padas` pādas of the formulae `ganas` ("ssslg/bbbgg"), repeated in turn.
func isPadaSeries(pat, ganas string, forms, padas int) bool {
	at := 0
	for p := range padas {
		formula := RowField(ganas, p%forms, '/')
		end := at + GanaLen(formula)
		if end > len(pat) || !GanaMatch(pat[at:end], formula) {
			return false
		}
		at = end
	}
	return at == len(pat)
}

// The Ardha row that `pat` is `padas` pādas of, or NoRow.
func ardhasamaRow(pat string, padas int, core bool) int {
	if len(pat)*2 < 21*padas || len(pat)*2 > 25*padas { // no half verse of Ardha is outside this
		return NoRow
	}
	n := len(Ardha)
	if core {
		n = ArdhaCore
	}
	for i := range n {
		if isPadaSeries(pat, RowField(Ardha[i], 1, '|'), 2, padas) {
			return i
		}
	}
	return NoRow
}

// ArdhasamaName is the name of the ardhasama metre of a whole verse, or "".
func ArdhasamaName(pat string) string {
	row := ardhasamaRow(pat, 4, false)
	if row < 0 {
		return ""
	}
	return RowField(Ardha[row], 0, '|')
}

// MatchArdhasama reads an ardhasama verse (four pādas) or half verse (two).
func MatchArdhasama(m *MeterMatch, pat string, padas int, vedic bool) bool {
	row := ardhasamaRow(pat, padas, vedic)
	if row < 0 {
		return false
	}
	m.Name = RowField(Ardha[row], 0, '|')
	kind := MeterKindFragment
	if padas == 4 {
		kind = MeterKindArdhasama
	}
	m.Mark(kind, true)
	m.Ganas = RowField(Ardha[row], 1, '|')
	m.Alt = SynonymsOf(m.Name)
	return true
}

// MatchVisama reads a viṣama verse.
func MatchVisama(m *MeterMatch, pat string) bool {
	if len(pat) < 43 || len(pat) > 60 {
		return false
	}
	for _, row := range Visama {
		ganas := RowField(row, 1, '|')
		if !isPadaSeries(pat, ganas, 4, 4) {
			continue
		}
		m.Name = RowField(row, 0, '|')
		m.Mark(MeterKindVisama, true)
		m.Ganas = ganas
		return true
	}
	return false
}
