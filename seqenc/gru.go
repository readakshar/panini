package seqenc

import "github.com/readakshar/panini/internal/libm"

// PyTorch r,z,n gate order. Reset-after: n=tanh(i_n+r*(W_hn*h+b_hn)).
// Parameters are descriptors in one immutable checkpoint. Biases are separate.

type GRUDirection struct {
	Input         Mat
	Recurrent     Mat
	BiasInput     int
	BiasRecurrent int
}

type BiGRU struct {
	Forward  GRUDirection
	Backward GRUDirection
}

// GRUScratch is caller-owned; it is not safe for concurrent use.
type GRUScratch struct {
	Projected []float32
	Recurrent []float32
	Hidden    []float32
}

// NewGRUScratch is Fox's gru_scratch.
func NewGRUScratch(capacity, hidden int) GRUScratch {
	assert(capacity >= 0 && hidden > 0)
	return GRUScratch{
		Projected: make([]float32, capacity*hidden*3),
		Recurrent: make([]float32, hidden*3),
		Hidden:    make([]float32, hidden),
	}
}

// EnsureGRUScratch grows s in place to hold capacity*hidden without reallocating when capacity fits.
func EnsureGRUScratch(s *GRUScratch, capacity, hidden int) {
	assert(capacity >= 0 && hidden > 0)
	needProj := capacity * hidden * 3
	if cap(s.Projected) < needProj {
		s.Projected = make([]float32, needProj)
	} else {
		s.Projected = s.Projected[:needProj]
	}
	if cap(s.Recurrent) < hidden*3 {
		s.Recurrent = make([]float32, hidden*3)
	} else {
		s.Recurrent = s.Recurrent[:hidden*3]
	}
	if cap(s.Hidden) < hidden {
		s.Hidden = make([]float32, hidden)
	} else {
		s.Hidden = s.Hidden[:hidden]
	}
}

func sigmoid(x float32) float32 { return 1 / (1 + libm.Expf(-x)) }

func gruDirection(weights *Safetensors, g GRUDirection, x []float32, length int,
	reverse bool, out []float32, s *GRUScratch) {
	h := g.Recurrent.Cols
	assert(h > 0 && g.Input.Rows == 3*h && g.Recurrent.Rows == 3*h)
	assert(len(s.Hidden) == h && len(s.Recurrent) == 3*h && len(s.Projected) >= length*3*h)
	projected := s.Projected[:length*3*h]
	LinearSeq(weights, g.Input, x[:length*g.Input.Cols], weights.Floats(g.BiasInput), projected)
	clear(s.Hidden)
	for step := range length {
		t := step
		if reverse {
			t = length - 1 - step
		}
		Matvec(weights, g.Recurrent, s.Hidden, weights.Floats(g.BiasRecurrent), s.Recurrent)
		offset := 0
		if reverse {
			offset = h
		}
		if hasAVX2FMA && h%8 == 0 {
			gruStepAVX(&projected[t*3*h], &s.Recurrent[0], &s.Hidden[0], &out[t*2*h+offset], h)
			continue
		}
		for j := range h {
			r := sigmoid(projected[t*3*h+j] + s.Recurrent[j])
			z := sigmoid(projected[t*3*h+h+j] + s.Recurrent[h+j])
			n := libm.Tanhf(projected[t*3*h+2*h+j] + float32(r*s.Recurrent[2*h+j]))
			// Matches torch's n + z * (h - n), including the final FP32 rounding.
			s.Hidden[j] = n + float32(z*(s.Hidden[j]-n))
			out[t*2*h+offset+j] = s.Hidden[j]
		}
	}
}

// Bigru runs one packed sequence from zero initial states. Only [0,length)
// participates in either direction. out is [padded_time,2*hidden]; padding is
// zero. Scratch is caller-owned.
func Bigru(weights *Safetensors, g BiGRU, x []float32, length int, out []float32, s *GRUScratch) {
	input := g.Forward.Input.Cols
	h := g.Forward.Recurrent.Cols
	assert(input > 0 && len(x)%input == 0 && length >= 0 && length <= len(x)/input)
	assert(g.Backward.Input.Cols == input && g.Backward.Recurrent.Cols == h && len(out) == len(x)/input*2*h)
	clear(out)
	gruDirection(weights, g.Forward, x, length, false, out, s)
	gruDirection(weights, g.Backward, x, length, true, out, s)
}
