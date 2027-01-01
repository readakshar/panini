// The choice between the readings of a token that looks beyond the token. The lattice tells its best reading from the
// next by cost alone, and shows none where they are close. Here a small trained scorer (../rerank, which panini-train
// writes) weighs the readings the lattice kept by their pieces, their costs and the words on either side.
//
// It overrides the lattice only at the lead that its calibration asks for (policy.go), and only with a reading
// that proves the token as a best path must. Anything less leaves what the lattice decided, a token shown whole
// among it. A token with one reading, as most are, costs nothing here.
//
// RerankBand is the shipped candidate band. Wider experimental bands in cfg require new
// calibration: they change the candidate identities and features seen by the trained scorer.

package verify

import (
	"github.com/readakshar/panini/choice"
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
	"github.com/readakshar/panini/rerank"
)

// RerankBand is the shipped candidate band.
const RerankBand = 60

// near is where a word of the text stands, and whether a danda is right before or after it.
type near struct {
	start       int
	end         int
	afterDanda  bool
	beforeDanda bool
}

// shownReading is one reading as it would be shown: a path of the parse's `rs`, and its pieces in `ends` and `kinds`.
type shownReading struct {
	path   int
	first  int
	pieces int
}

// Reranker holds the buffers reused across the tokens of a text; Begin before each text.
type Reranker struct {
	near   []near // the words of the text, listed when a token first asks for them
	listed bool
	at     int    // the word the last token was, or the one after it
	word   []byte // the spelling the lattice reads
	raw    lattice.Path
	shown  lattice.Parse
	last   int            // the path that `shown` shows
	reads  []shownReading // the different readings of the token, the lattice's first
	text   []byte         // their pieces in Devanagari, one after another
	ends   []int          // per piece: where it ends in `text`
	kinds  []byte
	seq    []phonetics.Phoneme
	scores []int // per reading
}

// Begin takes a new text.
func (rr *Reranker) Begin() {
	rr.near = rr.near[:0]
	rr.listed = false
	rr.at = 0
}

func (rr *Reranker) piece(i int) string {
	a := 0
	if i > 0 {
		a = rr.ends[i-1]
	}
	return string(rr.text[a:rr.ends[i]])
}

// The token `start`..`end` of `text` with its neighbors. The tokens of a text are asked for in order. One that is no
// whole word of the text by the scorer's own reading (a mark stands inside it) has none, as in training.
func (rr *Reranker) around(text string, start, end int) rerank.Context {
	if !rr.listed {
		var words []rerank.Word
		var ends []bool
		rerank.Words(text, &words, &ends)
		for i, w := range words {
			rr.near = append(rr.near, near{start: w.Start, end: w.Start + len(w.Text), afterDanda: w.AfterDanda, beforeDanda: ends[i]})
		}
		rr.listed = true
	}
	for rr.at < len(rr.near) && rr.near[rr.at].start < start {
		rr.at++
	}
	x := rerank.Context{Surface: text[start:end]}
	i := rr.at
	if i == len(rr.near) || rr.near[i].start != start || rr.near[i].end != end {
		return x
	}
	x.AtStart = rr.near[i].afterDanda
	x.AtEnd = rr.near[i].beforeDanda
	if i > 0 {
		x.Prev = text[rr.near[i-1].start:rr.near[i-1].end]
	}
	if i+1 < len(rr.near) {
		x.Next = text[rr.near[i+1].start:rr.near[i+1].end]
	}
	return x
}

// Whether the readings `a` and `b` are shown as the same pieces.
func (rr *Reranker) isSame(a, b shownReading) bool {
	if a.pieces != b.pieces {
		return false
	}
	for i := range a.pieces {
		if rr.piece(a.first+i) != rr.piece(b.first+i) {
			return false
		}
	}
	return true
}

// Adds the reading that path `p` stands for, shown as `path`, unless one shown like it is there.
func (rr *Reranker) take(p int, path *lattice.Path) {
	one := shownReading{path: p, first: len(rr.ends), pieces: path.Count()}
	for i := range one.pieces {
		slp1ToDeva(path.At(i), &rr.seq, &rr.text)
		rr.ends = append(rr.ends, len(rr.text))
		rr.kinds = append(rr.kinds, kindLetter(path.Kinds[i]))
	}
	isNew := one.pieces > 0
	for _, other := range rr.reads {
		if rr.isSame(other, one) {
			isNew = false
		}
	}
	if isNew {
		rr.reads = append(rr.reads, one)
	}
}

