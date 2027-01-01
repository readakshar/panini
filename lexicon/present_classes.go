// Finite forms whose ending does not follow a table stem directly: class 9 presents (gṛh-ṇā-si, gṛh-ṇī-te;
// 3.1.81 kryādibhyaḥ śnā, 6.4.113 ī haly aghoḥ) and the periphrastic future (vettāsi; 3.1.33 syatāsī lṛluṭoḥ).

package lexicon

import "strings"

// Class-9 stems up to the n of their suffix.
var Class9 = [44]string{
	"gfhR", "gfBR", "jAn", "krIR", "prIR", "SrIR", "BrIR", "pun", "lun", "Dun",
	"DUn", "stfR", "stfn", "vfR", "vfn", "mfR", "mfn", "SfR", "pfR", "gfR",
	"jun", "jin", "min", "mIn", "lin", "sin", "kzIR", "riR", "baDn", "aSn",
	"maTn", "graTn", "mfdn", "mfqn", "kliSn", "muzR", "puzR", "kuzR", "izR", "uBn",
	"stBn", "staBn", "skaBn", "badDn",
}

// What follows that n: -nā- before strong endings, -nī- before weak consonants, -n- before vowels.
var Class9Ends = [35]string{
	"Ami", "Asi", "Ati", "Ani", "Atu", "Am", "AH", "At", "Ava", "Ama", "IvaH", "ITaH", "ItaH", "ImaH", "ITa",
	"Ita", "ItAm", "Itam", "anti", "antu", "an", "Ize", "Ite", "ate", "Imahe", "Izva", "IDvam", "atAm",
	"ata", "IyAt", "IyuH", "IyAm", "IyAH", "Iran", "Ihi",
}

var TasiEnds = [6]string{"Asi", "Asmi", "AsmaH", "AsTa", "AsTaH", "AsvaH"}

const MaxClass9Stem = 5 // letters of the longest entry of CLASS9

func isClass9Form(w string) bool {
	if len(w) > 10 { // the longest stem and the longest ending
		return false
	}
	k := min(len(w)-1, MaxClass9Stem)
	var stop int
	if len(w) > 7 {
		stop = len(w) - 7
	} else {
		stop = 2
	}
	for k > stop {
		k -= 1
		if w[k] == 'n' || w[k] == 'R' {
			// The ending has an n of its own in -anti, -antu, -āni, -an.
			if !isSlpVowel(w[k+1]) || !isOneOf(w[k+1:], Class9Ends[:]) {
				continue
			}
			// A three-letter stem before a two-letter ending is too little to go by (upāsināḥ is no sināḥ).
			if k < 3 && len(w)-k < 4 {
				return false
			}
			if isOneOf(w[0:k+1], Class9[:]) {
				return true
			}
		}
	}
	return false
}

// vettāsi, bhavitāsmi: the agent noun in -tṛ and the present of as.
func (lx *Lexicon) isPeriphrasticFuture(w string) bool {
	// TASI_ENDS end in -i, -ḥ or -a.
	last := w[len(w)-1]
	if last != 'i' && last != 'H' && last != 'a' {
		return false
	}
	for i := 0; i < len(TasiEnds); i++ {
		e := TasiEnds[i]
		if len(w) < len(e)+4 || w[len(w)-len(e)-1] != 't' || !strings.HasSuffix(w, e) {
			continue
		}
		var agent []byte
		agent = append(agent, w[0:len(w)-len(e)]...)
		if lx.IsDhatu(string(agent)) { // vett-
			return true
		}
		agent = append(agent, 'f')
		return lx.isKrt(string(agent))
	}
	return false
}
