// The readings the lattice kept for each word of a text (../lattice/topk.go), for whoever weighs them against each
// other: `panini candidates`. The verdict and the parts of a word are those `analyze` gives; the readings are read
// from a second decode of the same letters, so that nothing of `analyze`, `check` or `parse` depends on this file.

package verify

import (
	"fmt"
	"strconv"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

// CandidateOpts says which readings of a word are shown; make it with DefaultCandidateOpts.
type CandidateOpts struct {
	Band         int  // tenths of a nat a reading may cost above the best
	Limit        int  // different readings shown for a word
	Width        int  // paths a state keeps in the decode; lattice.AsParsed for that of ParseToken
	OpenArcs     bool // candidate-only decoder with internal pieces read as printed words
	WithAssumed  bool // at most one unlisted-stem hypothesis, never proven
	PolicyScores bool // inspect the production reranker before applying experimental thresholds
}

// DefaultCandidateOpts is the band, limit and width of the command line without flags.
func DefaultCandidateOpts() CandidateOpts {
	return CandidateOpts{Band: lattice.Band, Limit: lattice.MaxReadings, Width: lattice.MaxWidened}
}

// CandidateScratch holds the buffers reused across the words of a text and across texts. The zero value is ready.
type CandidateScratch struct {
	ts        TokenScratch
	rr        Reranker
	parts     SplitParts
	slp       []byte
	word      []byte // the spelling the lattice reads: the regular one where only that verified
	rs        lattice.Readings
	proposals lattice.Proposals
	raw       lattice.Path  // one path at a time, as the decoder cut it
	top       lattice.Path  // the best path so, for the twin test
	shown     lattice.Parse // and as ParseToken would show it
	seq       []phonetics.Phoneme
	deva      []byte
	line      []byte
}

func jsonKey(out *[]byte, key string, first bool) {
	if !first {
		*out = append(*out, ',')
	}
	*out = append(*out, '"')
	*out = append(*out, key...)
	*out = append(*out, `":`...)
}

func jsonStr(out *[]byte, key, val string, first bool) {
	jsonKey(out, key, first)
	JSONEscape(out, val)
}

func jsonInt(out *[]byte, key string, val int, first bool) {
	jsonKey(out, key, first)
	*out = strconv.AppendInt(*out, int64(val), 10)
}

func jsonBool(out *[]byte, key string, val, first bool) {
	jsonKey(out, key, first)
	*out = appendBool(*out, val)
}

func kindLetter(kind byte) byte {
	switch kind & 15 {
	case lattice.KindStem:
		return 's'
	case lexicon.KindParticle:
		return 'p'
	case lexicon.KindPronoun:
		return 'r'
	case lexicon.KindVerb:
		return 'v'
	case lexicon.KindNominal:
		return 'n'
	}
	return 'w'
}

// The words of `line`, which a space separates, as one JSON array.
func jsonWords(out *[]byte, line string) {
	*out = append(*out, '[')
	a := 0
	for i := range len(line) + 1 {
		if i < len(line) && line[i] != ' ' {
			continue
		}
		if a > 0 {
			*out = append(*out, ',')
		}
		JSONEscape(out, line[a:i])
		a = i + 1
	}
	*out = append(*out, ']')
}

// The pieces of `path` in SLP1 as one JSON array.
func jsonPieces(out *[]byte, path *lattice.Path) {
	*out = append(*out, '[')
	for i := range path.Count() {
		if i > 0 {
			*out = append(*out, ',')
		}
		JSONEscape(out, path.At(i))
	}
	*out = append(*out, ']')
}

// One reading of the word `w`: the path `p` that stands for it as the decoder cut it, as it would be shown, and
// the other cuts kept of it.
func jsonReading(lx *lexicon.Lexicon, w string, p, rank int, cs *CandidateScratch, out *[]byte) {
	rs := &cs.rs
	lattice.ShowReading(lx, w, rs, p, &cs.ts.lat, &cs.raw, &cs.shown)
	if p == 0 {
		cs.top.CopyFrom(&cs.raw)
	}
	jsonInt(out, "rank", rank, true)
	jsonInt(out, "cost", rs.Cost[p], false)
	jsonInt(out, "gap", rs.Gap(p), false)
	jsonInt(out, "cuts", rs.Cuts(p), false)
	jsonBool(out, "proven", rs.Proves(p), false)
	if rs.Assumptions(p) > 0 {
		jsonInt(out, "assumed", rs.Assumptions(p), false)
	}
	jsonBool(out, "twin", p > 0 && lattice.IsTwin(&cs.top, &cs.raw), false)
	jsonKey(out, "pieces", false)
	*out = append(*out, '[')
	for i := range cs.raw.Count() {
		if i > 0 {
			*out = append(*out, ',')
		}
		*out = append(*out, '{')
		jsonStr(out, "slp1", cs.raw.At(i), true)
		jsonStr(out, "kind", kindName(cs.raw.Kinds[i]&15), false)
		if cs.raw.Kinds[i]&lattice.Assumed != 0 {
			jsonBool(out, "assumed", true, false)
		}
		jsonInt(out, "cost", cs.raw.Costs[i], false)
		jsonInt(out, "at", cs.raw.Ats[i], false)
		jsonStr(out, "rule", cs.raw.Rules[i], false)
		jsonStr(out, "sutra", cs.raw.Sutras[i], false)
		*out = append(*out, '}')
	}
	*out = append(*out, ']')
	jsonKey(out, "shown", false)
	jsonPieces(out, &cs.shown.Best)
	// The kind of each piece shown, a letter a piece: s a compound stem, n a nominal, v, p, r as kindLetter has them.
	jsonKey(out, "shown_kinds", false)
	*out = append(*out, '"')
	for i := range cs.shown.Best.Count() {
		*out = append(*out, kindLetter(cs.shown.Best.Kinds[i]))
	}
	*out = append(*out, '"')
	jsonKey(out, "shown_deva", false)
	*out = append(*out, '[')
	for i := range cs.shown.Best.Count() {
		if i > 0 {
			*out = append(*out, ',')
		}
		cs.deva = cs.deva[:0]
		slp1ToDeva(cs.shown.Best.At(i), &cs.seq, &cs.deva)
		JSONEscape(out, string(cs.deva))
	}
	*out = append(*out, ']')
	// The other cuts of the reading: ShowReading left the lattice with another word.
	jsonKey(out, "also", false)
	*out = append(*out, '[')
	loaded := false
	for q := p + 1; q < rs.Count(); q++ {
		if rs.Of[q] != p {
			continue
		}
		if loaded {
			*out = append(*out, ',')
		} else {
			cs.ts.lat.Load(w)
		}
		loaded = true
		cs.ts.lat.WriteReading(lx, w, rs, q, &cs.raw)
		*out = append(*out, '{')
		jsonInt(out, "cost", rs.Cost[q], true)
		jsonKey(out, "slp1", false)
		jsonPieces(out, &cs.raw)
		*out = append(*out, '}')
	}
	*out = append(*out, ']')
}

// One line of text for the path `p` of the word `w`: its place, cost and gap, its pieces as `parse` prints them,
// and what would be shown of it.
func textReading(lx *lexicon.Lexicon, w string, p, rank int, cs *CandidateScratch, out *[]byte) {
	rs := &cs.rs
	lattice.ShowReading(lx, w, rs, p, &cs.ts.lat, &cs.raw, &cs.shown)
	if p == 0 {
		cs.top.CopyFrom(&cs.raw)
	}
	*out = fmt.Appendf(*out, "  %d %d +%d cuts=%d", rank, rs.Cost[p], rs.Gap(p), rs.Cuts(p))
	if !rs.Proves(p) {
		*out = append(*out, " unproven"...)
	}
	if rs.Assumptions(p) > 0 {
		*out = append(*out, " assumed-stem"...)
	}
	if p > 0 && lattice.IsTwin(&cs.top, &cs.raw) {
		*out = append(*out, " twin"...)
	}
	*out = append(*out, ':')
	for i := range cs.raw.Count() {
		*out = fmt.Appendf(*out, " %s[%s %d]", cs.raw.At(i), kindName(cs.raw.Kinds[i]), cs.raw.Costs[i])
		if len(cs.raw.Rules[i]) > 0 {
			*out = append(*out, " +"...)
			*out = append(*out, cs.raw.Rules[i]...)
		}
	}
	*out = append(*out, " =>"...)
	for i := range cs.shown.Best.Count() {
		*out = append(*out, ' ')
		*out = append(*out, cs.shown.Best.At(i)...)
	}
	*out = append(*out, '\n')
}

// Reads the token `t` of `text` as `analyze` does, into cs.parts, and its readings into cs.rs. Returns the verdict on
// what is shown: parts.Confident, where the compiler verified the token.
func readCandidatesOf(lx *lexicon.Lexicon, text string, t grammar.Token, cfg *grammar.CompilerConfig, opts CandidateOpts, cs *CandidateScratch) bool {
	cs.ts.AtToken(t)
	cs.rr.scores = cs.rr.scores[:0]
	SplitWordMulti(lx, text[t.Start:t.End], t.AfterPada, cfg, &cs.ts, &cs.parts, &cs.slp)
	if !t.Verified && (cs.parts.Count() > 1 || cs.parts.Restored) {
		cs.parts.KeepWhole(string(cs.slp))
	}
	spelling(&cs.ts, &cs.parts, cs.slp, &cs.word)
	if t.Verified {
		cs.rr.decide(lx, text, t.Start, t.End, cfg, &cs.ts, cs.slp, &cs.parts)
	}
	confident := cs.parts.Confident && t.Verified
	vedic := cfg.Dialect == grammar.DialectChandasa
	if opts.OpenArcs || opts.WithAssumed {
		scores := lattice.ArcScores{}
		lattice.ProposalReadings(lx, string(cs.word), vedic, opts.Width, opts.Band, opts.Limit, opts.WithAssumed, &scores, &cs.ts.lat, &cs.proposals, &cs.rs)
	} else {
		lattice.TokenReadings(lx, string(cs.word), vedic, opts.Width, opts.Band, opts.Limit, &cs.ts.lat, &cs.rs)
	}
	return confident
}

// FormatCandidatesJSON appends the words of `text` with their readings, as one JSON object: {"tokens":[{surface, slp1,
// read, verified, confident, reranked, margin, parts, bar, kept, found, readings:[{rank, cost, gap, cuts, proven, twin,
// pieces, shown, shown_kinds, shown_deva, also}]}]}. `read` is the spelling the lattice was given; `parts` is what
// `analyze` shows of the word, and `reranked` is there where rerank.go chose it, so that it need not be the first
// reading.
func FormatCandidatesJSON(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, opts CandidateOpts, cs *CandidateScratch, out *[]byte) {
	comp := grammar.CompileText(lx, text, cfg)
	compText := string(comp.Text)
	cs.rr.Begin()
	cs.ts.Begin(compText, cfg)
	*out = append(*out, `{"tokens":[`...)
	words := 0
	for i := range comp.Tokens {
		t := comp.Tokens[i]
		if !t.IsWord {
			continue
		}
		surface := compText[t.Start:t.End]
		confident := readCandidatesOf(lx, compText, t, cfg, opts, cs)
		if words > 0 {
			*out = append(*out, ',')
		}
		words++
		word := string(cs.word)
		*out = append(*out, '{')
		jsonStr(out, "surface", surface, true)
		jsonStr(out, "slp1", string(cs.slp), false)
		jsonStr(out, "read", word, false)
		jsonBool(out, "verified", t.Verified, false)
		jsonBool(out, "confident", confident, false)
		if cs.parts.Reranked {
			jsonBool(out, "reranked", true, false)
		}
		jsonInt(out, "margin", cs.parts.Margin, false)
		if opts.PolicyScores {
			jsonPolicy(&cs.rr, out)
		}
		// What `analyze` shows of the word: its padas, or the word as printed.
		cs.line = cs.line[:0]
		appendPadas(surface, &cs.parts, &cs.seq, &cs.deva, &cs.line)
		jsonKey(out, "parts", false)
		jsonWords(out, string(cs.line))
		jsonInt(out, "bar", cs.rs.Bar, false)
		jsonInt(out, "kept", cs.rs.Kept, false)
		jsonInt(out, "found", cs.rs.Found, false)
		jsonKey(out, "readings", false)
		*out = append(*out, '[')
		rank := 0
		for p := range cs.rs.Count() {
			if !cs.rs.IsReading(p) {
				continue
			}
			if rank > 0 {
				*out = append(*out, ',')
			}
			rank++
			*out = append(*out, '{')
			jsonReading(lx, word, p, rank, cs, out)
			*out = append(*out, '}')
		}
		*out = append(*out, "]}"...)
	}
	*out = append(*out, "]}"...)
}

// FormatCandidates is the same for a reader: one block per word, its verdict and a line per reading.
func FormatCandidates(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, opts CandidateOpts, cs *CandidateScratch, out *[]byte) {
	comp := grammar.CompileText(lx, text, cfg)
	compText := string(comp.Text)
	cs.rr.Begin()
	cs.ts.Begin(compText, cfg)
	for i := range comp.Tokens {
		t := comp.Tokens[i]
		if !t.IsWord {
			continue
		}
		confident := readCandidatesOf(lx, compText, t, cfg, opts, cs)
		word := string(cs.word)
		*out = fmt.Appendf(*out, "%s verified=%t confident=%t margin=%d", word, t.Verified, confident, cs.parts.Margin)
		*out = fmt.Appendf(*out, " bar=%d kept=%d found=%d readings=%d band=%d\n", cs.rs.Bar, cs.rs.Kept, cs.rs.Found, cs.rs.Distinct, opts.Band)
		rank := 0
		for p := range cs.rs.Count() {
			if !cs.rs.IsReading(p) {
				continue
			}
			rank++
			textReading(lx, word, p, rank, cs, out)
		}
	}
}
