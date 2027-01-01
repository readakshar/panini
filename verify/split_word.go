// One printed token to its padas. The compiler's verdict and the division shown are the same parse of the sandhi
// lattice (../lattice): a token is divided along its cheapest grammatical path, and left as printed when it has no
// such path or when another reading comes too near the best one to choose between them.

package verify

import (
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

// SplitParts is the division of one token.
type SplitParts struct {
	Buf       []byte // contiguous SLP1 bytes of all output pieces
	Starts    []int
	Ends      []int
	Sutras    []string // junction sūtra between piece i and piece i+1 ("" on last)
	Rules     []string // junction rule name between piece i and piece i+1 ("" on last)
	Verified  bool     // the token has a grammatical parse
	Restored  bool     // pieces come from the pausa form of a sandhi-final pada (ity -> iti)
	Confident bool     // no other reading of the token comes near the one shown; false leaves the token undivided
	Reranked  bool     // shown by the choice of rerank.go, against that of the lattice
	Margin    int      // how far the next reading is behind, in tenths of a nat; lattice.NoRival when there is none
	Rival     []byte   // the next reading, its pieces separated by spaces; empty when there is none
}

// Clear empties sp, keeping its storage.
func (sp *SplitParts) Clear() {
	sp.Buf = sp.Buf[:0]
	sp.Starts = sp.Starts[:0]
	sp.Ends = sp.Ends[:0]
	sp.Sutras = sp.Sutras[:0]
	sp.Rules = sp.Rules[:0]
	sp.Verified = false
	sp.Restored = false
	sp.Confident = false
	sp.Reranked = false
	sp.Margin = 0
	sp.Rival = sp.Rival[:0]
}

// Count is the number of pieces.
func (sp *SplitParts) Count() int {
	return len(sp.Starts)
}

// PartAt is piece idx in SLP1.
func (sp *SplitParts) PartAt(idx int) string {
	return string(sp.Buf[sp.Starts[idx]:sp.Ends[idx]])
}

func (sp *SplitParts) push(piece, sutra, rule string) {
	a := len(sp.Buf)
	sp.Buf = append(sp.Buf, piece...)
	sp.Starts = append(sp.Starts, a)
	sp.Ends = append(sp.Ends, len(sp.Buf))
	sp.Sutras = append(sp.Sutras, sutra)
	sp.Rules = append(sp.Rules, rule)
}

// TokenScratch holds the buffers reused across the tokens of a text.
type TokenScratch struct {
	seq     []phonetics.Phoneme
	regular []byte
	lat     lattice.Lattice
	parse   lattice.Parse
	accents phonetics.Accents // of the text whose tokens are read
}

// Begin reads the accents of `text`, whose tokens are to be split: those of a Veda are evidence (../lattice/accent.go).
func (ts *TokenScratch) Begin(text string, cfg *grammar.CompilerConfig) {
	if !(cfg.Dialect == grammar.DialectChandasa && !cfg.NoAccents) {
		text = ""
	}
	phonetics.ReadAccents(text, &ts.accents)
	ts.lat.Marks = ts.lat.Marks[:0]
}

// AtToken tells the lattice the accents of the token `t` of that text, which is the next to be split.
func (ts *TokenScratch) AtToken(t grammar.Token) {
	ts.accents.OfRange(t.Start, t.End, &ts.lat.Marks)
}

// KeepWhole leaves the token `slp` as printed and without confidence: the compiler's verdict stands over the division.
func (sp *SplitParts) KeepWhole(slp string) {
	margin := sp.Margin
	sp.Clear()
	sp.Margin = margin
	sp.push(slp, "", "")
}

func pushPath(path *lattice.Path, out *SplitParts) {
	for i := range path.Count() {
		out.push(path.At(i), path.Sutras[i], path.Rules[i])
	}
}

// Shows the reading `path` of a verified token in place of what the lattice alone decided. `read` is the spelling
// the lattice was given, and `respelled` says that it is not the printed one.
func (sp *SplitParts) override(path *lattice.Path, read string, respelled bool) {
	margin := sp.Margin
	sp.Clear()
	sp.Verified = true
	sp.Confident = true
	sp.Reranked = true
	sp.Margin = margin
	if path.Count() > 1 || path.Restored {
		pushPath(path, sp)
	} else {
		sp.push(read, "", "")
	}
	sp.Restored = respelled || path.Restored
}

// Writes to `out` the spelling in which the lattice read a token that SplitWordMulti has just read into `parts`:
// the regular one where only that verified, else the printed one, `slp`. Returns whether it is the regular one.
func spelling(ts *TokenScratch, parts *SplitParts, slp []byte, out *[]byte) bool {
	respelled := parts.Verified && len(ts.regular) > 0
	if respelled {
		slp = ts.regular
	}
	*out = append((*out)[:0], slp...)
	return respelled
}

// SplitWordMulti splits a Devanagari word, already in NFC, into its padas and compound members in SLP1, reading
// 19th-century doubling and a carried-over sandhi consonant as the regular spelling when only that one verifies.
// out.Verified is the compiler's verdict on the word; an unverified or ambiguous word comes back whole. The readings
// that rerank.go may choose from stay in `ts`.
func SplitWordMulti(lx *lexicon.Lexicon, wordDeva string, afterPada bool, cfg *grammar.CompilerConfig, ts *TokenScratch, out *SplitParts, slpOut *[]byte) {
	out.Clear()
	*slpOut = (*slpOut)[:0]
	ts.seq = ts.seq[:0]
	phonetics.DecodeDevanagariNFC(wordDeva, &ts.seq)
	phonetics.EncodeSLP1(ts.seq, slpOut)
	slp := string(*slpOut)
	// A word without a parse has no readings, and not those of the word before it.
	ts.parse.Rs.Clear()
	if len(slp) == 0 {
		return
	}
	band := cfg.RerankBand
	if cfg.NoRerank {
		band = lattice.NoBand
	}
	out.Verified = grammar.IsWordParsed(lx, slp, afterPada, cfg, band, &ts.lat, &ts.regular, &ts.parse)
	respelled := out.Verified && len(ts.regular) > 0
	read := slp
	if respelled {
		read = string(ts.regular)
	}
	parsed := out.Verified && ts.parse.Verified
	out.Confident = parsed && ts.parse.Confident
	if parsed {
		out.Margin = ts.parse.Margin
		for i := range ts.parse.Second.Count() {
			if i > 0 {
				out.Rival = append(out.Rival, ' ')
			}
			out.Rival = append(out.Rival, ts.parse.Second.At(i)...)
		}
	}
	if out.Confident && (ts.parse.Best.Count() > 1 || ts.parse.Best.Restored) {
		pushPath(&ts.parse.Best, out)
		out.Restored = respelled || ts.parse.Best.Restored
		return
	}
	out.push(read, "", "")
	out.Restored = respelled
}
