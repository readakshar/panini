// What of an unverified word the lexicon does know: its longest verified beginning and end, and the piece between
// them that nothing explains. The pieces of a whole corpus, counted, are the list of what the lexicon lacks.

package grammar

import "github.com/readakshar/panini/lexicon"

const MinPiece = 3 // letters; two-letter pieces fit anywhere

// Residue holds offsets into the word: [0, Prefix) and [Suffix, len) are verified.
type Residue struct {
	Prefix int
	Suffix int
}

func isVerifiedPiece(lx *lexicon.Lexicon, w string, ws *WordScratch, before bool) bool {
	if len(w) < MinPiece {
		return false
	}
	if before && lx.IsCompoundMember(w, &ws.Lat.Scratch) {
		return true
	}
	if len(w) < lexicon.MinOpenClass {
		return lx.IsClosedClass(w) || lx.IsAttestedForm(w)
	}
	return isSpellingVerified(lx, w, &ws.Lat)
}

// FindResidue gives the verified pieces that leave the least of `slp` between them, the longer beginning winning a
// tie.
func FindResidue(lx *lexicon.Lexicon, slp string, ws *WordScratch) Residue {
	best := Residue{Prefix: 0, Suffix: len(slp)}
	if len(slp) > lexicon.MaxSegmentBytes {
		return best
	}
	var starts []int
	for k := len(slp) - MinPiece; k > 0; k-- {
		if isVerifiedPiece(lx, slp[k:], ws, false) {
			starts = append(starts, k)
		}
	}
	for p := len(slp) - 1; p >= 0; p-- {
		if p > 0 && !isVerifiedPiece(lx, slp[:p], ws, true) {
			continue
		}
		for _, s := range starts {
			if s >= p && s-p < best.Suffix-best.Prefix {
				best = Residue{Prefix: p, Suffix: s}
			}
		}
		if len(slp)-p < best.Suffix-best.Prefix {
			best = Residue{Prefix: p, Suffix: len(slp)}
		}
	}
	return best
}
