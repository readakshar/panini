// Nominals made of one known stem by a prefix or a taddhita suffix: a word of their own, whose only evidence is the
// stem under them. What they are made of is never a compound here: the lattice reads the members before it.

package lexicon

import "strings"

const MinAbstractBase = 4

// Forms of -tva (neuter) and -tā (feminine), of -vat and -mat, and the adverbs with their sandhi finals; sorted by last
// letter for SuffixIndex.
var AbstractEnds = [79]string{
	"tayA", "tA", "mayyA", "vatA", "vatyA", "matA", "matyA", "tAyE", "tAyAH", "taH", "tvataH", "mayaH", "mayAH",
	"vantaH", "vataH", "vadBiH", "vatyAH", "mantaH", "mataH", "madBiH", "matyAH", "mayI", "vatI", "matI", "tvaM",
	"tAM", "tAyAM", "tvAByAM", "mayaM", "mayIM", "vantaM", "vatAM", "vatIM", "mantaM", "matAM", "matIM", "taS",
	"tvena", "tvAya", "tvasya", "tva", "mayena", "mayasya", "tvAc", "tvAd", "vad", "tve", "maye", "vate", "mate",
	"tvAni", "tvAj", "tvam", "tAm", "tAyAm", "tvAByAm", "mayam", "vantam", "vatAm", "vatIm", "mantam", "matAm",
	"matIm", "tvAn", "mayAn", "vAn", "mAn", "to", "mayo", "vanto", "manto", "tas", "tvAt", "vat", "mayAt", "vantO",
	"mantO", "vatsu", "matsu",
}

// Forms of the suffix -ka (5.3.70 prāg ivāt kaḥ, 5.4.154 śeṣād vibhāṣā), sorted as above.
var KaEnds = [13]string{"kA", "kaH", "kAH", "kEH", "kaM", "kena", "kasya", "ke", "kAni", "kam", "kAn", "ko", "kezu"}

// The bare nominal `base` before a taddhita: a stem of the corpus, an n-stem without its n and, unless `corpus`,
// a stem of the hand-written tables or a participle of five letters. Those tables list verbs among their stems
// (gaccha), so that only the corpus shows a noun.
func (lx *Lexicon) isTaddhitaBase(base string, scratch *[]byte, corpus bool) bool {
	if len(base) < MinAbstractBase || HasHiatus(base) {
		return false
	}
	if lx.isInnerMember(base, scratch) || lx.IsCorpusStem(base) {
		return true
	}
	if corpus {
		return false
	}
	if endsLikeKrt(base) && lx.isKrtWithUpasarga(base) {
		return true
	}
	if len(base) < 5 {
		return false
	}
	if (lx.IsStem(base) && !lx.Printed.Has(base)) || lx.IsPrefixedNominal(base, scratch) {
		return true
	}
	bare := afterNegative(base) // a-prayukta-tva; one negative and no second behind it (*an-a-śeṣa)
	return len(bare) >= MinAbstractBase && endsLikeKrt(bare) && lx.isKrtWithUpasarga(bare)
}

// Whether the suffix `e` of possession stands on a stem that ends in `c`: -vat behind a, ā and m, and -mat behind any
// other (8.2.9 mād upadhāyāś ca mator vo 'yavādibhyaḥ). A stem in -t or -s takes either.
func matupFits(e string, c byte) bool {
	open := c == 'a' || c == 'A'
	return c == 't' || c == 's' || (func() bool {
		if e[0] == 'v' {
			return open
		} else {
			return !open
		}
	}())
}

// Whether `w` is an abstract or adverb on a known nominal (satya-tvam, paṇḍita-tayā, viveka-taḥ, ghaṭa-vat); with
// `corpus`, on a stem that the corpus declines.
func (lx *Lexicon) IsTaddhitaForm(w string, scratch *[]byte, corpus bool) bool {
	// kurutaḥ is the dual of kṛ, and no adverb of kuru.
	if len(w) < MinAbstractBase+2 || w == "kurutaH" {
		return false
	}
	from, to := lx.Tad.Range(w)
	for k := from; k < to; k++ {
		e := AbstractEnds[lx.Tad.Ids[k]]
		if len(w) < len(e)+MinAbstractBase || !endsAs(w, e) {
			continue
		}
		base := w[0 : len(w)-len(e)]
		// A stem in -t has a short vowel before it: -āt is an ablative.
		if !isSlpVowel(base[len(base)-1]) && (base[len(base)-1] != 't' || base[len(base)-2] == 'A') && base[len(base)-1] != 's' {
			continue
		}
		possessive := (e[0] == 'v' && len(e) != 3) || (e[0] == 'm' && e[2] != 'y') || e == "vAn"
		// The adverb in -vat (5.1.115 tena tulyaṃ kriyā ced vatiḥ) follows any stem. bhavati and its like are verbs
		// before they are locatives of -vat.
		if possessive && ((corpus && e[1] == 'a' && len(e) > 3 && e[2] == 't') || !matupFits(e, base[len(base)-1])) {
			continue
		}
		// -tā stands on no feminine in a long vowel (6.3.35 tasilādiṣv ā kṛtvasucaḥ): sthita-tā, no *sthitā-tā.
		feminine := base[len(base)-1] == 'A' || base[len(base)-1] == 'I' || base[len(base)-1] == 'U'
		if e[0] == 't' && len(e) > 1 && e[1] == 'A' && feminine {
			continue
		}
		// vivekitām is a misprinted vivekinām far more often than the abstract of vivekin.
		if e[1] == 'A' && base[len(base)-1] == 'i' && !lx.IsCorpusStem(base) {
			continue
		}
		if lx.isTaddhitaBase(base, scratch, corpus) {
			return true
		}
	}
	return false
}

