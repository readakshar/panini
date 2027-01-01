// The parse of each word of a text, for a reader of the lattice: the verdict, the margin, and the best two readings
// with the kind of every piece and the junction after it.

package verify

import (
	"fmt"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

func kindName(kind byte) string {
	switch kind {
	case lattice.KindStem:
		return "stem"
	case lexicon.KindParticle:
		return "particle"
	case lexicon.KindPronoun:
		return "pronoun"
	case lexicon.KindVerb:
		return "verb"
	case lexicon.KindNominal:
		return "nominal"
	}
	return "word"
}

func tracePath(lx *lexicon.Lexicon, vedic bool, label string, path *lattice.Path, out *[]byte) {
	if path.Count() == 0 {
		return
	}
	if vedic {
		lx.LoadVeda()
	}
	var scratch, pausa []byte
	*out = fmt.Appendf(*out, "  %s %d:", label, path.Cost)
	for i := range path.Count() {
		// The reading of the piece by itself: its cost as a pada, as a nominal and as a stem, and the tier. The last
		// piece may be a word only in its pausa form, which then stands after it (abhāsanta=abhāsantaḥ).
		piece := path.At(i)
		r := lx.ReadPiece(piece, vedic, &scratch)
		*out = append(*out, ' ')
		*out = append(*out, piece...)
		if i == path.Count()-1 && r.Pada == lexicon.NoCost && r.Nominal == lexicon.NoCost {
			r = lx.ReadFinalPiece(piece, vedic, len(piece), lexicon.NoSeen(), &scratch, &pausa)
			if len(pausa) > 0 {
				*out = append(*out, '=')
				*out = append(*out, pausa...)
			}
		}
		*out = fmt.Appendf(*out, "[%s %d %d/%d/%d/%d]", kindName(path.Kinds[i]), path.Costs[i], r.Pada, r.Nominal, r.Stem, r.Tier)
		if len(path.Rules[i]) > 0 {
			*out = append(*out, " +"...)
			*out = append(*out, path.Rules[i]...)
		}
	}
	*out = append(*out, '\n')
}

// FormatParseTrace appends one block per word of `text`: its SLP1 letters, the verdict of the lattice, and its best
// and next-best reading.
func FormatParseTrace(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, out *[]byte) {
	var norm []byte
	var toks []grammar.Token
	grammar.ReadTokens(text, cfg, &norm, &toks)
	var seq []phonetics.Phoneme
	var slp []byte
	var lat lattice.Lattice
	var parse lattice.Parse
	vedic := cfg.Dialect == grammar.DialectChandasa
	for i := range toks {
		if !toks[i].IsWord {
			continue
		}
		seq, slp = seq[:0], slp[:0]
		phonetics.DecodeDevanagariNFC(string(norm[toks[i].Start:toks[i].End]), &seq)
		phonetics.EncodeSLP1(seq, &slp)
		lattice.ParseToken(lx, string(slp), vedic, &lat, &parse)
		*out = fmt.Appendf(*out, "%s verified=%t confident=%t margin=%d junctions=%d\n", slp, parse.Verified, parse.Confident, parse.Margin, lat.Flat.Count())
		if !parse.Verified {
			tracePath(lx, vedic, "chance", &parse.Whole, out)
		}
		tracePath(lx, vedic, "best", &parse.Best, out)
		tracePath(lx, vedic, "next", &parse.Second, out)
	}
}
