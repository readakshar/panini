// Vedic metres named by the number of syllables alone. That is what defines them in the Veda, so there the
// name is exact; in classical text any line of 44 or 48 syllables would be one, and it is only a guess.

package chandas

var counts = [...]int{8, 11, 12, 22, 24, 44, 48}

var countNames = [...]string{
	"Anuṣṭubh / Gāyatrī pāda (8)", "Triṣṭubh pāda (11)", "Jagatī pāda (12)", "Triṣṭubh (hemistich 2×11)",
	"Gāyatrī (3×8)", "Triṣṭubh (4×11)", "Jagatī (4×12)",
}

// MatchVedicCount names a text of n syllables by its count.
func MatchVedicCount(m *MeterMatch, n int, vedic bool) bool {
	for i, c := range counts {
		if c != n {
			continue
		}
		m.Name = countNames[i]
		m.Mark(MeterKindVedicCount, vedic)
		m.Family = "vedic"
		return true
	}
	return false
}
