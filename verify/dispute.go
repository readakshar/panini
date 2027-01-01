// Disputed-token evidence for the OCR tie-breaker: judges each candidate only on the words where
// the candidates disagree, so one OCR slip in a long verse is not diluted to ~1/n of the score.

package verify

import (
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

// DisputeVerdict is what the disputed tokens say of one candidate.
type DisputeVerdict struct {
	Bonus     float64 // disputeWeight * (strong - unverified) / disputed, 0 with nothing disputed
	AllStrong bool    // every disputed token verifies as a whole word (not only via split/restoration)
}

// Weight of the disputed-token verdict: all disputed tokens strongly verified -> +W, none -> -W.
const disputeWeight = 0.30

// CandidateWords are the words of every candidate, at the compiler's own token boundaries.
type CandidateWords struct {
	Text   []byte          // the normalized texts, one after another
	Toks   []grammar.Token // the words of all candidates, ranges into `Text`
	Starts []int           // first word of each candidate, plus the end
}

// At is word k.
func (cw *CandidateWords) At(k int) string {
	t := cw.Toks[k]
	return string(cw.Text[t.Start:t.End])
}

func readCandidates(candidates []string, cfg *grammar.CompilerConfig, out *CandidateWords) {
	var text []byte
	var toks []grammar.Token
	for i := range candidates {
		out.Starts = append(out.Starts, len(out.Toks))
		grammar.ReadTokens(candidates[i], cfg, &text, &toks)
		base := len(out.Text)
		out.Text = append(out.Text, text...)
		for _, t := range toks {
			if !t.IsWord {
				continue
			}
			t.Start += base
			t.End += base
			out.Toks = append(out.Toks, t)
		}
	}
	out.Starts = append(out.Starts, len(out.Toks))
}

// Whether candidate `c` has the word `tok` anywhere.
func (cw *CandidateWords) has(c int, tok string) bool {
	for k := cw.Starts[c]; k < cw.Starts[c+1]; k++ {
		if cw.At(k) == tok {
			return true
		}
	}
	return false
}

// DisputedTokenVerdicts appends one verdict per candidate. With equal token counts the candidates are compared
// position by position (a repeated word cannot hide a slip); otherwise a token is disputed when some other candidate
// lacks it. Split- or restoration-verified tokens count as neither for nor against.
func DisputedTokenVerdicts(lx *lexicon.Lexicon, candidates []string, cfg *grammar.CompilerConfig, out *[]DisputeVerdict) {
	var cw CandidateWords
	readCandidates(candidates, cfg, &cw)
	aligned := true
	n0 := 0
	if len(candidates) > 0 {
		n0 = cw.Starts[1] - cw.Starts[0]
	}
	for i := 1; i < len(candidates); i++ {
		if cw.Starts[i+1]-cw.Starts[i] != n0 {
			aligned = false
		}
	}

	var parts SplitParts
	var scratch TokenScratch
	var slp []byte
	for i := range candidates {
		disputed, strong, unverified := 0, 0, 0
		for k := cw.Starts[i]; k < cw.Starts[i+1]; k++ {
			tok := cw.At(k)
			shared := true
			for j := range candidates {
				if j == i {
					continue
				}
				var same bool
				if aligned {
					same = cw.At(cw.Starts[j]+(k-cw.Starts[i])) == tok
				} else {
					same = cw.has(j, tok)
				}
				if !same {
					shared = false
					break
				}
			}
			if shared {
				continue
			}
			disputed++
			SplitWordMulti(lx, tok, cw.Toks[k].AfterPada, cfg, &scratch, &parts, &slp)
			if !parts.Verified {
				unverified++
			} else if !parts.Restored && (parts.Count() == 1 || lx.IsKnownForm(string(slp))) {
				strong++
			}
		}
		v := DisputeVerdict{AllStrong: strong == disputed}
		if disputed > 0 {
			v.Bonus = float64(disputeWeight*float64(strong-unverified)) / float64(disputed)
		}
		*out = append(*out, v)
	}
}

// Appends tok without anusvara, visarga and candrabindu (U+0901..U+0903).
func withoutMarks(tok string, out *[]byte) {
	p := 0
	for p < len(tok) {
		if p+2 < len(tok) && tok[p] == 0xE0 && tok[p+1] == 0xA4 && tok[p+2] >= 0x81 && tok[p+2] <= 0x83 {
			p += 3
			continue
		}
		*out = append(*out, tok[p])
		p++
	}
}

// DisputesMarkOnly reports whether the candidates disagree only in anusvara/visarga/candrabindu, position by position:
// a dropped or spurious dot usually leaves two valid forms (रामः / राम), so morphology alone
// cannot settle it and the decision is escalated.
func DisputesMarkOnly(candidates []string, cfg *grammar.CompilerConfig) bool {
	var cw CandidateWords
	readCandidates(candidates, cfg, &cw)
	if len(candidates) == 0 {
		return false
	}
	n0 := cw.Starts[1] - cw.Starts[0]
	for i := 1; i < len(candidates); i++ {
		if cw.Starts[i+1]-cw.Starts[i] != n0 {
			return false
		}
	}
	anyDiff := false
	var a, b []byte
	for k := range n0 {
		for i := 1; i < len(candidates); i++ {
			t0 := cw.At(cw.Starts[0] + k)
			ti := cw.At(cw.Starts[i] + k)
			if t0 == ti {
				continue
			}
			anyDiff = true
			a, b = a[:0], b[:0]
			withoutMarks(t0, &a)
			withoutMarks(ti, &b)
			if string(a) != string(b) {
				return false
			}
		}
	}
	return anyDiff
}
