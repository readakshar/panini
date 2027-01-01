// The verbal and indefinite readings of a piece of a token (reading.go): a finite verb, gerund or infinitive, which
// no compound stem stands before, and the indefinite pronouns in -cit and -cana.

package lexicon

import "strings"

// An indefinite: a form of the interrogative before -cit or -cana (kaścit, kenacit, kathaṃcana), one word.
func (lx *Lexicon) isIndefinite(p string) bool {
	var n int
	if strings.HasSuffix(p, "cit") {
		n = 3
	} else if strings.HasSuffix(p, "cana") {
		n = 4
	} else {
		n = 0
	}
	if n == 0 || len(p) < n+2 || p[0] != 'k' {
		return false
	}
	base := p[0 : len(p)-n]
	if lx.IsClosedClass(base) {
		return true
	}
	var cands []byte
	var ends []int
	PadantaCandidates(base, &cands, &ends)
	a := 0
	for k := 0; k < len(ends); k++ {
		c := string(cands[a:ends[k]])
		a = ends[k]
		if len(c) >= 2 && lx.IsClosedClass(c) {
			return true
		}
	}
	return false
}

// The first persons of the imperative (3.4.92 āḍ uttamasya pic ca): -āni, -āva, -āma after the full grade of the
// present stem, where the present has -āmi after it (bhavāni beside bhavāmi) or -mi after the same grade
// (karavāṇi beside karomi, hanāni beside hanmi). The n is ṇ after an r or ṣ of the stem (8.4.2). A neuter plural
// and the first persons of the past end so too.
func (lx *Lexicon) isImperativeFirst(p string) bool {
	if len(p) < MinTablePada {
		return false
	}
	natva := strings.HasSuffix(p, "ARi")
	if !(natva || strings.HasSuffix(p, "Ani") || strings.HasSuffix(p, "Ava") || strings.HasSuffix(p, "Ama")) {
		return false
	}
	stem := p[0 : len(p)-3]
	if natva != causesNatva(stem) && p[len(p)-1] == 'i' {
		return false
	}
	var form []byte
	form = append(form, stem...)
	form = append(form, "Ami"...)
	if lx.IsFiniteForm(string(form)) {
		return true
	}
	form = form[:0]
	glide := stem[len(stem)-1]
	if stem[len(stem)-2] == 'a' && (glide == 'v' || glide == 'y') {
		form = append(form, stem[0:len(stem)-2]...)
		form = append(form, func() byte {
			if glide == 'v' {
				return 'o'
			} else {
				return 'e'
			}
		}())
	} else {
		form = append(form, stem...)
	}
	form = append(form, "mi"...)
	return lx.IsFiniteForm(string(form))
}

// Endings that a noun seldom has: a verb in one of them is as sure as its root (COST_VERB). Whether a spelling is a
// finite verb for certain is asked of all of it, whatever it ends in (tinanta_sure.go).
var TinOnlyEnds = [16]string{"ti", "si", "mi", "tu", "hi", "Di", "sva", "ate", "ase", "nte", "mahe", "Dve", "Dvam", "yAt", "yuH", "et"}

// What a reader of a piece knows of whether it is a finite verb for certain.
const Unasked byte = 0

const NotFinite byte = 1

const Finite byte = 2

// Whether `p`, which costs `verb` as a verb, is a finite verb for certain or a gerund in -tvā: a verb, and a nominal
// only by a stem that the corpus itself declines to these letters (loke of loka beside lokate, cakre of cakra). What
// an analysis of the letters or a table alone makes of them (kuryāt of a gerundive kurya, brūte of a participle
// brūta, syāt of sya) and the verb's own participle (gacchati of gacchat, kṛtvā of kṛtvan: _is_verb_kin) are that
// verb read twice: no compound closes with it (apadaṃ na prayuñjīta). `finite`: what the caller knows, asked for
// here where it was not.
func (lx *Lexicon) isVerbAlone(p string, verb int, finite *byte) bool {
	if verb <= CostVerb && strings.HasSuffix(p, "tvA") {
		return true
	}
	if *finite == Unasked {
		if lx.IsSureFinite(p) {
			*finite = Finite
		} else {
			*finite = NotFinite
		}
	}
	return *finite == Finite
}

