package seqenc

import (
	"errors"
	"fmt"
)

// Mat is a row-major matrix descriptor, borrowing bytes only when used with its
// checkpoint. Construct with Matrix or MatrixAuto; use only with that same
// immutable Safetensors owner.
type Mat struct {
	Rows   int
	Cols   int
	tensor int
	scale  int // the scale tensor of an INT8 matrix, else -1
}

func (m *Mat) IsW8() bool  { return m.scale >= 0 }
func (m *Mat) Params() int { return m.Rows * m.Cols }

var errDimensions = errors.New("seqenc: matrix dimensions must be positive")

func matrixF32Key(s *Safetensors, key string, rows, cols int) (Mat, error) {
	if rows < 1 || cols < 1 {
		return Mat{}, errDimensions
	}
	id, err := s.Tensor(key)
	if err != nil {
		return Mat{}, err
	}
	t := s.Info(id)
	if len(t.Shape) != 2 || t.Shape[0] != rows || t.Shape[1] != cols || t.Dtype != DTypeF32 {
		return Mat{}, fmt.Errorf("seqenc: matrix shape/dtype mismatch: %s", key)
	}
	return Mat{Rows: rows, Cols: cols, tensor: id, scale: -1}, nil
}

// Matrix loads a 2D weight matrix, INT8 ({name}.q and {name}.scale) if w8.
func Matrix(s *Safetensors, name string, rows, cols int, w8 bool) (Mat, error) {
	if rows < 1 || cols < 1 {
		return Mat{}, errDimensions
	}
	key, want := name, DTypeF32
	if w8 {
		key, want = name+".q", DTypeI8
	}
	id, err := s.Tensor(key)
	if err != nil {
		return Mat{}, err
	}
	t := s.Info(id)
	if len(t.Shape) != 2 || t.Shape[0] != rows || t.Shape[1] != cols || t.Dtype != want {
		return Mat{}, fmt.Errorf("seqenc: matrix shape/dtype mismatch: %s", key)
	}
	scale := -1
	if w8 {
		scale, err = Vector(s, name+".scale", rows)
		if err != nil {
			return Mat{}, err
		}
		for _, v := range s.Floats(scale) {
			if v <= 0 {
				return Mat{}, errors.New("seqenc: scale must be positive")
			}
		}
	}
	return Mat{Rows: rows, Cols: cols, tensor: id, scale: scale}, nil
}

// Vector is the index of the 1D FP32 tensor name of n elements.
func Vector(s *Safetensors, name string, n int) (int, error) {
	id, err := s.Tensor(name)
	if err != nil {
		return 0, err
	}
	t := s.Info(id)
	if t.Dtype != DTypeF32 || len(t.Shape) != 1 || t.Shape[0] != n {
		return 0, fmt.Errorf("seqenc: vector shape/dtype mismatch: %s", name)
	}
	return id, nil
}

// MatrixAuto loads a 2D weight matrix in either per-channel INT8 ({name}.q +
// {name}.scale) or FP32 ({name} or {name}.fp32), rejecting ambiguous or
// orphan-scale layouts.
func MatrixAuto(s *Safetensors, name string, rows, cols int) (Mat, error) {
	hasQ := s.Has(name + ".q")
	hasBare := s.Has(name)
	hasFP32 := s.Has(name + ".fp32")
	kinds := 0
	for _, has := range []bool{hasQ, hasBare, hasFP32} {
		if has {
			kinds++
		}
	}
	if kinds > 1 {
		return Mat{}, fmt.Errorf("seqenc: ambiguous precision for matrix %s", name)
	}
	if !hasQ && s.Has(name+".scale") {
		return Mat{}, fmt.Errorf("seqenc: orphan scale tensor for %s", name)
	}
	switch {
	case hasQ:
		return Matrix(s, name, rows, cols, true)
	case hasFP32:
		return matrixF32Key(s, name+".fp32", rows, cols)
	case hasBare:
		return Matrix(s, name, rows, cols, false)
	}
	return Mat{}, fmt.Errorf("seqenc: missing matrix %s", name)
}

