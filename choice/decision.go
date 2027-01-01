package choice

// Handwritten choice API, also embedded by train/export.go. Scores and display policy
// are separate: candidate zero is a winner, never an abstention sentinel.

// Decision is the winner of the scores, its strongest rival, and the lead.
type Decision struct {
	Best   int
	Second int
	Lead   int
}

// Choose picks the best of the scores; -1 stands for none.
func Choose(scores []int) Decision {
	d := Decision{Best: -1, Second: -1, Lead: 0}
	for i, s := range scores {
		if d.Best < 0 || s > scores[d.Best] {
			d.Second = d.Best
			d.Best = i
		} else if d.Second < 0 || s > scores[d.Second] {
			d.Second = i
		}
	}
	// No rival supplies no calibrated evidence. Stable ties prefer the lower index.
	if d.Second >= 0 {
		d.Lead = scores[d.Best] - scores[d.Second]
	}
	return d
}
