// The typed reading of one piece of a token: what it costs as an inflected pada, and of which kind; as the declined
// last member of a compound; and as a bare stem before the next member. The sandhi lattice (../lattice) builds every
// path of a token from these readings, so that nothing else decides what a piece of a word may be.
//
// A cost is in tenths of a nat, as the corpus priors are (priors.go): a word the corpus has often is cheap, one that
// only an analysis or a hand-written table knows costs what a word seen once does, or more.

package lexicon

const NoCost = 4095

// Kinds of pada. A stem inside a compound stands before another stem or a nominal pada, never before the others
// (apadaṃ na prayuñjīta).
const KindNone byte = 0

const KindParticle byte = 1 // avyaya: particle, adverb, gerund, infinitive

const KindPronoun byte = 2

const KindVerb byte = 3

const KindNominal byte = 4

// What a piece costs by the evidence that it is a word, strongest first. A form of a stem the corpus inflects, a
// closed-class word and a word the corpus prints by itself cost what the corpus says. Below them stand a finite
// verb, gerund or infinitive known by root and ending alone, and then the weak evidence: a form of a stem that only
// the hand-written tables have, a participle or derivative that only an analysis finds, and last a spelling those
// tables list as it stands, which may as well be two words in sandhi (ityuktvā is listed so).
const CostForm = 12 // one case form among those of its stem

const CostName = 90 // form of a proper name: one lexical unit, whatever its letters spell

const CostClosed = 110 // particle or pronoun the corpus has under three times

const CostVerb = 125 // finite verb, gerund or infinitive known by root and ending alone

const CostGerund = 160 // gerund in -ya, which a gerundive or a dative may look like

const CostTableForm = 200 // form of a stem only the hand-written tables have

const CostKrt = 210 // participle of a listed root, known by the analysis alone

const CostUpapada = 150 // what only closes compounds: -kṛt, -stha (kvip.go)

const CostNegated = 195 // the negative of a noun that the corpus inflects

const CostDerived = 230 // agent noun, negation or taddhita derivative that an analysis of the letters finds

const CostListed = 300 // a spelling the hand-written tables have as it stands

const CostKnown = 312 // a printed token that is_known_word alone knows: COST_LISTED and COST_FORM

const CostUnseen = 190 // a printed token that is one word the corpus never prints: no piece put together

const CostVocative = 60 // a bare stem standing as a word, beside the cost of the stem

const CostRestored = 5 // a final that sandhi with the next word changed (-o, -r, -ś, -d, -y)

const CostNasalized = 25 // a final stop that a following nasal made a nasal, which is optional (8.4.45)

const CostHiatus = 45 // a final -a that stands for -aḥ or -e before a vowel, or -ā for -āḥ: few are

// What the nominal reading of a piece rests on, which decides whether its compound members are shown (lattice).
const Sure byte = 0 // a form of a stem the corpus inflects, or of the pronominal declension: one word

const Compound byte = 1 // the same, of a stem that is a compound of two more frequent stems: its members are shown

const Derived byte = 2 // a participle, agent noun or derivative: one word by its derivation

const Listed byte = 3 // a form or spelling of the hand-written tables: shown as its members when they are surer

const MaxPieceBytes = 48 // longest piece of a token read as one word

// Letters a piece of a divided token must have for its reading not to be there by chance, when the corpus does not
// print it as a word: the weaker the evidence, the longer. A whole token is read without them (read_token), but for
// a short one of later Sanskrit (_stands_unseen).
const MinFreePada = 5 // a noun or verb

const MinTablePada = 6 // a form of a stem only the hand-written tables have, or a spelling they list

const MinParticiplePada = 7 // a participle of a listed root that the corpus does not print

const MinWeakPada = 8 // a derivative that an analysis of the letters finds; a participle as a compound stem

const MinWeakVerb = 9 // a finite verb known by root and ending alone, whose ending nouns have too

const MinUnseenWhole = 7 // a whole token that no corpus prints: a shorter one is as soon a misprint (nītyam)

const MinUnseenClosed = 4 // a particle or pronoun (īm, om, id and enaḥ are no words of a classical text)

type Reading struct {
	Pada    int // as an inflected pada of its cheapest kind; NO_COST when it is none
	Kind    byte
	Nominal int  // as a declined nominal, which may also close a compound
	Stem    int  // as a stem before the next member of a compound
	Tier    byte // what the nominal reading rests on: SURE, COMPOUND, DERIVED or LISTED
}

func NoReading() Reading {
	return Reading{Pada: NoCost, Kind: KindNone, Nominal: NoCost, Stem: NoCost, Tier: Sure}
}

func pack(r Reading) uint64 {
	return (uint64(r.Pada)) | ((uint64(r.Nominal)) << 12) | ((uint64(r.Stem)) << 24) | ((uint64(r.Kind)) << 36) | ((uint64(r.Tier)) << 39)
}