// Lists in rr.reads the readings of the word `w` that its parse left in `ts`, as they would be shown. Returns whether
// there is a choice between them.
func (rr *Reranker) list(lx *lexicon.Lexicon, w string, ts *TokenScratch) bool {
	rr.reads = rr.reads[:0]
	rr.text = rr.text[:0]
	rr.ends = rr.ends[:0]
	rr.kinds = rr.kinds[:0]
	rr.last = -1
	rs := &ts.parse.Rs
	if rs.Distinct < 2 {
		return false
	}
	for p := range rs.Count() {
		if !rs.IsReading(p) {
			continue
		}
		if p == 0 && ts.parse.Verified && ts.parse.Kept == rs.Kept {
			// The parse has this one already.
			lattice.ShowBest(lx, &ts.lat, &ts.parse)
			rr.take(p, &ts.parse.Best)
			continue
		}
		lattice.ShowReading(lx, w, rs, p, &ts.lat, &rr.raw, &rr.shown)
		rr.last = p
		rr.take(p, &rr.shown.Best)
	}
	return len(rr.reads) > 1
}

// Scores the readings beside the token's neighbors. Returns the winner and strongest-rival
// margin, including a genuine candidate-zero win; policy.go decides whether to display it.
func (rr *Reranker) weigh(rs *lattice.Readings, x *rerank.Context) choice.Decision {
	x.Readings = len(rr.reads)
	x.Gap2 = rs.Gap(rr.reads[1].path)
	x.Pieces1 = rr.reads[0].pieces
	rr.scores = rr.scores[:0]
	around := rerank.PrepareContext(x)
	var pieces [rerank.MaxPieces]string // the scorer reads no more
	for k, r := range rr.reads {
		n := min(r.pieces, rerank.MaxPieces)
		for i := range n {
			pieces[i] = rr.piece(r.first + i)
		}
		one := rerank.Reading{
			Rank:   k + 1,
			Cost:   rs.Cost[r.path],
			Gap:    rs.Gap(r.path),
			Kinds:  string(rr.kinds[r.first : r.first+n]),
			Pieces: pieces[:n],
		}
		rr.scores = append(rr.scores, rerank.ScorePrepared(x, &around, &one))
	}
	return choice.Choose(rr.scores)
}

// Decide weighs the readings of the token `start`..`end` of `text`, which SplitWordMulti has just read into
// `parts` with `ts` and `slp`, and chooses another reading when the scorer is sure of it.
func (rr *Reranker) Decide(lx *lexicon.Lexicon, text string, start, end int, cfg *grammar.CompilerConfig, ts *TokenScratch, slp []byte, parts *SplitParts) bool {
	return rr.decide(lx, text, start, end, cfg, ts, slp, parts)
}

// Weighs the readings of the token `start`..`end` of `text`, which SplitWordMulti has just read into `parts` with
// `ts` and `slp`, and shows another of them where the scorer is sure of it. Returns whether there was a choice: what
// is shown of the token then depends on the words around it.
func (rr *Reranker) decide(lx *lexicon.Lexicon, text string, start, end int, cfg *grammar.CompilerConfig, ts *TokenScratch, slp []byte, parts *SplitParts) bool {
	// The margin is that of the first rival: beyond the band there is one reading.
	if cfg.NoRerank || !parts.Verified || parts.Margin > cfg.RerankBand {
		return false
	}
	respelled := spelling(ts, parts, slp, &rr.word)
	word := string(rr.word)
	if !rr.list(lx, word, ts) {
		return false
	}
	x := rr.around(text, start, end)
	d := rr.weigh(&ts.parse.Rs, &x)
	if rerankAction(d, parts.Verified, parts.Confident, cfg) == keep {
		return true
	}
	best := d.Best
	if !ts.parse.Rs.Proves(rr.reads[best].path) {
		return true
	}
	if rr.last != rr.reads[best].path {
		lattice.ShowReading(lx, word, &ts.parse.Rs, rr.reads[best].path, &ts.lat, &rr.raw, &rr.shown)
	}
	parts.override(&rr.shown.Best, word, respelled)
	return true
}
