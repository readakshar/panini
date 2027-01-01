// What the walk of reach_walk.go rules out before anything is analysed: the pieces of a token that run on beyond
// the letters that can begin a word, the printed tokens that are no single word, and the case forms of a stem that
// no table has.

package lexicon

const NoStops uint64 = 0xFFFFFFFFFFFFFFFF // every place: nothing is known

// What a walk has seen of its text, for the reading of a piece that begins as the text does: bit per number of
// letters after which a part of a word stops and its ending may follow. Where a bit is not set, no analysis finds
// such a part there: the walk follows every one of them (reach_walk.go). Where nothing is known every bit is set.
type Seen struct {
	Stems       uint64 // a stem of the tables before its case ending: without the final that the ending replaces
	Participles uint64 // such a stem behind any prefix, or the participle of a root, before its case ending
	Finite      uint64 // a verbal stem before its personal ending
}

func NoSeen() Seen {
	return Seen{Stems: NoStops, Participles: NoStops, Finite: NoStops}
}

// For a piece that has its first `alike` letters as the text has them: nothing is known of what follows them.
func (s Seen) Upto(alike int) Seen {
	if alike >= 63 {
		return s
	}
	rest := NoStops << (uint64(alike + 1))
	return Seen{Stems: s.Stems | rest, Participles: s.Participles | rest, Finite: s.Finite | rest}
}

func stopsAt(stops uint64, d int) bool {
	return d < 0 || d > 63 || (stops>>(uint64(d)))&1 == 1
}

// How many letters of `t` can begin one word that read_piece reads: a piece that shares more than that with `t`
// has no reading. `t.len` when nothing rules a piece out.
func (lx *Lexicon) WordReach(t string) int {
	if !lx.ReachOn {
		return len(t)
	}
	if hasRetroflexL(t) {
		// Read as it stands or with ḍ (vedic_finals.go): no one walk sees both.
		lx.Walk.N = min(len(t), ReachLetters)
		lx.Walk.Best = lx.Walk.N
		lx.Walk.Stops = NoStops
		return len(t)
	}
	site := innerAnusvara(t)
	if site == 0 {
		return lx.walkText(t)
	}
	// The text is one that either spelling of its nasals may read (anusvara.go): what is seen in one is seen.
	resolveAnusvara(t, &lx.Walk.Plain)
	resolved := lx.walkText(string(lx.Walk.Plain))
	if lx.Walk.Best >= lx.Walk.N {
		// The other spelling may stop elsewhere, but not before the letter in which they differ.
		if site < 64 {
			lx.Walk.Stops = lx.Walk.Stops | (NoStops << (uint64(site)))
		}
		return resolved
	}
	// A walk looks no more than three letters ahead of where it stops: an anusvāra beyond that changes nothing.
	if site > lx.Walk.Best+3 {
		return resolved
	}
	best, stops, kstops, finite := lx.Walk.Best, lx.Walk.Stops, lx.Walk.Kstops, lx.Walk.Finite
	printed := lx.walkText(t)
	lx.Walk.Best = max(lx.Walk.Best, best)
	lx.Walk.Stops = lx.Walk.Stops | stops
	lx.Walk.Kstops = lx.Walk.Kstops | kstops
	lx.Walk.Finite = lx.Walk.Finite | finite
	return max(printed, resolved)
}

// word_reach of `t` in the one spelling it has.
func (lx *Lexicon) walkText(t string) int {
	lx.Walk.Best = 0
	lx.Walk.Stops = 0
	lx.Walk.Kstops = 0
	lx.Walk.N = min(len(t), ReachLetters)
	lx.Walk.Nominal = 0
	lx.Walk.Finite = 0
	lx.Walk.Krt = 0
	lx.Walk.Formant = 0
	for l := 0; l < PrefixLevels; l++ {
		lx.Walk.Seen[l] = 0
	}
	lx.reachFrom(t, 0, 0, 0)
	if lx.Walk.Best >= lx.Walk.N {
		return len(t)
	} else {
		return lx.Walk.Best
	}
}

