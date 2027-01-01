// Daṇḍaka: pādas of 27 syllables and more, one gaṇa repeated, for the first group after two na-gaṇas.

package chandas

// DandakaMin is the shortest daṇḍaka pāda.
const DandakaMin = 27

// DandakaRa names nn + r × 7, 8, ... 14 and more.
var DandakaRa = [...]string{
	"Caṇḍavṛṣṭiprapāta (daṇḍaka)", "Arṇa (daṇḍaka)", "Arṇava (daṇḍaka)", "Vyāla (daṇḍaka)",
	"Jīmūta (daṇḍaka)", "Līlākara (daṇḍaka)", "Uddāma (daṇḍaka)", "Śaṅkha (daṇḍaka)",
}

// How often `unit` repeats to make up `s`, whose last syllable is anceps; 0 if it does not.
func repeats(s, unit string) int {
	if len(s) == 0 || len(s)%len(unit) != 0 {
		return 0
	}
	for i := 0; i < len(s)-1; i++ {
		if s[i] != unit[i%len(unit)] {
			return 0
		}
	}
	return len(s) / len(unit)
}

// Name and rule of the daṇḍaka that `pada` is, or "".
func dandakaOf(pada string) (string, string) {
	if len(pada) < DandakaMin {
		return "", ""
	}
	if GanaMatch(pada[:7], "nnl") { // two na-gaṇas; the seventh syllable is the anceps of the slice
		ra := repeats(pada[6:], "GLG")
		if ra >= 7 {
			return DandakaRa[min(ra, 14)-7], "nnr…"
		}
		if repeats(pada[6:], "LGG") >= 7 {
			return "Pracitaka (daṇḍaka)", "nny…"
		}
	}
	if repeats(pada, "LLG") >= 9 {
		return "Kusumastabaka (daṇḍaka)", "s…"
	}
	if repeats(pada, "GLG") >= 9 {
		return "Mattamātaṅgalīlākara (daṇḍaka)", "r…"
	}
	if repeats(pada, "LG") >= 14 {
		return "Anaṅgaśekhara (daṇḍaka)", "lg…"
	}
	if repeats(pada, "GL") >= 14 {
		return "Aśokapuṣpamañjarī (daṇḍaka)", "gl…"
	}
	return "", ""
}

// MatchDandaka reads `pat` as `padas` equal daṇḍaka pādas.
func MatchDandaka(m *MeterMatch, pat string, padas int) bool {
	if len(pat) < DandakaMin*padas || len(pat)%padas != 0 {
		return false
	}
	q := len(pat) / padas
	name, rule := dandakaOf(pat[:q])
	if name == "" {
		return false
	}
	for p := 1; p < padas; p++ {
		other, _ := dandakaOf(pat[p*q : (p+1)*q])
		if other != name {
			return false
		}
	}
	m.Name = name
	m.Mark(MeterKindDandaka, true)
	m.Ganas = rule
	return true
}
