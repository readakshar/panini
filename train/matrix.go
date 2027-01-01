package train

import "github.com/readakshar/panini/train/ranker"

// The tiers' weight tables, and the examples as the ranker's groups.

// SlotsOf is tier A0's 10,240 weights, and tier S's 98,304, whose frequency table brings it
// to 128 KiB.
func SlotsOf(tier int) int {
	if tier == TierA0 {
		return 10240
	}
	return 131072 - PriorBytes
}

func TierName(tier int) string {
	if tier == TierA0 {
		return "a0"
	}
	return "s"
}

// BuildMatrix makes group i of example i, its candidates the readings in the analyzer's
// order. Track A's gold always has two pieces, by how it was made: its readings with other
// counts are masked, or the model would learn that two pieces are right.
func BuildMatrix(d *Dataset, tier int, priors *Priors) *ranker.Matrix {
	m := ranker.NewMatrix(SlotsOf(tier))
	f := &Features{Slots: m.Slots}
	var pieces []string
	var kinds []byte
	for _, e := range d.Exs {
		fold := Folds
		if e.Split == Train {
			fold = FoldOf(d.Books[e.Book])
		}
		x := d.Context(e)
		m.AddGroup(int(e.Gold))
		for k := range int(e.Cands) {
			r := d.Reading(e, k, &pieces, &kinds)
			ListFeatures(tier, priors.Table(fold), &x, &r, f)
			m.AddCandidate(f.Idx[:f.N], f.Val[:f.N], e.Track == 'A' && len(r.Pieces) != 2)
		}
	}
	return m
}
