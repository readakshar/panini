// Proposal display is independent of grammatical evidence.

package verify

import (
	"fmt"
	"strings"

	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/neural"
)

func proposalJSON(p *neural.Proposal, sc *TextScratch, out *[]byte) {
	*out = append(*out, `,"proposal":{"parts":[`...)
	for i := range p.Best.Count() {
		if i > 0 {
			*out = append(*out, ',')
		}
		sc.deva = sc.deva[:0]
		slp1ToDeva(p.Best.At(i), &sc.seq, &sc.deva)
		JSONEscape(out, string(sc.deva))
	}
	*out = append(*out, `],"slp1":[`...)
	assumed := 0
	for i := range p.Best.Count() {
		if i > 0 {
			*out = append(*out, ',')
		}
		JSONEscape(out, p.Best.At(i))
		if p.Best.Kinds[i]&lattice.Assumed != 0 {
			assumed++
		}
	}
	*out = append(*out, `],"kinds":[`...)
	for i := range p.Best.Count() {
		if i > 0 {
			*out = append(*out, ',')
		}
		JSONEscape(out, kindName(p.Best.Kinds[i]&15))
	}
	*out = fmt.Appendf(*out, `],"assumed":%d,"margin":%.9f,"damage":%.9f`, assumed, p.Margin, p.Damage)
	jsonBool(out, "damaged", p.Damaged, false)
	jsonBool(out, "accepted", p.Accepted, false)
	jsonBool(out, "none", p.None, false)
	jsonInt(out, "candidates", p.Candidates, false)
	*out = append(*out, '}')
}

func applyProposal(p *neural.Proposal, parts *SplitParts, slp string) {
	parts.Clear()
	for i := range p.Best.Count() {
		parts.push(p.Best.At(i), "", "")
	}
	parts.Restored = p.Best.Restored || (p.Best.Count() == 1 && p.Best.At(0) != slp)
	// No symbolic confidence or verification is inferred from these pieces.
}

// IsNeuralEligible reports whether a proposal may alter a token: one that is already symbolically verified and
// confident cannot be altered by --neural-apply.
func IsNeuralEligible(verified, confident bool) bool {
	return !verified || !confident
}

// Advances the raw-text cursor past an ineligible token so later eligible tokens stay aligned.
func advanceNeuralCursor(raw, surface string, sc *TextScratch) {
	found := strings.Index(raw[sc.neuralCursor:], surface)
	if found >= 0 {
		sc.neuralCursor += found + len(surface)
	}
}

// Match against original text in order, as Stage 4a package() does. Normalized or
// rejoined tokens with no exact raw correspondence receive no guessed proposal.
func proposeToken(m *neural.Model, lx *lexicon.Lexicon, raw, surface, slp string, vedic bool, opts neural.Options, sc *TextScratch) (neural.Proposal, bool) {
	found := strings.Index(raw[sc.neuralCursor:], surface)
	if found < 0 {
		return neural.Proposal{}, false
	}
	start := sc.neuralCursor + found
	sc.neuralCursor = start + len(surface)
	if !sc.neuralBegun {
		sc.neuralContext.Begin(raw)
		sc.neuralBegun = true
	}
	a, e := sc.neuralContext.Verse.Span(start, sc.neuralCursor)
	if a < 0 || e <= a || e-a > 256 {
		return neural.Proposal{}, false
	}
	if string(sc.neuralContext.Verse.SLP[a:e]) != slp {
		return neural.Proposal{}, false
	}
	return neural.Propose(m, &sc.neuralContext, lx, slp, a, e, vedic, opts), true
}
