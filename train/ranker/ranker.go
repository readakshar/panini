// Package ranker is a sparse linear listwise reranker, on the CPU. A baseline gives each
// query an ordered list of candidates; the model learns from labeled lists when another
// candidate than the baseline's first is the right one. It is one weight per feature slot,
// so a trained scorer is a table of int8 and a loop.
//
//	m := ranker.NewMatrix(slots)              // feature indices are 0..slots
//	m.AddGroup(gold)                          // a query, and which candidate is right
//	m.AddCandidate(idx, val, false)           // its candidates, the baseline's first
//	w := ranker.Train(m, cfg, rows)           // listwise softmax, AdaGrad, L2
//	q := ranker.Quantize(w)
//	s := m.ScoresQ(&q)                        // every candidate's score
//	tau := ranker.Calibrate(m, s, dev, 0.005)
//	fmt.Println(ranker.TallyOf(m, s, test, tau).Line())
//
// Sweep trains a grid of configurations at once and CrossValidate scores each group by a
// model that did not see its fold. Every result is the same bits for any number of threads.
//
// Feature values are integers: a quantized score is then an exact integer sum, the same on
// every machine. Hash features into 0..slots before adding them; the package knows nothing
// of what they mean.
//
// A Matrix is built by one goroutine; once built it is only read.
package ranker

import "fmt"

// Candidate is one candidate of a group: its features are Idx[At:At+N] and Val[At:At+N].
type Candidate struct {
	At     int32
	N      int32
	Masked bool // training leaves it out of its group's softmax
}

// Group is the candidates of one query, in the baseline's order: Cands[First:First+N].
type Group struct {
	First int32
	N     int32
	Gold  int32 // which of them is right, from 0
}

// Matrix holds every candidate's features, in compressed rows. Built once and then only
// read, so training goroutines share it.
type Matrix struct {
	Slots  int // the size of the weight table
	Groups []Group
	Cands  []Candidate
	Idx    []int32
	Val    []int32
}

// NewMatrix is Fox's ranker.matrix.
func NewMatrix(slots int) *Matrix {
	if slots < 1 || slots > 0x7FFFFFFF {
		panic(fmt.Sprintf("ranker.matrix: %d slots", slots))
	}
	return &Matrix{Slots: slots}
}

// AddGroup starts a group whose candidate gold (from 0) is right, and gives its index.
// The candidates added next are its own.
func (m *Matrix) AddGroup(gold int) int {
	if gold < 0 || gold > 0x7FFFFFFF {
		panic(fmt.Sprintf("ranker.add_group: gold %d", gold))
	}
	m.Groups = append(m.Groups, Group{First: int32(len(m.Cands)), N: 0, Gold: int32(gold)})
	return len(m.Groups) - 1
}

// AddCandidate adds a candidate to the last group. An index given twice counts twice. A
// masked candidate is scored like any other, but training does not compare the right one
// with it: for one that the way the labels were made could never have chosen.
func (m *Matrix) AddCandidate(idx, val []int32, masked bool) {
	if len(m.Groups) == 0 {
		panic("ranker.add_candidate: no group")
	}
	if len(idx) != len(val) || len(m.Idx)+len(idx) > 0x7FFFFFFF {
		panic(fmt.Sprintf("ranker.add_candidate: %d indices and %d values after %d", len(idx), len(val), len(m.Idx)))
	}
	for _, i := range idx {
		if i < 0 || int(i) >= m.Slots {
			panic(fmt.Sprintf("ranker.add_candidate: index %d of %d slots", i, m.Slots))
		}
	}
	m.Cands = append(m.Cands, Candidate{At: int32(len(m.Idx)), N: int32(len(idx)), Masked: masked})
	m.Idx = append(m.Idx, idx...)
	m.Val = append(m.Val, val...)
	m.Groups[len(m.Groups)-1].N++
}

// Score is candidate c's score by the float weights. c counts over the whole matrix.
func (m *Matrix) Score(w []float32, c int) float32 {
	own := m.Cands[c]
	var s float32
	idx := m.Idx[own.At : own.At+own.N]
	val := m.Val[own.At:][:len(idx)]
	for j, x := range idx {
		s += float32(w[x] * float32(val[j]))
	}
	return s
}

// Scores is every candidate's score by the float weights.
func (m *Matrix) Scores(w []float32) []float64 {
	out := make([]float64, len(m.Cands))
	for c := range m.Cands {
		out[c] = float64(m.Score(w, c))
	}
	return out
}

// OfGroup is the scores of group g's candidates, of scores that has one for every
// candidate.
func (m *Matrix) OfGroup(scores []float64, g int) []float64 {
	own := m.Groups[g]
	return scores[own.First : own.First+own.N]
}
