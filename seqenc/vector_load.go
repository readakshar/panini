package seqenc

import "math"

// lanes is a vector of eight float32, as the SIMD kernels hold one.
type lanes [8]float32

func load8(x []float32, at int) *lanes { return (*lanes)(x[at : at+8]) }

func loadq8(x []int8, at int) (v lanes) {
	for i, q := range x[at : at+8] {
		v[i] = float32(q)
	}
	return v
}

// fma adds a*b to l, lane by lane, each with one rounding.
func (l *lanes) fma(a, b *lanes) {
	for i := range l {
		l[i] = fma32(a[i], b[i], l[i])
	}
}

// sum adds the lanes in the order the vector reduction does: halves, then pairs.
func (l *lanes) sum() float32 {
	even := float32(l[0]+l[4]) + float32(l[2]+l[6])
	odd := float32(l[1]+l[5]) + float32(l[3]+l[7])
	return even + odd
}

// fma32 is a*b+c rounded once to float32. The product is exact in float64; the
// sum is rounded to odd there, so that the second rounding is the right one.
func fma32(a, b, c float32) float32 {
	p := float64(float64(a) * float64(b))
	q := float64(c)
	s := float64(p + q)
	t := float64(s - p)
	err := float64(p-float64(s-t)) + float64(q-t)
	if err != 0 && err == err { // inexact and finite
		bits := math.Float64bits(s)
		if bits&1 == 0 {
			if (err > 0) == (s > 0) {
				bits++
			} else {
				bits--
			}
			s = math.Float64frombits(bits)
		}
	}
	return float32(s)
}
