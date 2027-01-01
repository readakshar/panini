// The reading of a whole printed token as one word: as a piece is read (reading.go), but with no floor of letters, and
// beyond that by what the tables and the analysis know of the word.

package lexicon

import "strings"

// The printed token read last. Whoever asks about a token remembers what it made of it (memo.go: the verdict, the
// padaccheda), so that a token is read once, and again only by the lattice that goes on to divide it.
type TokenRead struct {
	Text  []byte
	Vedic bool
	Bits  uint64 // _pack of its reading
}

// A whole printed token as one word: its reading as a piece, or else what is too short to stand inside a longer
// token, and last the tables' and the analysis' verdict on it.
func (lx *Lexicon) ReadToken(w string, vedic bool, scratch *[]byte) Reading {
	if len(w) > 0 && lx.Token.Vedic == vedic && string(lx.Token.Text) == w {
		return unpack(lx.Token.Bits)
	}
	short := lx.TokenShortfall(w)
	var r Reading
	if short > TokenSlack {
		r = NoReading()
	} else {
		r = lx.readToken(w, vedic, short, scratch)
	}
	lx.rememberToken(w, vedic, r)
	return r
}

// Whether read_token reads `w` as a word by its own letters, without asking for the best of its readings. Where it
// does not, is_token_otherwise is still to be asked.
func (lx *Lexicon) IsTokenWord(w string, vedic bool, scratch *[]byte) bool {
	// A token whose letters stop beginning a word well before its end is none, and needs no analysis.
	short := lx.TokenShortfall(w)
	// What the tables list, and a form of a stem of the corpus, _read_known takes for a word in any case: no other
	// reading of it is looked for.
	listed := short == 0 && lx.Known.Has(w)
	known := short <= TokenSlack && (vedic || !lx.isNoWord(w, true)) && (listed || lx.AttestedRank(w, scratch) >= 0 || lx.readOwn(w, vedic, short, true, scratch).Pada < NoCost)
	// The lattice, which goes on to divide the token, asks for this again.
	if !known {
		lx.rememberToken(w, vedic, NoReading())
	}
	return known
}

// Whether read_token reads `w`, which is_token_word does not, by the analysis of printed words (is_known_word), as a
// verb of the Veda or with another final.
func (lx *Lexicon) IsTokenOtherwise(w string, vedic bool, scratch *[]byte) bool {
	short := lx.TokenShortfall(w)
	if short > TokenSlack {
		return false
	}
	if !lx.isKnownToken(w, vedic, short) && lx.readTokenFinal(w, vedic, short, NoReading(), scratch).Pada == NoCost {
		return false
	}
	lx.ForgetToken()
	return true
}

// For a caller that has not asked is_token_otherwise after is_token_word.
func (lx *Lexicon) ForgetToken() {
	lx.Token.Text = lx.Token.Text[:0]
}

func (lx *Lexicon) rememberToken(w string, vedic bool, r Reading) {
	lx.Token.Text = lx.Token.Text[:0]
	lx.Token.Text = append(lx.Token.Text, w...)
	lx.Token.Vedic = vedic
	lx.Token.Bits = pack(r)
}

// `short`: token_shortfall of `w`.
func (lx *Lexicon) readToken(w string, vedic bool, short int, scratch *[]byte) Reading {
	r := lx.readOwn(w, vedic, short, false, scratch)
	if r.Pada < CostListed {
		return r
	} else {
		return lx.readTokenFinal(w, vedic, short, r, scratch)
	}
}

// The reading of the token `w` by the letters it has. `verdict`: is_token_word asks.
func (lx *Lexicon) readOwn(w string, vedic bool, short int, verdict bool, scratch *[]byte) Reading {
	var own Reading
	if len(w) == 0 || len(w) > MaxPieceBytes {
		own = NoReading()
	} else {
		own = lx.classifyPiece(w, vedic, true, lx.TokenSeen(w), scratch)
	}
	return lx.readKnown(w, own, vedic, short, verdict, scratch)
}

// The reading of the token `w` as a verb of the Veda (read_other_finite) or with another final, or `own`, what its own letters give, where that is as cheap.
func (lx *Lexicon) readTokenFinal(w string, vedic bool, short int, own Reading, scratch *[]byte) Reading {
	r := own
	if len(w) < 2 || len(w) > MaxPieceBytes {
		return r
	}
	seen := lx.TokenSeen(w)
	if vedic {
		finite := lx.ReadOtherFinite(w, len(w)-short, seen, scratch)
		if finite.Pada < r.Pada {
			return finite
		}
	}
	var restored []byte
	// A final that sandhi with the next token changed: uṣaso, vājino, madhumanta. An -a may as well be the final of the
	// word itself: a spelling in -a that is read as it stands stays so (yadindra).
	if w[len(w)-1] != 'a' || own.Pada >= CostKnown {
		p := lx.readPausa(w, NoReading(), vedic, true, len(w)-short, seen, scratch, &restored)
		// What a derivation alone finds is too weak for a final that is a guess as well (vaktita is no vakti-taḥ).
		if min(p.Pada, p.Nominal) < min(r.Pada, CostDerived+CostRestored) {
			r = p
			if p.Nominal < p.Pada {
				r.Pada = p.Nominal
				r.Kind = KindNominal
			}
		} else if r.Pada == NoCost && !vedic {
			r = lx.readAsInPausa(w, scratch)
		}
	}
	if !vedic || r.Pada < CostListed {
		return r
	}
	standsFor := lx.readVedicFinal(w, true, len(w)-short, seen, scratch, &restored)
	if standsFor.Pada < r.Pada {
		return standsFor
	} else {
		return r
	}
}

