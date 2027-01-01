// The decoder: one pass over the junctions of a token that keeps, for every state, its cheapest paths.
//
// A state is a place in the token, the letter a junction restored there, and whether the piece before it was a
// compound stem. After a stem only another stem or a declined nominal may follow (apadaṃ na prayuñjīta): never a
// finite verb, a particle or a pronoun, and never the end of the token. Every piece is what lexicon.ReadPiece says
// it is, at the cost it gives; every junction is one that sandhi/split.go undid, at its corpus prior.
//
// With lat.Members the token is one word and only its division into compound members is wanted: every piece but
// the last is then a stem, and the last is a declined nominal (MembersOfWord) or a stem too (MembersOfStem).

package lattice

import "github.com/readakshar/panini/lexicon"

const KindStem byte = 5 // beside the kinds of pada in lexicon/reading.go
const ViaStart = -1
const ViaEnd = -2
const MaxKept = 4     // paths kept per state when the caller wants the readings and not only the verdict,
const MaxWidened = 16 // and where those are all one reading that a rival may stand behind (DecodeReadings)
const MembersOff uint8 = 0
const MembersOfWord uint8 = 1
const MembersOfStem uint8 = 2
const NoBar = -1 // decode for the paths, not for the verdict alone
const NoBarCost = 1 << 40
const NoLimit = 1 << 30
const MinWalked = 5 // letters of a text whose pieces are worth ruling out before they are read

func state(at, head int, inCompound bool) int {
	s := (at*Heads + head) * 2
	if inCompound {
		s++
	}
	return s
}

// Whether the path kept at `e`, and the one that would go on from the kept path `from` through junction `via`, cut the
// token at the same junctions: they then differ only in which of their pieces are stems and which are padas.
func (lat *Lattice) sameCuts(e, from, via int) bool {
	a := e
	f := from
	v := via
	for lat.Via[a] == v {
		if v == ViaStart {
			return true
		}
		a = lat.From[a]
		v = lat.Via[f]
		f = lat.From[f]
	}
	return false
}

func (lat *Lattice) move(src, dst int) {
	lat.Cost[dst] = lat.Cost[src]
	lat.From[dst] = lat.From[src]
	lat.Via[dst] = lat.Via[src]
	lat.Kind[dst] = lat.Kind[src]
}

// Keeps a path into `st` if it is among the `k` cheapest there. Where more than one is kept, a reading is kept
// once: of two paths that cut the token at the same junctions the cheaper stands for both, so that the paths of a
// state are its cheapest different cuts, and no rival loses its place to one reading typed anew (deva- + artha- +
// indra beside deva + artha- + indra).
func (lat *Lattice) keep(k, st, cost, from, via int, kind byte) {
	n := int(lat.Count[st])
	base := st * k
	if k > 1 {
		twin := -1
		for q := 0; q < n; q++ {
			if lat.sameCuts(base+q, from, via) {
				twin = q
			}
		}
		if twin >= 0 {
			if lat.Cost[base+twin] <= cost {
				if cost == lat.Cost[base] {
					lat.Bent = true
				}
				return
			}
			for i := twin; i < n-1; i++ {
				lat.move(base+i+1, base+i)
			}
			n--
		}
	}
	at := n
	for at > 0 && lat.Cost[base+at-1] > cost {
		at--
	}
	if at >= k {
		if k > 1 && cost == lat.Cost[base] {
			lat.Bent = true
		}
		return
	}
	for i := min(n, k-1); i > at; i-- {
		lat.move(base+i-1, base+i)
	}
	lat.Cost[base+at] = cost
	lat.From[base+at] = from
	lat.Via[base+at] = via
	lat.Kind[base+at] = kind
	lat.Count[st] = uint8(min(n+1, k))
	lat.Reached[st/(Heads*2)] = 1
}

// Whether the left part `p` in -o is a word in -aḥ as it stands before a- and voiced consonants (6.1.113-114), and
// no vocative of a stem in -u. Such an -o is never -av before a vowel: that is a final -o of the word itself
// (6.1.78: go, viṣṇo).
func (lat *Lattice) standsForVisarga(lx *lexicon.Lexicon, p string) bool {
	lat.Tail = append(lat.Tail[:0], p[:len(p)-1]...)
	lat.Tail = append(lat.Tail, 'u')
	own := lx.ReadPiece(string(lat.Tail), lat.Vedic, &lat.Scratch)
	if own.Nominal < lexicon.NoCost || own.Stem < lexicon.NoCost {
		return false
	}
	lat.Tail = append(lat.Tail[:len(p)-1], "aH"...)
	rd := lx.ReadPiece(string(lat.Tail), lat.Vedic, &lat.Scratch)
	return rd.Pada < lexicon.NoCost || rd.Nominal < lexicon.NoCost
}

