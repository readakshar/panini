// The finite verb (tiṅanta) that is one for certain. Lexicon.is_finite_form takes whatever a root and an ending may
// spell, so that a rare verb is still a word. The reader of pieces asks a harder question (reading.go): whether a
// spelling that is also a nominal is a verb in its own right, before which no compound stem stands. Here a finite
// verb is a form the verb tables list, or a stem with a personal ending that the grammar gives it:
//   - an ending of the past (laṅ, luṅ, lṛṅ) only behind the augment (6.4.71 luṅlaṅlṛṅkṣv aḍ udāttaḥ); without it
//     caraḥ, saṃśayam and gacchan are a noun and a participle, and a verb only beside mā (6.4.74) or in the Veda;
//   - no ending of the present on a root whose present stem has a vikaraṇa or a reduplication of its own (3.1.68-
//     81): kṛ has karoti and kurute, so that kṛta, smṛtaḥ and prāpte are participles and nothing else;
//   - none of the declined forms of the participle in -āna, and not the -ām that stands before an auxiliary.

package lexicon

import "strings"

// Personal endings of the present, imperative and optative that TIN_ENDS leaves out. They stand here because the
// stem generator reads TIN_ENDS as spellings that no noun stem has (tools/gen_corpus_stems.py), and anta, ata are.
var SureTinEnds = [32]string{
	"ataH", "TaH", "vahe", "mahe", "Dve", "ATe", "atam", "tam", "ta", "sva", "Dvam", "ATAm", "atAt", "eva", "etam",
	"eya", "evahi", "emahi", "eDvam", "eyATAm", "eyAtAm", "yAva", "yAma", "yAta", "yAtam", "yAtAm", "Iya", "ITAH",
	"Ivahi", "Imahi", "IDvam", "IyAtAm",
}

// Endings of the past alone, which a verb has only behind the augment: those of TIN_ENDS, and those it leaves out.
var PastEnds = [21]string{
	"am", "m", "aH", "s", "at", "t", "It", "an", "uH", "Ava", "Ama", "aTAH", "Avahi", "Amahi", "anta", "va", "ma",
	"i", "TAH", "vahi", "mahi",
}

// Endings that the past shares with the imperative, the optative or the present middle: with the augment or without.
var SharedEnds = [13]string{"ata", "atAm", "tAm", "AtAm", "etAm", "eTAm", "aDvam", "e", "atam", "tam", "ta", "Dvam", "ATAm"}

// Entries of TIN_ENDS that end no finite verb: the participle in -āna and the periphrastic -ām.
var KrtTinEnds = [6]string{"Ana", "AnaH", "Ane", "AnA", "Anam", "Am"}

const PastEnd byte = 1 // an ending of PAST_ENDS,

const SharedEnd byte = 2 // of SHARED_ENDS

func endingKind(e string) byte {
	return (func() byte {
		if isOneOf(e, PastEnds[:]) {
			return PastEnd
		} else {
			return 0
		}
	}()) | (func() byte {
		if isOneOf(e, SharedEnds[:]) {
			return SharedEnd
		} else {
			return 0
		}
	}())
}

// The personal endings of this file in one index (lx.sure), each with its kind: those of TIN_ENDS that end a finite
// verb, SURE_TIN_ENDS, and the endings of the past that TIN_ENDS leaves out. And the last two letters of everything
// that is_sure_finite takes (lx.sure_tails): those endings, the endings of the perfect, of the ninth class, of the
// periphrastic future and of the first persons of the imperative, and the listed finite forms. After the verb
// tables are loaded.
func (lx *Lexicon) indexSureEndings() {
	var ends []string
	for last := 64; last < 128; last++ {
		for i := 0; i < len(TinEnds); i++ {
			e := TinEnds[i]
			if (int(e[len(e)-1])) == last && !isOneOf(e, KrtTinEnds[:]) {
				ends = append(ends, e)
			}
		}
		for i := 0; i < len(SureTinEnds); i++ {
			if (int(SureTinEnds[i][len(SureTinEnds[i])-1])) == last {
				ends = append(ends, SureTinEnds[i])
			}
		}
		for i := 9; i < len(PastEnds); i++ {
			if (int(PastEnds[i][len(PastEnds[i])-1])) == last {
				ends = append(ends, PastEnds[i])
			}
		}
	}
	for i := 0; i < len(ends); i++ {
		lx.SureAt = append(lx.SureAt, uint32(len(lx.SureEnds)))
		lx.SureEnds = append(lx.SureEnds, ends[i]...)
		lx.SureKinds = append(lx.SureKinds, endingKind(ends[i]))
	}
	lx.SureAt = append(lx.SureAt, uint32(len(lx.SureEnds)))
	lx.Sure.Build(ends[:])
	noteTails(&lx.SureTails, ends[:])
	noteTails(&lx.SureTails, PerfEnds[:])
	noteTails(&lx.SureTails, Class9Ends[:])
	noteTails(&lx.SureTails, TasiEnds[:])
	noteTails(&lx.SureTails, ImperativeFirst[:])
	for i := 0; i < lx.VerbForms.Len(); i++ {
		w := lx.VerbForms.Word(i)
		if len(w) >= 2 && !lx.NonFinite.Has(w) {
			noteTail(&lx.SureTails, w)
		}
	}
	// What _ends_as_sure_verb compares a spelling with.
	noteTails(&lx.VerbTails, ImperativeFirst[:])
	noteTails(&lx.VerbTails, TinOnlyEnds[:])
}

