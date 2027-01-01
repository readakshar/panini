// Anusvāra printed for a nasal before a stop inside one word. Inside a pada n and m before such a consonant become
// anusvāra (8.3.24 naścāpadāntasya jhali) and that becomes the nasal of the stop's own class (8.4.58 anusvārasya
// yayi parasavarṇaḥ): havante, bhavantu. The presses of the 19th century, Müller's Rigveda among them, leave the
// anusvāra standing (हवंते, भवंतु), and the tables spell their words either way. A piece printed so is therefore
// read in both spellings and is whatever the surer of the two is. What is printed stays as printed: the resolved
// spelling is asked about and never shown. Without it the dot at the end of a pada (havaṃ te) was the only reading.

package lexicon

// The place of the first anusvāra in `w` that stands before a stop, after its first letter; 0 when there is none.
func innerAnusvara(w string) int {
	for i := 1; i < len(w)-1; i++ {
		if w[i] == 'M' && classNasal(w[i+1]) != 0 {
			return i
		}
	}
	return 0
}

// Writes `w` with the nasal of its class before every stop that has an anusvāra before it (8.4.58).
func resolveAnusvara(w string, out *[]byte) {
	*out = (*out)[:0]
	for i := 0; i < len(w); i++ {
		var nasal byte
		if w[i] == 'M' && i+1 < len(w) {
			nasal = classNasal(w[i+1])
		} else {
			nasal = 0
		}
		*out = append(*out, func() byte {
			if nasal != 0 {
				return nasal
			} else {
				return w[i]
			}
		}())
	}
}

// The reading of a piece from those of its printed and its resolved spelling, each part of it from the surer one.
// A spelling that is only listed says nothing of the other: bhavaṃtu, which the tables have as it stands, is the
// verb bhavantu and no nominal, and siṃdhava is no word for sindhava being listed.
func surerReading(printed Reading, resolved Reading) Reading {
	r := printed
	read := min(resolved.Pada, resolved.Nominal) < CostListed
	if read && r.Nominal >= CostListed {
		r.Nominal = NoCost
	}
	if resolved.Nominal < min(r.Nominal, CostListed) {
		r.Nominal = resolved.Nominal
		r.Tier = resolved.Tier
	}
	if resolved.Pada < min(r.Pada, CostListed) {
		r.Pada = resolved.Pada
		r.Kind = resolved.Kind
	}
	r.Stem = min(r.Stem, resolved.Stem)
	return r
}

// _classify_spelling of `p` in both spellings of its nasals, and in a Veda with the dental that its first letter may
// stand for (vedic_finals.go).
func (lx *Lexicon) classifyPiece(p string, vedic bool, whole bool, seen Seen, scratch *[]byte) Reading {
	r := lx.classifyNasals(p, vedic, whole, seen, scratch)
	if vedic && min(r.Pada, r.Nominal) == NoCost && r.Stem == NoCost && hasRetroflexL(p) {
		var stops []byte
		restoreRetroflexStops(p, &stops)
		return lx.classifyNasals(string(stops), vedic, whole, NoSeen(), scratch)
	}
	if !vedic || !whole || !isCerebralized(p) || min(r.Pada, r.Nominal) < NoCost {
		return r
	}
	var dental []byte
	restoreDental(p, &dental)
	return lx.classifyNasals(string(dental), vedic, whole, NoSeen(), scratch)
}

// _classify_spelling of `p` in both spellings of its nasals. `seen` holds for either (word_reach walks both).
func (lx *Lexicon) classifyNasals(p string, vedic bool, whole bool, seen Seen, scratch *[]byte) Reading {
	printed := lx.classifySpelling(p, vedic, whole, seen, scratch)
	if innerAnusvara(p) == 0 {
		return printed
	}
	var resolved []byte
	resolveAnusvara(p, &resolved)
	return surerReading(printed, lx.classifySpelling(string(resolved), vedic, whole, seen, scratch))
}
