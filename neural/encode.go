// Exact common.py encoding: no normalization, original byte and codepoint ranges.

package neural

import (
	"strings"
	"unicode"
)

const alphabet = "aAiIuUfFxXeEoOMH~'kKgGNcCjJYwWqQRtTdDnpPbBmyrlLvSzsh |"

// Offset is where a phoneme stands in the original text, in bytes and in code points.
type Offset struct {
	Begin   int
	End     int
	CPBegin int
	CPEnd   int
}

// Verse is a text as the model reads it: SLP1 letters, their ids and accents, and where each stands.
type Verse struct {
	SLP     []byte
	IDs     []int
	Acc     []int
	Offsets []Offset
}

var phonemeTable = func() [256]int {
	var t [256]int
	for i := range t {
		t[i] = 1
	}
	for i := 0; i < len(alphabet); i++ {
		t[alphabet[i]] = i + 3
	}
	return t
}()

// PhonemeID is the model's id of the SLP1 letter c.
func PhonemeID(c byte) int {
	return phonemeTable[c]
}

func accentOf(c rune) int {
	switch {
	case c == '॒':
		return 1
	case c == '॑':
		return 2
	case c >= 0xa8e1 && c <= 0xa8e3:
		return 3 + int(c-0xa8e1)
	case (c >= 0xa8e0 && c <= 0xa8f1) || (c >= 0x1cd0 && c <= 0x1ce8) || c == 0x1cf4 || c == 0x1cf8 || c == 0x1cf9:
		return 6
	}
	return 0
}

// lookup is the byte of slp at the place of the rune c among letters, or 0.
func lookup(c rune, letters, slp string) byte {
	i := 0
	for _, r := range letters {
		if r == c {
			return slp[i]
		}
		i++
	}
	return 0
}

func (v *Verse) put(s string, a, b int, starts []int) {
	for k := 0; k < len(s); k++ {
		c := s[k]
		v.SLP = append(v.SLP, c)
		v.IDs = append(v.IDs, PhonemeID(c))
		v.Acc = append(v.Acc, 0)
		v.Offsets = append(v.Offsets, Offset{Begin: starts[a], End: starts[b], CPBegin: a, CPEnd: b})
	}
}

// runesOf is the code points of text and the byte at which each begins, plus the length of text.
func runesOf(text string) ([]rune, []int) {
	var chars []rune
	var starts []int
	for i, c := range text {
		starts = append(starts, i)
		chars = append(chars, c)
	}
	return chars, append(starts, len(text))
}

func encodeRaw(text string) Verse {
	var v Verse
	chars, starts := runesOf(text)
	i := 0
	for i < len(chars) {
		c := chars[i]
		mark := accentOf(c)
		if mark != 0 {
			k := len(v.IDs) - 1
			if k >= 0 {
				if v.Acc[k] == 0 {
					v.Acc[k] = mark
				} else {
					v.Acc[k] = 7
				}
				v.Offsets[k].End = starts[i+1]
				v.Offsets[k].CPEnd = i + 1
			}
			i++
			continue
		}
		consonant := lookup(c, "कखगघङचछजझञटठडढणतथदधनपफबभमयरलळवशषसहऱऩऴ", "kKgGNcCjJYwWqQRtTdDnpPbBmyrlLvSzshrnL")
		if consonant != 0 {
			start := i
			v.put(string(rune(consonant)), i, i+1, starts)
			i++
			if i < len(chars) && chars[i] == '़' {
				i++
			}
			if i < len(chars) && chars[i] == '्' {
				v.Offsets[len(v.Offsets)-1].End = starts[i+1]
				v.Offsets[len(v.Offsets)-1].CPEnd = i + 1
				i++
				continue
			}
			var matra byte
			if i < len(chars) {
				matra = lookup(chars[i], "ािीुूृॄॢॣेैोौ", "AiIuUfFxXeEoO")
			}
			if matra != 0 {
				v.put(string(rune(matra)), i, i+1, starts)
				i++
			} else {
				v.put("a", start, i, starts)
			}
			continue
		}
		vowel := lookup(c, "अआइईउऊऋॠऌॡएऐओऔािीुूृॄॢॣेैोौ", "aAiIuUfFxXeEoOAiIuUfFxXeEoO")
		s := "?"
		switch {
		case vowel != 0:
			s = string(rune(vowel))
		case unicode.IsSpace(c) || (c >= 0x1c && c <= 0x1f):
			s = " "
		case c == '।':
			s = "|"
		case c == '॥':
			s = "||"
		case c == 'ॐ' || c == 'ꣽ':
			s = "o~"
		case c == 'ꣷ':
			s = "'~"
		case c == 'ऽ':
			s = "'"
		case c == 'ं' || (c >= 0x1ce9 && c <= 0x1cef):
			s = "M"
		case c == 'ँ' || (c >= 0xa8f2 && c <= 0xa8f6):
			s = "~"
		case c == 'ः' || c == 0x1cf2 || c == 0x1cf3 || c == 0x1cf5 || c == 0x1cf6:
			s = "H"
		case c < 128 && strings.IndexByte(alphabet, byte(c)) >= 0:
			s = string(c)
		case c == '्' || c == '़' || c == 0x200c || c == 0x200d:
			s = ""
		case pythonDigit(c) || lookup(c, ".,;:!?-–—\"“”‘’()[]{}*॰…", "                        ") != 0:
			s = " "
		}
		v.put(s, i, i+1, starts)
		i++
	}
	return v
}

