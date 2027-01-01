// The nominal readings of a piece of a token (reading.go): as a stem before the next member of a compound, and as
// a declined nominal, with the tier of evidence it rests on.

package lexicon

import "strings"

// Rank of the stem that `l` is the compound form of, or -1: the bare stem; an n-stem without its n (rājan -> rāja-,
// 8.2.7); an s-stem as -aḥ/-o or -iḥ/-uḥ; a d-stem in pausa -t; mahat as mahā- (6.3.46).
func (lx *Lexicon) MemberRank(l string, scratch *[]byte) int {
	if len(l) < 3 || l == "maha" {
		return -1
	}
	if l == "mahA" {
		return lx.StemRank("mahat")
	}
	bare := lx.StemRank(l)
	if bare >= 0 {
		if bare < lx.MemberCount {
			return bare
		} else {
			return -1
		}
	}
	if len(l) < 4 {
		return -1
	}
	head := l[0 : len(l)-1]
	*scratch = (*scratch)[:0]
	switch l[len(l)-1] {
	case 'a', 'i':
		*scratch = append(*scratch, l...)
		*scratch = append(*scratch, 'n')
	case 'o':
		*scratch = append(*scratch, head...)
		*scratch = append(*scratch, "as"...)
	case 'H':
		*scratch = append(*scratch, head...)
		*scratch = append(*scratch, 's')
	case 't':
		*scratch = append(*scratch, head...)
		*scratch = append(*scratch, 'd')
	default:
		return -1
	}
	r := lx.StemRank(string((*scratch)))
	if r >= 0 && r < lx.MemberCount {
		return r
	} else {
		return -1
	}
}

// Cost of the stem of rank `rank` as a word of the corpus: a name is one unit however rare.
func (lx *Lexicon) stemCost(rank int, vedic bool) int {
	if lx.Names.Has(lx.Samasa.Word(rank)) {
		return CostName
	} else {
		return lx.StemPrior(rank, vedic)
	}
}

// Short stems of the tables that open no compound: nominatives and verbs without an ending (namaḥ iva, vada, maya
// beside mayā), and nati behind the doubled n of tasminn ati- (8.3.32 ṅamo hrasvād aci ṅamuṇ nityam).
var NoOpeners = [10]string{"maya", "vada", "svata", "nama", "tama", "vAca", "tana", "diva", "nati", "cEna"}

// A short stem in a long vowel hides the a- or ā- of the next member: megha-āloke is no meghā-loke.
func endsLong(p string) bool {
	c := p[len(p)-1]
	return c == 'A' || c == 'I' || c == 'U'
}

// As a stem before the next member: a corpus stem, a participle, or an indeclinable or table stem that opens compounds.
// `stops`: where the stems of the tables that begin as `p` does stop (Seen.stems).
func (lx *Lexicon) readStem(p string, vedic bool, stops uint64, scratch *[]byte) int {
	pronoun := lx.pronounStemCost(p, vedic)
	if pronoun < NoCost {
		return pronoun
	}
	// sam-ā-rūḍha has the upasargas, and no year (samā) before rūḍha.
	if !vedic && p == "samA" {
		return NoCost
	}
	// A stem of the tables stops with the last letter of its compound form or, before -o, -ḥ and -t, with the one
	// before it (member_rank).
	listed := stopsAt(stops, len(p)) || stopsAt(stops, len(p)-1)
	var rank int
	if listed {
		rank = lx.MemberRank(p, scratch)
	} else {
		rank = -1
	}
	if rank >= 0 && lx.MayOpen(rank, vedic) {
		// The few letters of a short stem that no audited book has prove less than its frequency would.
		var least int
		if len(p) < MinFreePada && lx.IsOcrStem(rank) {
			least = PriorHapaxCost
		} else {
			least = 0
		}
		return max(least, lx.stemCost(rank, vedic))
	}
	if listed && (len(p) >= MinFreePada || (len(p) >= 3 && !endsLong(p) && !isOneOf(p, NoOpeners[:]))) && lx.IsStem(p) && !lx.Fused.Has(p) {
		prior := lx.TableStemPrior(p, vedic)
		// Three or four letters are a stem by chance sooner than five.
		if prior != NoPrior {
			if len(p) >= MinFreePada {
				return prior
			} else {
				return max(prior+50, PriorHapaxCost)
			}
		}
	}
	// mithyā-jñāna: the false one, and no mithyā + ajñāna.
	if p == "miTyA" {
		return CostClosed
	}
	if p == "iti" { // ity-ādi
		return CostClosed
	}
	if len(p) < MinFreePada {
		if isOneOf(p, PurvapadaAvyayas[:]) {
			return CostClosed
		} else {
			return NoCost
		}
	}
	if len(p) >= MinWeakPada && endsLikeKrt(p) && p[len(p)-1] == 'a' && lx.isKrtWithUpasarga(p) {
		return CostKrt
	}
	if lx.isDisplayMember(p) {
		return CostListed
	} else {
		return NoCost
	}
}

