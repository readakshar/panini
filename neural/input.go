package neural

// Input is what the model reads: one window of a verse, and the candidates of one token of it.
type Input struct {
	IDs           []int
	Acc           []int
	WordIDs       []int
	Mask          []bool
	WordMask      []bool
	CandidateMask []bool
	TokenSpans    []int
	ArcSpans      []int
	Spell         []int
	SpellWidth    int
	Kind          []int
	Rule          []int
	Assumed       []float32
	ArcCandidate  []int
	Length        int
	Candidates    int
}