// What the left part `p` of junction `j`, read as `rd`, is beside the pausa spelling of the same word at the same
// place: loko 'yam restores lokaḥ (6.1.113) and stands as printed too (6.1.109), and punar iti restores punaḥ
// (8.3.15) and stands so. The two are one reading in two spellings, and a path in each would take the margin of the
// other. The printed one is kept only for what its pausa spelling is not read as.
func (lat *Lattice) withoutTwin(lx *lexicon.Lexicon, j int, p string, rd lexicon.Reading) lexicon.Reading {
	last := p[len(p)-1]
	if last != 'o' && last != 'r' {
		return rd
	}
	rule := lat.Flat.Rules[j]
	o := rule == "purvarupa" && last == 'o' && lat.standsForVisarga(lx, p)
	// sandhi/split.go lists the visarga beside the -r right after it, for the indeclinables in -r.
	rFinal := rule == "r-pada" && j+1 < len(lat.Next) && lat.Next[j+1] == lat.Next[j] && lat.Flat.Rules[j+1] == "rutva"
	if !o && !rFinal {
		return rd
	}
	lat.Tail = append(lat.Tail[:0], p[:len(p)-1]...)
	if o {
		lat.Tail = append(lat.Tail, "aH"...)
	} else {
		lat.Tail = append(lat.Tail, 'H')
	}
	pausa := lx.ReadPiece(string(lat.Tail), lat.Vedic, &lat.Scratch)
	r := rd
	if pausa.Pada < lexicon.NoCost {
		r.Pada = lexicon.NoCost
	}
	if pausa.Nominal < lexicon.NoCost {
		r.Nominal = lexicon.NoCost
	}
	if pausa.Stem < lexicon.NoCost {
		r.Stem = lexicon.NoCost
	}
	return r
}

// Extends the paths of the two states at `s0` (after a pada, after a stem) by the piece `p`, read as `rd`, through
// junction `j`.
func (lat *Lattice) extend(lx *lexicon.Lexicon, k, s0, j int, p string, asPrinted lexicon.Reading) {
	if s0 == 0 && lat.beginsClosed(j, asPrinted.Kind, 0) {
		lat.ClosedFirst = true
	}
	rd := lat.withoutTwin(lx, j, p, asPrinted)
	if s0 == 0 && lat.isBoundPreverb(lx, p, rd) {
		rd.Pada = lexicon.NoCost
	}
	t0 := state(lat.Next[j], headCode(lat.Head[j]), false)
	// No letter shows the junction of a stem and the next member: only a compound stem stands before it.
	rule := lat.Flat.Rules[j]
	code := junctionCode(rule, p[len(p)-1], lat.RightAt(j)[0])
	if code == lexicon.JAyadi && p[len(p)-1] == 'o' && lat.standsForVisarga(lx, p) {
		return
	}
	free := lat.Members == MembersOff && (rule != "samasa" || (s0 == 0 && (lat.isPlainEnclitic(j, p, rd) || lat.isRepeated(j))))
	stem := rd.Stem
	if code >= lexicon.JVowels && lx.IsUpasargaAndA(p) {
		stem = lexicon.NoCost
	}
	for c := 0; c < 2; c++ {
		pada, kind := rd.Pada, rd.Kind
		if c != 0 {
			pada, kind = rd.Nominal, lexicon.KindNominal
		}
		n := int(lat.Count[s0+c])
		for q := 0; q < n; q++ {
			e := (s0+c)*k + q
			strain := 0
			if lat.mayStrain(s0%(Heads*2) != 0, p[0]) {
				strain = lat.strain(lx, e, p[0], p, rd.Tier)
			}
			if strain != 0 {
				lat.Bent = true
			}
			if free && pada < lexicon.NoCost {
				lat.keep(k, t0, lat.Cost[e]+pada+strain+lx.JunctionPrior(code, false), e, j, kind)
			}
			if stem < lexicon.NoCost {
				lat.keep(k, t0+1, lat.Cost[e]+stem+strain+lx.JunctionPrior(code, true), e, j, KindStem)
			}
		}
	}
}

// The reading of what is left of `w` after place `at` as the last piece of the token. `reach`: how many of its
// letters may begin a word; `seen`: what the walk has seen of it.
func (lat *Lattice) readLast(lx *lexicon.Lexicon, w string, at int, head byte, reach int, seen lexicon.Seen) lexicon.Reading {
	if at == 0 && head == 0 {
		return lx.ReadToken(w, lat.Vedic, &lat.Scratch)
	}
	p := piece(&lat.Piece, head, w, at)
	if len(p) == 1 {
		return finalVowel()
	}
	if lat.Members != MembersOfStem {
		return lat.readFinal(lx, p, reach, seen)
	}
	if reach < len(p) {
		return lexicon.NoReading()
	}
	// The last member of a stem is a stem: its cost stands where that of a declined nominal does.
	rd := lx.ReadPieceIn(p, lat.Vedic, seen, &lat.Scratch)
	rd.Nominal = rd.Stem
	return rd
}

