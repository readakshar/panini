package libm

import "math"

// sinf and cosf are the Arm optimized routines that glibc uses, in the variant
// compiled with FMA.

type sincosPoly struct{ c0, c1, c2, c3, c4, s1, s2, s3 float64 }

var sincosPolys = [2]sincosPoly{
	{
		0x1p0, -0x1.ffffffd0c621cp-2, 0x1.55553e1068f19p-5, -0x1.6c087e89a359dp-10, 0x1.99343027bf8c3p-16,
		-0x1.555545995a603p-3, 0x1.1107605230bc4p-7, -0x1.994eb3774cf24p-13,
	},
	{
		-0x1p0, 0x1.ffffffd0c621cp-2, -0x1.55553e1068f19p-5, 0x1.6c087e89a359dp-10, -0x1.99343027bf8c3p-16,
		-0x1.555545995a603p-3, 0x1.1107605230bc4p-7, -0x1.994eb3774cf24p-13,
	},
}

var quadrantSign = [4]float64{1, -1, -1, 1}

const (
	halfPiHi = 0x1.921fb54442d18p0
	// 2/pi * 2^24
	halfPiInv = 0x1.45f306dc9c883p-1 * 0x1p24
)

func sinPoly(x, x2 float64, p *sincosPoly, n int) float32 {
	if n&1 == 0 {
		x3 := float64(x * x2)
		s1 := math.FMA(x2, p.s3, p.s2)
		x7 := float64(x3 * x2)
		s := math.FMA(x3, p.s1, x)
		return float32(math.FMA(x7, s1, s))
	}
	x4 := float64(x2 * x2)
	c2 := math.FMA(x2, p.c4, p.c3)
	c1 := math.FMA(x2, p.c1, p.c0)
	x6 := float64(x4 * x2)
	c := math.FMA(x4, p.c2, c1)
	return float32(math.FMA(x6, c2, c))
}

// sincos gives sin(y) for flip 0 and cos(y) for flip 1.
func sincos(y float32, flip int) float32 {
	x := float64(y)
	top := math.Float32bits(y) >> 20 & 0x7ff
	const (
		topPio4  = 0x3f4 // of pi/4
		topTiny  = 0x398 // of 2^-12
		topLarge = 0x42f // of 120
		topInf   = 0x7f8
	)
	switch {
	case top < topPio4:
		if top < topTiny {
			if flip == 1 {
				return 1
			}
			return y
		}
		return sinPoly(x, float64(x*x), &sincosPolys[0], flip)
	case top >= topInf:
		return float32(math.NaN())
	}
	var n, quadrant int
	var r float64
	if top < topLarge {
		n = int((int32(float64(x*halfPiInv)) + 0x800000) >> 24)
		r = math.FMA(-float64(n), halfPiHi, x)
		quadrant = n
	} else {
		// Reduce |y| by pi/2, then give the quadrant the sign of y.
		a := math.Abs(x)
		var k float64
		k, r = reduceLarge(a)
		n = int(k)
		quadrant = n
		if math.Signbit(x) {
			quadrant++
		}
	}
	p := &sincosPolys[0]
	if quadrant&2 != 0 {
		p = &sincosPolys[1]
	}
	return sinPoly(float64(r*quadrantSign[quadrant&3]), float64(r*r), p, n^flip)
}

// Sinf is glibc's sinf.
func Sinf(x float32) float32 { return sincos(x, 0) }

// Cosf is glibc's cosf.
func Cosf(x float32) float32 { return sincos(x, 1) }
