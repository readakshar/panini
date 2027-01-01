// The stems and words that only the Vedic editions show (veda_words.go, by tools/gen_veda.py), read in a Vedic text
// alone. What the other tables give is read first; these make a word where they find none, and price it by what the
// editions print where they do.

package lexicon

const MinVedaForm = 5 // letters of a form of such a stem inside a token, where a short piece fits by chance,

const MinVedaWord = 4 // and of a listed word

const MinVedaOpener = 4 // of a stem before the next member of a compound

const CostShortVeda = 25 // and what a listed word of so few letters costs over its frequency there

const MinVedaCost = 60 // no word of these tables is as frequent as those the closed classes have

// Loads the tables that only a Vedic text is read by, once: whoever reads one asks for it first.
func (lx *Lexicon) LoadVeda() {
	if lx.VedaLoaded {
		return
	}
	lx.VedaLoaded = true
	lx.loadVedaMined()
	var finals []uint64
	finalLengths(&finals)
	for i := 0; i < lx.VedaWords.Len(); i++ {
		lx.reachAdd(BaseClass, lx.VedaWords.Word(i), 0)
	}
	lx.reachAddStems(&lx.VedaStems, &finals)
	lx.reachAddDerived()
}

func (lx *Lexicon) loadVedaMined() {
	loadWords(VedaStems[:], len(VedaStemCosts), &lx.VedaStems)
	loadWords(VedaVerbs[:], len(VedaVerbCosts), &lx.VedaWords)
	loadWords(VedaWords[:], len(VedaWordCosts), &lx.VedaWords)
	for i := 0; i < len(VedaVerbCosts); i++ {
		lx.VedaWordCosts = append(lx.VedaWordCosts, VedaVerbCosts[i])
	}
	for i := 0; i < len(VedaWordCosts); i++ {
		lx.VedaWordCosts = append(lx.VedaWordCosts, VedaWordCosts[i])
	}
	for i := 0; i < len(VedaVerbCosts)+len(VedaWordCosts); i++ {
		lx.VedaWordKinds = append(lx.VedaWordKinds, func() byte {
			if i < len(VedaVerbCosts) {
				return KindVerb
			} else {
				return KindNominal
			}
		}())
	}
	var stems WordMap
	loadWords(VedaVerbStems[:], len(VedaVerbStemCosts), &stems)
	for i := 0; i < stems.Len(); i++ {
		addVedaVerb(lx, stems.Word(i), int(VedaVerbStemCosts[i]))
	}
	lx.VedaStems.IndexShapes()
	lx.VedaWords.IndexShapes()
}

// Lists `w`, unless it is listed.
func (lx *Lexicon) addVedaWord(w string, cost int, kind byte) {
	if lx.VedaWords.AddSeeded(w, 0) < len(lx.VedaWordCosts) {
		return
	}
	lx.VedaWordCosts = append(lx.VedaWordCosts, byte(min(cost, 255)))
	lx.VedaWordKinds = append(lx.VedaWordKinds, kind)
}

// Cost of `w` as a declined form of a stem of the table, or NO_COST. A stem in a short vowel as it stands is a vocative.
func (lx *Lexicon) vedaFormCost(w string) int {
	best := NoCost
	if len(w) < 3 {
		return best
	}
	own := lx.VedaStems.FindListed(w)
	if own >= 0 && isSlpVowel(w[len(w)-1]) {
		best = (int(VedaStemCosts[own])) + (func() int {
			if isSlpShortVowel(w[len(w)-1]) {
				return CostVocative
			} else {
				return CostForm
			}
		}())
	}
	var form []byte
	from, to := lx.Sup.Range(w)
	for k := from; k < to; k++ {
		i := lx.Sup.Ids[k]
		e := SupEnds[i]
		fin := SupFinals[i]
		n := len(w) - len(e)
		if n < 2 || (len(fin) == 2 && fin[0] == '*') || !endsAs(w, e) || (len(fin) == 0 && !bareEndingFits(w[n-1], e)) {
			continue
		}
		if !lx.VedaStems.HasShape(n+len(fin), w[0], func() byte {
			if len(fin) > 0 {
				return fin[len(fin)-1]
			} else {
				return w[n-1]
			}
		}()) || !natvaHolds(w, e) {
			continue
		}
		form = form[:0]
		form = append(form, w[0:n]...)
		form = append(form, fin...)
		id := lx.VedaStems.Find(string(form))
		if id < 0 || string(form) == w {
			continue
		}
		c := (int(VedaStemCosts[id])) + (int(SupEndCosts[i]))
		if c < best {
			best = c
			lx.FormEnd = i
		}
	}
	return best
}

// The place of `p` among the listed words, with -m for a final anusvāra (8.3.23), or -1.
func (lx *Lexicon) vedaWord(p string) int {
	if p[len(p)-1] != 'M' {
		return lx.VedaWords.FindListed(p)
	}
	var form []byte
	form = append(form, p[0:len(p)-1]...)
	form = append(form, 'm')
	return lx.VedaWords.FindListed(string(form))
}

// Reads `p` by those tables into `r`, which holds what the other tables make of it. `whole`: `p` is a printed token.
func (lx *Lexicon) readVedaMined(p string, whole bool, r *Reading) {
	if len(p) < 3 {
		return
	}
	if whole || len(p) >= MinVedaForm {
		form := lx.vedaFormCost(p)
		if form < r.Nominal {
			r.Nominal = form
			r.Tier = Sure
			if form < r.Pada {
				r.Pada = form
				r.Kind = KindNominal
			}
		}
	}
	if len(p) >= MinVedaOpener {
		stem := lx.VedaStems.FindListed(p)
		if stem >= 0 {
			r.Stem = min(r.Stem, int(VedaStemCosts[stem]))
		}
	}
	if !whole && len(p) < MinVedaWord {
		return
	}
	id := lx.vedaWord(p)
	if id < 0 {
		return
	}
	cost := max(MinVedaCost, int(lx.VedaWordCosts[id])) + (func() int {
		if !whole && len(p) == 5 {
			return 25
		} else {
			return 0
		}
	}()) + (func() int {
		if !whole && len(p) == MinVedaWord {
			return CostShortVeda
		} else {
			return 0
		}
	}())
	if cost >= r.Pada {
		return
	}
	if r.Pada == NoCost {
		r.Kind = lx.VedaWordKinds[id]
	}
	r.Pada = cost
}
