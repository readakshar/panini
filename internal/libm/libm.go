// Package libm gives the float32 functions of the C library that the Fox build
// of panini called (glibc 2.43), bit for bit, so that scores and trained weights
// stay the same in Go.
package libm

import (
	"math"
	"math/big"
)

// expTable[i] is the bits of 2^(i/32), less i<<47.
var expTable = func() (t [32]uint64) {
	root := new(big.Float).SetPrec(200).SetInt64(2)
	for range 5 {
		root.Sqrt(root)
	}
	p := new(big.Float).SetPrec(200).SetInt64(1)
	for i := range t {
		f, _ := p.Float64()
		t[i] = math.Float64bits(f) - uint64(i)<<47
		p.Mul(p, root)
	}
	return t
}()

// Expf is glibc's expf (the Arm optimized routine), computed in float64.
func Expf(x float32) float32 {
	const (
		n      = 32
		invLn2 = 0x1.71547652b82fep+0 * n
		shift  = 0x1.8p+52
		c0     = 0x1.c6af84b912394p-5 / n / n / n
		c1     = 0x1.ebfce50fac4f3p-3 / n / n
		c2     = 0x1.62e42ff0c52d6p-1 / n
	)
	bits := math.Float32bits(x)
	if bits>>20&0x7ff >= math.Float32bits(88)>>20 { // |x| >= 88, or nan
		switch {
		case bits == 0xff800000: // -inf
			return 0
		case bits>>20&0x7ff >= 0x7f8:
			return x + x
		case x > 0x1.62e42ep6:
			return float32(math.Inf(1))
		case x < -0x1.9fe368p6:
			return 0
		}
	}
	xd := float64(x)
	// The C library's FMA variant contracts each multiply-add.
	kd := math.FMA(invLn2, xd, shift)
	ki := math.Float64bits(kd)
	kd -= shift
	r := math.FMA(invLn2, xd, -kd)
	sc := math.Float64frombits(expTable[ki%n] + ki<<47)
	z := math.FMA(c0, r, c1)
	r2 := float64(r * r)
	y := math.FMA(c2, r, 1)
	y = math.FMA(z, r2, y)
	return float32(y * sc)
}

// Tanhf is the correctly rounded tanh, as glibc 2.41 and later give it.
func Tanhf(x float32) float32 { return float32(math.Tanh(float64(x))) }

// Erff is the correctly rounded erf, as glibc 2.41 and later give it.
func Erff(x float32) float32 { return float32(math.Erf(float64(x))) }

// Sqrtf is the correctly rounded square root.
func Sqrtf(x float32) float32 { return float32(math.Sqrt(float64(x))) }
