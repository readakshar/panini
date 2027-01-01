// Lexical blocking: a run of compound members that spells a word the lexicon knows is that word. The decoder reads
// samāpattiṣu as sama + āpattiṣu when that is cheaper than the participle, and guhyatamam as guhya + tamam; but
// what a derivation or a table gives as one word is one word, and whether its members are shown is then a matter
// of what the word rests on (parse.go), not of which reading happened to cost less.

package lattice

import "github.com/readakshar/panini/lexicon"

// The index of the piece that closes the compound opened by the stem at `i`: the first piece after it that is no stem.
func chainEnd(path *Path, i int) int {
	e := i
	for e+1 < path.Count() && path.Kinds[e] == KindStem {
		e++
	}
	return e
}

// What the pieces a..b of `path` spell as one word of the loaded token `w`, into lat.Piece.
func (lat *Lattice) span(w string, path *Path, a, b int) string {
	body := w
	if path.Vias[b] != ViaEnd {
		body = lat.LeftAt(path.Vias[b])
	}
	return piece(&lat.Piece, path.Heads[a], body, path.Ats[a])
}

// Copies `path`, a path of the loaded token `w`, to `out` with every run of compound members that the lexicon
// knows as one word joined into that word: the longest run first. `first` .. `last` of a run are stems and its
// closing nominal; a run that stops short of the closing nominal must be a stem itself.
func (lat *Lattice) joinKnown(lx *lexicon.Lexicon, w string, path, out *Path) {
	out.Clear()
	out.Cost = path.Cost
	out.Restored = path.Restored
	a := 0
	for a < path.Count() {
		end := chainEnd(path, a)
		b := end
		kind := KindStem
		for b > a {
			span := lat.span(w, path, a, b)
			if b < end {
				if lx.ReadPiece(span, lat.Vedic, &lat.Scratch).Stem < lexicon.NoCost {
					break
				}
			} else {
				var rd lexicon.Reading
				if path.Vias[b] == ViaEnd {
					rd = lat.readFinal(lx, span, len(span), lexicon.NoSeen())
				} else {
					rd = lx.ReadPiece(span, lat.Vedic, &lat.Scratch)
				}
				// After a stem only a nominal stands; a run from the first piece of a word may be any word.
				afterStem := a > 0 && path.Kinds[a-1] == KindStem
				// A suffix makes one word of the stem before it, whether or not anything else knows the word.
				suffixed := b == a+1 && lexicon.IsSuffixForm(path.At(b))
				if suffixed || rd.Nominal < lexicon.NoCost || (!afterStem && rd.Pada < lexicon.NoCost) {
					if suffixed || rd.Nominal < lexicon.NoCost {
						kind = lexicon.KindNominal
					} else {
						kind = rd.Kind
					}
					break
				}
			}
			b--
		}
		if b == a {
			out.pushFrom(path, a)
			a++
			continue
		}
		cost := 0
		for i := a; i < b+1; i++ {
			cost += path.Costs[i]
		}
		restored := false
		span := lat.span(w, path, a, b)
		text := span
		if path.Vias[b] == ViaEnd {
			text = lat.lastText(lx, span, &restored)
			out.Restored = restored
		}
		out.push(text, kind, path.Sutras[b], path.Rules[b], cost)
		out.place(path.Ats[a], path.Heads[a], path.Vias[b])
		a = b + 1
	}
}
