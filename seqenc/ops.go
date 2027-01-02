package seqenc

import (
	"math"

	"github.com/readakshar/panini/internal/libm"
)

// DefaultEps is LayerNorm's usual epsilon.
const DefaultEps float32 = 1.0e-5

// LayerNorm normalizes contiguous [time,width] rows. Population variance,
// epsilon inside sqrt; x and out may be identical, otherwise must not overlap.
func LayerNorm(x, weight, bias, out []float32, eps float32) {
	w := len(weight)
	assert(w > 0 && len(bias) == w && len(x)%w == 0 && len(out) == len(x) && eps > 0)
	for t := range len(x) / w {
		row := x[t*w:][:w]
		var mean float32
		for _, v := range row {
			mean += v
		}
		mean /= float32(w)
		var variance float32
		for _, v := range row {
			d := v - mean
			variance += float32(d * d)
		}
		inv := 1 / libm.Sqrtf(variance/float32(w)+eps)
		for j, v := range row {
			out[t*w+j] = float32(float32((v-mean)*inv)*weight[j]) + bias[j]
		}
	}
}

// GeluExact is x*(1+erf(x/sqrt 2))/2.
func GeluExact(x float32) float32 {
	return float32(float32(0.5*x) * (1 + libm.Erff(float32(x*0.7071067811865476))))
}

// GeluExactSlice applies GeluExact in place across x, using 8-wide AVX2 when available.
func GeluExactSlice(x []float32) {
	i := 0
	if hasAVX2FMA && len(x) >= 8 {
		n8 := len(x) / 8 * 8
		geluSliceAVX(&x[0], n8)
		i = n8
	}
	for ; i < len(x); i++ {
		x[i] = GeluExact(x[i])
	}
}

// SinusoidalPos adds PyTorch-style sin/cos positions, the first row at position
// first; width must be even. No table allocation.
func SinusoidalPos(x []float32, width, first int) {
	assert(width > 0 && width%2 == 0 && len(x)%width == 0 && first >= 0)
	for j := range width / 2 {
		frequency := libm.Expf(float32(float32(2*j) * float32(-math.Log(10000)/float64(width))))
		for t := range len(x) / width {
			a := float32(float32(first+t) * frequency)
			x[t*width+2*j] += libm.Sinf(a)
			x[t*width+2*j+1] += libm.Cosf(a)
		}
	}
}

// Softmax is stable, explicit FP32. Finite logits required; empty input is valid.
func Softmax(x []float32) {
	if len(x) == 0 {
		return
	}
	peak := x[0]
	for _, v := range x {
		peak = max(peak, v)
	}
	var sum float32
	for i := range x {
		x[i] = libm.Expf(x[i] - peak)
		sum += x[i]
	}
	for i := range x {
		x[i] /= sum
	}
}

// ScatterMean is the mean by group of the valid input rows; empty groups produce
// zeros. counts is scratch.
func ScatterMean(x []float32, width int, ids []int, valid []bool, out []float32, counts []int) {
	assert(width > 0 && len(x) == len(ids)*width && len(valid) == len(ids) && len(out) == len(counts)*width)
	clear(out)
	clear(counts)
	for t, g := range ids {
		if !valid[t] {
			continue
		}
		assert(g >= 0 && g < len(counts))
		counts[g]++
		for j := range width {
			out[g*width+j] += x[t*width+j]
		}
	}
	for g := range counts {
		for j := range width {
			out[g*width+j] /= float32(max(counts[g], 1))
		}
	}
}

// PrefixSum gives FP32 prefix values with float64 running accumulation, matching
// torch.cumsum on the CPU.
func PrefixSum(x []float32, width int, prefix []float32) {
	assert(width > 0 && len(x)%width == 0 && len(prefix) == len(x)+width)
	for j := range width {
		prefix[j] = 0
		var sum float64
		for t := range len(x) / width {
			sum += float64(x[t*width+j])
			prefix[(t+1)*width+j] = float32(sum)
		}
	}
}

// PrefixSpanPool pools a half-open nonempty span; out is [left,right,mean], each
// width elements.
func PrefixSpanPool(x, prefix []float32, width, begin, end int, out []float32) {
	assert(width > 0 && len(x)%width == 0 && len(prefix) == len(x)+width && len(out) == 3*width)
	assert(begin >= 0 && begin < end && end <= len(x)/width)
	for j := range width {
		out[j] = x[begin*width+j]
		out[width+j] = x[(end-1)*width+j]
		out[2*width+j] = (prefix[end*width+j] - prefix[begin*width+j]) / float32(end-begin)
	}
}

// RoundedCost is -scale*score clamped to +-limit and rounded, ties to even. The
// usual scale is 32 and limit 4095.
func RoundedCost(score, scale float32, limit int) int {
	assert(isFinite(score) && isFinite(scale) && limit >= 0 && limit <= 16777216)
	v := max(-float32(limit), min(float32(limit), float32(-scale*score)))
	lo := int(math.Floor(float64(v)))
	fraction := v - float32(lo)
	if fraction > 0.5 || (fraction == 0.5 && lo%2 != 0) {
		return lo + 1
	}
	return lo
}

func isFinite(x float32) bool { return x-x == 0 }

func assert(ok bool) {
	if !ok {
		panic("seqenc: assertion failed")
	}
}
