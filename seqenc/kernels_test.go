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

func TestFusedAVX2MatvecLinearAndGRUStep(t *testing.T) {
	if !hasAVX2FMA {
		t.Skip("no AVX2")
	}
	rng := rand.New(rand.NewPCG(3, 4))
	val := func() float32 { return float32(rng.NormFloat64() * 2.0) }

	// 1. matvecI8FourAVX & linearFourMatI8AVX vs scalar Go
	for _, tc := range [][2]int{{4, 16}, {12, 112}, {64, 256}} {
		rows, cols := tc[0], tc[1]
		q := make([]int8, rows*cols)
		scales := make([]float32, rows)
		bias := make([]float32, rows)
		x := make([]float32, 4*cols)
		for i := range q {
			q[i] = int8(rng.IntN(255) - 127)
		}
		for i := range rows {
			scales[i] = float32(0.01 + rng.Float64()*0.1)
			bias[i] = val()
		}
		for i := range x {
			x[i] = val()
		}

		// matvecI8FourAVX (with and without bias)
		for _, withBias := range []bool{true, false} {
			got := make([]float32, rows)
			var bp *float32
			if withBias {
				bp = &bias[0]
			}
			matvecI8FourAVX(&q[0], &scales[0], bp, &x[0], &got[0], rows, cols)
			for r := range rows {
				ref := dotI8Go(q[r*cols:(r+1)*cols], x[:cols], cols/8) * scales[r]
				if withBias {
					ref += bias[r]
				}
				if diff := math.Abs(float64(got[r] - ref)); diff > 1e-4 {
					t.Fatalf("matvecI8FourAVX rows=%d cols=%d bias=%v r=%d: got=%v ref=%v diff=%v", rows, cols, withBias, r, got[r], ref, diff)
				}
			}
		}

		// linearFourMatI8AVX (with and without bias)
		for _, withBias := range []bool{true, false} {
			got := make([]float32, 4*rows)
			var bp *float32
			if withBias {
				bp = &bias[0]
			}
			linearFourMatI8AVX(&q[0], &scales[0], bp, &x[0], &got[0], rows, cols)
			for r := range rows {
				var sums [4]float32
				linearFourI8Go(q[r*cols:(r+1)*cols], x, cols, cols, &sums)
				for ti := range 4 {
					ref := sums[ti] * scales[r]
					if withBias {
						ref += bias[r]
					}
					if diff := math.Abs(float64(got[ti*rows+r] - ref)); diff > 1e-4 {
						t.Fatalf("linearFourMatI8AVX rows=%d cols=%d bias=%v t=%d r=%d: got=%v ref=%v diff=%v", rows, cols, withBias, ti, r, got[ti*rows+r], ref, diff)
					}
				}
			}
		}
	}

	// 2. gruStepAVX vs scalar sigmoid/tanh over wide range including saturation and near-zero
	h := 256
	proj := make([]float32, 3*h)
	rec := make([]float32, 3*h)
	hidRef := make([]float32, h)
	hidGot := make([]float32, h)
	outRef := make([]float32, h)
	outGot := make([]float32, h)
	for i := range proj {
		proj[i] = float32(rng.NormFloat64() * 5.0)
		rec[i] = float32(rng.NormFloat64() * 5.0)
	}
	// Edge values: 0, tiny, huge +/-
	proj[0], rec[0] = 0, 0
	proj[1], rec[1] = 1e-5, 1e-5
	proj[2], rec[2] = 50, 50
	proj[3], rec[3] = -50, -50
	for i := range h {
		v := float32(rng.NormFloat64())
		hidRef[i], hidGot[i] = v, v
	}
	for j := range h {
		r := sigmoid(proj[j] + rec[j])
		z := sigmoid(proj[h+j] + rec[h+j])
		n := float32(math.Tanh(float64(proj[2*h+j] + float32(r*rec[2*h+j]))))
		hidRef[j] = n + float32(z*(hidRef[j]-n))
		outRef[j] = hidRef[j]
	}
	gruStepAVX(&proj[0], &rec[0], &hidGot[0], &outGot[0], h)
	maxDiff := 0.0
	for j := range h {
		if d := math.Abs(float64(hidGot[j] - hidRef[j])); d > maxDiff {
			maxDiff = d
		}
		if hidGot[j] != outGot[j] {
			t.Fatalf("gruStepAVX out != hidden at %d", j)
		}
	}
	if maxDiff > 1e-6 {
		t.Fatalf("gruStepAVX maxDiff=%e > 1e-6", maxDiff)
	}

	// 3. linearEightMatI8AVX (n=8, rows=12, cols=112) vs dotI8Go
	nSeq, rows, cols := 8, 12, 112
	qSeq := make([]int8, rows*cols)
	scSeq := make([]float32, rows)
	bSeq := make([]float32, rows)
	xSeq := make([]float32, nSeq*cols)
	for i := range qSeq {
		qSeq[i] = int8(rng.IntN(255) - 127)
	}
	for i := range rows {
		scSeq[i] = float32(0.01 + rng.Float64()*0.1)
		bSeq[i] = val()
	}
	for i := range xSeq {
		xSeq[i] = val()
	}
	gotSeq := make([]float32, nSeq*rows)
	linearEightMatI8AVX(&qSeq[0], &scSeq[0], &bSeq[0], &xSeq[0], &gotSeq[0], rows, cols)
	for ti := range nSeq {
		for r := range rows {
			ref := dotI8Go(qSeq[r*cols:(r+1)*cols], xSeq[ti*cols:(ti+1)*cols], cols/8)*scSeq[r] + bSeq[r]
			if d := math.Abs(float64(gotSeq[ti*rows+r] - ref)); d > 1e-4 {
				t.Fatalf("linearEightMatI8AVX t=%d r=%d: got=%v ref=%v diff=%v", ti, r, gotSeq[ti*rows+r], ref, d)
			}
		}
	}

	// 4. geluSliceAVX vs scalar GeluExact over [-12, 12]
	gx := make([]float32, 256)
	gref := make([]float32, 256)
	for i := range gx {
		v := float32(-12.0 + 24.0*float64(i)/255.0)
		gx[i] = v
		gref[i] = GeluExact(v)
	}
	geluSliceAVX(&gx[0], len(gx))
	gMax := 0.0
	for i := range gx {
		if d := math.Abs(float64(gx[i] - gref[i])); d > gMax {
			gMax = d
		}
	}
	if gMax > 2e-6 {
		t.Fatalf("geluSliceAVX maxDiff=%e > 2e-6", gMax)
	}
}
