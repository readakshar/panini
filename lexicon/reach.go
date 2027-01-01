// The beginnings of words: a hashed set of every way a piece of a token that the analysis reads may begin, built
// once from the tables the analysis itself looks into. The sandhi lattice asks how many letters after a junction
// can still be the beginning of one word (reach_walk.go) and reads no piece that runs on beyond them.
//
// What the analysis reads is prefixes, a base and endings: upasargas, the negative or a nominal prefix; a word or
// stem of the tables, or a root; and the endings its class takes. Each class is a set of strings. The index has a
// bit for every beginning of every string of a class, and a second bit where a base or an ending may stop for the
// next part to follow: a stem without the final that its case ending replaces, a root, a kṛt suffix before its
// case ending. A bit that two strings share by chance lets a walk run a letter longer and no more: the index
// only ever rules out what no table licenses.

package lexicon

import "strings"

// A beginning is followed letter by letter through its states. The state of none, one or two letters is the class
// and the letters themselves: the shortest beginnings are what every walk asks for first, and their pairs of bits
// stand side by side in a few kilobytes. A longer beginning is a hash, to a pair of the large table.
const ReachOne uint64 = 6 // the first state of one letter: after those of none, one per class

const ReachTwo uint64 = 390 // the first state of two letters: REACH_ONE + 6 * 64

const ReachShort = 24966 // states of two letters and fewer: REACH_TWO + 6 * 64 * 64

const ReachHashed uint64 = 0x8000000000000000 // set in the state of three letters and more

const ReachWords = 32768 // of 64 bits each: a pair of bits per hash

const ReachShift uint64 = 43 // a hash to one of those pairs, by the bits below REACH_HASHED

const ReachMul uint64 = 0x9E3779B97F4A7C15

const Begins uint64 = 1 // of a pair: some string of the class begins so

const Stops uint64 = 2 // and the next part may follow here

// The classes: what a walk starts from. Each is the state of none of its letters.
const BaseClass uint64 = 0 // words and stems of the tables

const RootClass uint64 = 1 // root stems

const NominalClass uint64 = 2 // what follows a nominal stem: case endings and taddhitas

const FiniteClass uint64 = 3 // what follows a verbal stem and ends the word

const KrtClass uint64 = 4 // kṛt suffixes, which nominal endings follow

const FormantClass uint64 = 5 // tense and voice formants, which either of the last two follows

const MaxIndexed = 63 // letters of a table entry that are indexed: a walk looks at fewer (REACH_LETTERS)

// The state after the letter `c`. Two letters that differ only above their low six bits share a state, which no
// two letters of a word do.
func reachStep(h uint64, c byte) uint64 {
	if h >= ReachHashed {
		return ((h ^ (uint64(c))) * ReachMul) | ReachHashed
	}
	if h < ReachOne {
		return ReachOne + h*64 + (uint64(c & 63))
	}
	if h < ReachTwo {
		return ReachTwo + (h-ReachOne)*64 + (uint64(c & 63))
	}
	return (((h << 8) | (uint64(c))) * ReachMul) | ReachHashed
}

// The pair of bits of the string in state `h`: BEGINS, STOPS, both or neither.
func (lx *Lexicon) reachPair(h uint64) uint64 {
	if h < ReachHashed {
		return (lx.ReachShort[int(h>>5)] >> ((h & 31) * 2)) & 3
	}
	slot := int((h >> ReachShift) & 0xFFFFF)
	return (lx.ReachBits[slot>>5] >> (uint64((slot & 31) * 2))) & 3
}

// The entry added last, and the hash of each of its beginnings: the tables are sorted, and an entry begins as the
// one before it does more often than not.
type ReachBuild struct {
	Class  uint64
	Last   []byte // MAX_INDEXED letters, of which the entry has `len`
	Len    int
	Hashes []uint64
}

func (lx *Lexicon) reachSet(h uint64, pair uint64) {
	if h < ReachHashed {
		lx.ReachShort[int(h>>5)] = lx.ReachShort[int(h>>5)] | (pair << ((h & 31) * 2))
		return
	}
	slot := int((h >> ReachShift) & 0xFFFFF)
	lx.ReachBits[slot>>5] = lx.ReachBits[slot>>5] | (pair << (uint64((slot & 31) * 2)))
}