// The cheapest path kept in either of the two states at `s0`; NO_COST times the letters of a token is more than any.
func (lat *Lattice) cheapest(k, s0 int) int {
	best := NoBarCost
	if lat.Count[s0] > 0 {
		best = lat.Cost[s0*k]
	}
	if lat.Count[s0+1] > 0 {
		best = min(best, lat.Cost[(s0+1)*k])
	}
	return best
}

// How many letters of `text`, which is what stands after a place of the token, may begin one word
// (lexicon/reach_walk.go). A short text is not worth the walk.
func reachOf(lx *lexicon.Lexicon, text string, whole bool) int {
	if len(text) < MinWalked {
		return NoLimit
	}
	var r int
	if whole {
		r = lx.TokenReach(text)
	} else {
		r = lx.WordReach(text)
	}
	if r >= len(text) {
		return NoLimit
	}
	return r
}

// Decode fills the states of the loaded token `w`, keeping `k` paths in each. The paths that cover the token are those
// of the state lat.End(w). With `bar` >= 0 only the verdict is wanted: whether some path covers the token at no more
// than `bar`. The decoder then stops at the first such path and follows none that costs more already.
//
// A token that the pieces do not prove is read once more with its words beside closed-class words as printed
// (lean.go).
//
// While a piece costs the same behind every path of a state, the cheapest path of all is found however many a state
// keeps, and any width tells the verdict. lat.Bent says where that may not hold: a piece cost more, or was not read,
// for the path it stood behind (strain.go, vedic.go); a path as cheap as the best of its state was not kept, which
// such a piece might have told from it; or the token was read a second time.
func (lat *Lattice) Decode(lx *lexicon.Lexicon, w string, k, bar int) {
	lat.Leaning = false
	lat.Bent = false
	lat.pass(lx, w, k, bar)
	if lat.Members != MembersOff {
		return
	}
	end := lat.End(w)
	best := lat.Count[end] > 0 && (beatsChance(lat.Cost[end*k], w) || lat.Via[lat.From[end*k]] == ViaStart)
	if best {
		return
	}
	if lat.extendByVerb(lx, w, k) {
		lat.Bent = true
		return
	}
	if !lat.leans(lx, w) {
		return
	}
	lat.Bent = true
	lat.Leaning = true
	lat.pass(lx, w, k, bar)
	lat.Leaning = false
}

