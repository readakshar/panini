// BLAKE2b with an eight-byte digest, used only for the model's rule features.

package neural

import (
	"encoding/binary"
	"math/bits"
)

var blakeIV = [8]uint64{0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1, 0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179}

var blakeSigma = [160]uint8{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3,
	11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4,
	7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8,
	9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13,
	2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9,
	12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11,
	13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10,
	6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5,
	10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0,
}

func mix(v *[16]uint64, a, b, c, d int, x, y uint64) {
	v[a] += v[b] + x
	v[d] = bits.RotateLeft64(v[d]^v[a], -32)
	v[c] += v[d]
	v[b] = bits.RotateLeft64(v[b]^v[c], -24)
	v[a] += v[b] + y
	v[d] = bits.RotateLeft64(v[d]^v[a], -16)
	v[c] += v[d]
	v[b] = bits.RotateLeft64(v[b]^v[c], -63)
}

// Blake2b8 is the BLAKE2b digest of s with an eight-byte output.
func Blake2b8(s string) uint64 {
	h := blakeIV
	h[0] ^= 0x01010008
	pos := 0
	for {
		n := min(128, len(s)-pos)
		var block [128]byte
		copy(block[:], s[pos:pos+n])
		var m, v [16]uint64
		for i := range 16 {
			m[i] = binary.LittleEndian.Uint64(block[i*8:])
		}
		for i := range 8 {
			v[i] = h[i]
			v[i+8] = blakeIV[i]
		}
		v[12] ^= uint64(pos + n)
		if pos+n == len(s) {
			v[14] ^= 0xffffffffffffffff
		}
		for r := range 12 {
			p := blakeSigma[(r%10)*16 : (r%10+1)*16]
			for i := range 4 {
				mix(&v, i, i+4, i+8, i+12, m[p[2*i]], m[p[2*i+1]])
			}
			for i := range 4 {
				mix(&v, i, (i+1)%4+4, (i+2)%4+8, (i+3)%4+12, m[p[8+2*i]], m[p[9+2*i]])
			}
		}
		for i := range 8 {
			h[i] ^= v[i] ^ v[i+8]
		}
		pos += n
		if pos == len(s) {
			break
		}
	}
	return h[0]
}

// RuleBucket is the model's feature bucket of a junction rule name.
func RuleBucket(rule string) int {
	return int(Blake2b8(rule) % 64)
}