// The token `w` as the word that its pausa form is when printed itself: a final that sandhi changed makes a word no
// weaker (avaliptair, siṣicuś, durvāsaso). It is as dear as one that only the analysis of printed words knows. An -a
// may be the final of the word itself, and stands for -aḥ in a form in -anta alone.
func (lx *Lexicon) readAsInPausa(w string, scratch *[]byte) Reading {
	last := w[len(w)-1]
	if last == 'A' || (last == 'a' && !(len(w) > MinUnseenWhole && strings.HasSuffix(w, "anta"))) {
		return NoReading()
	}
	var forms []byte
	var ends []int
	PadantaCandidates(w, &forms, &ends)
	a := 0
	for k := 0; k < len(ends); k++ {
		r := lx.ReadPrinted(string(forms[a:ends[k]]), false, NoSeen(), scratch)
		a = ends[k]
		if r.Pada < CostListed {
			r.Pada = CostKnown
			return r
		}
	}
	return NoReading()
}

// The piece `p` as a word printed alone: neither its length nor the corpus is asked about. A spelling that is only
// listed is none. `seen`: word_seen of `p`.
func (lx *Lexicon) ReadPrinted(p string, vedic bool, seen Seen, scratch *[]byte) Reading {
	if len(p) < 2 || len(p) > MaxPieceBytes {
		return NoReading()
	}
	r := lx.readKnown(p, lx.classifyPiece(p, vedic, true, seen, scratch), vedic, TokenSlack, false, scratch)
	if r.Pada < CostListed {
		return r
	} else {
		return NoReading()
	}
}

// The piece `p` with the floors open (Lexicon.open_floors): as the token `p` would be read, whatever its length and
// whether or not the corpus prints it. -cit and -cana stay what they are inside a token.
func (lx *Lexicon) readOpen(p string, vedic bool, seen Seen, scratch *[]byte) Reading {
	r := lx.classifyPiece(p, vedic, true, seen, scratch)
	if p == "cit" || p == "cana" {
		return r
	}
	return lx.readKnown(p, r, vedic, 0, false, scratch)
}

// The reading `r` of the token `w`, or else what is too short to stand inside a longer token, and last the tables'
// and the analysis' verdict on it. `verdict`: is_token_word asks, which has looked for a stem of the corpus itself and
// leaves the analysis of printed words to is_token_otherwise.
func (lx *Lexicon) readKnown(w string, found Reading, vedic bool, short int, verdict bool, scratch *[]byte) Reading {
	r := found
	// The weak readings cost what they do so that pieces do not make a word by chance. A printed token that the
	// grammar reads as one word is no such piece: it costs what a word that the corpus happens not to print does.
	// A spelling that is only listed may be two words printed as one (the tables have śāntimāpnoti), and stays dear.
	if r.Pada < NoCost {
		if r.Pada < CostListed {
			r.Pada = min(r.Pada, CostUnseen)
		}
		return r
	}
	if !vedic && lx.isNoWord(w, true) {
		return r
	}
	if !vedic && lx.WholeWords.Has(w) {
		r.Pada = CostUnseen
		r.Kind = KindNominal
		return r
	}
	r.Kind = KindNominal
	if r.Nominal < NoCost {
		if r.Nominal < CostListed {
			r.Pada = min(r.Nominal, CostUnseen)
		} else {
			r.Pada = r.Nominal
		}
		return r
	}
	if w == "cit" || w == "cana" {
		r.Pada = CostClosed
		r.Kind = KindParticle
		return r
	}
	// The reading above has asked for the verb of every word of MIN_FREE_PADA letters, and for every derivative.
	plain := len(w) <= MaxPieceBytes && !HasHiatus(w)
	unseen := lx.standsUnseen(w, vedic) || lx.IsAttested(w, vedic)
	var verb int
	if plain && unseen && len(w) >= 3 && len(w) < MinFreePada {
		verb = lx.verbalCost(w, false, NoStops)
	} else {
		verb = NoCost
	}
	if verb < NoCost {
		r.Pada = verb
		r.Kind = KindVerb
	} else if !verdict && (lx.AttestedRank(w, scratch) >= 0 || lx.isKnownToken(w, vedic, short)) {
		r.Pada = CostKnown
	} else {
		r.Kind = KindNone
	}
	return r
}
