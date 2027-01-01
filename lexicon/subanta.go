// Subanta analysis: strips a declension ending (SUP_ENDS) and checks the reconstructed prātipadika
// (word - ending + SUP_FINALS) against the nominal stems, or against a kṛt-derived stem
// (ukta-ḥ, gacchat-ā, nihata-m) whose verbal base is a known dhātu.

package lexicon

import "strings"

// Per first byte of the strings of `tbl`: bit per second letter of those that begin so, and every bit where one of
// them is that letter alone. A word whose second letter has no bit begins with none of them.
func BuildSecondLetters(tbl []string, second *[]uint64) {
	*second = (*second)[:0]
	*second = resize(*second, 256, 0)
	for i := 0; i < len(tbl); i++ {
		b := int(tbl[i][0])
		(*second)[b] = (*second)[b] | (func() uint64 {
			if len(tbl[i]) < 2 {
				return 0xFFFFFFFFFFFFFFFF
			} else {
				return (uint64(1)) << (uint64(bits6(tbl[i][1])))
			}
		}())
	}
}

// First-byte buckets over a table sorted by its strings' first byte.
func BuildFirstByteBuckets(tbl []string, lo *[]int, hi *[]int) {
	*lo = (*lo)[:0]
	*hi = (*hi)[:0]
	for i_ := 0; i_ < 256; i_++ {
		*lo = append(*lo, 0)
		*hi = append(*hi, 0)
	}
	i := 0
	for i < len(tbl) {
		b := int(tbl[i][0])
		j := i
		for j < len(tbl) && (int(tbl[j][0])) == b {
			j += 1
		}
		(*lo)[b] = i
		(*hi)[b] = j
		i = j
	}
}

// Stem shapes of the declinable kṛt formations worth a dhātu analysis: past participles
// (-ta/-ita/-na/-Ra/-wa/-Da), gerundives (-ya/-tavya/-anIya), present participles (-at/-mAna/-Ana).
func endsLikeKrt(s string) bool {
	return len(s) >= 4 && isKrtFinal(s[len(s)-2], s[len(s)-1])
}

func isKrtFinal(a byte, b byte) bool {
	if b == 'a' {
		return a == 't' || a == 'n' || a == 'y' || a == 'w' || a == 'D' || a == 'R'
	}
	return b == 't' && a == 'a'
}

// Whether `e` declines the agent noun in -tṛ of a verb (3.1.133 ṇvultṛcau): pradātā, pradātāram, pradātuḥ. In the strong
// cases it has -ār- (6.4.11 aptṛn-), where the names of kin have -ar-: no *pradātaram.
func declinesAgent(before byte, last byte, e string) bool {
	return last == 'f' && before == 't' && !strings.HasPrefix(e, "ar") && !(e == "aH") || (last == 'f' && before == 't' && e == "ari")
}

func (lx *Lexicon) isNominalStem(st string, pronOnly bool) bool {
	if pronOnly {
		return lx.Pron.Has(st)
	}
	if lx.IsStem(st) {
		return true
	}
	if len(st) >= 4 && endsLikeKrt(st) && lx.isKrtWithUpasarga(st) {
		return true
	}
	return false
}

const AnyStem byte = 0

const TableStem byte = 1

const PronounStem byte = 2

const NounStem byte = 3 // a table stem that the corpus shows declined, of a word that is a finite verb

// True if `w` is a declined form of a known nominal or kṛt stem.
func (lx *Lexicon) IsSubantaForm(w string) bool {
	return lx.declines(w, AnyStem, false, NoStops) < NoCost
}

// True if `w` is a declined form of a stem of the hand-written tables other than `w` itself. Those tables also list
// words as they are printed, some of them two words in sandhi, so that an entry that only matches itself is no sign
// of one word, and one that the corpus shows to be two words (priors.go, FUSED_WORDS) is no stem.
func (lx *Lexicon) IsTableForm(w string) bool {
	return lx.declines(w, TableStem, false, NoStops) < NoCost
}

// What `w` costs as such a form: of a stem whose own forms the corpus prints, what that stem and the ending cost; of
// any other, COST_TABLE_FORM and what a rare ending adds. NO_COST when it is none. `verbal`: `w` is a finite verb
// for certain, and a form only of a stem that is not its own participle and that the corpus prints in a case form
// which is nothing else (_shown_stem_cost): the tables list verbs and printed words among their stems. `stops`: as for
// _declines_from.
func (lx *Lexicon) TableFormCost(w string, vedic bool, verbal bool, stops uint64) int {
	return lx.declines(w, func() byte {
		if verbal {
			return NounStem
		} else {
			return TableStem
		}
	}(), vedic, stops)
}