// _ends_with_any, which looks at the last letter before it compares an ending.
func endsWithOne(w string, list []string) bool {
	last := w[len(w)-1]
	for i := 0; i < len(list); i++ {
		e := list[i]
		if e[len(e)-1] == last && strings.HasSuffix(w, e) {
			return true
		}
	}
	return false
}

// Whether `p` may cost less than COST_KRT as a verb, by its first and last letters alone: it ends as the first
// person of an imperative, in an ending only a finite verb has, as a third person behind the augment, or as a
// gerund or infinitive.
func (lx *Lexicon) endsAsSureVerb(p string) bool {
	n := len(p)
	last := p[n-1]
	before := p[n-2]
	if (last == 'A' && before == 'v') || ((last == 'm' || last == 'M') && before == 'u') || (last == 'a' && before == 'y') {
		return true
	}
	if hasTail(&lx.VerbTails, p) && (endsWithOne(p, ImperativeFirst[:]) || endsWithOne(p, TinOnlyEnds[:])) {
		return true
	}
	augmented := p[0] == 'a' || p[0] == 'A' || p[0] == 'E' || p[0] == 'O'
	return augmented && (last == 't' || last == 'n' || strings.HasSuffix(p, "ata"))
}

// The lengths of a personal ending of a word of `n` letters that leave a verbal stem before it. `stops`: where a walk
// has seen the verbal stems of the word stop (Seen.finite).
func endingLengths(n int, stops uint64) uint64 {
	if stops == NoStops {
		return AnyLength
	}
	ends := AnyLength
	ends <<= MaxGatedEnding + 1
	for k := 0; k < MaxGatedEnding+1; k++ {
		if stopsAt(stops, n-k) {
			ends = ends | bit(k)
		}
	}
	return ends
}

// What `p` costs as a finite verb under its upasargas, or as the gerund or infinitive of a root: a pada no compound
// stem stands before. NO_COST when it is none. With `sure` the caller takes no verb of COST_KRT, and one that can
// cost no less is not analysed. `stops`: as for _ending_lengths.
func (lx *Lexicon) verbalCost(p string, sure bool, stops uint64) int {
	if sure && !lx.endsAsSureVerb(p) && !lx.ShortFinite.Has(p) {
		return NoCost
	}
	ends := endingLengths(len(p), stops)
	// The augment stands before the endings of the past only: a-yāsi is no verb (ā-yāsi is).
	finite := (lx.VerbForms.Has(p) || lx.stripUpasargas(p, 2, WantFinite, ends)) && !lx.IsMisaugmented(p)
	if !finite && lx.isImperativeFirst(p) && !(p[0] == 'a' && isSlpCons(p[1]) && !lx.beginsWithUpasarga(p)) {
		return CostGerund
	}
	if finite {
		// The commonest forms of as, bhū and their like are function words.
		if lx.ShortFinite.Has(p) {
			return CostClosed
		}
		for i := 0; i < len(TinOnlyEnds); i++ {
			if strings.HasSuffix(p, TinOnlyEnds[i]) {
				return CostVerb
			}
		}
	}
	// A gerund in -ya looks like an imperative of the tenth class (ādāya, saṃdhāya): the gerund it is. Behind the
	// augment of the past a stem with a third person's ending is a verb (abhavat, akurvan, akurvata); with -am, -aḥ
	// or -ta it may as well be a negated noun.
	third := p[len(p)-1] == 't' || p[len(p)-1] == 'n' || strings.HasSuffix(p, "ata")
	var weak int
	if !finite {
		weak = NoCost
	} else if third && len(p) >= MinTablePada && lx.isAugmented(p, AnyLength, NoAugment) {
		weak = CostGerund
	} else {
		weak = CostKrt
	}
	if len(p) < MinFreePada {
		return weak
	}
	last := p[len(p)-1]
	before := p[len(p)-2]
	if last == 'a' && before == 'y' && lx.IsLyap(p) {
		return CostGerund
	}
	absolutive := (last == 'A' && before == 'v') || ((last == 'm' || last == 'M') && before == 'u')
	if absolutive && lx.NonFinite.Has(p) { // soḍhum, voḍhum, datvā
		return CostVerb
	}
	inYa := last == 'a' && before == 'y' && lx.beginsWithUpasarga(p)
	if !(absolutive || inYa) || !lx.stripUpasargas(p, 2, WantKrt, AnyLength) {
		return weak
	}
	if absolutive {
		return CostVerb
	} else {
		return CostGerund
	}
}
