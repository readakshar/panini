package ranker

import "math"

// Weights as int8, whose scores are exact integers.

// Never is the margin, in int8 units, that no lead reaches: never override the baseline.
const Never = 1 << 40

type Quantized struct {
	W     []int8
	Scale float64 // an integer score times Scale is a float score
}

// Quantize puts the weights in 255 steps, symmetric about zero. The largest is 127 or -127.
func Quantize(w []float32) Quantized {
	var top float32
	for _, x := range w {
		top = max(top, float32(math.Abs(float64(x))))
	}
	q := Quantized{Scale: 1.0, W: make([]int8, 0, len(w))}
	if top > 0 {
		q.Scale = float64(top) / 127.0
	}
	for _, x := range w {
		q.W = append(q.W, int8(int(math.Round(float64(x)/q.Scale))))
	}
	return q
}

// ScoreInt is candidate c's score in int8 units.
func (m *Matrix) ScoreInt(q []int8, c int) int {
	own := m.Cands[c]
	s := 0
	for j := int(own.At); j < int(own.At)+int(own.N); j++ {
		s += int(q[m.Idx[j]]) * int(m.Val[j])
	}
	return s
}

// ScoresQ is every candidate's score by the int8 weights, scaled to compare with the float
// ones.
func (m *Matrix) ScoresQ(q *Quantized) []float64 {
	out := make([]float64, len(m.Cands))
	for c := range m.Cands {
		out[c] = float64(float64(m.ScoreInt(q.W, c)) * q.Scale)
	}
	return out
}

// Units is the least whole lead that is at least tau, 1 or more; Never for NoMargin.
func (q *Quantized) Units(tau float64) int {
	if tau >= NoMargin {
		return Never
	}
	return max(int(math.Ceil(tau/q.Scale)), 1)
}

// Tau is the tau that takes the leads of units or more and no others: halfway to the lead
// below, so that rounding in a scaled score cannot move one across.
func (q *Quantized) Tau(units int) float64 {
	if units >= Never {
		return NoMargin
	}
	return float64((float64(units) - 0.5) * q.Scale)
}