// What the walk made last has seen. The stems that begin the text are followed first and to their end; a walk
// that stopped because all of its text may begin a word has not seen the rest, nor has any what lies beyond the
// letters it looks at.
func (lx *Lexicon) WordSeen() Seen {
	if !lx.ReachOn {
		return NoSeen()
	}
	beyond := NoStops << (uint64(lx.Walk.N + 1))
	if lx.Walk.Best >= lx.Walk.N {
		return Seen{Stems: lx.Walk.Stops | beyond, Participles: NoStops, Finite: NoStops}
	}
	return Seen{Stems: lx.Walk.Stops | beyond, Participles: lx.Walk.Stops | lx.Walk.Kstops | beyond, Finite: lx.Walk.Finite | beyond}
}

// word_reach of a printed token, which the lattice asks for again after read_token has.
func (lx *Lexicon) TokenReach(w string) int {
	if len(lx.Walk.Token) == len(w) && string(lx.Walk.Token) == w {
		return lx.Walk.Reach
	}
	r := lx.WordReach(w)
	lx.Walk.Token = lx.Walk.Token[:0]
	lx.Walk.Token = append(lx.Walk.Token, w...)
	lx.Walk.Reach = r
	lx.Walk.TokenSeen = lx.WordSeen()
	return r
}

// word_seen of the printed token `w` if it is the one that token_reach walked last.
func (lx *Lexicon) TokenSeen(w string) Seen {
	walked := lx.ReachOn && len(lx.Walk.Token) == len(w) && string(lx.Walk.Token) == w
	if walked {
		return lx.Walk.TokenSeen
	} else {
		return NoSeen()
	}
}

const MinRuledOut = 6 // letters of a printed token worth a walk before it is read as one word

const TokenSlack = 3 // letters at the end of a token that its pausa form and the spelling of a nasal change

const MinPlainKnown = 10 // letters of a printed word that only the analysis of printed words finds

const PausaLetters = 2 // letters at the end of a word that its pausa form changes at most (padanta.go)

// How many letters before its end the printed token `w` stops beginning a word, in the better of its two spellings
// (dhvāṃta, dhvānta); 0 when it does not stop, and when nothing is known. Left to the analysis are a short token
// and the spellings that are read after changing their first letter (an avagraha, ch- for ś-, ṣ- for s-) or a candrabindu.
func (lx *Lexicon) TokenShortfall(w string) int {
	if !lx.ReachOn || len(w) < MinRuledOut || w[0] == '\'' || w[0] == 'C' || isCerebralized(w) {
		return 0
	}
	r := lx.TokenReach(w)
	if r >= len(w) {
		return 0
	}
	site := -1 // the first nasal before a stop that is printed so: word_reach has walked past an anusvāra
	for i := 0; i < len(w); i++ {
		c := w[i]
		if c == '~' {
			return 0
		}
		if site < 0 && i+1 < len(w) {
			nasal := classNasal(w[i+1])
			if nasal != 0 && c == nasal {
				site = i
			}
		}
	}
	// A walk looks no more than three letters ahead of where it stops.
	if site < 0 || r+4 <= site {
		return len(w) - r
	}
	swapNasals(w, &lx.Walk.Other)
	return len(w) - max(r, min(lx.walkText(string(lx.Walk.Other)), len(w)))
}

// Whether the tables or the analysis know the printed token `w` as it stands or in a pausa form (is_known_word),
// when it stops beginning a word `short` letters before its end: as it stands it is no word then, and its pausa
// forms share all but its last two letters. A word of a few letters that nothing better reads is as soon a misprint of
// another (prāhūḥ, asthād, maniḥ), and later Sanskrit has no spellings of its own that would excuse it.
func (lx *Lexicon) isKnownToken(w string, vedic bool, short int) bool {
	if !vedic && len(w) < MinPlainKnown && w[0] != '\'' && w[len(w)-1] != '~' && !lx.Known.Has(w) && !lx.IsUpasarga(w) {
		return false
	}
	if short == 0 {
		return lx.IsKnownWord(w)
	}
	return short <= PausaLetters && lx.IsKnownPadaFinal(w)
}
