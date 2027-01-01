package train

// The words of a verse. The trainer uses this file, and embeds it as it does features.go: the
// words around a token are the same to the program that trains a scorer and to the one that asks it.

type Word struct {
	Text       string
	Start      int // where it stands in the verse, in bytes
	AfterDanda bool
}

// Words lists the Devanagari words of a verse, without its punctuation and numbers; whether a
// danda ends it is said by ends.
func Words(verse string, out *[]Word, ends *[]bool) {
	*out = (*out)[:0]
	*ends = (*ends)[:0]
	from := -1
	danda := true
	for i := 0; i <= len(verse); {
		r := 0
		if i < len(verse) {
			r = runeAt(verse, i)
		}
		isDanda := r == 0x964 || r == 0x965 || r == 0
		inside := r >= 0x900 && r <= 0x97F && !isDanda && !(r >= 0x966 && r <= 0x970) || isAccent(r)
		if inside && from < 0 {
			from = i
		}
		if !inside && from >= 0 {
			*out = append(*out, Word{Text: verse[from:i], Start: from, AfterDanda: danda})
			*ends = append(*ends, false)
			from = -1
			danda = false
		}
		if isDanda {
			danda = true
			if len(*ends) > 0 {
				(*ends)[len(*ends)-1] = true
			}
		}
		if i < len(verse) {
			i += runeLen(verse, i)
		} else {
			i++
		}
	}
}
