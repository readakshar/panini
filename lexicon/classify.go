// Lexicon-aware ending classification. match_pratyaya sees only the string, so an ending shared by
// two categories (-āti laṭ/leṭ, -an verb/n-stem, -o/-aḥ dual/nominative) is settled here against the
// dhātu stems, the closed classes and the attested noun stems. `vedic` is the Chāndasa dialect, where
// a leṭ or -tana reading outranks its Laukika homonym. A shape with no evidence gets no tag.

package lexicon

import "strings"

// ā-roots whose own laṭ ends in -āti (class 2), and reduplicated presents: never leṭ.
var ARootLat = [18]string{
	"yAti", "vAti", "BAti", "pAti", "mAti", "rAti", "lAti", "dAti", "snAti", "KyAti",
	"GrAti", "DyAti", "drAti", "trAti", "psAti", "SrAti", "glAti", "mlAti",
}

var ReduplicatedLat = [6]string{"dadAti", "daDAti", "jahAti", "jigAti", "mimAti", "jAnAti"}

// Thematic bases before a leṭ -āti that no other table lists, or that also read otherwise (suvāti is
// sū- with -āti, not su- with vāti).
var LetBases = [8]string{"suv", "ej", "aj", "SumB", "Bfjj", "mfD", "van", "voc"}

// na/vā/mā/atha run into āyāti, apayāti, upayāti: laṭ, although the string also looks causative.
var FusedLat = [8]string{"nAyAti", "vAyAti", "mAyAti", "nApayAti", "aTApayAti", "svaryAti", "upayAti", "prayAti"}

func endsWithAny(w string, list []string) bool {
	for i := 0; i < len(list); i++ {
		if strings.HasSuffix(w, list[i]) {
			return true
		}
	}
	return false
}

func (lx *Lexicon) isNoun(stem string) bool {
	return len(stem) >= 3 && (lx.IsCorpusStem(stem) || lx.IsStem(stem))
}

func (lx *Lexicon) isNounInA(head string) bool {
	var stem []byte
	stem = append(stem, head...)
	stem = append(stem, 'a')
	return lx.isNoun(string(stem))
}

// A noun stem of `min`+ letters closes `w` as the last member of a compound.
func (lx *Lexicon) endsWithNoun(w string, min_ int) bool {
	for k := 2; k < len(w)-min_+1; k++ {
		if lx.isNoun(w[k:]) {
			return true
		}
	}
	return false
}

// `w` or its pausa form satisfies the noun or closed-class tables (vāyur -> vāyuḥ, tair -> taiḥ).
func (lx *Lexicon) isNominalPada(w string, closedOnly bool) bool {
	if len(w) < 2 {
		return false
	}
	if lx.IsClosedClass(w) || (!closedOnly && lx.IsSubantaForm(w)) {
		return true
	}
	var cands []byte
	var ends []int
	PadantaCandidates(w, &cands, &ends)
	a := 0
	for k := 0; k < len(ends); k++ {
		c := string(cands[a:ends[k]])
		a = ends[k]
		if lx.IsClosedClass(c) || (!closedOnly && !HasHiatus(c) && lx.IsSubantaForm(c)) {
			return true
		}
	}
	return false
}

// Reduplicated aorist or intensive stem (sīṣadh-, vāvṛdh-) whose subjunctive is in -āti.
func (lx *Lexicon) isReduplicatedBase(b string) bool {
	if len(b) < 5 || !isSlpVowel(b[1]) {
		return false
	}
	hiddenS := b[0] == 's' && b[2] == 'z'
	if !hiddenS && reduplicantOf(b[2]) != b[0] {
		return false
	}
	var root []byte
	root = append(root, b[2:]...)
	if hiddenS {
		root[0] = 's'
	}
	if lx.isDegradedRoot(string(root)) {
		return true
	}
	for i := 0; i < len(root); i++ {
		if root[i] == 'a' {
			root[i] = 'A'
		}
	}
	return lx.IsDhatu(string(root))
}

