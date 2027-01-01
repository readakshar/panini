// Classification of the two most ambiguous finals: -n (n-stem, śatṛ nominative, 3pl past, or a final
// -t before a nasal) and -aḥ/-o (a-stem nominative, finite dual/plural, participle, tasil adverb).

package lexicon

import "strings"

// Consonant stems in -man/-van/-an, matched as whole words or as the last member of a compound.
var NStems = [63]string{
	"brahman", "Atman", "karman", "nAman", "janman", "Darman", "Sarman", "varman", "carman", "marman",
	"vartman", "veSman", "sadman", "Cadman", "paDman", "Basman", "aSman", "Uzman", "Slezman", "SArman",
	"sAman", "DAman", "dAman", "sTAman", "yAman", "homan", "loman", "roman", "vyoman", "heman",
	"preman", "sIman", "BUman", "aryaman", "pApman", "yakzman", "varzman", "lakzman", "grAvan", "aDvan",
	"yajvan", "parvan", "Danvan", "aTarvan", "maGavan", "Bagavan", "yuvan", "pIvan", "pUzan", "rAjan",
	"takzan", "ukzan", "mUrDan", "majjan", "plIhan", "vfzan", "satvan", "dfSvan", "kftvan", "jitvan",
	"arvan", "snAvan", "SIrzan",
}

// Words in -at that are not participles (Uṇādi 2.84 vartamāne pṛṣad-bṛhan-mahaj-jagac chatṛvac ca).
var AtNouns = [5]string{"jagan", "mahan", "bfhan", "pfzan", "SaSvan"}

// Aorist-only stems: unaugmented -an on them is an injunctive (gman, vocan), never a śatṛ.
var AoristBases = [6]string{"gm", "kr", "daB", "voc", "Gas", "yam"}

// Participles in -ita that are also plain nouns or adjectives.
var NotPpp = [5]string{"sahitaH", "lohitaH", "rohitaH", "haritaH", "saritaH"}

// Roots in -t with a participle in -ita; any other -tita- is a ktin noun + tas (śakti-taḥ).
var TRoots = [10]string{"pat", "pAt", "yat", "yAt", "cint", "kIrt", "vart", "nart", "dyot", "cet"}

// Verb stems whose -a noun is a deverbal in its own right (3.3.18 bhāve ghañ), so that -ataḥ on them is
// noun + tas (krama-taḥ, artha-taḥ). A stem with vṛddhi (vicāra, prasāda) needs no listing; on any other
// verb stem (gaccha-, bhava-) -ataḥ is the finite dual or the śatṛ genitive.
var GhanNouns = [12]string{"kram", "arT", "Bed", "Ced", "kzep", "veS", "deS", "lok", "moh", "kop", "roD", "varR"}

// A pronoun's final -t before a nasal (8.4.45 yaro 'nunāsike 'nunāsiko vā).
var NasalizedPronouns = [7]string{"tan", "yan", "etan", "anyan", "tvan", "asman", "yuzman"}

func (lx *Lexicon) nStemMember(w string) bool {
	for i := 0; i < len(NStems); i++ {
		s := NStems[i]
		if !strings.HasSuffix(w, s) {
			continue
		}
		// a-takṣan ("they fashioned"): bare a- before a non -man/-van stem is the augment.
		manVan := strings.HasSuffix(s, "man") || strings.HasSuffix(s, "van")
		if len(w) == len(s)+1 && w[0] == 'a' && !manVan {
			continue
		}
		return true
	}
	// Abstracts in -iman (gariman, laghiman; 5.1.122 pṛthvādibhya imanij vā).
	return len(w) >= 6 && strings.HasSuffix(w, "iman") && w[0] != 'a'
}

// Weak stem of class 5/8 or of an u-root before a vowel: kṛṇv-, tanv-, aśaknuv-, stuv-.
func isNuClass(base string) bool {
	weak := [5]string{"nv", "Rv", "nuv", "Ruv", "uv"}
	return len(base) >= 4 && endsWithAny(base, weak[:])
}

// An augmented verb after a fused word: iha + agaman, ca + abhavan, te 'bhavan.
func (lx *Lexicon) hasFusedAugment(base string) bool {
	for k := 1; k < len(base)-2; k++ {
		if base[k] != 'A' && base[k] != '\'' {
			continue
		}
		root := base[k+1:]
		if len(root) >= 3 && (lx.isVerbBase(root) || isNuClass(root)) {
			return true
		}
	}
	return false
}