// Adds `w` to a class. `stops`: bit k where the next part may follow the first k letters of `w`.
func (lx *Lexicon) reachAdd(class uint64, w string, stops uint64) {
	n := min(len(w), MaxIndexed)
	// The beginnings that the entry before has set already want their stops only.
	same := 0
	if class == lx.ReachBuild.Class {
		shared := min(n, lx.ReachBuild.Len)
		for same < shared && w[same] == lx.ReachBuild.Last[same] {
			same += 1
		}
	}
	if (stops>>1)&(((uint64(1))<<(uint64(same)))-1) != 0 {
		for k := 0; k < same; k++ {
			if (stops>>(uint64(k+1)))&1 == 1 {
				lx.reachSet(lx.ReachBuild.Hashes[k], Stops)
			}
		}
	}
	var h uint64
	if same > 0 {
		h = lx.ReachBuild.Hashes[same-1]
	} else {
		h = class
	}
	for k := same; k < n; k++ {
		h = reachStep(h, w[k])
		lx.ReachBuild.Hashes[k] = h
		lx.ReachBuild.Last[k] = w[k]
		lx.reachSet(h, Begins|(((stops>>(uint64(k+1)))&1)*Stops))
	}
	lx.ReachBuild.Class = class
	lx.ReachBuild.Len = n
}

func (lx *Lexicon) reachAddAll(class uint64, tbl []string) {
	for i := 0; i < len(tbl); i++ {
		lx.reachAdd(class, tbl[i], 0)
	}
}

func bit(k int) uint64 {
	if k < 0 || k > 63 {
		return 0
	} else {
		return (uint64(1)) << (uint64(k))
	}
}

// Where a case ending may follow a stem: after all of it, after all but its last letter (the final a case ending
// replaces, the n, s or d that a stem loses or changes before the next member, the vowel that an echo compound
// swallows), and after all but a longer final that the endings of SUP_FINALS replace. `finals`: per last letter,
// bit per length of such a final.
func stemStops(w string, finals *[]uint64) uint64 {
	n := len(w)
	stops := bit(n) | bit(n-1)
	lens := (*finals)[int(w[n-1]&127)]
	for k := 2; k < 4; k++ {
		if (lens>>(uint64(k)))&1 == 1 {
			stops = stops | bit(n-k)
		}
	}
	// The agent noun stands on the stem of the gerundive (bhoktavya: bhokt-āram; samjna.go).
	if n > 4 && strings.HasSuffix(w, "avya") {
		stops = stops | bit(n-4)
	}
	return stops
}

func (lx *Lexicon) reachAddStems(m *WordMap, finals *[]uint64) {
	for i := 0; i < m.Len(); i++ {
		w := m.Word(i)
		lx.reachAdd(BaseClass, w, stemStops(w, finals))
	}
}

// The first persons of the imperative of an irregular present (reading_verbal.go): -āni, -āva, -āma where the
// table has -āmi, or -mi after the same stem or after its -o or -e as -av- or -ay-.
var ImperativeFirst = [4]string{"Ani", "ARi", "Ava", "Ama"}

func (lx *Lexicon) reachAddImperatives(form string) {
	if len(form) < 4 || !strings.HasSuffix(form, "mi") {
		return
	}
	var stem []byte
	stem = append(stem, form[0:len(form)-2]...)
	last := stem[len(stem)-1]
	if last == 'A' {
		stem = stem[:len(stem)-1]
	} else if last == 'o' || last == 'e' {
		// The stem as it stands is added below as well: the walk asks for less than the analysis, never more.
		var glide []byte
		glide = append(glide, stem[0:len(stem)-1]...)
		glide = append(glide, func() string {
			if last == 'o' {
				return "av"
			} else {
				return "ay"
			}
		}()...)
		for i := 0; i < len(ImperativeFirst); i++ {
			n := len(glide)
			glide = append(glide, ImperativeFirst[i]...)
			lx.reachAdd(BaseClass, string(glide), 0)
			glide = glide[:n]
		}
	}
	for i := 0; i < len(ImperativeFirst); i++ {
		n := len(stem)
		stem = append(stem, ImperativeFirst[i]...)
		lx.reachAdd(BaseClass, string(stem), 0)
		stem = stem[:n]
	}
}

// A root stem: endings follow all of it, or all but a final -ā (deya of dā; an imperative in -āni of a stem the
// table has with -ā). A present stem in -o or -e stands as -av- or -ay- before the first persons of the imperative.
func (lx *Lexicon) reachAddRoot(r string) {
	n := len(r)
	last := r[n-1]
	lx.reachAdd(RootClass, r, bit(n)|(func() uint64 {
		if last == 'A' {
			return bit(n - 1)
		} else {
			return 0
		}
	}()))
	if n < 2 || (last != 'o' && last != 'e') {
		return
	}
	var glide []byte
	glide = append(glide, r[0:n-1]...)
	glide = append(glide, func() string {
		if last == 'o' {
			return "av"
		} else {
			return "ay"
		}
	}()...)
	lx.reachAdd(RootClass, string(glide), bit(n+1))
}

