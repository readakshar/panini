package lattice

// Optional contextual costs, computed once before decoding. SLP1 surface offsets are half-open;
// restorations share a span score. Positive costs discourage an arc. Empty means exactly zero.
// The caller owns the table; lattice imports neither a model nor the verifier.
type ArcScores struct {
	Size  int
	Costs []int // row-major (size + 1)^2, indexed by start, end
}

const MaxArcAdjustment = 4095

func (scores *ArcScores) At(start, end int) int {
	if start < 0 || end < start || end > scores.Size || scores.Size > 256 {
		return 0
	}
	width := scores.Size + 1
	if len(scores.Costs) != width*width {
		return 0
	}
	return max(-MaxArcAdjustment, min(MaxArcAdjustment, scores.Costs[start*width+end]))
}