// The ending groups of which one must be open to `e`: _finite_needs, with the optative in -yā- of every person.
func sureNeeds(e string) byte {
	if len(e) >= 3 && e[0] == 'y' && e[1] == 'A' {
		return Athematic | Passive
	} else {
		return finiteNeeds(e)
	}
}

// How a stem stands to the augment of the past: without it, behind one that is written, or behind one that the long
// vowel of an upasarga or of the root hides (ā-laya-m, āsam). Nothing in the letters shows a hidden augment: behind
// it only what is no case form of the action noun in -a is a verb for certain (ālayam, āśrayaḥ and parākrame are
// that noun as they stand).
const NoAugment byte = 0

const Augment byte = 1

const HiddenAugment byte = 2

// Whether the root stem `b` also makes a noun in -a: a stem of the root's own grade (3.1.134 nandigrahipacādibhyo
// lyuṇinyacaḥ: cara, vada), or the guṇa of a root in i, u or ṛ, which the tables have as a present stem (3.3.56 er
// ac, 3.3.57 ṝd or ap: jaya, bhava, avasara). That guṇa is the one syllable of its stem: a causative or a stem of the
// tenth class in -ay- has more, and makes no such noun (cintay-e, dhāray-a).
func (lx *Lexicon) makesNounInA(b string) bool {
	if lx.IsRootFor(b, Ana) {
		return true
	}
	glide := b[len(b)-1] == 'y' || b[len(b)-1] == 'v' || b[len(b)-1] == 'r'
	if !glide || b[len(b)-2] != 'a' || !lx.IsRootFor(b, Thematic) || lx.IsRootFor(b, Tum) {
		return false
	}
	for i := 0; i < len(b)-2; i++ {
		if isSlpVowel(b[i]) {
			return false
		}
	}
	return true
}