// A long reduplicant (6.1.7 tujādīnāṃ dīrgho 'bhyāsasya, 7.4.94 dīrgho laghoḥ) marks an aorist or intensive
// stem: no classical present or perfect has one, so vāvṛdhāti and sīṣadhāti are leṭ in any dialect.
func hasLongReduplicant(b string) bool {
	return len(b) >= 5 && (b[1] == 'A' || b[1] == 'I' || b[1] == 'U')
}

// Finite ā-root verb written together with the word before it (vāyurvāti, ihāyāti); what precedes
// must be a word (not bhūt|vāti, rājaput|rāti).
func (lx *Lexicon) isFusedARoot(w string) bool {
	for i := 0; i < len(ARootLat); i++ {
		v := ARootLat[i]
		if len(w) < len(v)+2 || !strings.HasSuffix(w, v) {
			continue
		}
		rest := w[0 : len(w)-len(v)]
		if lx.isNominalPada(rest, false) {
			return true
		}
		if rest[len(rest)-1] == 'A' && len(rest) >= 3 {
			var short []byte
			short = append(short, rest[0:len(rest)-1]...)
			short = append(short, 'a')
			if lx.isNominalPada(string(short), false) {
				return true
			}
		}
	}
	return false
}

// Present -āti: laṭ of class 9 (gṛhṇāti), of ā-roots and of reduplicated stems, against the leṭ -āti of
// a thematic or root stem (bhavāti, hanāti; 3.4.94 leṭo 'ḍāṭau) and against X-ā + ati (viśeṣeṇāti).
func (lx *Lexicon) classifyAti(w string, vedic bool) (PratyayaKind, string) {
	base := w[0 : len(w)-3]
	if endsWithAny(w, ReduplicatedLat[:]) || lx.isPrefixedMember(base, Class9[:], 2) {
		return PratyayaKindTinanta, "Ati"
	}
	if lx.isPrefixedMember(base, LetBases[:], 2) {
		return PratyayaKindVedicTinanta, "Ati"
	}
	if vedic && len(base) >= 3 && (lx.isVerbBase(base) || lx.isReduplicatedBase(base)) {
		return PratyayaKindVedicTinanta, "Ati"
	}
	if hasLongReduplicant(base) && lx.isReduplicatedBase(base) {
		return PratyayaKindVedicTinanta, "Ati"
	}
	if lx.isPrefixedMember(w, ARootLat[:], 3) {
		// khyāti and Sampāti are nouns; the other prefixed ā-roots (āyāti, prayāti) are verbs.
		if strings.HasSuffix(w, "KyAti") && lx.isNoun(w) {
			return PratyayaKindNone, ""
		}
		if w == "saMpAti" || w == "sampAti" {
			return PratyayaKindNone, ""
		}
		return PratyayaKindTinanta, "Ati"
	}
	if lx.IsCorpusStem(w) {
		return PratyayaKindNone, ""
	}
	if strings.HasSuffix(w, "opayAti") || endsWithAny(w, FusedLat[:]) {
		return PratyayaKindTinanta, "Ati"
	}
	l := base[len(base)-1]
	// nigṛhya + ati: a lyap gerund (prefixed root + -ya) run into ati.
	if l == 'y' && len(base) >= 4 && isSlpCons(base[len(base)-2]) && !lx.isVerbBase(base) {
		return PratyayaKindNone, ""
	}
	var perfect []byte
	perfect = append(perfect, base...)
	perfect = append(perfect, 'a')
	// cukopa + ati, prajajvāla + ati: a perfect run into ati, not a subjunctive.
	if lx.isPrefixedPerfect(string(perfect)) {
		return PratyayaKindNone, ""
	}
	if lx.isPrefixedVerbBase(base, 2) || base == "sT" {
		return PratyayaKindVedicTinanta, "Ati"
	}
	// Causative/denominative leṭ (sūdayāti, kalpayāti) of a root not in the table.
	if len(base) >= 4 && strings.HasSuffix(base, "ay") {
		return PratyayaKindVedicTinanta, "Ati"
	}
	if lx.isFusedARoot(w) {
		return PratyayaKindTinanta, "Ati"
	}
	if lx.isFusedSubjunctive(base) {
		return PratyayaKindVedicTinanta, "Ati"
	}
	return PratyayaKindNone, ""
}