// A kṛt suffix: a case ending follows all of it, or all but the final that the ending replaces; the agent noun
// follows the infinitive without its -um. False when a final is longer than a suffix it ends in, so that a case
// ending would begin inside the root: no walk describes that, and the index stays off.
func (lx *Lexicon) reachAddKrt(e string) bool {
	stops := bit(len(e))
	for i := 0; i < len(SupFinals); i++ {
		fin := SupFinals[i]
		if len(fin) > 0 && fin[0] == '*' {
			fin = fin[1:]
		}
		if len(fin) == 0 {
			continue
		}
		if len(fin) > len(e) && strings.HasSuffix(fin, e) {
			return false
		}
		if strings.HasSuffix(e, fin) {
			stops = stops | bit(len(e)-len(fin))
		}
	}
	if strings.HasSuffix(e, "um") {
		stops = stops | bit(len(e)-2)
	}
	if stops&1 == 1 {
		lx.ReachBareKrt = true
	}
	lx.reachAdd(KrtClass, e, stops)
	// -māṇa, -aṇa, -aṇīya: the ṇ that a root with r or ṣ gives the suffix (satva.go).
	for i := 1; i < len(e); i++ {
		if e[i] != 'n' || i+1 == len(e) || (e[i+1] != 'a' && e[i+1] != 'I') {
			continue
		}
		var cerebral []byte
		cerebral = append(cerebral, e[0:i]...)
		cerebral = append(cerebral, 'R')
		cerebral = append(cerebral, e[i+1:]...)
		lx.reachAdd(KrtClass, string(cerebral), stops)
	}
	return true
}

// The personal endings that only the finite verb for certain has (tinanta_sure.go), with either nasal at their end.
func (lx *Lexicon) reachAddSureEnds() {
	var form []byte
	for i := 0; i < len(SureTinEnds)+len(PastEnds); i++ {
		var e string
		if i < len(SureTinEnds) {
			e = SureTinEnds[i]
		} else {
			e = PastEnds[i-len(SureTinEnds)]
		}
		lx.reachAdd(FiniteClass, e, 0)
		if e[len(e)-1] != 'm' {
			continue
		}
		form = form[:0]
		form = append(form, e[0:len(e)-1]...)
		form = append(form, 'M')
		lx.reachAdd(FiniteClass, string(form), 0)
	}
}

// The endings of -tama and -tara as samasa.go reads them.
func (lx *Lexicon) reachAddDegrees() {
	own := [3]string{"aH", "aM", "am"}
	var form []byte
	for d := 0; d < 2; d++ {
		for i := 0; i < len(DegreeEnds)+len(own); i++ {
			form = form[:0]
			form = append(form, func() string {
				if d == 0 {
					return "tam"
				} else {
					return "tar"
				}
			}()...)
			form = append(form, func() string {
				if i < len(DegreeEnds) {
					return DegreeEnds[i]
				} else {
					return own[i-len(DegreeEnds)]
				}
			}()...)
			lx.reachAdd(NominalClass, string(form), 0)
		}
	}
}

// Per last letter, a bit per length of a final that the endings of SUP_FINALS replace.
func finalLengths(finals *[]uint64) {
	*finals = resize(*finals, 128, 0)
	for i := 0; i < len(SupFinals); i++ {
		fin := SupFinals[i]
		if len(fin) > 0 && fin[0] == '*' {
			fin = fin[1:]
		}
		if len(fin) > 0 {
			(*finals)[int(fin[len(fin)-1]&127)] = (*finals)[int(fin[len(fin)-1]&127)] | bit(len(fin))
		}
	}
}

