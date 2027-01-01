// The readings of a token, all that its decode kept and not only the best two: what a choice between them that looks
// beyond the token (the other words of the verse) has to choose from. parse.go tells the best reading from its first
// rival and abstains when they are close. This file only reads what the decoder left in the last state: it changes
// nothing of a parse, and ParseToken calls none of it (ParseWithReadings does).
//
// A decode keeps the cheapest different cuts of a token. Several cuts may be one reading (a compound read whole and
// by its members: sameReading); the cheapest of them stands for the reading and the others name it in `Of`.
// Readings holds numbers alone, so that taking them makes no Path: a piece is where it begins, the letter restored
// before it, the junction after it, its kind and its cost. One path at a time is written out where its letters are
// wanted (WriteReading), or as ParseToken would show it (ShowReading).

package lattice

import "github.com/readakshar/panini/lexicon"

const MaxReadings = MaxWidened // different readings of a token that are told apart
const Band = 60                // tenths of a nat behind the best within which a reading is a candidate
const MaxWidth = 64            // paths a state may keep when a caller asks for more than ParseToken decodes with
const AsParsed = 0             // the width of ParseToken: MaxKept, widened where the paths are crowded

// Readings are the paths kept in the last state of a decode.
type Readings struct {
	Kept     int    // paths a state kept in the decode these were read from
	Found    int    // paths the last state kept; those of the wanted readings within the band are here
	Distinct int    // different readings among the paths here
	Bar      int    // what a division of the token may cost and still beat chance
	Cost     []int  // per path, cheapest first
	Of       []int  // per path: the cheapest path of the same reading, itself where it stands for its reading
	First    []int  // per path: its first piece in the vectors below; one more entry closes the last
	At       []int  // per piece: where it begins in the token,
	Head     []byte // the letter restored before it (0 if none),
	Via      []int  // the junction after it (ViaEnd after the last),
	Kind     []byte // what it was read as (KindStem, or the kind of pada),
	Step     []int  // and what it and the junction after it add to the cost of the path
	Entry    []int  // per piece, while the decode stands: the kept path that ends with it
}

// Clear empties rs, keeping its storage.
func (rs *Readings) Clear() {
	rs.Kept = 0
	rs.Found = 0
	rs.Distinct = 0
	rs.Bar = 0
	rs.Cost = rs.Cost[:0]
	rs.Of = rs.Of[:0]
	rs.First = append(rs.First[:0], 0)
	rs.At = rs.At[:0]
	rs.Head = rs.Head[:0]
	rs.Via = rs.Via[:0]
	rs.Kind = rs.Kind[:0]
	rs.Step = rs.Step[:0]
	rs.Entry = rs.Entry[:0]
}

// Count is the number of paths held: every reading, and the other cuts of each.
func (rs *Readings) Count() int {
	return len(rs.Cost)
}

// Pieces is the number of pieces of path p.
func (rs *Readings) Pieces(p int) int {
	return rs.First[p+1] - rs.First[p]
}

// Gap is how far path `p` is behind the best, in tenths of a nat.
func (rs *Readings) Gap(p int) int {
	return rs.Cost[p] - rs.Cost[0]
}

// IsReading reports whether path `p` stands for a reading: it is the cheapest cut of it.
func (rs *Readings) IsReading(p int) bool {
	return rs.Of[p] == p
}

// Cuts is the number of cuts kept of the reading that path `p` stands for, itself among them.
func (rs *Readings) Cuts(p int) int {
	n := 0
	for q := p; q < rs.Count(); q++ {
		if rs.Of[q] == p {
			n++
		}
	}
	return n
}

// Proves reports whether path `p` proves the token as the best path must (parse.go): it is one word, or beats chance.
func (rs *Readings) Proves(p int) bool {
	return rs.Assumptions(p) == 0 && (rs.Pieces(p) == 1 || rs.Cost[p] <= rs.Bar)
}

// Whether the path traced into lat.Other is the reading that path `p` of `rs` stands for.
func (lat *Lattice) isReadingOf(rs *Readings, p int) bool {
	lat.Steps = lat.Steps[:0]
	for i := rs.First[p+1] - 1; i >= rs.First[p]; i-- {
		lat.Steps = append(lat.Steps, rs.Entry[i])
	}
	return lat.sameReading(&lat.Steps, &lat.Other)
}