func unpack(b uint64) Reading {
	return Reading{Pada: int(b & 4095), Kind: byte((b >> 36) & 7), Nominal: int((b >> 12) & 4095), Stem: int((b >> 24) & 4095), Tier: byte((b >> 39) & 3)}
}

// Whether the printed token `p` may be a word that the corpora do not print, known by its letters alone. The Veda has many
// such; of the short words of later Sanskrit the corpora print nearly all, the tables list others or a stem whose
// other forms are printed (toṣam), and a finite verb for certain is one (yāsi).
func (lx *Lexicon) standsUnseen(p string, vedic bool) bool {
	if vedic || len(p) >= MinUnseenWhole || lx.Known.Has(p) || lx.isShortWord(p) || lx.IsSureFinite(p) || lx.IsLyap(p) {
		return true
	}
	return len(p) >= MinFreePada && lx.TableFormCost(p, vedic, false, NoStops) < CostTableForm
}

// `token`: `p` is a printed token and no piece of one. `seen`: what a walk has seen of the text that `p` begins
// (reach_rule.go), which spares the search for a stem where there is none.
func (lx *Lexicon) classifySpelling(p string, vedic bool, token bool, seen Seen, scratch *[]byte) Reading {
	r := NoReading()
	if HasHiatus(p) || (!vedic && lx.isNoWord(p, token)) {
		return r
	}
	id := lx.priorID(p)
	prior := lx.priorOf(id, vedic)
	attested := lx.isAttestedID(id, vedic)
	whole := token && (attested || lx.standsUnseen(p, vedic))
	floors := !whole && !attested
	// -cit and -cana lean on the interrogative before them and are no words inside a token; cit- opens compounds.
	if p == "cit" || p == "cana" {
		r.Stem = lx.readStem(p, vedic, seen.Stems, scratch)
		// In the Veda they lean on any word (yac cit, gha cit), and a token may begin with them.
		if vedic {
			if prior != NoPrior {
				r.Pada = min(prior, CostClosed)
			} else {
				r.Pada = CostClosed
			}
			r.Kind = KindParticle
		}
		return r
	}
	// A table entry that is two words in sandhi (caiva) is no word of its own.
	closed := len(p) >= 2 && ((lx.IsClosedClass(p) && !lx.IsFused(p)) || lx.isIndefinite(p))
	pronoun := closed && (lx.IsSarvanama(p) || IsNasalizedPronoun(p))
	if closed && !(floors && len(p) < MinUnseenClosed && !lx.ShortFinite.Has(p)) {
		if prior != NoPrior {
			r.Pada = min(prior, CostClosed)
		} else {
			r.Pada = CostClosed
		}
		if pronoun {
			r.Kind = KindPronoun
		} else if isOneOf(p, FixedNominals[:]) {
			r.Kind = KindNominal
		} else {
			r.Kind = KindParticle
		}
		if r.Kind == KindNominal {
			r.Nominal = r.Pada
		}
	}
	if !closed && !vedic && lx.IsAvyayibhava(p) {
		if prior != NoPrior {
			r.Pada = prior
		} else {
			r.Pada = CostVerb
		}
		r.Kind = KindParticle
	}
	// The Veda has its upasargas apart from the verb and after it (1.4.81 chandasi pare 'pi, 1.4.82 vyavahitāś ca).
	if vedic && !closed && lx.IsFreeUpasarga(p) {
		if prior != NoPrior {
			r.Pada = min(prior, CostClosed)
		} else {
			r.Pada = CostClosed
		}
		r.Kind = KindParticle
	}
	if vedic && r.Pada == NoCost {
		lx.readVeda(p, whole, prior, &r)
	}
	if len(p) < 3 {
		return r
	}
	r.Stem = lx.readStem(p, vedic, seen.Stems, scratch)
	// A noun or verb the corpus does not have as a word must be long enough not to be there by chance.
	long := len(p) >= MinFreePada || attested
	// Inside a token a verb that is known by root and ending alone, and has an ending nouns have too, needs its
	// letters: of a shorter piece only the surer verbs are asked for.
	sure := floors && len(p) < MinWeakVerb
	verb := NoCost
	finite := Unasked
	if !closed && (long || lx.ShortFinite.Has(p)) {
		verb = lx.verbalCost(p, sure, seen.Finite)
	}
	if sure && verb >= CostKrt {
		verb = NoCost
	}
	if token && !vedic && !attested && verb >= CostKrt && verb < NoCost && lx.lacksAugment(p, scratch) {
		verb = NoCost
	}
	// The Veda has the subjunctive (tiṣṭhāti, vibhajāsi) and infinitives of its own (kartave), which later Sanskrit
	// lost.
	if vedic && verb == NoCost && !closed && (lx.IsSubjunctive(p) || lx.IsVedicInfinitive(p)) {
		verb = CostVerb
		finite = Finite
	}
	// A gerund in -tvā, infinitive or finite verb that the hand-written tables list among their stems opens no
	// compound (jñātvā); what only looks like a gerund in -ya may be a noun (svādhyāya).
	if verb <= CostVerb && r.Stem < NoCost && lx.MemberRank(p, scratch) < 0 {
		r.Stem = NoCost
	}
	// `spelled`: what a verb would cost as the nominal that its letters also spell; `alone`: the reading is of a word
	// that closes no compound.
	spelled := NoCost
	alone := false
	if r.Nominal == NoCost {
		kin := lx.readNominal(p, !closed, floors, whole, vedic, false, seen, scratch, &r)
		// A nominal that a stem of the corpus gives is one whatever else the letters spell. One that rests on the
		// participle of a verb spelled so, on an analysis of the letters or on a table is asked whether it is a verb.
		if r.Nominal < NoCost && (kin || r.Tier >= Derived) {
			if lx.isVerbAlone(p, verb, &finite) {
				// The verb it is, and it costs what the letters did: the corpus that prints the participle of a
				// present stem attests its finite verb as much. A nominal it is where the corpus shows one.
				spelled = r.Nominal
				r.Nominal = NoCost
				r.Tier = Sure
				lx.readNominal(p, !closed, floors, whole, vedic, true, seen, scratch, &r)
			} else if r.Tier >= Derived && lx.IsPrefixedVerb(p, scratch) {
				alone = true
			}
		}
	}
	if !closed && len(p) >= 2*MinEchoBase+2 {
		lx.readEcho(p, vedic, scratch, &r)
	}
	// What the corpus says a printed word costs is the cost of its surest reading: a form of a corpus stem, else a
	// verb, else what an analysis finds. A spelling that is only listed is no word for being frequent.
	if prior != NoPrior && !closed {
		if r.Nominal < NoCost && r.Tier <= Compound {
			if isAudited(id) {
				r.Nominal = min(r.Nominal, prior)
			}
		} else if verb < NoCost {
			verb = min(verb, prior)
		} else if spelled < CostListed {
			spelled = min(spelled, prior)
		} else if r.Nominal < CostListed {
			r.Nominal = min(r.Nominal, prior)
		}
	}
	if verb < NoCost {
		r.Pada = verb
		r.Kind = KindVerb
	}
	free := long || p == "Adi" || (len(p) >= 4 && min(r.Nominal, spelled) < CostVerb)
	if !closed && free && spelled < r.Pada {
		r.Pada = spelled
		r.Kind = KindVerb
	}
	if !closed && free && r.Nominal < r.Pada {
		r.Pada = r.Nominal
		r.Kind = KindNominal
	}
	if alone {
		r.Nominal = NoCost
	}
	// A spelling that the tables list as it stands, and that nothing else reads: a stem they list is a nominal, and
	// so is a form of a stem the noun tables have, unless it is a finite verb. Of their other spellings nothing says
	// what kind of word they are: such a one stands by itself, and closes no compound as a nominal would
	// (sundara-karoti).
	if r.Pada == NoCost && r.Nominal == NoCost && !closed && (whole || len(p) >= MinTablePada) && lx.Known.Has(p) && !lx.IsFused(p) {
		if (lx.IsStem(p) || lx.isFormOfListedStem(p)) && !lx.isVerbAlone(p, verb, &finite) {
			// yoṣitaḥ, of a stem that opens compounds too, is surer than a spelling of a list.
			if lx.isFormOfMember(p) {
				r.Nominal = CostUnseen
			} else {
				r.Nominal = CostListed
			}
		}
		if free || r.Nominal == NoCost {
			r.Pada = min(r.Nominal, CostListed)
			r.Kind = KindNominal
		}
	}
	if !token && r.Nominal == NoCost && lx.Upapada.Has(p) {
		r.Nominal = CostUpapada
		r.Tier = Compound
	}
	if vedic && lx.VedaLoaded {
		lx.readVedaMined(p, token, &r)
		lx.readVedaDerived(p, token, scratch, &r)
	}
	return r
}

