// Unicode NFC for texts that nearly always have it already.

package phonetics

// Combining class of the Devanagari letter E0 A5 b2: of the virama and the tone marks, else 0.
func markClass(b2 byte) int {
	if b2 == 0x8D {
		return 9
	}
	if b2 < 0x91 || b2 > 0x94 {
		return 0
	}
	if b2 == 0x92 {
		return 220
	}
	return 230
}

// Fast-path check: returns false ONLY when s is mathematically guaranteed already in Unicode NFC.
// Verified against Unicode NFC invariants: within Devanagari (U+0900..097F), only U+093C (nukta) and
// U+0958..095F compose/decompose, and only U+093C/094D/0951..0954 have non-zero CCC. Marks in the order of their
// classes (the anudatta before the svarita) stay as they are.
func needsNFC(s string) bool {
	// Class of the mark just read, 0 for none; of a mark outside Devanagari the highest, so that none may follow.
	prev := 0
	i := 0
	for i < len(s) {
		b0 := s[i]
		if b0 < 0x80 {
			prev = 0
			i++
			continue
		}
		if i+2 >= len(s) || b0&0xF0 != 0xE0 {
			return true
		}
		b1, b2 := s[i+1], s[i+2]
		if b1&0xC0 != 0x80 || b2&0xC0 != 0x80 {
			return true
		}
		if b0 == 0xE0 && (b1 == 0xA4 || b1 == 0xA5) {
			if b1 == 0xA4 && b2 == 0xBC {
				return true
			}
			if b1 == 0xA5 && b2 >= 0x98 && b2 <= 0x9F {
				return true
			}
			class := 0
			if b1 == 0xA5 {
				class = markClass(b2)
			}
			if class != 0 && class < prev {
				return true
			}
			prev = class
			i += 3
			continue
		}
		if (b0 == 0xE1 && b1 == 0xB3 && b2 >= 0x90) || (b0 == 0xEA && b1 == 0xA3 && b2 >= 0xA0) {
			if prev != 0 {
				return true
			}
			prev = 255
			i += 3
			continue
		}
		if b0 == 0xE2 && b1 == 0x80 && b2 >= 0x82 {
			prev = 0
			i += 3
			continue
		}
		return true
	}
	return false
}

// NFCOf is text in NFC: itself where it is so already, else built in the caller's scratch buf.
func NFCOf(text string, buf *[]byte) string {
	if !needsNFC(text) {
		return text
	}
	*buf = appendNFC(text, (*buf)[:0])
	return string(*buf)
}
