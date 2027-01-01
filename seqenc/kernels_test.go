package seqenc

import (
	"math"
	"math/rand/v2"
	"testing"
)

// The AVX2 kernels and their pure Go forms give the same bits.
func TestKernelsAgreeWithPureGo(t *testing.T) {
	if !hasAVX2FMA {
		t.Skip("no AVX2")
	}
	rng := rand.New(rand.NewPCG(1, 2))
	value := func() float32 { return float32(rng.NormFloat64() * math.Pow(2, float64(rng.IntN(20)-10))) }
	for _, cols := range []int{8, 16, 40, 96, 256, 512} {
		w, q, x := make([]float32, cols), make([]int8, cols), make([]float32, 4*cols)
		for range 50 {
			for i := range w {
				w[i], q[i] = value(), int8(rng.IntN(255)-127)
			}
			for i := range x {
				x[i] = value()
			}
			blocks, n := cols/8, cols/16*16
			if a, b := dotF32AVX(w, x[:cols], blocks), dotF32Go(w, x[:cols], blocks); a != b {
				t.Fatalf("dotF32 %d: %v %v", cols, a, b)
			}
			if a, b := dotI8AVX(q, x[:cols], blocks), dotI8Go(q, x[:cols], blocks); a != b {
				t.Fatalf("dotI8 %d: %v %v", cols, a, b)
			}
			var a, b [4]float32
			linearFourF32AVX(w, x, cols, n, &a)
			linearFourF32Go(w, x, cols, n, &b)
			if a != b {
				t.Fatalf("linearFourF32 %d: %v %v", cols, a, b)
			}
			linearFourI8AVX(q, x, cols, n, &a)
			linearFourI8Go(q, x, cols, n, &b)
			if a != b {
				t.Fatalf("linearFourI8 %d: %v %v", cols, a, b)
			}
		}
	}
}