// Whether `w` is a verbal stem and the personal ending `e`. `past`: how `w` stands to the augment; `kind`: whether
// `e` is of PAST_ENDS and of SHARED_ENDS (_ending_kind).
func (lx *Lexicon) joinsAsVerb(w string, e string, past byte, kind byte) bool {
	if len(w) < len(e)+2 || !strings.HasSuffix(w, e) {
		return false
	}
	augmented := past != NoAugment
	if (kind&PastEnd != 0) != augmented && !(augmented && kind&SharedEnd != 0) {
		return false
	}
	bare := len(e) == 1 && (e[0] == 'e' || e[0] == 'a')
	if past == HiddenAugment && (bare || e[len(e)-1] == 'm' || e[len(e)-1] == 'H' || e[len(e)-1] == 's') {
		return false
	}
	base := w[0 : len(w)-len(e)]
	if clashesWithT(base, e) || !lx.isBaseFor(base, sureNeeds(e)) {
		return false
	}
	// The first person in -e and the imperative in -a are, letter for letter, the locative and the bare stem of the
	// noun in -a that the same stem makes. They are verbs for certain on a stem that only the present has: gacch-a,
	// many-e, dhāray-a, kariṣy-e.
	if bare && past == NoAugment && lx.makesNounInA(base) {
		return false
	}
	// Behind an a- the same noun stands negated in its nominative, accusative and locative (2.2.6 nañ: a-bhedaḥ,
	// a-bhedam, a-bhede), letter for letter the first and second persons of the past: no verbs for certain there.
	caseLike := e == "e" || e == "aH" || e == "am"
	if past == Augment && caseLike && lx.makesNounInA(base) {
		return false
	}
	// The causative of a root of VIKARANA_ROOTS has another grade than the one listed there (kār-ay-, vād-ay-,
	// darś-ay-): ud-ay-e is the noun udaya. gam-ay- and yam-ay- go with them, which no noun is spelled as.
	if strings.HasSuffix(base, "ay") && lx.Vikarana.Has(base[0:len(base)-2]) && !lx.IsRootFor(base, Thematic) {
		return false
	}
	// An ending of the middle joins no stem in -ā: the weak stem stands before it (6.4.112 śnābhyastayor ātaḥ:
	// dat-te, mimī-te, krīṇī-te), and the roots in -ā of the second class are active alone (yāti, pāti, bhāti), so
	// that saṃpāte, prabhāte and ākhyāte are locatives.
	if e[len(e)-1] == 'e' && e[0] != 'y' && base[len(base)-1] == 'A' {
		return false
	}
	// The imperative in -āya is of the Veda (3.1.84 chandasi śāyaj api), and its letters the dative of a noun in -a.
	if len(e) == 1 && e[0] == 'a' && strings.HasSuffix(base, "Ay") && !lx.IsRootFor(base, Thematic) {
		return false
	}
	// The dual and plural in -taḥ, -tam and -ta are, letter for letter, the participle in -ta of a root that takes
	// them with nothing between (3.2.102 niṣṭhā: hataḥ, yātam, stuta, khyātaḥ): no verb for certain.
	if past == NoAugment && e[0] == 't' && (len(e) == 2 || e[1] == 'a') && e[len(e)-1] != 'e' && lx.makesNistha(base) {
		return false
	}
	// Behind the augment the bare root is its aorist (a-bhū-t, a-kṛ-ta), and before -yā- its benedictive (bhū-yāt).
	return augmented || e[0] == 'y' || !lx.Vikarana.Has(base)
}

// Whether the stem `b` is a root that the participle in -ta joins as the personal endings do: a root of one syllable
// that is not reduplicated. A stem with a vikaraṇa or a reduplication has more (ku-ru-taḥ, ju-hu-ta, jā-nī-tam,
// da-d-, 6.1.5 ubhe abhyastam), and stands before the endings of the present alone; so does the stem with the nasal
// of the seventh class, which -ta never follows (3.1.78 rudhādibhyaḥ śnam, 6.4.24: yuṅk-taḥ beside yukta); and
// the participle of brū is that of vac (2.4.53 bruvo vaciḥ: ukta).
func (lx *Lexicon) makesNistha(b string) bool {
	vowels := 0
	for i := 0; i < len(b); i++ {
		if isSlpVowel(b[i]) {
			vowels += 1
		}
	}
	if vowels != 1 || b == "brU" || (len(b) >= 3 && reduplicantOf(b[2]) == b[0]) {
		return false
	}
	c := b[len(b)-2]
	nasal := !isSlpVowel(b[len(b)-1]) && (c == 'N' || c == 'Y' || c == 'R' || c == 'n' || c == 'm' || c == 'M')
	return !nasal && lx.IsRootFor(b, Kit)
}

// Whether the vowel `rv` of a reduplicant is the one that the perfect stem `s` after it takes: the short vowel of the
// root, and a for its ṛ (7.4.59 hrasvaḥ, 7.4.66 ur at: ca-kār-a, ni-nāy-a, tu-tod-a); i or u for the y or v of a
// root that has samprasāraṇa there (6.1.17 liṭy abhyāsasyobhayeṣām: vi-vyādh-a, su-ṣvāp-a); a for bhū (7.4.73).
// The Veda lengthens the a (dā-dhār-a). vi-var-e and vi-vād-e are the nouns under vi-, and no perfects.
func reduplicantFits(rv byte, s string) bool {
	vowel := byte('a')
	for i := 0; i < len(s); i++ {
		if isSlpVowel(s[i]) {
			vowel = s[i]
			break
		}
	}
	last := s[len(s)-1]
	var glide byte
	if len(s) > 1 {
		glide = s[1]
	} else {
		glide = last
	}
	if rv == 'i' {
		return vowel == 'i' || vowel == 'I' || vowel == 'e' || vowel == 'E' || last == 'y' || glide == 'y'
	}
	if rv == 'u' {
		return vowel == 'u' || vowel == 'U' || vowel == 'o' || vowel == 'O' || last == 'v' || glide == 'v'
	}
	return vowel == 'a' || vowel == 'A' || vowel == 'f' || vowel == 'F' || strings.HasPrefix(s, "BU")
}