// Builds the index from the loaded tables. What only a Veda has is added when one is read (load_veda).
func LoadReach(lx *Lexicon) {
	lx.ReachBits = lx.ReachBits[:0]
	lx.ReachBits = resize(lx.ReachBits, ReachWords, 0)
	lx.ReachShort = lx.ReachShort[:0]
	lx.ReachShort = resize(lx.ReachShort, ReachShort/32+1, 0)
	lx.ReachBuild.Class = BaseClass
	lx.ReachBuild.Last = resize(lx.ReachBuild.Last, MaxIndexed, 0)
	lx.ReachBuild.Len = 0
	lx.ReachBuild.Hashes = resize(lx.ReachBuild.Hashes, MaxIndexed, 0)
	lx.ReachBareKrt = false
	var finals []uint64
	finalLengths(&finals)
	// Words as they stand, and stems: a word that is a stem too is walked once, as the stem.
	for i := 0; i < lx.Known.Len(); i++ {
		if !isMarked(&lx.KnownStems, i) {
			lx.reachAdd(BaseClass, lx.Known.Word(i), 0)
		}
	}
	for i := 0; i < lx.Closed.Len(); i++ {
		lx.reachAdd(BaseClass, lx.Closed.Word(i), 0)
	}
	for i := 0; i < lx.Veda.Len(); i++ {
		lx.reachAdd(BaseClass, lx.Veda.Word(i), 0)
	}
	for i := 0; i < lx.Upasargas.Len(); i++ {
		lx.reachAdd(BaseClass, lx.Upasargas.Word(i), 0)
	}
	lx.reachAddStems(&lx.Stems, &finals)
	lx.reachAddStems(&lx.Samasa, &finals)
	lx.reachAddStems(&lx.Pron, &finals)
	lx.reachAddStems(&lx.Nizwa, &finals)
	for i := 0; i < lx.Upapada.Len(); i++ {
		lx.reachAdd(BaseClass, lx.Upapada.Word(i), 0)
	}
	lx.reachAddAll(BaseClass, WholeWords[:])
	lx.reachAddAll(BaseClass, AdiForms[:])
	lx.reachAddAll(BaseClass, LyapForms[:])
	lx.reachAddAll(BaseClass, BhaguriForms[:])
	lx.reachAddAll(BaseClass, PurvapadaAvyayas[:])
	lx.reachAddAll(BaseClass, PurvapadaPronouns[:])
	lx.reachAdd(BaseClass, "cit", 0)
	lx.reachAdd(BaseClass, "cana", 0)
	lx.reachAdd(BaseClass, "mahA", bit(4)) // the stem of mahat before a taddhita (samasa.go)
	for i := 0; i < lx.VerbForms.Len(); i++ {
		lx.reachAddImperatives(lx.VerbForms.Word(i))
	}
	// Roots.
	longest := 0
	for i := 0; i < lx.Dhatus.Len(); i++ {
		lx.reachAddRoot(lx.Dhatus.Word(i))
		longest = max(longest, len(lx.Dhatus.Word(i)))
	}
	for i := 0; i < len(Class9); i++ {
		lx.reachAddRoot(Class9[i])
	}
	for i := 0; i < len(LetBases); i++ {
		lx.reachAddRoot(LetBases[i])
	}
	// A reduplicated stem is two letters, a root whose grade may add one, and an ending of the perfect or the
	// three letters of a subjunctive.
	ending := 3
	for i := 0; i < len(PerfEnds); i++ {
		ending = max(ending, len(PerfEnds[i]))
	}
	lx.ReachReduplicated = 3 + longest + ending
	// Endings.
	lx.reachAddAll(NominalClass, SupEnds[:])
	lx.reachAddAll(NominalClass, AbstractEnds[:])
	lx.reachAddAll(NominalClass, KaEnds[:])
	lx.reachAddAll(NominalClass, TasilEnds[:])
	lx.reachAddAll(NominalClass, MatupEnds[:])
	lx.reachAddAll(NominalClass, AgentEnds[:])
	lx.reachAddAll(NominalClass, TasiEnds[:])
	lx.reachAddDegrees()
	// The endings that a printed word is matched against by its letters alone (pratyaya.go).
	lx.reachAddAll(NominalClass, SubantaSuffixes[:])
	lx.reachAddAll(NominalClass, VedicSupSuffixes[:])
	lx.reachAdd(NominalClass, "pate", 0)
	lx.reachAddAll(FiniteClass, TinantaSuffixes[:])
	lx.reachAddAll(FiniteClass, VedicTinSuffixes[:])
	lx.reachAddAll(FiniteClass, KrtSuffixes[:])
	lx.reachAddAll(FiniteClass, TinEnds[:])
	lx.reachAddAll(FiniteClass, PerfEnds[:])
	lx.reachAddAll(FiniteClass, Class9Ends[:])
	lx.reachAddAll(FiniteClass, TasiEnds[:])
	lx.reachAddAll(FiniteClass, ImperativeFirst[:])
	lx.reachAddSureEnds()
	on := lx.reachAddKrt("eya")
	for i := 0; i < len(KrtEnds); i++ {
		on = lx.reachAddKrt(KrtEnds[i]) && on
	}
	for i := 0; i < len(TenseFormants); i++ {
		lx.reachAdd(FormantClass, TenseFormants[i], bit(len(TenseFormants[i])))
	}
	lx.reachAdd(FormantClass, "ay", bit(2))
	// The walk takes an upasarga off in the shapes of UPA_SURFACES only.
	for i := 0; i < len(CoreUpasargas); i++ {
		on = on && isOneOf(CoreUpasargas[i], UpaSurfaces[:])
	}
	lx.ReachOn = on
}
