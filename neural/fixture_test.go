package neural

// tensor is one entry of the parity file's inputs.
type tensor struct {
	Shape  []int     `json:"shape"`
	Values []float64 `json:"values"`
}

type flags struct {
	Shape  []int  `json:"shape"`
	Values []bool `json:"values"`
}

type fixtureInput struct {
	IDs           tensor `json:"ids"`
	Acc           tensor `json:"acc"`
	WordIDs       tensor `json:"word_ids"`
	Mask          flags  `json:"mask"`
	WordMask      flags  `json:"word_mask"`
	CandidateMask flags  `json:"candidate_mask"`
	TokenSpans    tensor `json:"token_spans"`
	ArcSpans      tensor `json:"arc_spans"`
	Spell         tensor `json:"spell"`
	Kind          tensor `json:"kind"`
	Rule          tensor `json:"rule"`
	Assumed       tensor `json:"assumed"`
	ArcCandidate  tensor `json:"arc_candidate"`
	Lengths       tensor `json:"lengths"`
}

func ints(v []float64) []int {
	out := make([]int, len(v))
	for i, x := range v {
		out[i] = int(x)
	}
	return out
}

func (v *fixtureInput) input() Input {
	var b Input
	b.IDs = ints(v.IDs.Values)
	b.Acc = ints(v.Acc.Values)
	b.WordIDs = ints(v.WordIDs.Values)
	b.Mask = v.Mask.Values
	b.WordMask = v.WordMask.Values
	b.CandidateMask = v.CandidateMask.Values
	b.TokenSpans = ints(v.TokenSpans.Values)
	b.ArcSpans = ints(v.ArcSpans.Values)
	b.Spell = ints(v.Spell.Values)
	b.SpellWidth = v.Spell.Shape[1]
	b.Kind = ints(v.Kind.Values)
	b.Rule = ints(v.Rule.Values)
	for _, x := range v.Assumed.Values {
		b.Assumed = append(b.Assumed, float32(x))
	}
	b.ArcCandidate = ints(v.ArcCandidate.Values)
	b.Length = int(v.Lengths.Values[0])
	b.Candidates = v.CandidateMask.Shape[1]
	if v.IDs.Shape[0] != 1 {
		panic("fixture: one verse per input")
	}
	return b
}
