package lexicon

import "encoding/binary"

// load64 is the eight bytes of s from i, little-endian.
func load64(s string, i int) uint64 {
	_ = s[i+7]
	return uint64(s[i]) | uint64(s[i+1])<<8 | uint64(s[i+2])<<16 | uint64(s[i+3])<<24 |
		uint64(s[i+4])<<32 | uint64(s[i+5])<<40 | uint64(s[i+6])<<48 | uint64(s[i+7])<<56
}

// resize cuts s to n entries, or fills it up to n with v.
func resize[T any](s []T, n int, v T) []T {
	if n <= len(s) {
		return s[:n]
	}
	for len(s) < n {
		s = append(s, v)
	}
	return s
}

// load64b is load64 of a byte slice, which it does not copy.
func load64b(s []byte, i int) uint64 {
	return binary.LittleEndian.Uint64(s[i:])
}
