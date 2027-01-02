package seqenc

// The AVX2+FMA kernels of dot.go and linear_tile.go, with the same arithmetic.

var hasAVX2FMA = detectAVX2FMA()

func detectAVX2FMA() bool {
	maxLeaf, _, _, _ := cpuid(0, 0)
	if maxLeaf < 7 {
		return false
	}
	_, _, c, _ := cpuid(1, 0)
	const fma, osxsave, avx = 1 << 12, 1 << 27, 1 << 28
	if c&(fma|osxsave|avx) != fma|osxsave|avx {
		return false
	}
	if xgetbv()&6 != 6 { // the system saves the XMM and YMM registers
		return false
	}
	_, b, _, _ := cpuid(7, 0)
	return b&(1<<5) != 0
}

func cpuid(leaf, sub uint32) (a, b, c, d uint32)

func xgetbv() uint32

//go:noescape
func dotF32AVX(w, x []float32, blocks int) float32

//go:noescape
func dotI8AVX(w []int8, x []float32, blocks int) float32

//go:noescape
func linearFourF32AVX(row, x []float32, cols, n int, sums *[4]float32)

//go:noescape
func linearFourI8AVX(row []int8, x []float32, cols, n int, sums *[4]float32)

//go:noescape
func matvecI8FourAVX(q *int8, scales, bias, x, out *float32, rows, cols int)

//go:noescape
func linearFourMatI8AVX(q *int8, scales, bias, x, out *float32, rows, cols int)

//go:noescape
func gruStepAVX(proj, rec, hidden, out *float32, h int)

//go:noescape
func linearEightMatI8AVX(q *int8, scales, bias, x, out *float32, rows, cols int)

//go:noescape
func geluSliceAVX(x *float32, n8 int)
