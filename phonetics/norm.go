// Unicode NFC (UAX #15, Unicode 18.0.0): canonical decomposition, canonical ordering by combining
// class and canonical composition, as the norm package the Fox build used. Tables: nfc_tables.go.

package phonetics

import (
	"cmp"
	"slices"
	"unicode/utf8"
)

const (
	hangulSBase  = 0xAC00
	hangulLBase  = 0x1100
	hangulVBase  = 0x1161
	hangulTBase  = 0x11A7
	hangulSCount = 11172
	hangulNCount = 588
	hangulTCount = 28
	hangulLCount = 19
	hangulVCount = 21
)

// ccc is the Canonical Combining Class of code point r.
func ccc(r uint32) uint8 {
	if r < 0x0300 {
		return 0
	}
	if i, ok := slices.BinarySearch(nfcCCCCp[:], r); ok {
		return nfcCCCVal[i]
	}
	return 0
}

// decompRune appends the full recursive canonical decomposition of r to out.
func decompRune(r uint32, out []uint32) []uint32 {
	if r >= hangulSBase && r < hangulSBase+hangulSCount {
		si := r - hangulSBase
		out = append(out, hangulLBase+si/hangulNCount, hangulVBase+(si%hangulNCount)/hangulTCount)
		if t := hangulTBase + si%hangulTCount; t != hangulTBase {
			out = append(out, t)
		}
		return out
	}
	if r >= 0x00C0 {
		if i, ok := slices.BinarySearch(nfcDecCp[:], r); ok {
			out = decompRune(nfcDecA[i], out)
			if b := nfcDecB[i]; b != 0 {
				out = decompRune(b, out)
			}
			return out
		}
	}
	return append(out, r)
}

// composePair composes the canonical pair (a, b) into a single code point, or returns 0.
func composePair(a, b uint32) uint32 {
	// Hangul L + V -> LV
	if a >= hangulLBase && a < hangulLBase+hangulLCount && b >= hangulVBase && b < hangulVBase+hangulVCount {
		return hangulSBase + ((a-hangulLBase)*hangulVCount+(b-hangulVBase))*hangulTCount
	}
	// Hangul LV + T -> LVT
	if a >= hangulSBase && a < hangulSBase+hangulSCount && (a-hangulSBase)%hangulTCount == 0 && b > hangulTBase && b < hangulTBase+hangulTCount {
		return a + (b - hangulTBase)
	}
	if i, ok := slices.BinarySearch(nfcCompKey[:], uint64(a)<<21|uint64(b)); ok {
		return nfcCompVal[i]
	}
	return 0
}

// canonicalOrder puts each run of combining marks (ccc > 0) into Canonical Ordering: by ccc, marks
// of one class staying in their order.
func canonicalOrder(runes []uint32) {
	for i := 0; i < len(runes); i++ {
		if ccc(runes[i]) == 0 {
			continue
		}
		end := i + 1
		for end < len(runes) && ccc(runes[end]) != 0 {
			end++
		}
		if end-i > 1 {
			slices.SortStableFunc(runes[i:end], func(a, b uint32) int { return cmp.Compare(ccc(a), ccc(b)) })
		}
		i = end // the starter that ended the run
	}
}

func composeInPlace(buf []uint32) []uint32 {
	if len(buf) < 2 {
		return buf
	}
	starter := -1
	lastCC := uint8(0)
	w := 0
	for _, ch := range buf {
		cc := ccc(ch)
		if starter >= 0 && (lastCC < cc || lastCC == 0) {
			if comp := composePair(buf[starter], ch); comp != 0 {
				buf[starter] = comp
				continue
			}
		}
		if cc == 0 {
			starter = w
			lastCC = 0
		} else {
			lastCC = cc
		}
		buf[w] = ch
		w++
	}
	return buf[:w]
}

// appendNFC appends the NFC of s to out; each malformed byte of s becomes U+FFFD.
func appendNFC(s string, out []byte) []byte {
	buf := make([]uint32, 0, len(s))
	for _, r := range s {
		buf = decompRune(uint32(r), buf)
	}
	canonicalOrder(buf)
	for _, r := range composeInPlace(buf) {
		out = utf8.AppendRune(out, rune(r))
	}
	return out
}