// What the stem in -a held by `stem` costs by its nominative or accusative singular as the corpus prints them, or
// NO_COST when it prints neither. `stem` is left as it was.
func (lx *Lexicon) printedStemCost(stem *[]byte, vedic bool) int {
	n := len(*stem)
	if n < 3 || (*stem)[n-1] != 'a' {
		return NoCost
	}
	best := NoCost
	*stem = append(*stem, 'm')
	for k := 0; k < 2; k++ {
		if k == 1 {
			(*stem)[n] = 'H'
		}
		form := string((*stem))
		if lx.IsAttested(form, vedic) {
			best = min(best, lx.PadaPrior(form, vedic))
		}
	}
	*stem = (*stem)[:n]
	return best
}

// What `stem` costs by a case form of it that the corpus prints and that is nothing else, or NO_COST when it prints
// none: the evidence by which a spelling that is a finite verb for certain is a form of `stem` as well. The analysis
// of the letters and the hand-written tables both give stems that are none (a gerundive kurya for kuryāt; the
// tables list bhavata, japat and the nominative śāstā among their stems), and a printed form that is a word in its
// own right shows no stem either: a finite verb (brūtam is the dual of brūte, and prints no participle brūta), a
// word of the closed classes, or a form of a stem that the corpus declines (bhūyaḥ is the comparative bhūyas, and
// prints no gerundive bhūya that bhūyāt could be the ablative of). The bare stem is no case form, and a form in a
// sandhi final (kuryād) is not looked at: its pausa form is.
func (lx *Lexicon) shownStemCost(stem string, vedic bool) int {
	best := NoCost
	var form []byte
	var scratch []byte
	last := stem[len(stem)-1]
	for i := 0; i < len(SupEnds); i++ {
		fin := SupFinals[i]
		e := SupEnds[i]
		if (len(fin) > 0 && fin[len(fin)-1] != last) || len(e) == 0 || !isPausaFinal(e[len(e)-1]) {
			continue
		}
		if (len(fin) == 2 && fin[0] == '*') || e == fin || !strings.HasSuffix(stem, fin) || len(stem) < len(fin)+2 {
			continue
		}
		if len(fin) == 0 && !bareEndingFits(last, e) {
			continue
		}
		form = form[:0]
		form = append(form, stem[0:len(stem)-len(fin)]...)
		form = append(form, e...)
		f := string(form)
		if !natvaHolds(f, e) || !lx.IsAttested(f, vedic) {
			continue
		}
		if lx.IsClosedClass(f) || lx.IsSureFinite(f) {
			continue
		}
		declined := lx.declinesFrom(f, false, false, NoStops, &scratch)
		if declined >= 0 && !lx.IsOcrStem(declined) {
			continue
		}
		best = min(best, lx.PadaPrior(f, vedic))
	}
	return best
}

// Whether a case ending that ends in `c` is as a word ends before a pause: in a vowel but the -o of sandhi, or in
// -m, -ḥ, -t or -n.
func isPausaFinal(c byte) bool {
	return (isSlpVowel(c) && c != 'o') || c == 'm' || c == 'H' || c == 't' || c == 'n'
}

// Whether entry `end` of SUP_ENDS is the nominative in -ā that every stem in -a may have as a feminine.
func isFeminineGuess(end int) bool {
	return SupEnds[end] == "A" && SupFinals[end] == "a"
}

// Whether `w` may be a case form of a stem: some ending that it ends in begins where a stem stops (`stops`: of
// what a walk has seen of `w`, the stems that the caller asks about).
func (lx *Lexicon) mayDecline(w string, stops uint64) bool {
	if stops == NoStops {
		return true
	}
	if !lx.Sup.MayEnd(w, stops) {
		return false
	}
	from, to := lx.Sup.Range(w)
	for k := from; k < to; k++ {
		e := SupEnds[lx.Sup.Ids[k]]
		if len(w) >= len(e)+2 && stopsAt(stops, len(w)-len(e)) && endsAs(w, e) {
			return true
		}
	}
	return false
}

