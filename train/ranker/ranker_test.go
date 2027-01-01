package ranker

import (
	"math"
	"slices"
	"testing"

	"github.com/readakshar/panini/internal/splitmix"
)

const slots = 64

type fixtureData struct {
	m     *Matrix
	train []Row
	test  []int32
	folds []int32
}

// n groups of 2 to 5 candidates, the right one at random: feature 1 is the right one's,
// features 2 and 3 the others', and the rest is noise. The baseline's order says nothing.
// One group in four is for testing, in no fold.
func fixture(n int) fixtureData {
	f := fixtureData{m: NewMatrix(slots)}
	rng := splitmix.New(7)
	for i := range n {
		size := 2 + int(rng.Below(4))
		gold := int(rng.Below(uint64(size)))
		g := f.m.AddGroup(gold)
		for k := range size {
			mark := int32(1)
			if k != gold {
				mark = 2 + int32(rng.Below(2))
			}
			idx := []int32{mark, 4 + int32(rng.Below(60))}
			val := []int32{1, 1 + int32(rng.Below(2))}
			f.m.AddCandidate(idx, val, false)
		}
		if i%4 == 3 {
			f.test = append(f.test, int32(g))
			f.folds = append(f.folds, -1)
		} else {
			f.train = append(f.train, Row{Group: int32(g), Weight: 1.0})
			f.folds = append(f.folds, int32(i%3))
		}
	}
	return f
}

func config() Config { return Config{Lr: 0.05, L2: 1.0e-4, Epochs: 10, Batch: 32, Seed: 1} }

func TestLearnsWhatTheBaselineDoesNotKnow(t *testing.T) {
	f := fixture(400)
	w := Train(f.m, config(), f.train)
	q := Quantize(w)
	float := f.m.Scores(w)
	int8s := f.m.ScoresQ(&q)
	tally := TallyOf(f.m, float, f.test, 0)
	if !(tally.Base < tally.N) || tally.Right != tally.N || TallyOf(f.m, int8s, f.test, 0).Right != tally.N {
		t.Fatal(tally.Line())
	}
	for i, x := range w {
		if !(math.Abs(float64(x)-float64(q.W[i])*q.Scale) <= q.Scale*0.5001) {
			t.Fatalf("weight %d", i)
		}
	}
}

// One batch of all the rows takes the parallel way.
func TestALargeBatchLearnsToo(t *testing.T) {
	f := fixture(1200)
	cfg := config()
	cfg.Batch = 2000
	cfg.Epochs = 60
	w := Train(f.m, cfg, f.train)
	s := f.m.Scores(w)
	if right := TallyOf(f.m, s, f.test, 0).Right; right != len(f.test) {
		t.Fatal(right)
	}
}

func TestAMaskedCandidateTeachesNothing(t *testing.T) {
	m := NewMatrix(8)
	m.AddGroup(1)
	m.AddCandidate([]int32{1}, []int32{1}, true)
	m.AddCandidate([]int32{2}, []int32{1}, false)
	for _, x := range Train(m, config(), []Row{{Group: 0, Weight: 1.0}}) {
		if x != 0 {
			t.Fatal(x)
		}
	}
}

func TestHeldOutLabelsDoNotChangeTheWeights(t *testing.T) {
	a := fixture(200)
	b := fixture(200)
	for _, g := range b.test {
		b.m.Groups[g].Gold = 0
	}
	if !slices.Equal(Train(a.m, config(), a.train), Train(b.m, config(), b.train)) {
		t.Fatal("weights differ")
	}
}

func TestQuantizesZerosAndExtremes(t *testing.T) {
	if w := Quantize([]float32{0, 0}).W[0]; w != 0 {
		t.Fatal(w)
	}
	q := Quantize([]float32{-2, 1, 2})
	if q.W[0] != -127 || q.W[1] != 64 || q.W[2] != 127 {
		t.Fatal(q.W)
	}
}

