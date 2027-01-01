// The lexical verdict on one word, shared by the compiler and the padaccheda tokenizer so that
// `compile.verified_words` and a token's `verified` cannot disagree: both are the parse of ../lattice.

package grammar

import (
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
)

func verdictMode(lat *lattice.Lattice) byte {
	if lat.Vedic {
		return 'V'
	}
	return 'L'
}

// One word, or a path of words and compound members that covers every letter: the verdict of the sandhi lattice,
// remembered per spelling and per dialect (lat.Vedic: a Veda has its own words and the subjunctive).
func isSpellingVerified(lx *lexicon.Lexicon, slp string, lat *lattice.Lattice) bool {
	// No table word or form of one is this long, and the junctions of a longer token cost quadratic space.
	if len(slp) > lexicon.MaxSegmentBytes {
		return false
	}
	mode := verdictMode(lat)
	seen := lx.MemoGet(slp, mode)
	if seen >= 0 {
		return seen == 1
	}
	ok := lattice.IsGrammatical(lx, slp, lat)
	lx.MemoPut(slp, mode, ok)
	return ok
}

// isSpellingVerified, and in `parse` the parse of a spelling that verified, with its readings within `band`
// (lattice.ParseWithReadings). The parse tells the verdict on most tokens of several words, which are so decoded once.
func isSpellingParsed(lx *lexicon.Lexicon, slp string, band int, lat *lattice.Lattice, parse *lattice.Parse) bool {
	if len(slp) == 0 || len(slp) > lexicon.MaxSegmentBytes {
		return false
	}
	mode := verdictMode(lat)
	seen := lx.MemoGet(slp, mode)
	if seen == 0 {
		return false
	}
	ok := seen == 1 || lx.IsTokenWord(slp, lat.Vedic, &lat.Scratch)
	// IsTokenWord has left word that the token is none, for a decode that asks no more of it than that.
	if !ok {
		lx.ForgetToken()
	}
	lattice.ParseWithReadings(lx, slp, lat.Vedic, band, lat, parse)
	if !ok {
		if parse.Verdict >= 0 {
			ok = parse.Verdict == 1
		} else {
			ok = lattice.IsGrammatical(lx, slp, lat)
		}
	}
	if seen < 0 {
		lx.MemoPut(slp, mode, ok)
	}
	return ok
}

// Verdict on a printed word. With Allow19cOrtho a word unknown as printed is tried again without
// 19th-century doubling after r and, when a pada precedes it (`afterPada`), without the sandhi final
// of that pada carried over to its head. The spelling that verified goes to `regular` if it is not
// the printed one.
func isPrintVerified(lx *lexicon.Lexicon, slp string, afterPada bool, cfg *CompilerConfig, lat *lattice.Lattice, regular *[]byte) bool {
	*regular = (*regular)[:0]
	if len(slp) == 0 {
		return false
	}
	// bhāryyā is always the doubled print of bhāryā, even where the letters also fit some stem.
	if cfg.Allow19cOrtho && lexicon.HasDoubledYa(slp) && lexicon.UndoubleRepha(slp, regular) {
		if isSpellingVerified(lx, string(*regular), lat) {
			return true
		}
		*regular = (*regular)[:0]
	}
	if isSpellingVerified(lx, slp, lat) {
		return true
	}
	if !cfg.Allow19cOrtho {
		return false
	}
	doubled := lexicon.UndoubleRepha(slp, regular)
	if doubled && isSpellingVerified(lx, string(*regular), lat) {
		return true
	}
	if !doubled {
		*regular = (*regular)[:0]
		if afterPada && lexicon.HasCarriedSandhi(slp) {
			*regular = append(*regular, slp[1:]...)
		}
	} else if afterPada && lexicon.HasCarriedSandhi(string(*regular)) {
		lexicon.DropFirst(regular)
	} else {
		*regular = (*regular)[:0]
	}
	if len(*regular) > 0 && isSpellingVerified(lx, string(*regular), lat) {
		return true
	}
	*regular = (*regular)[:0]
	return false
}

