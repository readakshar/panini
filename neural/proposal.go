// Neural hypotheses never modify a lattice.Parse or the symbolic verifier.

package neural

import (
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
)

// Options are the gates of a proposal; make them with DefaultOptions.
type Options struct {
	Margin float64
	Damage float64
	// VerifiedDamage gates a word the symbolic prover has verified but whose division it withheld. Such a word is
	// accepted with or without a proposal, so a wider budget there admits no word that Damage would keep out.
	VerifiedDamage float64
	Width          int
	Apply          bool
	AnnotateAll    bool
}

// DefaultOptions are the shipped thresholds.
func DefaultOptions() Options {
	return Options{Margin: 0.04718, Damage: 0.02822, VerifiedDamage: 0.3, Width: 16}
}

// ForToken gives the options for one token, with Damage as the budget that its symbolic verdict allows.
func (o *Options) ForToken(verified bool) Options {
	t := *o
	if verified {
		t.Damage = o.VerifiedDamage
	}
	return t
}

// Pieces are the pieces of a proposed division.
type Pieces struct {
	Buf      []byte
	Ends     []int
	Kinds    []byte
	Restored bool
}

// Count is the number of pieces.
func (p *Pieces) Count() int { return len(p.Ends) }

// At is piece i in SLP1.
func (p *Pieces) At(i int) string {
	a := 0
	if i > 0 {
		a = p.Ends[i-1]
	}
	return string(p.Buf[a:p.Ends[i]])
}

// Proposal is the model's choice among the readings of one token.
type Proposal struct {
	Best       Pieces
	Margin     float64
	Damage     float64
	Damaged    bool
	Accepted   bool
	None       bool
	Candidates int
}

// Context holds the encoded verse and the buffers of Propose. Call Begin before Propose. It is not safe for use by
// several goroutines.
type Context struct {
	Verse    Verse
	input    Input
	states   *States
	start    int
	lat      lattice.Lattice
	dp       lattice.Proposals
	readings lattice.Readings
}

// Begin takes a new verse.
func (c *Context) Begin(text string) {
	c.Verse = EncodeVerse(text, "auto")
	c.start = -1
}

func (c *Context) encode(m *Model, a, e int) {
	start := WindowStart(len(c.Verse.IDs), a, e)
	if start == c.start && c.states != nil {
		return
	}
	c.input = Window(&c.Verse, start)
	c.states = Setup(&c.input)
	EncodeStates(m, &c.input, c.states)
	c.start = start
}

func clearCandidates(b *Input) {
	b.TokenSpans = b.TokenSpans[:0]
	b.ArcSpans = b.ArcSpans[:0]
	b.Spell = b.Spell[:0]
	b.Kind = b.Kind[:0]
	b.Rule = b.Rule[:0]
	b.Assumed = b.Assumed[:0]
	b.ArcCandidate = b.ArcCandidate[:0]
	b.CandidateMask = b.CandidateMask[:0]
	b.Candidates = 0
	b.SpellWidth = 1
}

func kindID(k byte) int {
	switch k & 15 {
	case lattice.KindStem:
		return 1
	case lexicon.KindParticle:
		return 2
	case lexicon.KindPronoun:
		return 3
	case lexicon.KindVerb:
		return 4
	case lexicon.KindNominal:
		return 5
	}
	return 0
}

func (c *Context) candidates(lx *lexicon.Lexicon, w string, a int) {
	var path lattice.Path
	b := &c.input
	for p := range c.readings.Count() {
		c.lat.WriteReading(lx, w, &c.readings, p, &path)
		for i := range path.Count() {
			b.SpellWidth = max(b.SpellWidth, len(path.At(i)))
		}
	}
	b.Candidates = c.readings.Count()
	for range b.Candidates {
		b.CandidateMask = append(b.CandidateMask, true)
	}
	for p := range b.Candidates {
		c.lat.WriteReading(lx, w, &c.readings, p, &path)
		for i := range path.Count() {
			end := len(w)
			if i+1 < path.Count() {
				end = path.Ats[i+1]
			}
			b.ArcSpans = append(b.ArcSpans, 0, a+path.Ats[i], a+end)
			spelling := path.At(i)
			for j := range b.SpellWidth {
				id := 0
				if j < len(spelling) {
					id = PhonemeID(spelling[j])
				}
				b.Spell = append(b.Spell, id)
			}
			b.Kind = append(b.Kind, kindID(path.Kinds[i]))
			b.Rule = append(b.Rule, RuleBucket(path.Rules[i]))
			var assumed float32
			if path.Kinds[i]&lattice.Assumed != 0 {
				assumed = 1.0
			}
			b.Assumed = append(b.Assumed, assumed)
			b.ArcCandidate = append(b.ArcCandidate, p)
		}
	}
}

// Propose asks the model to divide the token w, which the verse has at phonemes a..e. The caller must establish exact
// raw-encoding/token agreement; no guessed coordinates.
func Propose(m *Model, c *Context, lx *lexicon.Lexicon, w string, a, e int, vedic bool, opts Options) Proposal {
	if !(e-a == len(w) && a >= 0 && e <= len(c.Verse.IDs) && len(w) > 0 && len(w) <= 256) {
		panic("neural: token does not match its span")
	}
	c.encode(m, a, e)
	begin := a - c.start
	clearCandidates(&c.input)
	c.input.TokenSpans = append(c.input.TokenSpans, 0, begin, begin+len(w))
	PrepareHeads(&c.input, c.states)
	ScoreHeads(m, &c.input, c.states, false)
	CostTable(m, &c.input, c.states)
	scores := lattice.ArcScores{Size: len(w), Costs: c.states.Costs}
	if vedic {
		lx.LoadVeda()
	}
	lattice.ProposalReadings(lx, w, vedic, opts.Width, 250, 16, true, &scores, &c.lat, &c.dp, &c.readings)
	c.candidates(lx, w, begin)
	PrepareHeads(&c.input, c.states)
	ScoreHeads(m, &c.input, c.states, false)
	result := Proposal{Candidates: c.readings.Count()}
	logits := c.states.Candidate
	best := 0
	second := float32(-1.0e30)
	for i := 1; i < len(logits); i++ {
		if logits[i] > logits[best] {
			second = logits[best]
			best = i
		} else {
			second = max(second, logits[i])
		}
	}
	if len(logits) > 1 {
		result.Margin = float64(logits[best] - second)
	}
	result.Damage = float64(damageProbability(c.states.Damage[0]))
	result.Damaged = result.Damage >= opts.Damage
	result.None = best == 0
	result.Accepted = !result.None && !result.Damaged && result.Margin >= opts.Margin
	if best > 0 {
		var raw lattice.Path
		var shown lattice.Parse
		lattice.ShowReading(lx, w, &c.readings, best-1, &c.lat, &raw, &shown)
		p := &shown.Best
		result.Best.Buf = append(result.Best.Buf, p.Buf...)
		result.Best.Ends = append(result.Best.Ends, p.Ends...)
		result.Best.Kinds = append(result.Best.Kinds, p.Kinds...)
		result.Best.Restored = p.Restored
	}
	return result
}
