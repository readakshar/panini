// What only the Veda has in the pieces of a token: the forms of vedic_finals.go at its end, and
// the upasargas as words of their own. Later Sanskrit has them before a verb only and joined to it (1.4.80
// te prāg dhātoḥ); the Veda has them behind it too, and apart from it (1.4.81 chandasi pare 'pi, 1.4.82
// vyavahitāś ca): divas pari, yonim ā. A token shows one of these only where it is no part of the word it stands by:
//
//   - at the head of a token that no analysis reads as one word (saṃvidam is one, sam indra is not),
//     and su, which leans on a word before it (mo ṣu), begins no token but as part of a noun (svanīka);
//   - at its end where the junction leaves it whole: duvasyati is a verb as it stands, and no duvasi ati.

package lattice

import (
	"strings"

	"github.com/readakshar/panini/lexicon"
)

// Whether `p`, read as `rd` at the head of the token and before other pieces, only seems a word of its own.
func (lat *Lattice) isBoundPreverb(lx *lexicon.Lexicon, p string, rd lexicon.Reading) bool {
	if !lat.Vedic || rd.Kind != lexicon.KindParticle || !lx.IsFreeUpasarga(p) {
		return false
	}
	return lat.WholeKnown || p == "su"
}

// Whether junction `j` parts a word from its own repetition (8.1.1 sarvasya dve, 8.1.4 nityavīpsayoḥ), which the Veda
// prints as one: dive-dive, yajñe-yajñe, dame-dame.
func (lat *Lattice) isRepeated(j int) bool {
	if !lat.Vedic {
		return false
	}
	l := lat.LeftAt(j)
	r := lat.RightAt(j)
	return len(l) >= 3 && len(r)-len(l) <= 1 && len(l)-len(r) <= 1 && strings.HasPrefix(r, l[:len(l)-1])
}

// Whether the piece `p`, read last behind the kept path `e`, is ati or ava behind a -y- or -v-, where the letters are
// those of an ending (duvasyati, avasyavaḥ).
func (lat *Lattice) isEndingLike(lx *lexicon.Lexicon, p string, e int) bool {
	j := lat.Via[e]
	if !lat.Vedic || j < 0 {
		return false
	}
	if len(p) == 1 {
		return lat.WholeKnown
	}
	return lat.Flat.Rules[j] == "yan" && (p == "ati" || p == "ava")
}

// The reading of a last piece of one letter (sandhi/final_vowel.go).
func finalVowel() lexicon.Reading {
	r := lexicon.NoReading()
	r.Pada = lexicon.CostClosed
	r.Kind = lexicon.KindParticle
	return r
}

// lexicon.ReadFinalPiece, and in a Veda the form with a final of its own (lexicon/vedic_finals.go) that nothing else
// reads; not where the token is one word as it stands, for these forms are the last to be thought of (tvaṣṭā is no tu
// aṣṭā for aṣṭau). The pausa form goes to lat.Tail.
func (lat *Lattice) readFinal(lx *lexicon.Lexicon, p string, reach int, seen lexicon.Seen) lexicon.Reading {
	r := lx.ReadFinalPiece(p, lat.Vedic, reach, seen, &lat.Scratch, &lat.Tail)
	if !lat.Vedic || lat.WholeKnown || min(r.Pada, r.Nominal) < lexicon.NoCost {
		return r
	}
	finite := lx.ReadOtherFinite(p, reach, seen, &lat.Scratch)
	if finite.Pada < lexicon.NoCost {
		return finite
	}
	return lx.ReadVedicFinal(p, reach, seen, &lat.Scratch, &lat.Tail)
}
