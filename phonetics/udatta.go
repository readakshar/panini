// Which syllables of an accented Vedic text have the accent of their word: an udātta, or a svarita of its own. A word has
// one or none (6.1.158 anudāttaṃ padam ekavarjam), so that the accents of a token tell how many words it is. A line
// without marks, or one that seems to have lost some, says nothing.

package phonetics

import "slices"

// MaxUdattaRun is the most udāttas in a row: a line with more has lost marks, for every fourth word is not
// accented so.
const MaxUdattaRun = 3

// The marks of Accents. (Named AccentMark* because AccentNone and AccentSvarita are the Accent enum's.)
const (
	AccentMarkNone    uint8 = 0
	AccentMarkUdatta  uint8 = 1
	AccentMarkSvarita uint8 = 2 // independent (8.2.4 udāttasvaritayor yaṇaḥ svarito 'nudāttasya: vy āpa)
	AccentMarkUnknown uint8 = 3
)

// Accents are the syllables of a text whose accents are known.
type Accents struct {
	At   []int   // per syllable: the byte of the text at which the letter begins that has its vowel
	Mark []uint8 // AccentMark*
}

func utf8LenOf(r uint32) int {
	switch {
	case r < 0x80:
		return 1
	case r < 0x800:
		return 2
	case r < 0x10000:
		return 3
	}
	return 4
}

func isAccentMark(r uint32) bool {
	return r == '\u0951' || r == '\u0952' || r == '\u1CD5' || r == '\u1CD6' || isSamavedaAny(r)
}

// ReadAccents reads the accents of text into out: every syllable of it where text has marks at all, else none.
func ReadAccents(text string, out *Accents) {
	out.At = out.At[:0]
	out.Mark = out.Mark[:0]
	var runes []uint32
	PushRunes(text, &runes)
	if !slices.ContainsFunc(runes, isAccentMark) {
		return
	}
	a := 0
	at := 0
	for p := 0; p <= len(runes); p++ {
		if p < len(runes) && runes[p] != '।' && runes[p] != '॥' && runes[p] != '|' && runes[p] != '\n' {
			continue
		}
		at = readLineAccents(runes[a:p], at, out)
		if p < len(runes) {
			at += utf8LenOf(runes[p])
		}
		a = p + 1
	}
}

// The same for one line, which begins at byte start of the text. Returns where it ends.
func readLineAccents(line []uint32, start int, out *Accents) int {
	first := len(out.Mark)
	at := start
	for i := range line {
		if isDevaVowelLetter(line[i]) || (isDevaConsLetter(line[i]) && !isVowelless(line, i)) {
			out.At = append(out.At, at)
		}
		at += utf8LenOf(line[i])
	}
	var syls []vedicSyl
	known := deriveAccents(line, false, &syls)
	run, longest := 0, 0
	for _, s := range syls {
		if s.accent == VaccAcute {
			run++
		} else {
			run = 0
		}
		longest = max(longest, run)
	}
	counted := known && first+len(syls) == len(out.At) && longest <= MaxUdattaRun
	n := len(out.At) - first
	for k := 0; k < n; k++ {
		mark := AccentMarkNone
		switch {
		case !counted:
			mark = AccentMarkUnknown
		case syls[k].accent == VaccAcute:
			mark = AccentMarkUdatta
		case syls[k].accent == VaccGrave:
			mark = AccentMarkSvarita
		}
		out.Mark = append(out.Mark, mark)
	}
	return at
}

func isVowelless(line []uint32, i int) bool {
	k := i + 1
	if k < len(line) && line[k] == '\u093C' {
		k++
	}
	return k < len(line) && line[k] == '्'
}

// OfRange puts into out the accents of the syllables that stand in start..end of the text; none where one
// is not known.
func (acc *Accents) OfRange(start, end int, out *[]uint8) {
	*out = (*out)[:0]
	if len(acc.At) == 0 {
		return
	}
	// The first syllable at or after start.
	lo, _ := slices.BinarySearch(acc.At, start)
	for lo < len(acc.At) && acc.At[lo] < end {
		if acc.Mark[lo] == AccentMarkUnknown {
			*out = (*out)[:0]
			return
		}
		*out = append(*out, acc.Mark[lo])
		lo++
	}
}