// Whether a form of `stem` that is spelled as a verb is that verb, and no nominal: a participle in -at beside the
// finite verb of its present stem (gacchat-i, gacchat-aḥ, kurvat-e), unless a noun of Uṇādi 2.84 (mahat-i); its
// feminine in -antī or -atī (4.1.6 ugitaś ca), whose vocative is the plural of the verb (caranti, bibhrati); an
// agent in -van beside the gerund (kṛtvan, whose nominative is kṛtvā).
func isVerbKin(stem string) bool {
	if strings.HasSuffix(stem, "van") || strings.HasSuffix(stem, "antI") {
		return true
	}
	if strings.HasSuffix(stem, "atI") {
		return isVerbKin(stem[0 : len(stem)-1])
	}
	if !strings.HasSuffix(stem, "at") {
		return false
	}
	for i := 0; i < len(AtNouns); i++ {
		noun := AtNouns[i]
		if len(noun) == len(stem) && noun[0:len(noun)-1] == stem[0:len(stem)-1] {
			return false
		}
	}
	return true
}

// True if `w` is a form of the pronominal declension (7.1.14-17: sarvasmin, uttarasyām) of a stem that takes it.
// `stops`: as for _declines_from.
func (lx *Lexicon) IsPronominalForm(w string, stops uint64) bool {
	return lx.declines(w, PronounStem, false, stops) < NoCost
}

// An ending with no stem final of its own (-ī and its cases on a consonant stem: bhagavat-ī, -yā, -yau) stands
// after a vowel only as the feminine instrumental of a stem in -a (para-yā) and as the -yāḥ, -yai, -yām of one in
// -ā: parayau, vismayau and guruyā are no forms.
func bareEndingFits(before byte, e string) bool {
	if !isSlpVowel(before) {
		return true
	}
	if before == 'a' {
		return e == "yA"
	}
	return before == 'A' && (e == "yAH" || e == "yE" || e == "yAM" || e == "yAm")
}

// NO_COST when `w` declines from no stem of the kind `of`; else 0, or for a table stem the cost of the cheapest.
func (lx *Lexicon) declines(w string, of byte, vedic bool, stops uint64) int {
	best := NoCost
	if len(w) < 3 {
		return best
	}
	from, to := lx.Sup.Range(w)
	for k := from; k < to; k++ {
		i := lx.Sup.Ids[k]
		e := SupEnds[i]
		if len(w) < len(e)+2 || !stopsAt(stops, len(w)-len(e)) || !endsAs(w, e) {
			continue
		}
		fin := SupFinals[i]
		pronOnly := len(fin) == 2 && fin[0] == '*'
		if (of == PronounStem) != pronOnly && of != AnyStem {
			continue
		}
		n := len(w) - len(e)
		if len(fin) == 0 && !bareEndingFits(w[n-1], e) {
			continue
		}
		if !pronOnly {
			var last byte
			if len(fin) > 0 {
				last = fin[len(fin)-1]
			} else {
				last = w[n-1]
			}
			var before byte
			if len(fin) > 1 {
				before = fin[len(fin)-2]
			} else if len(fin) == 1 {
				before = w[n-1]
			} else {
				before = w[n-2]
			}
			if !lx.Stems.HasShape(n+len(fin), w[0], last) && !isKrtFinal(before, last) {
				continue
			}
		}
		if !natvaHolds(w, e) {
			continue
		}
		lx.Form = lx.Form[:0]
		lx.Form = append(lx.Form, w[0:len(w)-len(e)]...)
		lx.Form = append(lx.Form, func() string {
			if pronOnly {
				return fin[1:]
			} else {
				return fin
			}
		}()...)
		if len(lx.Form) < 2 {
			continue
		}
		st := string(lx.Form)
		if of == TableStem || of == NounStem {
			// The stem as it stands is its own nominative after a long vowel (ahiṃsā), and only a vocative else.
			bare := st == w && isSlpShortVowel(w[len(w)-1])
			if lx.IsStem(st) && !bare && !lx.Fused.Has(st) && (st == w || !lx.Printed.Has(st)) {
				c := NoCost
				if of == NounStem {
					// The search for the printed forms of the stem looks words up through lx.form: it gets a copy.
					var stem []byte
					stem = append(stem, st...)
					if !isVerbKin(string(stem)) {
						c = min(lx.shownStemCost(string(stem), vedic)+(int(SupEndCosts[i])), NoCost)
					}
				} else {
					prior := lx.TableStemPrior(st, vedic)
					if prior != NoPrior {
						c = prior + (int(SupEndCosts[i]))
					} else {
						c = CostTableForm + lx.RareEndingCost(i)
					}
				}
				if c < best {
					best = c
					lx.FormEnd = i
				}
			}
		} else if lx.isNominalStem(st, pronOnly) {
			return 0
		}
	}
	return best
}
