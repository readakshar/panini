// Untrusted-input sanitation for live tool calls: every CLI entry point passes raw argv/stdin
// text through here so that downstream code (and JSON output) only ever sees valid UTF-8.

package phonetics

import "unicode/utf8"

func isBadControl(c byte) bool {
	return (c < 0x20 && c != '\t' && c != '\n' && c != '\r') || c == 0x7F
}

// Whether s needs rewriting: malformed UTF-8 or a C0/DEL control other than tab/newline/CR.
func needsSanitize(s string) bool {
	for i := 0; i < len(s); i++ {
		if isBadControl(s[i]) {
			return true
		}
	}
	return !utf8.ValidString(s)
}

// SanitizeInput appends s to out with malformed UTF-8 replaced by U+FFFD (one per bad byte) and
// C0/DEL controls (other than tab, newline and CR) replaced by a space. Valid, control-free input
// is copied unchanged.
func SanitizeInput(s string, out *[]byte) {
	if !needsSanitize(s) {
		*out = append(*out, s...)
		return
	}
	i := 0
	for i < len(s) {
		c := s[i]
		if c < 0x80 {
			if isBadControl(c) {
				*out = append(*out, ' ')
			} else {
				*out = append(*out, c)
			}
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n <= 1 {
			*out = utf8.AppendRune(*out, utf8.RuneError)
			i++
			continue
		}
		*out = append(*out, s[i:i+n]...)
		i += n
	}
}
