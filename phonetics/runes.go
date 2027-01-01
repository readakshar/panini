// UTF-8 decoding for the Devanagari readers.

package phonetics

import "slices"

// PushRunes appends the code points of text; each malformed byte is U+FFFD. Devanagari is three
// bytes a letter, E0 A4..A5 xx, and is read directly.
func PushRunes(text string, out *[]uint32) {
	*out = slices.Grow(*out, len(text)/3+8)
	i := 0
	for i < len(text) {
		b := text[i]
		if b < 0x80 {
			*out = append(*out, uint32(b))
			i++
		} else if b == 0xE0 && i+2 < len(text) && (text[i+1] == 0xA4 || text[i+1] == 0xA5) && text[i+2]&0xC0 == 0x80 {
			*out = append(*out, uint32(text[i+1]&0x3F)<<6|uint32(text[i+2]&0x3F))
			i += 3
		} else {
			from := i
			i++
			for i < len(text) && text[i]&0xC0 == 0x80 {
				i++
			}
			for _, r := range text[from:i] {
				*out = append(*out, uint32(r))
			}
		}
	}
}
