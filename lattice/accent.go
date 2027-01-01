// What the accents of a token say of its readings. In the Veda a word has one udātta (6.1.158 anudāttaṃ padam
// ekavarjam) or, by the rules of the sentence, none: the enclitics, a vocative (8.1.19 āmantritasya ca), the finite verb
// of a main clause (8.1.28 tiṅ atiṅaḥ). A reading that gives one word two accents, or none to a case form that must have
// one, costs so much more; the others keep what they cost. Asked of a token whose accents are known, in lat.Marks, and of
// the readings the decode kept: no search depends on it, and a text without accents never comes here.

package lattice

import (
	"slices"
	"strings"

	"github.com/readakshar/panini/lexicon"
)

const CostSecondAccent = 60 // of each accent of a word after its first
const CostNoAccent = 30     // of a case form, or of an accented particle, without one
const MarkNone byte = 0     // phonetics.Accent*: any other mark is an accent, or may be one
const MarkUnknown byte = 3

// One word of a reading while its pieces are counted, a compound with all its members.
type accentUnit struct {
	sure  int // accents on vowels that are its own
	maybe int // and on those it shares with the word beside it
}

// The marks of the vowels of `w`, by the place of each in it, into lat.Accents. False where they are not known.
func (lat *Lattice) spreadMarks(w string) bool {
	lat.Accents = lat.Accents[:0]
	if len(lat.Marks) == 0 {
		return false
	}
	vowels := 0
	for i := 0; i < len(w); i++ {
		if isVowel(w[i]) {
			vowels++
		}
	}
	// The spelling that is read may have the a- that an avagraha stands for (lexicon/veda_spelling.go).
	extra := vowels - len(lat.Marks)
	if extra != 0 && !(extra == 1 && w[0] == 'a') {
		return false
	}
	k := 0 - extra
	for i := 0; i < len(w); i++ {
		if isVowel(w[i]) {
			if k < 0 {
				lat.Accents = append(lat.Accents, MarkUnknown)
			} else {
				lat.Accents = append(lat.Accents, lat.Marks[k])
			}
			k++
		} else {
			lat.Accents = append(lat.Accents, MarkNone)
		}
	}
	return true
}

// Words with two accents: the infinitives in -tavai (6.1.200 antaś ca tavai yugapat), and compounds of two names of
// gods or of a genitive and pati and the like (6.2.140 ubhe vanaspatyādiṣu yugapat, 6.2.141 devatādvandve ca).
var doubleAccents = [12]string{"aspat", "varuR", "pfTiv", "vizRU", "pUzaR", "SaMs", "tavE", "parjany", "tanUnap", "SunaHSep", "sUryAmAs", "narASaMs"}

func hasTwoAccents(word string) bool {
	for i := 0; i < len(doubleAccents); i++ {
		if strings.Contains(word, doubleAccents[i]) {
			return true
		}
	}
	return false
}

// Endings of a case form that is no vocative.
var caseEnds = [20]string{"m", "M", "At", "sya", "ena", "eRa", "Aya", "AyE", "su", "zu", "ByaH", "BiH", "smE", "smAt", "smin", "nA", "vatA", "matA", "ezAm", "BiS"}

// Words of the closed classes that never have an accent (Phiṭsūtra 4.16 cādayo 'nudāttāḥ, 8.1.20-23, 2.4.32).
var neverAccented = [34]string{
	"ca", "vA", "u", "U", "ha", "sma", "cit", "iva", "Im", "sIm", "svit", "Ga", "GA", "kam", "me", "te", "naH", "vaH", "vAm", "nO", "mA", "tvA",
	"enam", "enAm", "enat", "enAn", "enAH", "ena", "enena", "enoH", "tva", "samaha", "it", "cana",
}

// And of those that may lack it: the forms of idam that refer back, the indefinite sama (Phiṭsūtra 4.10), and the upasargas before an accented verb.
var mayLackAccent = [21]string{
	"asya", "asmE", "asmin", "asmAt", "eBiH", "eByaH", "ezAm", "ezu", "AByAm", "asyAH", "asyAm", "asyE", "ABiH", "AByaH", "AsAm", "Asu",
	"samasya", "samasmE", "samasmin", "samasmAt", "same",
}