// Ending `id` of lx.sure. The lexicon keeps the letters themselves: it holds nothing that it borrows, so that a
// program may keep a Lexicon behind a lock and lend it to one thread after another.
func (lx *Lexicon) sureEnd(id int) string {
	return string(lx.SureEnds[(int(lx.SureAt[id])):(int(lx.SureAt[id+1]))])
}

// Whether `w` ends in a personal ending that its stem takes; no upasarga is looked for. `ends`: as for _is_finite.
func (lx *Lexicon) hasSureEnding(w string, past byte, ends uint64) bool {
	if len(w) < 3 || !lx.mayStartRoot(w) {
		return false
	}
	from, to := lx.Sure.Range(w)
	for k := from; k < to; k++ {
		id := lx.Sure.Ids[k]
		if (ends>>(uint64(int(lx.SureAt[id+1]-lx.SureAt[id]))))&1 == 0 {
			continue
		}
		if lx.joinsAsVerb(w, lx.sureEnd(id), past, lx.SureKinds[id]) {
			return true
		}
	}
	return false
}

// The same for `w` under no upasarga: a listed form, a stem and its ending with the augment or without, a perfect, a
// present of the ninth class or a first or second person of the periphrastic future. Its third persons are the
// nominative of the agent noun itself (2.4.85 luṭaḥ prathamasya ḍāraurasaḥ: kartā), and stay that noun. `hidden`:
// the first letter of `w` was read out of the long vowel of an upasarga, and is no augment that the text writes.
func (lx *Lexicon) isSureFinite(w string, hidden bool, ends uint64) bool {
	if lx.VerbForms.Has(w) && !lx.NonFinite.Has(w) {
		return true
	}
	if len(w) < 3 {
		return false
	}
	if lx.hasSureEnding(w, NoAugment, ends) || lx.isPerfect(w, true) || isClass9Form(w) || lx.isPeriphrasticFuture(w) {
		return true
	}
	return lx.isAugmented(w, ends, func() byte {
		if hidden {
			return HiddenAugment
		} else {
			return Augment
		}
	}())
}

// Whether the upasarga surface `u` is su or dus: before a verb they are no upasargas (1.4.94 suḥ pūjāyām), and make
// nouns of what follows (su-kṛta, sva-stha, dur-gati).
func isNominalPrefix(u string) bool {
	return strings.HasPrefix(u, "du") || u == "su" || u == "sv"
}

// Whether `p` is a finite verb for certain, of any tense, mood and voice, under its upasargas: see above. The first
// persons of the imperative are verbs where their present is one (_is_imperative_first); the one in -āni is the
// neuter plural of the noun in -a wherever the imperative in -a is that noun's stem (ujjvalāni).
func (lx *Lexicon) IsSureFinite(p string) bool {
	return lx.isSureFiniteIn(p, AnyLength)
}

// is_sure_finite of a word that a caller has walked. `ends`: as for _is_finite.
func (lx *Lexicon) isSureFiniteIn(p string, ends uint64) bool {
	if len(p) < 3 || !hasTail(&lx.SureTails, p) {
		return false
	}
	if lx.stripUpasargas(p, 2, WantSure, ends) {
		return true
	}
	if !lx.isImperativeFirst(p) {
		return false
	}
	if p[len(p)-1] != 'i' {
		return true
	}
	var second []byte
	second = append(second, p[0:len(p)-3]...)
	second = append(second, 'a')
	return lx.IsSureImperative(string(second))
}

// Whether `p` is the imperative in -a of a stem that only the present has, under its upasargas (gaccha, paśya,
// tiṣṭha): a verb for certain, and no stem of a noun.
func (lx *Lexicon) IsSureImperative(p string) bool {
	return len(p) >= 3 && p[len(p)-1] == 'a' && lx.stripUpasargas(p, 2, WantSureBare, AnyLength)
}