// A taddhita in -taḥ, -tā, -tva, -vat or -maya on a stem that the corpus declines (rūpa-taḥ, bheda-taḥ). The
// corpus shows the noun, and the suffix makes a nominal of every noun (5.1.119 tasya bhāvas tvatalau), so that it
// stands where a root spelled as that noun would give a verb in the same letters (rūp-ataḥ, rūp-atām).
func (lx *Lexicon) IsTaddhitaOfCorpusStem(w string, scratch *[]byte) bool {
	return lx.isStemWith(w, TasilEnds[:], true) || lx.IsTaddhitaForm(w, scratch, true)
}

// nirapekṣa-kaḥ, bāla-kaḥ: -ka on a stem of five letters or more.
func (lx *Lexicon) IsKaForm(w string, scratch *[]byte) bool {
	if len(w) < MinOpenClass {
		return false
	}
	from, to := lx.Ka.Range(w)
	for k := from; k < to; k++ {
		e := KaEnds[lx.Ka.Ids[k]]
		if len(w) < len(e)+MinOpenClass || !endsAs(w, e) {
			continue
		}
		base := w[0 : len(w)-len(e)]
		if isSlpVowel(base[len(base)-1]) && lx.isTaddhitaBase(base, scratch, false) {
			return true
		}
	}
	return false
}

// The prefixes of nañ- and prādi-compounds (2.2.6, 2.2.18, 6.3.78 vopasarjanasya) before an attested noun.
var NominalPrefixes = [17]string{
	"a", "an", "sa", "su", "dur", "duz", "nir", "niz", "ku", "niH", "duH", "niS", "duS", "nis", "dus", "nI", "dU",
}

// Whether the prefix `p` stands so before `rest`: a- before a consonant, an- before a vowel (6.3.73-74); the visarga of
// niḥ- and duḥ- before a sibilant or a voiceless guttural or labial (8.3.36-37), or as that sibilant, and their r
// lost with its vowel long before another (8.3.14 ro ri, 6.3.111).
func prefixFits(p string, rest string) bool {
	last := p[len(p)-1]
	switch last {
	case 'H':
		return isVoiceless(rest[0]) && rest[0] != 'c' && rest[0] != 't'
	case 'S', 's':
		return upasargaJoins(p, rest)
	case 'I', 'U':
		return rest[0] == 'r'
	default:
	}
	return last == 'r' || isSlpVowel(rest[0]) == (last == 'n')
}

// asama-, anāśrita-, salajjā, nirmala-: a prefix and a form of an attested stem of five letters or more.
func (lx *Lexicon) IsPrefixedNominal(w string, scratch *[]byte) bool {
	for i := 0; i < len(NominalPrefixes); i++ {
		p := NominalPrefixes[i]
		if len(w) < len(p)+MinOpenClass || !strings.HasPrefix(w, p) {
			continue
		}
		rest := w[len(p):]
		if prefixFits(p, rest) && lx.AttestedRank(rest, scratch) >= 0 {
			return true
		}
	}
	return false
}

// Whether `w` is the negative or another of those prefixes before what is spelled as a finite verb, and is no form
// of a stem that the corpus declines other than that verb's own participle (an-icchati, a-paśyataḥ, a-kariṣyati).
// The negative makes a word of a nominal alone (2.2.6), so this is the participle: a word that stands by itself. No
// longer compound closes with it, as none does with the participle (2.2.11 bars it from the genitive compound).
func (lx *Lexicon) IsPrefixedVerb(w string, scratch *[]byte) bool {
	for i := 0; i < len(NominalPrefixes); i++ {
		p := NominalPrefixes[i]
		if len(w) < len(p)+3 || !strings.HasPrefix(w, p) {
			continue
		}
		rest := w[len(p):]
		if !prefixFits(p, rest) || !lx.IsSureFinite(rest) {
			continue
		}
		if lx.StemRank(rest) < 0 && lx.declinesFrom(rest, false, true, NoStops, scratch) < 0 {
			return true
		}
	}
	return false
}

// The negative of a noun that the corpus declines (a-kāraṇam): it is made of any noun (2.2.6), where ā- under a root
// is a verb of its own that the corpus would show. A present participle is a verb, and as soon under ā- (yajñāya
// ācarataḥ), and an- before a vowel as soon the end of an accusative plural (viṣayān indriyaiḥ).
func (lx *Lexicon) IsNegatedCorpusNoun(w string, scratch *[]byte) bool {
	bare := afterNegative(w)
	if len(bare) < MinOpenClass || w[1] == 'n' {
		return false
	}
	rank := lx.AttestedRank(bare, scratch)
	return rank >= 0 && !strings.HasSuffix(lx.Samasa.Word(rank), "at")
}

// One word by derivation: a noun under a prefix or the negative, or before -tva, -tā, -taḥ, -vat, -mat or -ka.
func (lx *Lexicon) IsDerivedNominal(w string, scratch *[]byte) bool {
	if lx.isStemWith(w, TasilEnds[:], false) || lx.isStemWith(w, MatupEnds[:], false) || lx.isNegatedNominal(w) {
		return true
	}
	return lx.IsPrefixedNominal(w, scratch) || lx.IsTaddhitaForm(w, scratch, false) || lx.IsKaForm(w, scratch)
}

// A stem that is an upasarga and the vowel a (sama: sam + a). Before a coalesced vowel it is the upasarga and ā or
// the vowel of the base (sam-ā-gama, sam-eta), not the first member of a compound.
func (lx *Lexicon) IsUpasargaAndA(p string) bool {
	return len(p) >= 3 && p[len(p)-1] == 'a' && !isSlpVowel(p[len(p)-2]) && lx.IsUpasarga(p[0:len(p)-1])
}