// Reads `p` as a declined nominal into r.nominal and r.tier: a form of a corpus stem or of the pronominal
// declension; then, with `open`, what an analysis alone finds or a table lists. `floors`: `p` is a piece of a
// longer token that the corpus does not print by itself, and the weak readings need their length; `whole`: `p` is a
// printed token; `seen`: what a walk has seen of the text that `p` begins. `verbal`: `p` is a finite verb for certain
// (_is_verb_alone), and a nominal only where the corpus itself shows the stem declined: a corpus stem, or a
// participle or a stem of the tables that it prints in a case form which is nothing else (_shown_stem_cost), in no
// case the verb's own participle. True when the reading is a form of that participle (_is_verb_kin), which a verb
// spelled so is not.
func (lx *Lexicon) readNominal(p string, open bool, floors bool, whole bool, vedic bool, verbal bool, seen Seen, scratch *[]byte, r *Reading) bool {
	short := !whole && len(p) < MinFreePada
	if (len(p) < 4 || strings.HasPrefix(p, "Adik")) && isOneOf(p, AdiForms[:]) {
		r.Nominal = lx.StemPrior(lx.StemRank("Adi"), vedic) + CostForm
	}
	// Where no stem of the tables stops before an ending of `p`, the forms of those stems are not looked for.
	stops := seen.Stems
	declines := len(p) >= 3 && lx.mayDecline(p, stops)
	var declined int
	if declines {
		declined = lx.declinesFrom(p, false, verbal, stops, scratch)
	} else {
		declined = -1
	}
	// The OCR corpus is classical: in a Veda its stems decline as if no table had them.
	// The feminine in -ā of a stem in -a is a guess where the corpus prints neither it nor a stem in -ā: inside a
	// token it needs what the bare stem needs (saumyeti is no saumyā + iti for the vocative being barred).
	if declined >= 0 && floors && isFeminineGuess(lx.FormEnd) {
		declined = -1
	}
	kin := false
	if declined >= 0 {
		r.Nominal = lx.stemCost(declined, vedic) + (int(SupEndCosts[lx.FormEnd]))
		if lx.IsCompoundStem(declined) {
			r.Tier = Compound
		} else {
			r.Tier = Sure
		}
		kin = lx.FormKin
		// A form of a stem that no audited book has declined costs no more than the hand-written tables have it cost.
		if !short && lx.IsUnauditedStem(declined) {
			r.Nominal = min(r.Nominal, lx.TableFormCost(p, vedic, verbal, stops))
		}
	}
	// A stem in a short vowel as it stands is a vocative or a neuter, rare beside its other forms unless it is a
	// name: inside a token it is a word only where the corpus prints it as one.
	var bare int
	if !stopsAt(stops, len(p)) || (floors && isSlpShortVowel(p[len(p)-1]) && !lx.Names.Has(p)) {
		bare = -1
	} else {
		bare = lx.StemRank(p)
	}
	// An oblique base (maha- of mahas) is no word as it stands.
	if bare >= lx.MemberCount {
		bare = -1
	}
	if bare >= 0 {
		var c int
		if lx.Names.Has(p) {
			c = CostName
		} else {
			c = lx.StemPrior(bare, vedic) + CostVocative
		}
		if c < r.Nominal {
			r.Nominal = c
			if lx.IsCompoundStem(bare) {
				r.Tier = Compound
			} else {
				r.Tier = Sure
			}
			kin = false
		}
	}
	if r.Nominal < NoCost {
		return kin
	}
	if len(p) >= MinFreePada && declines && lx.IsPronominalForm(p, stops) {
		r.Nominal = CostClosed
		return false
	}
	if !open {
		return false
	}
	r.Tier = Listed
	// A participle whose nominative or accusative the corpus prints is a form of a stem it has (uktā beside uktam).
	participle := lx.mayDecline(p, seen.Participles) && lx.declinesFrom(p, true, verbal, seen.Participles, scratch) >= 0
	end := lx.FormEnd
	derived := participle && isOfDerivedRoot(string((*scratch)))
	var printed int
	if !participle {
		printed = NoCost
	} else if verbal {
		printed = lx.shownStemCost(string((*scratch)), vedic)
	} else {
		printed = lx.printedStemCost(scratch, vedic)
	}
	if printed < NoCost && !short {
		r.Nominal = printed + (int(SupEndCosts[end]))
		r.Tier = Derived
		return false
	}
	// A participle of a listed root is one step of derivation, and that of a derived root, whose long stem no chance
	// joins, as sure as its finite verb (namasyantaḥ beside namasyanti); an agent noun, a negation or a taddhita
	// found by its letters is a looser guess, and needs more of them. As its bare stem either is a vocative. Of a
	// verb they are that verb again, but for a taddhita on a stem of the corpus: one step from a stem that is
	// known, as the participle is.
	var vocative int
	if p[len(p)-1] == 'a' {
		vocative = CostVocative
	} else {
		vocative = 0
	}
	weak := len(p) >= (func() int {
		if floors {
			return MinWeakPada
		} else {
			return MinFreePada
		}
	}())
	step := len(p) >= (func() int {
		if floors {
			return MinParticiplePada
		} else {
			return MinFreePada
		}
	}())
	if verbal {
		if step && lx.IsTaddhitaOfCorpusStem(p, scratch) {
			r.Nominal = CostKrt + vocative
			r.Tier = Derived
		}
	} else if participle && step {
		r.Nominal = (func() int {
			if derived {
				return CostVerb
			} else {
				return CostKrt
			}
		}()) + vocative + lx.RareEndingCost(end)
		r.Tier = Derived
	} else if (weak && (lx.IsAgentForm(p) || lx.IsDerivedNominal(p, scratch))) || (step && !vedic && lx.IsTaddhitaOfCorpusStem(p, scratch)) {
		r.Nominal = (func() int {
			if !vedic && lx.IsNegatedCorpusNoun(p, scratch) {
				return CostNegated
			} else {
				return CostDerived
			}
		}()) + vocative
		r.Tier = Derived
	}
	// A form of a table stem whose forms the corpus prints stands as one of a corpus stem does; of any other table
	// stem it needs its length. Of a verb it is a form of a table stem that the corpus shows declined, or none.
	var table int
	if declines {
		table = lx.TableFormCost(p, vedic, verbal, stops)
	} else {
		table = NoCost
	}
	if table < NoCost && floors && isFeminineGuess(lx.FormEnd) {
		table = NoCost
	}
	var fits bool
	if verbal || table < CostTableForm {
		fits = !short
	} else {
		fits = !floors || len(p) >= MinTablePada
	}
	if table < NoCost && fits {
		r.Nominal = min(r.Nominal, table)
	}
	return false
}