// etan = etat before a nasal.
func IsNasalizedPronoun(w string) bool {
	return isOneOf(w, NasalizedPronouns[:])
}

// Whether the last vowel of a verb stem is ā, the mark of a vṛddhi deverbal (vicār-a).
func hasFinalVrddhi(root string) bool {
	i := len(root)
	for i > 0 {
		i -= 1
		if isSlpVowel(root[i]) {
			return root[i] == 'A'
		}
	}
	return false
}

// Final -n: accusative plurals, -in/-an stems, 3pl pasts, śatṛ nominatives of a known verb stem.
func (lx *Lexicon) classifyN(w string) (PratyayaKind, string) {
	switch w[len(w)-2] {
	case 'I':
		return PratyayaKindSubanta, "In"
	case 'U':
		return PratyayaKindSubanta, "Un"
	case 'F':
		return PratyayaKindSubanta, "Fn"
	case 'i':
		return PratyayaKindSubanta, "n"
	case 'a':
	default:
		return PratyayaKindTinanta, "n"
	}
	if IsNasalizedPronoun(w) {
		return PratyayaKindNone, ""
	}
	if lx.nStemMember(w) {
		return PratyayaKindSubanta, "n"
	}
	pastInitial := w[0] == 'a' || w[0] == 'A' || w[0] == 'E' || w[0] == 'O'
	if lx.VerbForms.Has(w) {
		if pastInitial {
			return PratyayaKindTinanta, "n"
		}
		return PratyayaKindKrt, "an"
	}
	base := w[0 : len(w)-2]
	if lx.isAugmentedBase(base, 2) {
		return PratyayaKindTinanta, "n"
	}
	if isNuClass(base) && !lx.IsCorpusStem(w) {
		if w[0] == 'a' || lx.hasFusedAugment(base) {
			return PratyayaKindTinanta, "n"
		}
		return PratyayaKindKrt, "an"
	}
	if isOneOf(base, AoristBases[:]) {
		return PratyayaKindTinanta, "n"
	}
	if isOneOf(w, AtNouns[:]) {
		return PratyayaKindNone, ""
	}
	// The -at stem of the same participle in the corpus is evidence as good as its root.
	var tForm []byte
	tForm = append(tForm, base...)
	tForm = append(tForm, "at"...)
	if lx.isPrefixedVerbBase(base, 2) || lx.IsCorpusStem(string(tForm)) {
		return PratyayaKindKrt, "an"
	}
	// ca + āsan, tatra + abruvan, iha + agaman
	if strings.HasSuffix(w, "Asan") || strings.HasSuffix(w, "bruvan") || lx.hasFusedAugment(base) {
		return PratyayaKindTinanta, "n"
	}
	// Attested -an stems outside the table (parijman, vṛtrahan).
	if lx.IsCorpusStem(w) {
		return PratyayaKindSubanta, "n"
	}
	if pastInitial && len(w) >= 5 { // augment-initial word of an unknown root
		return PratyayaKindTinanta, "n"
	}
	return PratyayaKindNone, ""
}

// Vocative of an ṛ-stem (duhitaḥ, savitaḥ), whose -ar is -aḥ in pausa.
func (lx *Lexicon) isRVocative(p string) bool {
	var stem []byte
	stem = append(stem, p[0:len(p)-2]...)
	stem = append(stem, 'f')
	return len(p) >= 5 && p[len(p)-3] == 't' && lx.isNoun(string(stem))
}

