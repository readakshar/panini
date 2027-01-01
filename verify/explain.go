// `--explain-unverified`: beside the report of a text, what is known of each word that failed the lexicon.

package verify

import (
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

// AppendUnverifiedJSON adds `"unverified":[{"word":…,"slp1":…,"prefix":…,"middle":…,"suffix":…}]` to a JSON report
// object.
func AppendUnverifiedJSON(lx *lexicon.Lexicon, r *grammar.CompileResult, out *[]byte) {
	*out = (*out)[:len(*out)-1] // the closing brace
	*out = append(*out, `,"unverified":[`...)
	text := string(r.Text)
	var ws grammar.WordScratch
	var seq []phonetics.Phoneme
	var slp []byte
	first := true
	for _, t := range r.Tokens {
		if !t.IsWord || t.Verified {
			continue
		}
		seq, slp = seq[:0], slp[:0]
		phonetics.DecodeDevanagariNFC(text[t.Start:t.End], &seq)
		phonetics.EncodeSLP1(seq, &slp)
		w := string(slp)
		res := grammar.FindResidue(lx, w, &ws)
		if !first {
			*out = append(*out, ',')
		}
		first = false
		*out = append(*out, `{"word":`...)
		JSONEscape(out, text[t.Start:t.End])
		*out = append(*out, `,"slp1":`...)
		JSONEscape(out, w)
		*out = append(*out, `,"prefix":`...)
		JSONEscape(out, w[:res.Prefix])
		*out = append(*out, `,"middle":`...)
		JSONEscape(out, w[res.Prefix:res.Suffix])
		*out = append(*out, `,"suffix":`...)
		JSONEscape(out, w[res.Suffix:])
		*out = append(*out, '}')
	}
	*out = append(*out, "]}"...)
}