// Whether `stem` is the participle in -at of a derived root: a desiderative or a denominative (3.1.32 sanādyantā
// dhātavaḥ).
func isOfDerivedRoot(stem string) bool {
	if !strings.HasSuffix(stem, "at") {
		return false
	}
	root := stem[0 : len(stem)-2]
	return isOneOf(root, NamaDhatus[:]) || isOneOf(root, DerivedDhatus[:])
}

// The endings that begin with a vowel, which a stem in a consonant takes as it stands (4.1.2 svaujasamauṭ...).
var HalStemEnds = [10]string{"aH", "am", "aM", "A", "e", "i", "oH", "Am", "AM", "O"}

// Whether `p` is such a form of a noun in -t or -d that opens compounds (yoṣit-aḥ).
func (lx *Lexicon) isFormOfMember(p string) bool {
	for i := 0; i < len(HalStemEnds); i++ {
		e := HalStemEnds[i]
		if len(p) < len(e)+5 || !strings.HasSuffix(p, e) {
			continue
		}
		base := p[0 : len(p)-len(e)]
		var rank int
		if base[len(base)-1] == 't' || base[len(base)-1] == 'd' {
			rank = lx.StemRank(base)
		} else {
			rank = -1
		}
		if rank >= 0 && rank < lx.MemberCount {
			return true
		}
	}
	return false
}

// Whether `p` is a noun stem of the tables before the adverb's -śaḥ (5.4.42-43 bahvalpārthāc chas: vibhāga-śaḥ),
// or one in a consonant before such an ending (vīrudh-aḥ).
func (lx *Lexicon) isFormOfListedStem(p string) bool {
	if len(p) >= 7 && strings.HasSuffix(p, "SaH") && lx.StemRank(p[0:len(p)-3]) >= 0 {
		return true
	}
	for i := 0; i < len(HalStemEnds); i++ {
		e := HalStemEnds[i]
		if len(p) < len(e)+3 || !strings.HasSuffix(p, e) {
			continue
		}
		base := p[0 : len(p)-len(e)]
		if !isSlpVowel(base[len(base)-1]) && lx.StemRank(base) >= 0 {
			return true
		}
	}
	return false
}
