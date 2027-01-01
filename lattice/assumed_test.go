package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

func TestOneAssumedArcIsBoundedAndNeverProvesAToken(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var ps Proposals
	var rs Readings
	scores := ArcScores{}
	w := "rAmakjapulaH"
	must(t, ProposalReadings(lx, w, false, 16, 250, 16, true, &scores, &lat, &ps, &rs))
	found := false
	for p := 0; p < rs.Count(); p++ {
		must(t, rs.Assumptions(p) <= 1)
		if rs.Assumptions(p) == 1 {
			must(t, !rs.Proves(p))
			must(t, rs.Pieces(p) >= 2)
			found = true
		}
	}
	must(t, found)
	must(t, rs.Count() <= 16)
	must(t, !ProposalReadings(lx, w, false, 16, 250, 16, false, &scores, &lat, &ps, &rs))
	for _, p := range []string{"abc1", "kHaka", "Haka", "kkkkt", "aaii", "rA"} {
		must(t, !assumedShape(p))
	}
}

func TestSpanCostsAreAddedBeforePruningAndEmptyIsZero(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var ps Proposals
	var rs Readings
	w := "rAmakjapulaH"
	empty := ArcScores{}
	must(t, ProposalReadings(lx, w, false, 1, 250, 1, true, &empty, &lat, &ps, &rs))
	cost := rs.Cost[0]
	table := make([]int, (len(w)+1)*(len(w)+1))
	table[4*(len(w)+1)+len(w)] = -100
	scores := ArcScores{Size: len(w), Costs: table}
	must(t, ProposalReadings(lx, w, false, 1, 250, 1, true, &scores, &lat, &ps, &rs))
	must(t, rs.Cost[0] == cost-100)
	must(t, !rs.Proves(0))
}