// What `p` may be as one piece of a token, remembered per spelling. `vedic`: the text is a Veda.
func (lx *Lexicon) ReadPiece(p string, vedic bool, scratch *[]byte) Reading {
	return lx.read(p, vedic, false, NoSeen(), scratch)
}

// read_piece for a caller that has walked a text which begins as `p` does: `seen` is word_seen of that text, up to
// the letters that `p` shares with it.
func (lx *Lexicon) ReadPieceIn(p string, vedic bool, seen Seen, scratch *[]byte) Reading {
	return lx.read(p, vedic, false, seen, scratch)
}

const WholeReading byte = 2 // seed of the reading of a string read as a printed token is, beside that of a piece

// `h`: _word_hash(p, seed), which lx.readings does not have.
func (lx *Lexicon) remember(p string, seed byte, h uint64, r Reading) {
	if lx.Readings.Len() >= MemoCap {
		lx.Readings.Clear()
		lx.ReadingBits = lx.ReadingBits[:0]
	}
	lx.Readings.add(p, seed, h)
	lx.ReadingBits = append(lx.ReadingBits, pack(r))
}

func (lx *Lexicon) read(p string, vedic bool, whole bool, seen Seen, scratch *[]byte) Reading {
	if len(p) == 0 || len(p) > MaxPieceBytes {
		return NoReading()
	}
	seed := (func() byte {
		if vedic {
			return 1
		} else {
			return 0
		}
	}()) + (func() byte {
		if whole {
			return WholeReading
		} else {
			return 0
		}
	}())
	h := wordHash(p, seed)
	id := lx.Readings.find(p, seed, h)
	if id >= 0 {
		return unpack(lx.ReadingBits[id])
	}
	var r Reading
	if lx.OpenFloors {
		r = lx.readOpen(p, vedic, seen, scratch)
	} else {
		r = lx.classifyPiece(p, vedic, whole, seen, scratch)
	}
	lx.remember(p, seed, h, r)
	return r
}