// Appends the path traced into lat.Other, which costs `cost`, to `rs`, its first piece first; `of`: the path that
// stands for its reading, -1 when it is a reading of its own.
func (lat *Lattice) take(kept, cost, of int, rs *Readings) {
	if of < 0 {
		of = len(rs.Cost)
	}
	rs.Of = append(rs.Of, of)
	rs.Cost = append(rs.Cost, cost)
	for i := len(lat.Other) - 1; i >= 0; i-- {
		e := lat.Other[i]
		source := lat.From[e] / kept / 2
		rs.At = append(rs.At, source/Heads)
		rs.Head = append(rs.Head, headLetter(source%Heads))
		rs.Via = append(rs.Via, lat.Via[e])
		rs.Kind = append(rs.Kind, lat.Kind[e])
		rs.Step = append(rs.Step, lat.Cost[e]-lat.Cost[lat.From[e]])
		rs.Entry = append(rs.Entry, e)
	}
	rs.First = append(rs.First, len(rs.At))
}

// ReadReadings reads what the decode of the loaded token `w`, `kept` paths a state, left in the last state: the paths
// of its first `limit` different readings that cost no more than `band` above the best. The decode stands as it was.
// All of `rs` but `Entry` stays good when the lattice decodes again.
func (lat *Lattice) ReadReadings(w string, kept, band, limit int, rs *Readings) {
	rs.Clear()
	rs.Kept = kept
	rs.Bar = ChanceBase + ChancePerLetter*len(w)
	st := lat.End(w)
	end := st * kept
	rs.Found = int(lat.Count[st])
	for q := 0; q < rs.Found; q++ {
		if lat.Cost[end+q]-lat.Cost[end] > band {
			break
		}
		lat.trace(end+q, &lat.Other)
		of := -1
		for p := 0; p < rs.Count(); p++ {
			if rs.Of[p] == p && lat.isReadingOf(rs, p) {
				of = p
				break
			}
		}
		if of < 0 {
			if rs.Distinct >= limit {
				continue
			}
			rs.Distinct++
		}
		lat.take(kept, lat.Cost[end+q], of, rs)
	}
}

// TokenReadings decodes the token `w` and reads its readings into `rs`. `width`: the paths a state keeps, AsParsed
// for the decode of ParseToken, whose best path and first rival are then paths 0 and the next reading here. False
// when the token is none that divides (parse.go: too short, too long, or with a hiatus) or no path covers it; else
// the lattice holds the junctions of `w`.
func TokenReadings(lx *lexicon.Lexicon, w string, vedic bool, width, band, limit int, lat *Lattice, rs *Readings) bool {
	rs.Clear()
	lat.Vedic = vedic
	if vedic {
		lx.LoadVeda()
	}
	if !mayDivide(w, vedic) {
		return false
	}
	lat.Load(w)
	kept := min(width, MaxWidth)
	if kept <= AsParsed {
		kept = lat.DecodeReadings(lx, w)
	} else {
		lat.DecodeForReadings(lx, w, kept)
	}
	lat.ReadReadings(w, kept, band, limit, rs)
	return rs.Count() > 0
}

// WriteReading writes path `p` of `rs`, read from the token `w`, to `out` as the decoder cut it. The lattice must hold
// the junctions of `w` (Load); its decode may be gone.
func (lat *Lattice) WriteReading(lx *lexicon.Lexicon, w string, rs *Readings, p int, out *Path) {
	out.Clear()
	out.Cost = rs.Cost[p]
	for i := rs.First[p]; i < rs.First[p+1]; i++ {
		j := rs.Via[i]
		if j == ViaEnd {
			printed := piece(&lat.Piece, rs.Head[i], w, rs.At[i])
			text := printed
			if rs.Kind[i]&Assumed == 0 {
				text = lat.lastText(lx, printed, &out.Restored)
			}
			out.push(text, rs.Kind[i], "", "", rs.Step[i])
		} else {
			out.push(piece(&lat.Piece, rs.Head[i], lat.LeftAt(j), rs.At[i]), rs.Kind[i], lat.Flat.Sutras[j], lat.Flat.Rules[j], rs.Step[i])
		}
		out.place(rs.At[i], rs.Head[i], j)
	}
}

// ShowReading shows path `p` of `rs`, read from the token `w`, as ParseToken shows a best path it is sure of: `raw` as
// the decoder cut it, and out.Best with the words the lexicon knows joined and the compounds divided into their
// members. The lattice may be left holding some word of the path.
func ShowReading(lx *lexicon.Lexicon, w string, rs *Readings, p int, lat *Lattice, raw *Path, out *Parse) {
	out.Clear()
	lat.Load(w)
	lat.WriteReading(lx, w, rs, p, raw)
	if rs.Assumptions(p) > 0 {
		out.Best.CopyFrom(raw)
		return
	}
	lat.joinKnown(lx, w, raw, &out.Best)
	divideAll(lx, lat, out)
}

// IsTwin reports whether two paths are one division read with a restored vowel long or short (parse.go, TwinMargin).
func IsTwin(a, b *Path) bool {
	return isTwin(a, b)
}