func (lx *Lexicon) isPrefixedPerfect(w string) bool {
	if lx.isPerfect(w, false) {
		return true
	}
	for i := 0; i < len(CoreUpasargas); i++ {
		u := CoreUpasargas[i]
		if len(w) > len(u)+4 && strings.HasPrefix(w, u) && lx.isPerfect(w[len(u):], false) {
			return true
		}
	}
	return false
}

// Leṭ base printed with the pada before it (antas-tiṣṭh-, samitir-bhav-), which must end in a consonant:
// -ā- and -o- run the two together, and a vowel before a verb base is more often a compound.
func (lx *Lexicon) isFusedSubjunctive(base string) bool {
	for k := 2; k < len(base)-2; k++ {
		if !isSlpCons(base[k-1]) || !isSlpCons(base[k]) || isSlpCons(base[k-2]) {
			continue
		}
		if isOneOf(base[k:], Class9[:]) { // pāśair badhnāti
			continue
		}
		verb := lx.isVerbBase(base[k:]) || isOneOf(base[k:], LetBases[:])
		if verb && lx.isNominalPada(base[0:k], false) {
			return true
		}
	}
	return false
}

// A leṭ in -āti or -āsi (vibhajāsi) of a known verbal stem, for the dialect that has the mood.
func (lx *Lexicon) IsSubjunctive(w string) bool {
	if len(w) < 5 || len(w) > MaxSegmentBytes || (!strings.HasSuffix(w, "Ati") && !strings.HasSuffix(w, "Asi")) {
		return false
	}
	base := w[0 : len(w)-3]
	known := lx.isPrefixedVerbBase(base, 2) || lx.isReduplicatedBase(base) || lx.isPrefixedMember(base, LetBases[:], 2)
	if !known {
		return false
	}
	var third []byte
	third = append(third, base...)
	third = append(third, "Ati"...)
	kind, _ := lx.classifyAti(string(third), true)
	return kind == PratyayaKindVedicTinanta
}

// Leṭ in -āsi for every dialect: a subjunctive whose letters are not also a feminine, participle or particle joined
// to asi (vidyā asi, muktā asi, saha asi), na + āyāsi or the future vettāsi. jīvā and bhavā are rare beside the verbs.
var AsiVerbs = [2]string{"jIvAsi", "BavAsi"}

var FusedLetHeads = [6]string{"nAy", "vAy", "mAy", "cAy", "upay", "pray"}

func (lx *Lexicon) isClearLetAsi(w string) bool {
	if !strings.HasSuffix(w, "Asi") || !lx.IsSubjunctive(w) {
		return false
	}
	if isOneOf(w, AsiVerbs[:]) {
		return true
	}
	head := w[0 : len(w)-3]
	if isOneOf(head, FusedLetHeads[:]) || lx.isPeriphrasticFuture(w) {
		return false
	}
	feminine := w[0 : len(w)-2]
	if lx.isNoun(feminine) || lx.IsKnownForm(feminine) {
		return false
	}
	var word []byte
	word = append(word, head...)
	word = append(word, 'a')
	return !lx.isNoun(string(word)) && !lx.IsClosedClass(string(word))
}

// -masi (7.1.46 idanto masi) needs a verbal stem before it; tvam-asi and tamasi do not have one.
func (lx *Lexicon) classifyMasi(w string) (PratyayaKind, string) {
	short := w[0 : len(w)-1]
	if lx.IsCorpusStem(short) { // tamas-i
		return PratyayaKindSubanta, "i"
	}
	base := w[0 : len(w)-4]
	thematic := len(base) >= 3 && base[len(base)-1] == 'A' && lx.isPrefixedVerbBase(base[0:len(base)-1], 2)
	if thematic || lx.isPrefixedVerbBase(base, 2) {
		return PratyayaKindVedicTinanta, "masi"
	}
	var pausa []byte
	pausa = append(pausa, short[0:len(short)-1]...)
	pausa = append(pausa, 'H')
	if lx.VerbForms.Has(string(pausa)) {
		return PratyayaKindVedicTinanta, "masi"
	}
	vowelClass := [6]string{"ayA", "hU", "nI", "RI", "nu", "Ru"}
	if len(base) >= 3 && endsWithAny(base, vowelClass[:]) {
		return PratyayaKindVedicTinanta, "masi"
	}
	return PratyayaKindTinanta, "asi"
}