// One pass of the decoder.
func (lat *Lattice) pass(lx *lexicon.Lexicon, w string, k, bar int) {
	n := len(w)
	states := (n + 1) * Heads * 2
	lat.Count = zeroed(lat.Count, states)
	if len(lat.Cost) < states*k {
		lat.Cost = resize(lat.Cost, states*k, 0)
		lat.From = resize(lat.From, states*k, 0)
		lat.Via = resize(lat.Via, states*k, 0)
		lat.Kind = resize(lat.Kind, states*k, 0)
	}
	lat.Reached = zeroed(lat.Reached, n+1)
	lat.keep(k, 0, 0, -1, ViaStart, lexicon.KindNone)
	if !lat.Leaning {
		lat.ClosedFirst = false
	}
	lat.Late = lat.Late[:0]
	lat.Arrived = zeroed(lat.Arrived, (n+1)*Heads)
	if len(lat.Arrivals) < (n+1)*Heads {
		lat.Arrivals = resize(lat.Arrivals, (n+1)*Heads, noArrival())
	}
	end := lat.End(w)
	junctions := len(lat.Next)
	for at := 0; at < n; at++ {
		if lat.Reached[at] == 0 {
			continue
		}
		for hc := 0; hc < Heads; hc++ {
			s0 := state(at, hc, false)
			if lat.Count[s0] == 0 && lat.Count[s0+1] == 0 {
				continue
			}
			if bar >= 0 && lat.cheapest(k, s0) > bar {
				continue
			}
			head := headLetter(hc)
			extra := 1
			if head == 0 {
				extra = 0
			}
			here := at*Heads + hc
			if lat.Arrived[here] == 0 {
				lat.arrive(lx, w, at, hc, bar >= 0)
			}
			reach, seen := lat.Arrivals[here].Reach, lat.Arrivals[here].Seen
			if (at == 0 && hc == 0) || len(w)-at+extra-2 <= reach {
				if bar < 0 || at+hc == 0 {
					last := lat.readLast(lx, w, at, head, reach, seen)
					if at == 0 && hc == 0 && lat.Members == MembersOff {
						lat.WholeKnown = min(last.Pada, last.Nominal) < lexicon.NoCost
					}
					lat.finish(lx, w, k, at, hc, last)
					if bar >= 0 && lat.Count[end] > 0 && lat.Cost[end*k] <= bar {
						return
					}
				} else if lat.Arrivals[here].Last.Pada == lexicon.NoCost {
					lat.Late = append(lat.Late, here)
				}
			}
			same := -1 // the junction before `j` whose left part was read from here
			rd := lexicon.NoReading()
			// The junctions after this place, to where every left part shares more than `reach` letters with the
			// text: a left part stands in the token as far as `shared` says. For a verdict the longest come first, which
			// soonest prove a token; paths that cost the same are otherwise kept as they are listed.
			q0 := lat.First[at]
			q1 := q0
			for q1 < junctions && lat.Least[q1]-at+extra <= reach {
				q1++
			}
			for step := 0; step < q1-q0; step++ {
				q := q0 + step
				if bar >= 0 {
					q = q1 - 1 - step
				}
				j := lat.Order[q]
				l := lat.LeftAt(j)
				length := len(l) - at + extra
				if at > lat.Shared[j] || length < 2 || length > lexicon.MaxPieceBytes {
					continue
				}
				if length > reach && l[at:at+reach+1-extra] == w[at:at+reach+1-extra] {
					continue
				}
				p := piece(&lat.Piece, head, l, at)
				// Junctions that differ in what they restore after them have the same left part.
				if same < 0 || l != lat.LeftAt(same) {
					rd = lx.ReadPieceIn(p, lat.Vedic, seen.Upto(lat.Shared[j]-at+extra), &lat.Scratch)
				}
				same = j
				r := rd
				if lat.Leaning && s0 == 0 && rd.Pada == lexicon.NoCost && len(w)-lat.Next[j] <= MaxEnclitics {
					leaning := lat.readLeaning(lx, j, p)
					if leaning.Pada < lexicon.NoCost {
						r = lexicon.Reading{Pada: leaning.Pada, Kind: leaning.Kind, Nominal: leaning.Nominal, Stem: rd.Stem, Tier: leaning.Tier}
					}
				}
				if r.Stem == lexicon.NoCost && r.Pada == lexicon.NoCost && r.Nominal == lexicon.NoCost {
					continue
				}
				lat.extend(lx, k, s0, j, p, r)
				if bar >= 0 && lat.isProvedFrom(lx, w, lat.Next[j], headCode(lat.Head[j]), bar) {
					return
				}
			}
		}
	}
	if bar >= 0 {
		lat.readLate(lx, w, bar)
	}
}

// Whether the paths kept for the readings of `w`, `k` a state, may hide a rival of the best: they fill the last state,
// none of them costs MARGIN more than the best, and none is another reading within TWIN_MARGIN, which settles the
// matter by itself (parse.go).
func (lat *Lattice) isCrowded(w string, k int) bool {
	end := lat.End(w) * k
	found := int(lat.Count[lat.End(w)])
	if found < k || lat.Cost[end+found-1]-lat.Cost[end] >= Margin {
		return false
	}
	lat.trace(end, &lat.Steps)
	for q := 1; q < found; q++ {
		lat.trace(end+q, &lat.Other)
		if lat.Cost[end+q]-lat.Cost[end] < TwinMargin && !lat.sameReading(&lat.Steps, &lat.Other) {
			return false
		}
	}
	return true
}

// DecodeReadings decodes the loaded token `w` for its readings and returns how many paths a state keeps. Those of the
// last state are the cheapest that cut the token differently, and the margin of the best over its rivals is sound when
// they reach MARGIN beyond it or are all there are. Where they do not (a compound and its divisions are one reading in
// many cuts), the token is decoded again with more kept; whoever still finds them crowded at MaxWidened abstains.
func (lat *Lattice) DecodeReadings(lx *lexicon.Lexicon, w string) int {
	lat.DecodeForReadings(lx, w, MaxKept)
	return lat.widen(lx, w)
}

// The rest of DecodeReadings, for a token decoded with MaxKept paths a state.
func (lat *Lattice) widen(lx *lexicon.Lexicon, w string) int {
	k := MaxKept
	lat.Crowded = lat.isCrowded(w, k)
	for k < MaxWidened && lat.Crowded {
		k *= 4
		lat.DecodeForReadings(lx, w, k)
		lat.Crowded = lat.isCrowded(w, k)
	}
	return k
}

// End is the state in which a path has covered all of `w`.
func (lat *Lattice) End(w string) int {
	return state(len(w), 0, false)
}
