// The one place that cuts a text into tokens. The compiler, the padaccheda tokenizer, the analyzer and
// the OCR tie-breaker all read these boundaries, so none of them can disagree on what a word is or on
// whether a pada precedes it.

package grammar

import (
	"strings"

	"github.com/readakshar/panini/phonetics"
)

// Token is a run of text between spaces and compound hyphens, without its edge punctuation.
type Token struct {
	Start          int // byte range in the normalized text
	End            int
	IsWord         bool // false for numbers, lone marks and editorial labels, which are not compiled
	IsContinuation bool // hyphenated line break: the word goes on in the next token
	AfterPada      bool // a Sanskrit word precedes it
	Verified       bool // the compiler's lexical verdict, set by CompileText
}

func isWordSep(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// Where the run of `text` from `i` on that no separator breaks ends.
func wordEnd(text string, i int) int {
	k := i
	for k < len(text) && !isWordSep(text[k]) {
		k++
	}
	return k
}

// Rejoins hyphenated line breaks (`-\n`, `–\n`) common in 19th-century Sanskrit print editions.
func rejoinLineBreaks(src string, out *[]byte) {
	i := 0
	for i < len(src) {
		dashLen := 0
		if src[i] == '-' {
			dashLen = 1
		} else if i+2 < len(src) && src[i] == 0xE2 && src[i+1] == 0x80 && src[i+2] == 0x93 {
			dashLen = 3 // en-dash U+2013
		}
		if dashLen > 0 {
			j := i + dashLen
			for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
				j++
			}
			if j < len(src) && (src[j] == '\n' || src[j] == '\r') {
				for j < len(src) && (src[j] == '\n' || src[j] == '\r' || src[j] == ' ' || src[j] == '\t') {
					j++
				}
				i = j
				continue
			}
		}
		*out = append(*out, src[i])
		i++
	}
}

func endsWithHyphen(s string) bool {
	if len(s) >= 1 && s[len(s)-1] == '-' {
		return true
	}
	return len(s) >= 3 && s[len(s)-3] == 0xE2 && s[len(s)-2] == 0x80 && s[len(s)-1] == 0x93
}

func isTrimASCII(c byte) bool {
	switch c {
	case ' ', '[', ']', '(', ')', '{', '}', ',', ';', ':', '.', '"', '\'', '-', '*', '!', '?':
		return true
	default:
		return false
	}
}

// – — ‘ ’ “ ” by the last byte of E2 80 xx.
func isTrimMark(c byte) bool {
	return c == 0x93 || c == 0x94 || c == 0x98 || c == 0x99 || c == 0x9C || c == 0x9D
}

// The range `from`..`to` of `s` without the punctuation at its edges.
func trimDandas(s string, from, to int) (int, int) {
	a := from
	b := to
	for a < b {
		if isTrimASCII(s[a]) {
			a++
		} else if a+2 < b && s[a] == 0xE0 && s[a+1] == 0xA5 && (s[a+2] == 0xA4 || s[a+2] == 0xA5) {
			a += 3 // । or ॥
		} else if a+2 < b && s[a] == 0xE2 && s[a+1] == 0x80 && isTrimMark(s[a+2]) {
			a += 3 // – — ‘ ’ “ ”
		} else {
			break
		}
	}
	for b > a {
		if isTrimASCII(s[b-1]) {
			b--
		} else if b-3 >= a && s[b-3] == 0xE0 && s[b-2] == 0xA5 && (s[b-1] == 0xA4 || s[b-1] == 0xA5) {
			b -= 3 // । or ॥
		} else if b-3 >= a && s[b-3] == 0xE2 && s[b-2] == 0x80 && isTrimMark(s[b-1]) {
			b -= 3 // – — ‘ ’ “ ”
		} else {
			break
		}
	}
	return a, b
}

func isRomanOrLabel(s string) bool {
	if len(s) == 0 || len(s) > 6 {
		return false
	}
	// Single ASCII letter editorial label (a, b, c, i, k, l, A, B, ...)
	if len(s) == 1 && ((s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z')) {
		return true
	}
	// Roman numerals (I..XII, i..xii)
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := c == 'I' || c == 'V' || c == 'X' || c == 'L' || c == 'C' || c == 'M' || c == 'i' || c == 'v' || c == 'x'
		if !ok {
			return false
		}
	}
	return true
}

// Marks that decode to no phoneme: stray accents and zero-width joiners.
func isSilent(r uint32) bool {
	return r == 0x200C || r == 0x200D || phonetics.AccentOfRune(r) != phonetics.AccentNone
}

func isPurePunct(s string, allow19c bool) bool {
	if len(s) == 0 {
		return true
	}
	if s == "।" || s == "॥" || s == "ऽ" {
		return true
	}
	if allow19c && isRomanOrLabel(s) {
		return true
	}
	for _, r := range s {
		okP := (r >= '०' && r <= '९') || (r >= '0' && r <= '9') || r == '\u00B2' || r == '\u00B3' || r == '\u00B9' || r == '\u2070' || (r >= '\u2074' && r <= '\u2079') || r == '।' || r == '॥' || r == 'ऽ' || r == '॰' || r == '.' || r == '-' || r == '\u2013' || r == '\u2014' || r == '*' || r == '\u2020' || r == '\u2021' || r == '(' || r == ')' || r == '[' || r == ']' || r == '=' || isSilent(uint32(r))
		if !okP {
			return false
		}
	}
	return true
}

func hasNewline(s string) bool {
	return strings.IndexByte(s, '\n') >= 0 || strings.IndexByte(s, '\r') >= 0
}

// Whether a word has a Devanagari letter (U+0900..097F other than accents), so that it can be a pada.
func hasDevanagari(s string) bool {
	for _, c := range s {
		if (c >= 0x904 && c <= 0x939) || c == 0x950 || (c >= 0x958 && c <= 0x961) || (c >= 0x972 && c <= 0x97F) {
			return true
		}
	}
	return false
}

// ReadTokens writes `raw` to `text` in NFC with hyphenated line breaks rejoined, and its tokens to `out`.
func ReadTokens(raw string, cfg *CompilerConfig, text *[]byte, out *[]Token) {
	*text = (*text)[:0]
	*out = (*out)[:0]
	var nfc []byte
	src := phonetics.NFCOf(raw, &nfc)
	if hasNewline(src) {
		rejoinLineBreaks(src, text)
	} else {
		*text = append(*text, src...)
	}
	scanTokens(string(*text), cfg, out)
}

func scanTokens(text string, cfg *CompilerConfig, out *[]Token) {
	hyphenated := strings.IndexByte(text, '-') >= 0
	afterPada := false
	i := 0
	for i < len(text) {
		for i < len(text) && isWordSep(text[i]) {
			i++
		}
		start := i
		i = wordEnd(text, i)
		if i == start {
			continue
		}
		isCont := endsWithHyphen(text[start:i])
		// An internal ASCII hyphen separates compound members (जहत्-अजहत्, आट्-ग्रहणं).
		sub := start
		k := i
		if hyphenated {
			k = start
		}
		for k <= i {
			if k < i && text[k] != '-' {
				k++
				continue
			}
			a, b := trimDandas(text, sub, k)
			isLast := k == i
			k++
			sub = k
			if a == b {
				continue
			}
			isWord := !isPurePunct(text[a:b], cfg.Allow19cOrtho)
			*out = append(*out, Token{Start: a, End: b, IsWord: isWord, IsContinuation: isCont && isLast, AfterPada: afterPada, Verified: false})
			if isWord && !afterPada {
				afterPada = hasDevanagari(text[a:b])
			}
		}
	}
}