func TestMarginsRoundUpToWholeUnits(t *testing.T) {
	q := Quantized{Scale: 0.01}
	if q.Units(0.021) != 3 || q.Units(0.0) != 1 || q.Units(NoMargin) != Never || q.Tau(Never) != NoMargin {
		t.Fatal("units")
	}
	// A lead of 3 passes and one of 2 does not, though 0.29 - 0.26 is below 0.03 in floats.
	at := func(n float64) float64 { return float64(n * q.Scale) }
	if !(at(29)-at(26) >= q.Tau(3)) || !(at(28)-at(26) < q.Tau(3)) {
		t.Fatal("tau")
	}
}

// The threads may change the time a run takes and nothing else.
func TestTheThreadCountChangesNothing(t *testing.T) {
	f := fixture(200)
	some := slices.Clone(f.train[:60])
	sets := [][]Row{slices.Clone(f.train), some}
	trials := Grid(2, []float32{0.01, 0.1}, []float32{1.0e-4, 1.0e-2}, []int{2, 5}, []int{16, 64}, 1)
	if len(trials) != 32 {
		t.Fatal(len(trials))
	}
	folds := Folds{Of: f.folds, N: 3}
	var cv []int32
	for _, r := range f.train {
		cv = append(cv, r.Group)
	}
	one := Sweep(f.m, sets, trials, f.test, 1)
	oneCv := SweepCV(f.m, sets, trials, f.test, folds, cv, 1)
	for _, threads := range []int{2, 8, 40} {
		many := Sweep(f.m, sets, trials, f.test, threads)
		manyCv := SweepCV(f.m, sets, trials, f.test, folds, cv, threads)
		for k := range trials {
			if one[k].Trial.ID != many[k].Trial.ID || one[k].Held.Nll != many[k].Held.Nll ||
				oneCv[k].Trial.ID != manyCv[k].Trial.ID || oneCv[k].Cv.Nll != manyCv[k].Cv.Nll {
				t.Fatalf("threads %d, trial %d", threads, k)
			}
		}
	}
}

// Fold 0's scores come from a model that never saw fold 0, and are 0 for no fold.
func TestCrossValidationLeavesTheFoldOut(t *testing.T) {
	f := fixture(120)
	folds := Folds{Of: f.folds, N: 3}
	cv := CrossValidate(f.m, config(), f.train, folds, 2)
	var kept []Row
	for _, r := range f.train {
		if f.folds[r.Group] != 0 {
			kept = append(kept, r)
		}
	}
	s := f.m.Scores(Train(f.m, config(), kept))
	for g, fold := range f.folds {
		for k, x := range f.m.OfGroup(cv, g) {
			if fold == 0 && x != f.m.OfGroup(s, g)[k] {
				t.Fatalf("group %d", g)
			}
			if fold < 0 && x != 0 {
				t.Fatalf("group %d", g)
			}
		}
	}
}

func TestTheMarginKeepsToItsAllowance(t *testing.T) {
	f := fixture(400)
	rng := splitmix.New(3)
	var scores []float64
	for range f.m.Cands {
		scores = append(scores, float64(rng.Below(20))) // many leads are equal
	}
	for _, rate := range []float64{0.0, 0.02, 0.1} {
		tally := TallyOf(f.m, scores, f.test, Calibrate(f.m, scores, f.test, rate))
		if !(float64(tally.Losses) <= rate*float64(tally.Base)) {
			t.Fatal(rate, tally.Line())
		}
	}
	for i, x := range scores {
		scores[i] = 0.0 * x
	}
	if tau := Calibrate(f.m, scores, f.test, 0.1); tau != NoMargin {
		t.Fatal(tau)
	}
}

func TestSignTestIsExact(t *testing.T) {
	if !(math.Abs(SignTest(0, 5)-0.0625) < 1.0e-12 && math.Abs(SignTest(5, 5)-1.0) < 1.0e-12 && math.Abs(SignTest(0, 0)-1.0) < 1.0e-12) {
		t.Fatal("sign test")
	}
	even := SignTest(654, 651) // 2^-1305 is 0 as an f64
	if !(even > 0.9 && even <= 1.0) {
		t.Fatal(even)
	}
}