// Whether the word `p`, read as `kind`, has an accent wherever it stands.
func isAlwaysAccented(lx *lexicon.Lexicon, p string, kind byte) bool {
	form := p
	if len(p) >= 2 && p[len(p)-1] == 'M' {
		form = p[:len(p)-1] + "m"
	}
	switch kind {
	case lexicon.KindParticle:
		return !slices.Contains(neverAccented[:], form) && !lx.IsUpasarga(form)
	case lexicon.KindPronoun:
		return !slices.Contains(neverAccented[:], form) && !slices.Contains(mayLackAccent[:], form)
	case lexicon.KindNominal:
		if slices.Contains(neverAccented[:], form) || slices.Contains(mayLackAccent[:], form) {
			return false
		}
		for i := 0; i < len(caseEnds); i++ {
			if strings.HasSuffix(form, caseEnds[i]) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// What the accents add to the cost of the traced path `steps` of the loaded token `w`, `k` paths a state.
func (lat *Lattice) accentCost(lx *lexicon.Lexicon, w string, k int, steps *[]int) int {
	cost := 0
	unit := accentUnit{}
	for i := len(*steps) - 1; i >= 0; i-- {
		e := (*steps)[i]
		source := lat.From[e] / k / 2
		at := source / Heads
		j := lat.Via[e]
		to, sharedFrom := len(w), len(w)
		if j != ViaEnd {
			to = lat.Next[j]
			sharedFrom = lat.sharedFrom(w, j)
		}
		for x := at; x < to; x++ {
			if lat.Accents[x] == MarkNone {
				continue
			}
			if x >= sharedFrom || lat.Accents[x] == MarkUnknown {
				unit.maybe++
			} else {
				unit.sure++
			}
		}
		isStem := lat.Kind[e] == KindStem
		// The accent of the vowel at the junction may be that of the next piece: ekādeśa udāttenodāttaḥ (8.2.5). Behind
		// y and v for a vowel that lost its own, the next vowel has it as a svarita (8.2.4).
		next := accentUnit{}
		if j != ViaEnd {
			for x := sharedFrom; x < to; x++ {
				if lat.Accents[x] != MarkNone {
					next.maybe++
				}
			}
			if to < len(w) && lat.Accents[to] == 2 && lat.Flat.Rules[j] == "yan" {
				unit.maybe++
			}
		}
		if isStem {
			// An accent at the junction inside a compound is the compound's, whichever member has it.
			if unit.maybe > 0 && next.maybe > 0 {
				unit.sure++
			}
			unit.maybe -= min(unit.maybe, next.maybe)
			continue
		}
		var p string
		if j == ViaEnd {
			p = piece(&lat.Piece, headLetter(source%Heads), w, at)
		} else {
			p = piece(&lat.Piece, headLetter(source%Heads), lat.LeftAt(j), at)
		}
		if unit.sure > 1 && !hasTwoAccents(p) {
			cost += (unit.sure - 1) * CostSecondAccent
		}
		if unit.sure+unit.maybe == 0 && isAlwaysAccented(lx, p, lat.Kind[e]) {
			cost += CostNoAccent
		}
		unit = next
	}
	return cost
}

// Where the letters begin that the left and the right part of junction `j` have in common.
func (lat *Lattice) sharedFrom(w string, j int) int {
	to := lat.Next[j]
	if lat.Head[j] == 0 || !isVowel(lat.Head[j]) {
		return to
	}
	// o'- and e'- for -aḥ a- and -e a-.
	if to >= 2 && w[to-1] == '\'' {
		return to - 2
	}
	return to - 1
}

// Adds to the cost of every path that covers the loaded token `w` what its accents say of it, and puts them in the
// order of their costs again. `k`: paths a state.
func (lat *Lattice) weighAccents(lx *lexicon.Lexicon, w string, k int) {
	end := lat.End(w)
	found := int(lat.Count[end])
	var costs [MaxWidth]int
	for q := 0; q < found; q++ {
		lat.trace(end*k+q, &lat.Other)
		costs[q] = lat.Cost[end*k+q] + lat.accentCost(lx, w, k, &lat.Other)
	}
	// Insertion keeps the order of paths that cost the same.
	spare := (end + 1) * k
	for q := 0; q < found; q++ {
		base := end * k
		at := q
		cost := costs[q]
		lat.move(base+q, spare)
		for at > 0 && lat.Cost[base+at-1] > cost {
			lat.move(base+at-1, base+at)
			at--
		}
		lat.move(spare, base+at)
		lat.Cost[base+at] = cost
	}
}
