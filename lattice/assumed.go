// Candidate-only morphology for one unlisted stem. These are hypotheses, never proofs.
// The inverse-sandhi inventory supplies junctions; no letters are freely generated here.

package lattice

import (
	"strings"

	"github.com/readakshar/panini/lexicon"
)

const Assumed byte = 16 // evidence bit beside the ordinary piece kind
const AssumedCost = 190
const AssumedMin = 4
const AssumedMax = 24

// A bounded SLP1 syllable shape. This deliberately is necessary, not sufficient, morphology.
func assumedShape(p string) bool {
	if len(p) < AssumedMin || len(p) > AssumedMax || lexicon.HasHiatus(p) {
		return false
	}
	if p[0] == 'N' || p[0] == 'Y' || p[0] == 'R' || p[0] == p[1] {
		return false
	}
	if p[0] == 'n' && !isVowel(p[1]) && p[1] != 'y' {
		return false
	}
	vowels := 0
	cluster := 0
	for i := 0; i < len(p); i++ {
		c := p[i]
		if isVowel(c) {
			vowels++
			cluster = 0
		} else {
			if strings.IndexByte("kKgGNcCjJYwWqQRtTdDnpPbBmyrlvSzshMH", c) < 0 {
				return false
			}
			if (c == 'M' || c == 'H') && (i == 0 || !isVowel(p[i-1])) {
				return false
			}
			if c == 'H' && i+1 != len(p) {
				return false
			}
			cluster++
			if cluster > 4 {
				return false
			}
		}
	}
	return vowels >= 1
}

func assumedEnds(p string, endings []string) bool {
	for _, ending := range endings {
		if len(p) >= len(ending)+2 && strings.HasSuffix(p, ending) {
			return true
		}
	}
	return false
}

var (
	assumedStemEndings    = []string{"a", "A", "i", "I", "u", "U", "f", "an", "in", "as", "at", "mat", "vat"}
	assumedNominalEndings = []string{"aH", "AH", "am", "aM", "Am", "AM", "ena", "eRa", "Aya", "At", "asya", "e", "O", "EH", "An", "ARAm", "AnAm", "ezu", "iH", "IH", "I", "Im", "IM", "In", "inAm", "InAm", "iBiH", "iByaH", "IBiH", "IByaH", "yA", "yEH", "yAH", "yoH", "izu", "uH", "UH", "um", "uM", "Un", "oH", "ave", "avaH", "uBiH", "uByaH", "uzu", "o", "a", "A", "an", "at"}
	assumedVerbEndings    = []string{"ati", "anti", "asi", "Ami", "AmaH", "ate", "ante", "yati", "yante", "izyati", "izyanti", "tvA", "tum"}
)

// Regular surface endings with at least two letters before the ending. A compound stem
// may end in a thematic vowel, -an/-in/-as/-at/-mat/-vat; it cannot close the token.
func assumedReading(p string) lexicon.Reading {
	r := lexicon.NoReading()
	if !assumedShape(p) {
		return r
	}
	if assumedEnds(p, assumedStemEndings) {
		r.Stem = AssumedCost
	}
	if assumedEnds(p, assumedNominalEndings) {
		r.Pada = AssumedCost
		r.Nominal = AssumedCost
		r.Kind = lexicon.KindNominal
	}
	if assumedEnds(p, assumedVerbEndings) {
		r.Pada = AssumedCost
		r.Kind = lexicon.KindVerb
	}
	return r
}

// Assumptions is the number of assumed pieces in path p.
func (rs *Readings) Assumptions(p int) int {
	n := 0
	for i := rs.First[p]; i < rs.First[p+1]; i++ {
		if rs.Kind[i]&Assumed != 0 {
			n++
		}
	}
	return n
}