// Letters that `a` and `b` begin with alike.
func sharedLetters(a string, b string) int {
	k := 0
	for k < len(a) && k < len(b) && a[k] == b[k] {
		k += 1
	}
	return k
}

// The last piece of a token, whose final the next word may have changed (-o, -r, -ś, -y, -d): read as it stands, or
// else in the cheapest of its pausa forms, which goes to `restored`. `reach` and `seen`: word_reach and word_seen
// of `p` where the caller has them, else p.len and no_seen(); neither `p` nor a pausa form of it that shares more
// letters than `reach` with `p` is a word.
func (lx *Lexicon) ReadFinalPiece(p string, vedic bool, reach int, seen Seen, scratch *[]byte, restored *[]byte) Reading {
	*restored = (*restored)[:0]
	var direct Reading
	if reach < len(p) {
		direct = NoReading()
	} else {
		direct = lx.ReadPieceIn(p, vedic, seen, scratch)
	}
	if direct.Pada < NoCost || len(p) < 2 || len(p) > MaxPieceBytes {
		return direct
	}
	return lx.readPausa(p, direct, vedic, false, reach, seen, scratch, restored)
}

// The cheapest pausa form of `p`, or `direct`, its own reading, where none is cheaper. The rest: as for read_final_piece.
func (lx *Lexicon) readPausa(p string, direct Reading, vedic bool, whole bool, reach int, seen Seen, scratch *[]byte, restored *[]byte) Reading {
	PadantaCandidates(p, &lx.Pausa, &lx.PausaEnds)
	// What only closes compounds as it stands may be a pada in pausa: ugro is short, ugraḥ is well known.
	closes := direct.Nominal < NoCost
	best := direct
	last := p[len(p)-1]
	var restore int
	if last == 'a' || last == 'A' {
		restore = CostHiatus
	} else if last == 'n' || last == 'N' || last == 'Y' {
		restore = CostNasalized
	} else {
		restore = CostRestored
	}
	a := 0
	for k := 0; k < len(lx.PausaEnds); k++ {
		c := string(lx.Pausa[a:lx.PausaEnds[k]])
		a = lx.PausaEnds[k]
		// The first letter of a piece is what the junction before it restored: only its final is read back here.
		if len(c) == 0 || c[0] != p[0] {
			continue
		}
		alike := sharedLetters(c, p)
		if reach < len(p) && alike > reach {
			continue
		}
		r := lx.ReadPieceIn(c, vedic, seen.Upto(alike), scratch)
		// -stha is no -sthaḥ before a vowel, but a misread -sya; and what only closes compounds is no word (kvip.go).
		if r.Pada == NoCost && (last == 'a' || last == 'A' || whole) && lx.Upapada.Has(c) {
			continue
		}
		if func() bool {
			if closes {
				return r.Pada+restore >= best.Pada
			} else {
				return min(r.Pada, r.Nominal)+restore >= min(best.Pada, best.Nominal)
			}
		}() {
			continue
		}
		best = Reading{Pada: min(r.Pada+restore, NoCost), Kind: r.Kind, Nominal: min(r.Nominal+restore, NoCost), Stem: NoCost, Tier: r.Tier}
		*restored = (*restored)[:0]
		*restored = append(*restored, c...)
	}
	return best
}
