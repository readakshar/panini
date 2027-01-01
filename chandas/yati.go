// Yati: the pauses inside a pāda, as syllable counts from its start ("4,10"). The catalog row gives them where
// a treatise states them (yati_source "treatise"). The rest is convention: the pāda boundary of the
// eight-syllable metres, and the customary break of a few classical ones.

package chandas

import "strings"

var yatiCustom = [...]string{
	"Anuṣṭubh|8", "Gāyatrī|8", "Vasantatilakā|8", "Indravajrā|5", "Upendravajrā|5", "Upajāti|5",
}

// SettleYati says where the yati of a named metre comes from, after filling in the customary one if its row states
// none.
func (m *MeterMatch) SettleYati() {
	if m.Yati != "" {
		m.YatiSource = "treatise"
		return
	}
	// The Upajāti of Rathoddhatā and Svāgatā (rnrlg, rnbgg) has no customary break.
	if strings.HasPrefix(m.Ganas, "rn") {
		return
	}
	for _, row := range yatiCustom {
		name := RowField(row, 0, '|')
		if strings.HasPrefix(m.Name, name) {
			m.Yati = RowField(row, 1, '|')
			m.YatiSource = "convention"
			return
		}
	}
}