// -tana/-thana (7.1.45 taptanaptanathanāś ca) is a Vedic imperative (dadhātana); the same letters end
// lyuṭ nouns of roots in -t/-th (kartana, nartana, granthana) and tyu adverbial stems (purātana). Only
// kartana is both, and there the dialect decides.
func (lx *Lexicon) classifyTana(w string, suf string, vedic bool) (PratyayaKind, string) {
	if w == "kartana" {
		if vedic {
			return PratyayaKindVedicTinanta, suf
		} else {
			return PratyayaKindNone, ""
		}
	}
	root := w[0 : len(w)-3]
	base := w[0 : len(w)-4]
	if lx.isNoun(w) || lx.IsAvyaya(base) || lx.endsWithNoun(w, 6) || strings.HasSuffix(w, "stana") {
		return PratyayaKindNone, ""
	}
	if lx.isPrefixedVerbBase(root, 2) && !isSlpVowel(base[len(base)-1]) {
		return PratyayaKindNone, ""
	}
	vowelStem := isSlpVowel(base[len(base)-1]) && len(base) >= 3 && lx.isPrefixedVerbBase(base[0:len(base)-1], 2)
	if vedic || vowelStem || lx.isPrefixedVerbBase(base, 2) {
		return PratyayaKindVedicTinanta, suf
	}
	return PratyayaKindNone, ""
}

// Ghañ nouns of roots in -s (aṭṭahāsa, vikāsa, upavāsa, abhyāsa): their nominative ends like the Vedic
// plural -āsaḥ.
var AsRootNouns = [12]string{"hAsa", "kAsa", "lAsa", "trAsa", "grAsa", "SvAsa", "BAsa", "nyAsa", "vAsa", "ByAsa", "AyAsa", "prayAsa"}

// `w` closes on a corpus stem of `min`+ letters (sarva-deva).
func (lx *Lexicon) endsWithMember(w string, min_ int) bool {
	for k := 2; k < len(w)-min_+1; k++ {
		if lx.IsMemberStem(w[k:]) {
			return true
		}
	}
	return false
}

// -āsaḥ (7.1.50 āj jaser asuk) belongs to an a-stem (devāsaḥ); vyāsaḥ, nivāsaḥ, aṭṭahāsaḥ are the
// plain nominative of a stem in -āsa.
func (lx *Lexicon) classifyAsah(w string, vedic bool) (PratyayaKind, string) {
	var short []byte
	short = append(short, w[0:len(w)-4]...)
	short = append(short, 'a')
	long := w[0 : len(w)-1]
	if lx.isNoun(long) {
		return PratyayaKindSubanta, "aH"
	}
	if lx.isNoun(string(short)) {
		return PratyayaKindVedicSubanta, "AsaH"
	}
	if lx.endsWithNoun(long, 4) {
		return PratyayaKindSubanta, "aH"
	}
	if lx.endsWithMember(string(short), 4) {
		return PratyayaKindVedicSubanta, "AsaH"
	}
	for i := 0; i < len(AsRootNouns); i++ {
		if !vedic && strings.HasSuffix(long, AsRootNouns[i]) {
			return PratyayaKindSubanta, "aH"
		}
	}
	return PratyayaKindVedicSubanta, "AsaH"
}

