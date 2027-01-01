// Inflected words that are one pada even where stems or particles would fit their letters: finite verbs,
// participles, and either of these or a noun under the negative a-/an- (a-kurvataḥ is not akuru + ataḥ).

package lexicon

import "strings"

// Nouns no longer read as the two stems their letters show: bhaya + ānaka is a drum, rasa + atala and
// marya + ādāna nothing.
var FusedNouns = [3]string{"BayAnak", "maryAdA", "rasAtal"}

func IsFusedNoun(w string) bool {
	for i := 0; i < len(FusedNouns); i++ {
		if strings.HasPrefix(w, FusedNouns[i]) {
			return true
		}
	}
	return false
}

// Finite verb, declined participle or gerundive, or a Vedic finite form (vardhayāmasi, vāvṛdhāti).
func (lx *Lexicon) isVerbalWord(w string) bool {
	if lx.IsTinantaForm(w) || lx.IsDeclinedKrt(w) {
		return true
	}
	kind, _ := lx.ClassifyWord(w, false)
	return kind == PratyayaKindVedicTinanta
}

// What follows the negative prefix (2.2.6 nañ; 6.3.74 tasmān nuḍ aci): a- before a consonant, an- before
// a vowel. Empty when `w` cannot begin with it.
func afterNegative(w string) string {
	if len(w) < 6 || w[0] != 'a' {
		return ""
	}
	if w[1] == 'n' && isSlpVowel(w[2]) {
		return w[2:]
	}
	if isSlpCons(w[1]) {
		return w[1:]
	} else {
		return ""
	}
}

// a-kurvataḥ, an-āgatasya, a-nayānām: a participle or noun under the negative prefix, and no finite verb.
func (lx *Lexicon) isNegatedNominal(w string) bool {
	rest := afterNegative(w)
	if len(rest) >= 4 && (lx.IsDeclinedKrt(rest) || lx.IsSubantaForm(rest)) {
		return true
	}
	// anayānām also reads as a- + naya.
	return len(rest) >= 4 && w[1] == 'n' && isSlpVowel(w[2]) && lx.IsSubantaForm(w[1:])
}

// -aḥ for a final -o (6.1.113-114), any other word as it is.
func inPausa(w string, scratch *[]byte) string {
	if len(w) == 0 || w[len(w)-1] != 'o' {
		return w
	}
	*scratch = (*scratch)[:0]
	*scratch = append(*scratch, w[0:len(w)-1]...)
	*scratch = append(*scratch, "aH"...)
	return string((*scratch))
}

func (lx *Lexicon) isNegatedPada(w string) bool {
	var scratch []byte
	return lx.isNegatedNominal(inPausa(w, &scratch))
}

// Whether `w` is, in a sandhi final or not, a noun or participle under the negative.
func (lx *Lexicon) IsNegation(w string) bool {
	return lx.isNegatedPada(w)
}

// `w`, or its pausa form when it ends in -o, is an inflected verb, participle or negated nominal.
func (lx *Lexicon) IsOneWord(w string) bool {
	if len(w) == 0 {
		return false
	}
	if lx.isVerbalWord(w) || lx.isNegatedNominal(w) {
		return true
	}
	if w[len(w)-1] != 'o' {
		return false
	}
	var scratch []byte
	p := inPausa(w, &scratch)
	return lx.isVerbalWord(p) || lx.isNegatedNominal(p)
}