// IsSeveralPadas reports whether the classical lattice reads the token `slp` as several pieces with confidence: a
// nominal ending is then that of its last pada, and the token as one word has none (yad + ebhiḥ is no Vedic
// instrumental of *yada). Asked of nominal endings only: no division unmakes a Vedic verb (morph.go).
func IsSeveralPadas(lx *lexicon.Lexicon, slp string, lat *lattice.Lattice, parse *lattice.Parse) bool {
	lattice.ParseToken(lx, slp, false, lat, parse)
	return parse.Verified && parse.Confident && parse.Whole.Count() > 1
}

// IsWordVerified is the verdict on a printed word, with the reader's opt-in profiles: a gaṇa string, or a word whose
// व stands for ब.
func IsWordVerified(lx *lexicon.Lexicon, printed string, afterPada bool, cfg *CompilerConfig, lat *lattice.Lattice, regular *[]byte) bool {
	lat.Vedic = cfg.Dialect == DialectChandasa
	if lat.Vedic {
		lx.LoadVeda()
	}
	var spelled []byte
	respelled := lat.Vedic && lexicon.RespellVeda(printed, &spelled)
	word := printed
	if respelled {
		word = string(spelled)
	}
	ok := isWordVerified(lx, word, afterPada, cfg, lat, regular)
	if ok && respelled && len(*regular) == 0 {
		*regular = append(*regular, spelled...)
	}
	return ok
}

func isWordVerified(lx *lexicon.Lexicon, slp string, afterPada bool, cfg *CompilerConfig, lat *lattice.Lattice, regular *[]byte) bool {
	if isPrintVerified(lx, slp, afterPada, cfg, lat, regular) {
		return true
	}
	if cfg.GanaTerms && lexicon.IsGanaTerm(slp) {
		return true
	}
	if cfg.VaForBa && len(slp) <= lexicon.MaxSegmentBytes {
		end := 1 << lexicon.BaSites(slp)
		for sites := 1; sites < end; sites++ {
			lexicon.PrintBaForVa(slp, sites, regular)
			if isSpellingVerified(lx, string(*regular), lat) {
				return true
			}
		}
	}
	*regular = (*regular)[:0]
	return false
}

// IsWordParsed is IsWordVerified for a caller that goes on to parse the word: `parse` is then that of the spelling
// that verified.
func IsWordParsed(lx *lexicon.Lexicon, printed string, afterPada bool, cfg *CompilerConfig, band int, lat *lattice.Lattice, regular *[]byte, parse *lattice.Parse) bool {
	lat.Vedic = cfg.Dialect == DialectChandasa
	if lat.Vedic {
		lx.LoadVeda()
	}
	var spelled []byte
	respelled := lat.Vedic && lexicon.RespellVeda(printed, &spelled)
	word := printed
	if respelled {
		word = string(spelled)
	}
	ok := isWordParsed(lx, word, afterPada, cfg, band, lat, regular, parse)
	if ok && respelled && len(*regular) == 0 {
		*regular = append(*regular, spelled...)
	}
	return ok
}

func isWordParsed(lx *lexicon.Lexicon, slp string, afterPada bool, cfg *CompilerConfig, band int, lat *lattice.Lattice, regular *[]byte, parse *lattice.Parse) bool {
	if !(cfg.Allow19cOrtho && lexicon.HasDoubledYa(slp)) {
		*regular = (*regular)[:0]
		if isSpellingParsed(lx, slp, band, lat, parse) {
			return true
		}
	}
	if !IsWordVerified(lx, slp, afterPada, cfg, lat, regular) {
		return false
	}
	word := slp
	if len(*regular) > 0 {
		word = string(*regular)
	}
	lattice.ParseWithReadings(lx, word, lat.Vedic, band, lat, parse)
	return true
}
