// Multi-model OCR ensemble tie-breaker.
// Scores N candidate transcriptions (e.g. Nemotron + Gemma-4-E4B + PaddleOCR-VL-1.6)
// using Pāṇini morphology, Prātiśākhya accents, and Chandas meter to select the cleanest
// reading or flag for Gemini/human escalation when all candidates fail compilation.

package verify

import (
	"fmt"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

// CandidateScore is the verdict on one candidate.
type CandidateScore struct {
	Index      int
	Score      float64
	Errors     int
	Warnings   int
	MeterExact bool
	Passed     bool
}

// TiebreakDecision is the choice among the candidates.
type TiebreakDecision struct {
	BestIndex       int
	BestScore       float64
	Margin          float64
	NeedsEscalation bool
	Scores          []CandidateScore
}

// Whether some candidate other than the winner compiles without hard errors (so the choice
// rests on lexical evidence alone).
func rivalIsClean(dec *TiebreakDecision) bool {
	for i := range dec.Scores {
		if i != dec.BestIndex && dec.Scores[i].Errors == 0 {
			return true
		}
	}
	return false
}

func clamp01(x float64) float64 {
	if x < 0.0 {
		return 0.0
	}
	if x > 1.0 {
		return 1.0
	}
	return x
}

// Tiebreak evaluates all OCR candidates under cfg and picks the highest-scoring reading.
func Tiebreak(lx *lexicon.Lexicon, candidates []string, cfg *grammar.CompilerConfig) TiebreakDecision {
	dec := TiebreakDecision{BestIndex: -1, BestScore: -1.0, NeedsEscalation: true}
	if len(candidates) == 0 {
		return dec
	}

	bestErrors := 999
	var disputes []DisputeVerdict
	DisputedTokenVerdicts(lx, candidates, cfg, &disputes)

	for i := range candidates {
		r := grammar.CompileText(lx, candidates[i], cfg)
		// Unclamped score plus the verdict on the tokens this candidate disputes: one OCR slip in
		// a long verse moves the whole-text lexical share by ~1/n, which the 0..1 clamp then hides.
		sc := ScoreResultRaw(&r) + disputes[i].Bonus
		dec.Scores = append(dec.Scores, CandidateScore{
			Index:      i,
			Score:      sc,
			Errors:     r.ErrorCount,
			Warnings:   r.WarningCount,
			MeterExact: r.Meter.Exact,
			Passed:     r.Passed(),
		})
		if dec.BestIndex < 0 || sc > dec.BestScore || (sc == dec.BestScore && r.ErrorCount < bestErrors) {
			dec.BestIndex = i
			dec.BestScore = sc
			bestErrors = r.ErrorCount
		}
	}

	// Margin against the best reading that differs from the winner (duplicates of the winner, as
	// when two of three OCR engines agree, are support, not competition).
	rivalFound := false
	secondScore := 0.0
	for i := range candidates {
		if candidates[i] == candidates[dec.BestIndex] {
			continue
		}
		if !rivalFound || dec.Scores[i].Score > secondScore {
			secondScore = dec.Scores[i].Score
			rivalFound = true
		}
	}
	if rivalFound {
		dec.Margin = dec.BestScore - secondScore
	} else {
		dec.Margin = dec.BestScore
	}
	// Report scores on the documented 0..1 scale; selection and margin used the unclamped values.
	dec.BestScore = clamp01(dec.BestScore)
	for i := range dec.Scores {
		dec.Scores[i].Score = clamp01(dec.Scores[i].Score)
	}

	// Escalate if the best candidate still has hard Pāṇini errors or ties with a different candidate.
	allAgree := true
	for i := 1; i < len(candidates); i++ {
		if candidates[i] != candidates[0] {
			allAgree = false
			break
		}
	}
	switch {
	case bestErrors > 0:
		dec.NeedsEscalation = true
	case DisputesMarkOnly(candidates, cfg):
		dec.NeedsEscalation = true
	case dec.BestIndex >= 0 && !disputes[dec.BestIndex].AllStrong && rivalIsClean(&dec):
		// The winner's own reading of a disputed word is unverified, or verified only through a
		// sandhi split / pausa restoration: OCR slips often land on such analysable non-words.
		dec.NeedsEscalation = true
	case !allAgree && dec.Margin < 0.05:
		dec.NeedsEscalation = true
	default:
		dec.NeedsEscalation = false
	}
	return dec
}

// FormatTiebreakJSON appends dec to out.
func FormatTiebreakJSON(dec *TiebreakDecision, out *[]byte) {
	*out = fmt.Appendf(*out, `{"best_index":%d,"best_score":%.4f,"margin":%.4f,"needs_escalation":%t,"candidates":[`,
		dec.BestIndex, dec.BestScore, dec.Margin, dec.NeedsEscalation)
	for i, s := range dec.Scores {
		if i > 0 {
			*out = append(*out, ',')
		}
		*out = fmt.Appendf(*out, `{"index":%d,"score":%.4f,"errors":%d,"warnings":%d,"meter_exact":%t,"passed":%t}`,
			s.Index, s.Score, s.Errors, s.Warnings, s.MeterExact, s.Passed)
	}
	*out = append(*out, "]}"...)
}