// Noun + tasil (5.3.7 pañcamyās tasil): samāsa-taḥ, śakti-taḥ, against finite -ataḥ and participial -itaḥ.
func (lx *Lexicon) isTasil(p string) bool {
	noun := p[0 : len(p)-3]
	if len(noun) < 4 || lx.IsCorpusStem(p[0:len(p)-1]) {
		return false
	}
	root := noun[0 : len(noun)-1]
	if noun[len(noun)-1] == 'i' {
		if root[len(root)-1] != 't' {
			return lx.isNoun(noun) && !lx.isPrefixedVerbBase(root, 2)
		}
		// A ktin noun (yuk-ti, 3.3.94) has its own -t-, so only a root in -t can be read as root + -ita.
		return (lx.isNoun(noun) || lx.isPrefixedVerbBase(root, 2)) && !lx.isPrefixedMember(root, TRoots[:], 2)
	}
	if noun[len(noun)-1] != 'a' || !lx.isNoun(noun) {
		return false
	}
	return hasFinalVrddhi(root) || lx.isPrefixedMember(root, GhanNouns[:], 2) || !lx.isPrefixedVerbBase(root, 2)
}

// A finite verb written together with an infinitive or closed-class word (śrotum icchāmaḥ).
func (lx *Lexicon) hasFusedVerb(base string) bool {
	for k := 2; k < len(base)-2; k++ {
		if !lx.isVerbBase(base[k:]) {
			continue
		}
		if strings.HasSuffix(base[0:k], "tum") || lx.isNominalPada(base[0:k], true) {
			return true
		}
	}
	return false
}

// Present stems whose -ataḥ (śatṛ genitive, finite dual) outweighs the homonym in -ata: a rare adjective
// (paśyata, yajata) or the imperative plural listed in the core table (bhavata, gacchata).
var PresentGenitive = [10]string{"paSy", "pac", "yaj", "Bav", "gacC", "tizW", "vad", "jay", "car", "jAn"}

func isOneOf(w string, list []string) bool {
	for i := 0; i < len(list); i++ {
		if w == list[i] {
			return true
		}
	}
	return false
}

// Finite duals/plurals in -thaḥ, -taḥ, -vaḥ, -maḥ and participles in -itaḥ, also under sandhi as -o
// (6.1.113 ato ror aplutād aplute, 6.1.114 haśi ca), against the nominative of an a-stem. `w` ends in -aḥ or -o.
func (lx *Lexicon) classifyAhO(w string) (PratyayaKind, string) {
	var pausa []byte
	sandhiO := w[len(w)-1] == 'o'
	pausa = append(pausa, w[0:func() int {
		if sandhiO {
			return len(w) - 1
		} else {
			return len(w)
		}
	}()]...)
	if sandhiO {
		pausa = append(pausa, "aH"...)
	}
	p := string(pausa)
	var nominal string
	if sandhiO {
		nominal = "o"
	} else {
		nominal = "aH"
	}
	if lx.VerbForms.Has(p) {
		if strings.HasSuffix(p, "maH") {
			return PratyayaKindTinanta, "AmaH"
		}
	}
	if !sandhiO && lx.isRVocative(p) {
		return PratyayaKindSubanta, "ar"
	}
	if len(p) < 6 {
		return PratyayaKindSubanta, nominal
	}
	noun := p[0 : len(p)-1]
	if strings.HasSuffix(p, "taH") && lx.isTasil(p) {
		return PratyayaKindNone, "tas"
	}
	if strings.HasSuffix(p, "itaH") {
		ppp := lx.isPrefixedVerbBase(p[0:len(p)-4], 2) && !endsWithAny(p, NotPpp[:])
		if ppp {
			return PratyayaKindKrt, "itaH"
		}
		return PratyayaKindSubanta, nominal
	}
	ends := [4]string{"aTaH", "ataH", "AvaH", "AmaH"}
	future := [3]string{"izy", "kzy", "sy"}
	for i := 0; i < len(ends); i++ {
		e := ends[i]
		if !strings.HasSuffix(p, e) {
			continue
		}
		base := p[0 : len(p)-4]
		// rathaḥ, parvataḥ, grāmaḥ, bhāvaḥ: the attested noun.
		if lx.isNoun(noun) && !(i == 1 && isOneOf(base, PresentGenitive[:])) {
			return PratyayaKindSubanta, nominal
		}
		if endsWithAny(base, future[:]) || lx.isPrefixedVerbBase(base, 2) || lx.hasFusedVerb(base) {
			return PratyayaKindTinanta, e
		}
		// -thaḥ is hardly ever nominal outside the -ratha/-patha/-śapatha compounds.
		if i == 0 && !lx.endsWithNoun(noun, 4) {
			return PratyayaKindTinanta, e
		}
	}
	return PratyayaKindSubanta, nominal
}
