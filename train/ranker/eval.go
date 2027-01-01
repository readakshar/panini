package ranker

import (
	"fmt"
	"math"
	"slices"
)

// Measuring a scorer against the baseline, whose choice is each group's first candidate.

// NoMargin is the margin Calibrate gives when none keeps to the allowance: never override.
const NoMargin = 1.0e9

type Tally struct {
	N      int
	Base   int     // the baseline's first right
	Right  int     // the reranked choice right
	Wins   int     // the first wrong, the choice right
	Losses int     // the first right, the choice wrong
	Nll    float64 // the right candidate's mean -log probability
}

// BestOf is the best of one group's scores, and its lead over the first. A tie keeps the
// baseline's order.
func BestOf(scores []float64) (int, float64) {
	best := 0
	for k, s := range scores {
		if s > scores[best] {
			best = k
		}
	}
	return best, scores[best] - scores[0]
}

func nll(scores []float64, gold int) float64 {
	top := 0.0
	if len(scores) > 0 {
		top = slices.Max(scores)
	}
	sum := 0.0
	for _, s := range scores {
		sum += math.Exp(s - top)
	}
	return math.Log(sum) - (scores[gold] - top)
}

// TallyOf counts the choices over groups, where a lead of at least tau overrides the
// baseline's first (tau 0 for any lead). scores has one for every candidate of m.
func TallyOf(m *Matrix, scores []float64, groups []int32, tau float64) Tally {
	var t Tally
	for _, g := range groups {
		gold := int(m.Groups[g].Gold)
		own := m.OfGroup(scores, int(g))
		best, lead := BestOf(own)
		was := gold == 0
		choice := 0
		if lead >= tau {
			choice = best
		}
		is := gold == choice
		t.N++
		t.Base += count(was)
		t.Right += count(is)
		t.Wins += count(is && !was)
		t.Losses += count(was && !is)
		t.Nll += nll(own, gold)
	}
	t.Nll /= float64(max(t.N, 1))
	return t
}

func count(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (t Tally) Net() int { return t.Wins - t.Losses }

func percent(a, n int) float64 {
	if n == 0 {
		return 0
	}
	return float64(float64(100.0*float64(a)) / float64(n))
}

// Accuracy is the rank-1 accuracy, in percent: the baseline's and the reranked.
func (t Tally) Accuracy() (float64, float64) {
	return percent(t.Base, t.N), percent(t.Right, t.N)
}

func (t Tally) Line() string {
	base, right := t.Accuracy()
	return fmt.Sprintf("n %5d  base %6.2f%%  reranked %6.2f%%  wins %4d  regressions %4d  net %4d  p %.4f",
		t.N, base, right, t.Wins, t.Losses, t.Net(), SignTest(t.Wins, t.Losses))
}

// SignTest is McNemar's exact two-sided p: how likely a split of wins and losses this
// uneven is when each is as likely as the other.
func SignTest(wins, losses int) float64 {
	n := wins + losses
	term := float64(-float64(n) * math.Log(2.0)) // logs: 2^-n is 0 as an f64 from a thousand rows
	sum := 0.0
	for k := range min(wins, losses) + 1 {
		sum += math.Exp(term)
		term += math.Log(float64(n-k) / float64(k+1))
	}
	return min(2.0*sum, 1.0)
}

type move struct {
	margin float64
	win    int
	loss   int
}

// Calibrate is the least margin at which overriding the first candidate of groups costs at
// most rate of those that were right, with the most wins; NoMargin if there is none. Give
// it scores of groups the model was not trained on, as CrossValidate's are.
func Calibrate(m *Matrix, scores []float64, groups []int32, rate float64) float64 {
	var moves []move
	base := 0
	for _, g := range groups {
		gold := int(m.Groups[g].Gold)
		best, lead := BestOf(m.OfGroup(scores, int(g)))
		base += count(gold == 0)
		if best > 0 {
			moves = append(moves, move{margin: lead, win: count(best == gold), loss: count(gold == 0)})
		}
	}
	slices.SortStableFunc(moves, func(a, b move) int {
		switch {
		case a.margin > b.margin:
			return -1
		case b.margin > a.margin:
			return 1
		}
		return 0
	})
	allowed := int(rate * float64(base))
	tau := NoMargin
	wins, losses, most := 0, 0, 0
	for i, o := range moves {
		wins += o.win
		losses += o.loss
		if losses > allowed {
			break
		}
		below := 0.0
		if i+1 < len(moves) {
			below = moves[i+1].margin
		}
		if wins > most && below != o.margin {
			most = wins
			mid := (o.margin + below) / 2.0
			if mid > below {
				tau = mid
			} else {
				tau = o.margin
			}
		}
	}
	return tau
}

// CalibrateCheck is how Calibrate does on groups it was not given: set on the even folds
// and measured on the odd ones, and the other way around. Nll is left out.
func CalibrateCheck(m *Matrix, scores []float64, groups []int32, folds Folds, rate float64) Tally {
	var halves [2][]int32
	for _, g := range groups {
		half := max(folds.Of[g], 0) % 2
		halves[half] = append(halves[half], g)
	}
	var out Tally
	for h := range 2 {
		t := TallyOf(m, scores, halves[h], Calibrate(m, scores, halves[1-h], rate))
		out.N += t.N
		out.Base += t.Base
		out.Right += t.Right
		out.Wins += t.Wins
		out.Losses += t.Losses
	}
	return out
}
