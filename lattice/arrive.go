// What the decoder (decode.go) learns of a place when a path first comes to it: how far one word may run on from there,
// and what the rest of the token is as a word.
//
// Where only the verdict is wanted, the first path that covers the token at a cost that proves it is as good as any.
// The rest of the token is then read as soon as a path comes to a place, before other pieces are asked about; first as
// it stands, and where no such reading proves the token, in pausa or as the Veda has it (readFinal).

package lattice

import "github.com/readakshar/panini/lexicon"

// Arrival is what is known of a place of the token behind a restored letter.
type Arrival struct {
	Reach int             // letters of the text that may begin one word (reach)
	Seen  lexicon.Seen    // what the walk has seen of the text
	Last  lexicon.Reading // of a verdict: the rest of the token as it stands
}

func noArrival() Arrival {
	return Arrival{Reach: 0, Seen: lexicon.NoSeen(), Last: lexicon.NoReading()}
}

// Notes what there is to know of place `at` behind the head `hc`. With `verdict` the rest of the token is read too, but
// not the whole of it.
func (lat *Lattice) arrive(lx *lexicon.Lexicon, w string, at, hc int, verdict bool) {
	whole := at == 0 && hc == 0
	// No piece that shares more than `reach` letters with what stands here is a word (lexicon/reach_rule.go): the
	// junctions that lie beyond are not asked about, nor is the rest of the token when its final cannot make up for it
	// (a pausa form changes the last two letters at most).
	text := piece(&lat.Text, headLetter(hc), w, at)
	reach := reachOf(lx, text, whole)
	// The walk has also seen where the stems that begin so stop: the reading of a piece is told, as far as the piece
	// stands so.
	var seen lexicon.Seen
	if len(text) < MinWalked {
		seen = lexicon.NoSeen()
	} else if whole {
		seen = lx.TokenSeen(text)
	} else {
		seen = lx.WordSeen()
	}
	last := lexicon.NoReading()
	if verdict && !whole {
		if len(text) == 1 {
			last = finalVowel()
		} else if reach >= len(text) {
			last = lx.ReadPieceIn(text, lat.Vedic, seen, &lat.Scratch)
		}
		// A piece that is no word as it stands is left to readLate.
		if last.Pada == lexicon.NoCost {
			last = lexicon.NoReading()
		}
	}
	here := at*Heads + hc
	lat.Arrivals[here] = Arrival{Reach: reach, Seen: seen, Last: last}
	lat.Arrived[here] = 1
}

// Ends the paths that stand at place `at` behind the head `hc` with the rest of the token, read as `last`.
func (lat *Lattice) finish(lx *lexicon.Lexicon, w string, k, at, hc int, last lexicon.Reading) {
	s0 := state(at, hc, false)
	for c := 0; c < 2; c++ {
		pada := last.Pada
		if c != 0 {
			pada = last.Nominal
		}
		if pada >= lexicon.NoCost || (lat.Members != MembersOff && c == 0) {
			continue
		}
		n := int(lat.Count[s0+c])
		for q := 0; q < n; q++ {
			e := (s0+c)*k + q
			if last.Kind == lexicon.KindParticle && lat.isEndingLike(lx, piece(&lat.Text, headLetter(hc), w, at), e) {
				lat.Bent = true
				continue
			}
			strain := 0
			if at != len(w) && lat.mayStrain(hc != 0, w[at]) {
				head := headLetter(hc)
				if hc == 0 {
					head = w[at]
				}
				strain = lat.strain(lx, e, head, piece(&lat.Text, headLetter(hc), w, at), last.Tier)
			}
			if strain != 0 {
				lat.Bent = true
			}
			kind := last.Kind
			if c != 0 {
				kind = lexicon.KindNominal
			}
			lat.keep(k, lat.End(w), lat.Cost[e]+pada+strain, e, ViaEnd, kind)
		}
	}
}

// Whether a path that has come to place `at` behind the head `hc` proves the token with all that is left of it as one
// word, at no more than `bar`.
func (lat *Lattice) isProvedFrom(lx *lexicon.Lexicon, w string, at, hc, bar int) bool {
	if lat.cheapest(1, state(at, hc, false)) > bar {
		return false
	}
	if lat.Arrived[at*Heads+hc] == 0 {
		lat.arrive(lx, w, at, hc, true)
	}
	last := lat.Arrivals[at*Heads+hc].Last
	if last.Pada == lexicon.NoCost {
		return false
	}
	lat.finish(lx, w, 1, at, hc, last)
	end := lat.End(w)
	return lat.Count[end] > 0 && lat.Cost[end] <= bar
}

// The last pieces that are no words as they stand. Stops at the first that proves the token.
func (lat *Lattice) readLate(lx *lexicon.Lexicon, w string, bar int) {
	end := lat.End(w)
	for i := 0; i < len(lat.Late); i++ {
		here := lat.Late[i]
		at, hc := here/Heads, here%Heads
		last := lat.readLast(lx, w, at, headLetter(hc), lat.Arrivals[here].Reach, lat.Arrivals[here].Seen)
		lat.finish(lx, w, 1, at, hc, last)
		if lat.Count[end] > 0 && lat.Cost[end] <= bar {
			return
		}
	}
}