// Nominal reading of a word in -ti (jāti, śānti, senāpati): a noun stem that is not itself a finite
// form of an ā-root (prayānti) or of a verb base (bhavati, bhavanti). The core table lists both.
func (lx *Lexicon) isTiNoun(w string) bool {
	if !lx.isNoun(w) || strings.HasSuffix(w, "anti") {
		return false
	}
	if lx.VerbForms.Has(w) {
		return false
	}
	var singular []byte
	singular = append(singular, w...)
	if strings.HasSuffix(w, "Anti") {
		singular = singular[:0]
		singular = append(singular, w[0:len(w)-3]...)
		singular = append(singular, "ti"...)
	}
	if lx.isPrefixedMember(string(singular), ARootLat[:], 3) {
		return false
	}
	return !strings.HasSuffix(w, "ati") || !lx.isPrefixedVerbBase(w[0:len(w)-3], 2)
}

func (lx *Lexicon) classifyRegular(w string, vedic bool) (PratyayaKind, string) {
	k, suf := MatchPratyaya(w)
	if k == PratyayaKindVedicTinanta {
		if suf == "Ati" {
			return lx.classifyAti(w, vedic)
		}
		if suf == "masi" {
			return lx.classifyMasi(w)
		}
		return lx.classifyTana(w, suf, vedic)
	}
	if k == PratyayaKindVedicSubanta {
		if suf == "AsaH" {
			return lx.classifyAsah(w, vedic)
		}
		// tair ebhiḥ, mantrair ebhiḥ: the pronoun ebhiḥ after another pada.
		if strings.HasSuffix(w, "EreBiH") {
			return PratyayaKindNone, ""
		}
		if w[len(w)-5] == 'r' && lx.isNominalPada(w[0:len(w)-4], true) {
			return PratyayaKindNone, ""
		}
		// pratyekam ebhiḥ, but kāmebhiḥ on the noun kāma.
		if w[len(w)-5] == 'm' && !lx.isNounInA(w[0:len(w)-4]) && lx.isNominalPada(w[0:len(w)-4], false) {
			return PratyayaKindNone, ""
		}
		return k, suf
	}
	if k == PratyayaKindTinanta {
		if suf == "n" {
			return lx.classifyN(w)
		}
		if (suf == "ti" || suf == "ati") && lx.isTiNoun(w) {
			return PratyayaKindNone, ""
		}
		if strings.HasSuffix(w, "Anti") { // prayānti
			return PratyayaKindTinanta, "anti"
		}
		if suf == "asi" || suf == "si" {
			if lx.isClearLetAsi(w) {
				return PratyayaKindVedicTinanta, "Asi"
			}
		}
	}
	if suf == "o" || suf == "aH" || suf == "aTaH" || suf == "AmaH" {
		return lx.classifyAhO(w)
	}
	return k, suf
}

// Classifies the inflectional ending of an SLP1 word, resolving string-level ambiguities lexically and
// reading 19th-century doubling (karttana) as the regular spelling. The lexical tests look at every suffix
// of the word, so one over the segmentation limit is read by its letters alone and gets no doubtful tag.
func (lx *Lexicon) ClassifyWord(w string, vedic bool) (PratyayaKind, string) {
	if len(w) > MaxSegmentBytes {
		k, suf := MatchPratyaya(w)
		if k == PratyayaKindSubanta {
			return k, suf
		} else {
			return PratyayaKindNone, ""
		}
	}
	var regular []byte
	if UndoubleRepha(w, &regular) {
		return lx.classifyRegular(string(regular), vedic)
	}
	return lx.classifyRegular(w, vedic)
}

// How `w` ends as only Vedic does: .VedicSubanta in -āsaḥ or -ebhiḥ, .VedicTinanta in -masi or -tana or as a
// subjunctive in -āti or -āsi, and .None when it does not.
func (lx *Lexicon) VedicEnding(w string) PratyayaKind {
	ends := [5]string{"AsaH", "eBiH", "Ati", "si", "ana"}
	if !endsWithAny(w, ends[:]) {
		return PratyayaKindNone
	}
	kind, _ := lx.ClassifyWord(w, false)
	if kind == PratyayaKindVedicSubanta || kind == PratyayaKindVedicTinanta {
		return kind
	} else {
		return PratyayaKindNone
	}
}
