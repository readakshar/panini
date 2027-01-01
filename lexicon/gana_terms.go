// The technical words of a treatise on metre (--domain=chandas): the eight gaṇas and the syllables la and ga,
// strung together and declined (म्सौ, नजौ, सजसा, गः). They look like OCR debris in any other text, so they are never
// recognised by default.

package lexicon

// Endings a string of gaṇa letters takes: nominative and genitive, by number, with their sandhi finals.
var GanaEnds = [19]string{
	"", "a", "aH", "o", "O", "Av", "AH", "A", "am", "aM", "as", "aS", "Az", "AS", "As", "yoH", "ena", "AByAM", "EH",
}

func isGanaLetter(c byte) bool {
	switch c {
	case 'm', 'y', 'r', 's', 't', 'j', 'B', 'n', 'l', 'g':
		return true
	default:
		return false
	}
}

// One to eight gaṇa letters, each bare or with its a, and an ending.
func IsGanaTerm(w string) bool {
	if len(w) < 2 || len(w) > 14 {
		return false
	}
	letters := 0
	i := 0
	for i < len(w) && letters < 8 {
		if !isGanaLetter(w[i]) {
			return false
		}
		letters += 1
		i += 1
		if letters+(len(w)-i) > 1 && isOneOf(w[i:], GanaEnds[:]) {
			return true
		}
		if i < len(w) && w[i] == 'a' {
			i += 1
		}
	}
	return false
}