// VectorAuto loads a 1D FP32 vector from {name}.fp32 or bare {name}.
func VectorAuto(s *Safetensors, name string, n int) (int, error) {
	hasFP32 := s.Has(name + ".fp32")
	hasBare := s.Has(name)
	if hasFP32 && hasBare {
		return 0, fmt.Errorf("seqenc: ambiguous precision for vector %s", name)
	}
	if hasFP32 {
		return Vector(s, name+".fp32", n)
	}
	return Vector(s, name, n)
}

// Matvec: all inputs and outputs contiguous, no alias with weights or each other.
// FP32 arithmetic. No allocations, no globals, no goroutines. bias is either
// empty or rows elements.
func Matvec(s *Safetensors, m Mat, x, bias, out []float32) {
	assert(len(x) == m.Cols && len(out) == m.Rows && (len(bias) == 0 || len(bias) == m.Rows))
	if m.scale >= 0 {
		q := s.int8s(m.tensor)
		scales := s.Floats(m.scale)
		r := 0
		if hasAVX2FMA && m.Cols%16 == 0 && m.Rows >= 4 {
			rows4 := m.Rows / 4 * 4
			var biasPtr *float32
			if len(bias) > 0 {
				biasPtr = &bias[0]
			}
			matvecI8FourAVX(&q[0], &scales[0], biasPtr, &x[0], &out[0], rows4, m.Cols)
			r = rows4
		}
		for ; r < m.Rows; r++ {
			sum := dotI8(q[r*m.Cols:(r+1)*m.Cols], x)
			var b float32
			if len(bias) > 0 {
				b = bias[r]
			}
			out[r] = float32(sum*scales[r]) + b
		}
		return
	}
	w := s.Floats(m.tensor)
	for r := range m.Rows {
		sum := dotF32(w[r*m.Cols:(r+1)*m.Cols], x)
		var b float32
		if len(bias) > 0 {
			b = bias[r]
		}
		out[r] = sum + b
	}
}

// LinearSeq applies the matrix to each row of x, eight rows at a time on AVX2 (four otherwise).
func LinearSeq(s *Safetensors, m Mat, x, bias, out []float32) {
	assert(m.Cols > 0 && len(x)%m.Cols == 0 && len(out) == len(x)/m.Cols*m.Rows)
	assert(len(bias) == 0 || len(bias) == m.Rows)
	n := len(x) / m.Cols
	t := 0
	if m.scale >= 0 && hasAVX2FMA && m.Cols%8 == 0 && m.Rows > 0 && n >= 8 {
		q := s.int8s(m.tensor)
		scales := s.Floats(m.scale)
		var biasPtr *float32
		if len(bias) > 0 {
			biasPtr = &bias[0]
		}
		for ; t+8 <= n; t += 8 {
			linearEightMatI8AVX(&q[0], &scales[0], biasPtr, &x[t*m.Cols], &out[t*m.Rows], m.Rows, m.Cols)
		}
	}
	for ; t+4 <= n; t += 4 {
		linearFour(s, m, x[t*m.Cols:(t+4)*m.Cols], bias, out[t*m.Rows:(t+4)*m.Rows])
	}
	for ; t < n; t++ {
		Matvec(s, m, x[t*m.Cols:(t+1)*m.Cols], bias, out[t*m.Rows:(t+1)*m.Rows])
	}
}

// EmbeddingLookup copies row id of the matrix to out.
func EmbeddingLookup(s *Safetensors, m Mat, id int, out []float32) {
	assert(id >= 0 && id < m.Rows && len(out) == m.Cols)
	if m.scale >= 0 {
		q := s.int8s(m.tensor)
		scale := s.Floats(m.scale)[id]
		for j := range m.Cols {
			out[j] = float32(float32(q[id*m.Cols+j]) * scale)
		}
		return
	}
	copy(out, s.Floats(m.tensor)[id*m.Cols:(id+1)*m.Cols])
}