// Span is the half-open phoneme span of the byte span start..end of the original input, matching cp_span; -1, -1 if
// no phoneme lies inside.
func (v *Verse) Span(start, end int) (int, int) {
	a, b := -1, -1
	for i := range v.Offsets {
		p := v.Offsets[i]
		if p.Begin >= start && p.End <= end {
			if a < 0 {
				a = i
			}
			b = i + 1
		}
	}
	return a, b
}

// WindowStart is where the window of 512 phonemes around a..b of n begins.
func WindowStart(n, a, b int) int {
	if !(a >= 0 && b > a && b <= n && b-a <= 512) {
		panic("neural: span outside the verse")
	}
	if n <= 512 {
		return 0
	}
	return max(0, min(a-(512-(b-a))/2, n-512))
}

// Window is the model's input for the window of v that begins at start.
func Window(v *Verse, start int) Input {
	var b Input
	WindowInto(v, start, &b)
	return b
}

// WindowInto fills b with the window of v that begins at start, reusing b's backing slices.
func WindowInto(v *Verse, start int, b *Input) {
	end := min(len(v.IDs), start+512)
	b.IDs = append(b.IDs[:0], v.IDs[start:end]...)
	b.Acc = append(b.Acc[:0], v.Acc[start:end]...)
	if len(b.IDs) == 0 {
		b.IDs = append(b.IDs, 1)
		b.Acc = append(b.Acc, 0)
	}
	b.Length = len(b.IDs)
	if cap(b.Mask) < b.Length {
		b.Mask = make([]bool, b.Length)
	} else {
		b.Mask = b.Mask[:b.Length]
	}
	b.WordIDs = b.WordIDs[:0]
	spaceID := phonemeTable[' ']
	barID := phonemeTable['|']
	word := 0
	previousSpace := true
	for j, id := range b.IDs {
		b.Mask[j] = true
		space := id == spaceID || id == barID
		if !space && previousSpace && j > 0 {
			word++
		}
		b.WordIDs = append(b.WordIDs, word)
		previousSpace = space
	}
	nWords := word + 1
	if cap(b.WordMask) < nWords {
		b.WordMask = make([]bool, nWords)
	} else {
		b.WordMask = b.WordMask[:nWords]
	}
	for i := range b.WordMask {
		b.WordMask[i] = true
	}
	clearCandidates(b)
}

// The digits of Unicode 16 to 18, which the tables of Go do not have yet.
var newDigits = [][2]rune{{0x10d40, 0x10d49}, {0x116d0, 0x116e3}, {0x11bf0, 0x11bf9}, {0x11de0, 0x11de9},
	{0x16130, 0x16139}, {0x16d70, 0x16d79}, {0x1ccf0, 0x1ccf9}, {0x1e5f1, 0x1e5fa}}

// Python str.isdigit includes Numeric_Type=Digit, beyond Unicode category Nd.
var otherDigits = [][2]rune{{178, 179}, {185, 185}, {4969, 4977}, {6618, 6618},
	{8304, 8304}, {8308, 8313}, {8320, 8329}, {9312, 9320},
	{9332, 9340}, {9352, 9360}, {9450, 9450}, {9461, 9469},
	{9471, 9471}, {10102, 10110}, {10112, 10120}, {10122, 10130},
	{68160, 68163}, {69216, 69224}, {69714, 69722}, {127232, 127242}}

func pythonDigit(c rune) bool {
	if unicode.IsDigit(c) {
		return true
	}
	for _, table := range [][][2]rune{otherDigits, newDigits} {
		for _, pair := range table {
			if c >= pair[0] && c <= pair[1] {
				return true
			}
		}
	}
	return false
}
