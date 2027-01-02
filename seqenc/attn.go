package seqenc

import "github.com/readakshar/panini/internal/libm"

type PreNormMHA struct {
	Heads       int
	Norm1Weight int
	Norm1Bias   int
	Qkv         Mat
	QkvBias     int
	Output      Mat
	OutputBias  int
	Norm2Weight int
	Norm2Bias   int
	Fc1         Mat
	Fc1Bias     int
	Fc2         Mat
	Fc2Bias     int
	Eps         float32 // 0 means DefaultEps
}

// AttnScratch is caller-owned; it is not safe for concurrent use.
type AttnScratch struct {
	Norm        []float32
	Qkv         []float32
	Context     []float32
	Residual    []float32
	Scores      []float32
	Feedforward []float32
}

// NewAttnScratch is Fox's attn_scratch.
func NewAttnScratch(capacity, width, ffn int) AttnScratch {
	assert(capacity >= 0 && width > 0 && ffn > 0)
	return AttnScratch{
		Norm:        make([]float32, capacity*width),
		Qkv:         make([]float32, capacity*width*3),
		Context:     make([]float32, capacity*width),
		Residual:    make([]float32, capacity*width),
		Scores:      make([]float32, capacity),
		Feedforward: make([]float32, capacity*ffn),
	}
}

func growF32(s []float32, n int) []float32 {
	if cap(s) < n {
		return make([]float32, n)
	}
	return s[:n]
}

// EnsureAttnScratch grows s in place to hold capacity without reallocating when capacity fits.
func EnsureAttnScratch(s *AttnScratch, capacity, width, ffn int) {
	assert(capacity >= 0 && width > 0 && ffn > 0)
	s.Norm = growF32(s.Norm, capacity*width)
	s.Qkv = growF32(s.Qkv, capacity*width*3)
	s.Context = growF32(s.Context, capacity*width)
	s.Residual = growF32(s.Residual, capacity*width)
	s.Scores = growF32(s.Scores, capacity)
	s.Feedforward = growF32(s.Feedforward, capacity*ffn)
}

// PrenormMha works in place on x, [time,width]: explicit key mask (-1e4), then
// output row mask. Inference only (dropout disabled). All attention, softmax and
// residual arithmetic is FP32.
func PrenormMha(weights *Safetensors, a PreNormMHA, x []float32, mask []bool, s *AttnScratch) {
	w := a.Qkv.Cols
	n := len(mask)
	eps := a.Eps
	if eps == 0 {
		eps = DefaultEps
	}
	assert(w > 0 && a.Heads > 0 && w%a.Heads == 0 && len(x) == n*w)
	assert(a.Qkv.Rows == 3*w && a.Output.Rows == w && a.Output.Cols == w)
	assert(a.Fc1.Cols == w && a.Fc2.Rows == w && a.Fc2.Cols == a.Fc1.Rows)
	d := w / a.Heads
	norm := s.Norm[:n*w]
	qkv := s.Qkv[:n*w*3]
	context := s.Context[:n*w]
	residual := s.Residual[:n*w]
	scores := s.Scores[:n]
	ff := s.Feedforward[:n*a.Fc1.Rows]
	LayerNorm(x, weights.Floats(a.Norm1Weight), weights.Floats(a.Norm1Bias), norm, eps)
	LinearSeq(weights, a.Qkv, norm, weights.Floats(a.QkvBias), qkv)
	divisor := libm.Sqrtf(float32(d))
	for h := range a.Heads {
		for t := range n {
			query := qkv[t*3*w+h*d:][:d]
			for k := range n {
				var sum float32
				key := qkv[k*3*w+w+h*d:][:d]
				for j, q := range query {
					sum += float32(q * key[j])
				}
				if mask[k] {
					scores[k] = sum / divisor
				} else {
					scores[k] = -1.0e4
				}
			}
			Softmax(scores)
			for j := range d {
				var sum float32
				for k := range n {
					sum += float32(scores[k] * qkv[k*3*w+2*w+h*d+j])
				}
				context[t*w+h*d+j] = sum
			}
		}
	}
	LinearSeq(weights, a.Output, context, weights.Floats(a.OutputBias), residual)
	for i := range x {
		x[i] += residual[i]
	}
	LayerNorm(x, weights.Floats(a.Norm2Weight), weights.Floats(a.Norm2Bias), norm, eps)
	LinearSeq(weights, a.Fc1, norm, weights.Floats(a.Fc1Bias), ff)
	GeluExactSlice(ff)
	LinearSeq(weights, a.Fc2, ff, weights.Floats(a.Fc2Bias), residual)
	for t := range n {
		for j := range w {
			if mask[t] {
				x[t*w+j] += residual[t*w+j]
			} else {
				x[t*w+j] = 0
			}
		}
	}
}
