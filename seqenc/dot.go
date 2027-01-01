package seqenc

// Four independent 8-lane accumulators, then a scalar tail. The reduction order
// is fixed and the multiply-add is fused (single rounding), so the AVX2 and pure
// Go forms give the same bits; the tail is not fused. No reassociation.

func dotF32(w, x []float32) float32 {
	assert(len(w) == len(x))
	n := len(x) / 8 * 8
	var sum float32
	if hasAVX2FMA {
		sum = dotF32AVX(w, x, n/8)
	} else {
		sum = dotF32Go(w, x, n/8)
	}
	for j := n; j < len(x); j++ {
		sum += float32(w[j] * x[j])
	}
	return sum
}

func dotI8(w []int8, x []float32) float32 {
	assert(len(w) == len(x))
	n := len(x) / 8 * 8
	var sum float32
	if hasAVX2FMA {
		sum = dotI8AVX(w, x, n/8)
	} else {
		sum = dotI8Go(w, x, n/8)
	}
	for j := n; j < len(x); j++ {
		sum += float32(float32(w[j]) * x[j])
	}
	return sum
}

func dotF32Go(w, x []float32, blocks int) float32 {
	var acc [4]lanes
	i := 0
	for ; i+4 <= blocks; i += 4 {
		for k := range 4 {
			acc[k].fma(load8(w, (i+k)*8), load8(x, (i+k)*8))
		}
	}
	for ; i < blocks; i++ {
		acc[0].fma(load8(w, i*8), load8(x, i*8))
	}
	return reduce(&acc)
}

func dotI8Go(w []int8, x []float32, blocks int) float32 {
	var acc [4]lanes
	i := 0
	for ; i+4 <= blocks; i += 4 {
		for k := range 4 {
			v := loadq8(w, (i+k)*8)
			acc[k].fma(&v, load8(x, (i+k)*8))
		}
	}
	for ; i < blocks; i++ {
		v := loadq8(w, i*8)
		acc[0].fma(&v, load8(x, i*8))
	}
	return reduce(&acc)
}

// reduce is ((a+b)+(c+d)).sum().
func reduce(acc *[4]lanes) float32 {
	var l lanes
	for i := range l {
		l[i] = float32(acc[0][i]+acc[1][i]) + float32(acc[2][i]+acc[3][i])
	}
	return l.sum()
}
