package ranker

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
)

// Many configurations at once, each trained whole on a goroutine of its own, and the
// cross-validation that says how a configuration does on folds it did not see.

// Folds says which fold each group is in, 0..N, or -1 for a group in none. Put groups that
// share a source in one fold, or cross-validation measures what the model remembers of the
// source.
type Folds struct {
	Of []int32
	N  int
}

type Trial struct {
	ID  int // breaks ties: the lower is the better
	Set int // which of the sweep's sets of rows it trains on
	Cfg Config
}

type Outcome struct {
	Trial Trial
	Held  Tally // on the held-out groups
	Cv    Tally // cross-validated, by SweepCV alone
}

// Grid is every combination, for each of the sets of rows: numbered with batch changing
// fastest, then epochs, l2, lr and the set. The usual seed is 1.
func Grid(sets int, lr, l2 []float32, epochs, batch []int, seed uint64) []Trial {
	var out []Trial
	for set := range sets {
		for _, a := range lr {
			for _, b := range l2 {
				for _, e := range epochs {
					for _, n := range batch {
						out = append(out, Trial{
							ID:  len(out),
							Set: set,
							Cfg: Config{Lr: a, L2: b, Epochs: e, Batch: n, Seed: seed},
						})
					}
				}
			}
		}
	}
	return out
}

// Sweep trains each trial on its set of rows and measures it on held, best first: the most
// net wins, then the lowest loss. sets must not have a group of held.
func Sweep(m *Matrix, sets [][]Row, trials []Trial, held []int32, threads int) []Outcome {
	return sweep(m, sets, trials, held, Folds{}, nil, threads)
}

// SweepCV is the same, but best on the groups of cv, each scored by a model that did not
// see its fold.
func SweepCV(m *Matrix, sets [][]Row, trials []Trial, held []int32, folds Folds, cv []int32, threads int) []Outcome {
	return sweep(m, sets, trials, held, folds, cv, threads)
}

// each runs job(0..n) on up to workers goroutines.
func each(n, workers int, job func(k int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(max(workers, 1), n) {
		wg.Go(func() {
			for k := int(next.Add(1)) - 1; k < n; k = int(next.Add(1)) - 1 {
				job(k)
			}
		})
	}
	wg.Wait()
}

func sweep(m *Matrix, sets [][]Row, trials []Trial, held []int32, folds Folds, cv []int32, threads int) []Outcome {
	out := make([]Outcome, len(trials)) // in the trials' order, whichever finished first
	each(len(trials), threads, func(k int) {
		t := trials[k]
		w := Train(m, t.Cfg, sets[t.Set])
		s := m.Scores(w)
		o := Outcome{Trial: t, Held: TallyOf(m, s, held, 0)}
		if folds.N > 0 {
			c := CrossValidate(m, t.Cfg, sets[t.Set], folds, 1)
			o.Cv = TallyOf(m, c, cv, 0)
		}
		out[k] = o
	})
	byCv := folds.N > 0
	slices.SortStableFunc(out, func(a, b Outcome) int {
		x, y := a.Held, b.Held
		if byCv {
			x, y = a.Cv, b.Cv
		}
		switch {
		case better(x, y, a.Trial.ID < b.Trial.ID):
			return -1
		case better(y, x, b.Trial.ID < a.Trial.ID):
			return 1
		}
		return 0
	})
	return out
}

// better: more net wins; then the lower loss, which moves by less than a whole group.
func better(a, b Tally, first bool) bool {
	if a.Net() != b.Net() {
		return a.Net() > b.Net()
	}
	if a.Nll != b.Nll {
		return a.Nll < b.Nll
	}
	return first
}

// CrossValidate is every candidate's score by a model trained on the rows outside its
// group's fold; 0 for the groups in no fold, whose rows every model trains on.
func CrossValidate(m *Matrix, cfg Config, rows []Row, folds Folds, threads int) []float64 {
	if len(folds.Of) != len(m.Groups) {
		panic(fmt.Sprintf("ranker.cross_validate: folds of %d groups, not %d", len(folds.Of), len(m.Groups)))
	}
	scores := make([][]float64, folds.N) // those of each fold's groups, in order
	each(folds.N, threads, func(k int) {
		scores[k] = scoreFold(m, cfg, rows, folds, k)
	})
	out := make([]float64, len(m.Cands))
	for fold := range folds.N {
		at := 0
		for i, g := range m.Groups {
			if int(folds.Of[i]) == fold {
				for c := int(g.First); c < int(g.First+g.N); c++ {
					out[c] = scores[fold][at]
					at++
				}
			}
		}
	}
	return out
}

func scoreFold(m *Matrix, cfg Config, rows []Row, folds Folds, k int) []float64 {
	var kept []Row
	for _, r := range rows {
		if int(folds.Of[r.Group]) != k {
			kept = append(kept, r)
		}
	}
	w := Train(m, cfg, kept)
	var out []float64
	for i, g := range m.Groups {
		if int(folds.Of[i]) == k {
			for c := int(g.First); c < int(g.First+g.N); c++ {
				out = append(out, float64(m.Score(w, c)))
			}
		}
	}
	return out
}
