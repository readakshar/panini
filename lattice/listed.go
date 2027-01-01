// Fused phrases. The hand-written tables list some spellings that are two words or more in sandhi (śrībhagavānuvāca),
// and stems that were read off such spellings (caina from cainam, yasta from yaste, namasta from namaste). A whole
// token that rests on nothing better than such an entry is shown whole only while the lattice has no surer reading:
//
//   - a spelling that is only listed, which nothing reads, gives way to words and members each surer than a form that
//     only a table knows;
//   - a form of a stem that only the hand-written tables have gives way to words of the closed classes, and to those
//     alone: ca enam, yaḥ te, namaḥ te. Before a noun such a stem may be a true compound (tat-para, hari-ścandra);
//   - so does a word that only an analysis of its letters finds and the corpus never prints: eva asya, no gerundive.
//
// Either division must beat chance, have no other reading near it, and show its junctions in the letters: no long
// vowel that may as well be all of one word's (mānāpamānayoḥ is no mā + anapamānayoḥ, māsāṃ no mā + āsāṃ), and no n
// that stands before a consonant as it would inside a word (bhavānyā is no bhavān + yā). Whatever a corpus stem, a derivation, a verb or a closed class
// reads whole stays whole.

package lattice

import "github.com/readakshar/panini/lexicon"

// Whether nothing in the letters shows the junction before piece `k` of `path`.
func isUnmarked(path *Path, k int) bool {
	left := path.At(k - 1)
	c := left[len(left)-1]
	next := path.At(k)[0]
	if c == 'n' && path.Rules[k-1] == "hal-join-split" {
		return !isVowel(next)
	}
	return (c == 'A' || c == 'I' || c == 'U') && sameButLength(c, next)
}

// Whether every piece of `path` is as sure as a division that takes the place of a listed word must be. `closed`: only
// words of the closed classes will do.
func (lat *Lattice) isSurerDivision(lx *lexicon.Lexicon, path *Path, closed bool) bool {
	for i := 0; i < path.Count(); i++ {
		if i > 0 && isUnmarked(path, i) {
			return false
		}
		kind := path.Kinds[i]
		if closed {
			if kind != lexicon.KindParticle && kind != lexicon.KindPronoun {
				return false
			}
			continue
		}
		p := path.At(i)
		rd := lat.readFinal(lx, p, len(p), lexicon.NoSeen())
		own := min(rd.Pada, rd.Nominal)
		if kind == KindStem {
			own = rd.Stem
		}
		if own >= lexicon.CostTableForm {
			return false
		}
	}
	return true
}

// DecodeForReadings fills the states of the loaded token `w` for its readings, `k` paths in each: what Decode finds,
// a listed phrase behind the words it is made of.
func (lat *Lattice) DecodeForReadings(lx *lexicon.Lexicon, w string, k int) {
	lat.Decode(lx, w, k, NoBar)
	if lat.Members == MembersOff {
		lat.yieldListed(lx, w, k, lx.ReadToken(w, lat.Vedic, &lat.Scratch))
	}
}

// Puts the reading of the token `w` as one word that is listed or only analysed, `whole`, behind the division that is
// surer than it: where the cheapest division of the last state is such a one, the word goes MARGIN behind it.
func (lat *Lattice) yieldListed(lx *lexicon.Lexicon, w string, k int, whole lexicon.Reading) {
	st := lat.End(w)
	end := st * k
	n := int(lat.Count[st])
	if n < 2 || whole.Kind != lexicon.KindNominal {
		return
	}
	listed := whole.Pada == lexicon.CostListed
	guessed := whole.Tier == lexicon.Derived && whole.Pada > lexicon.CostGerund
	if !listed && !guessed && (whole.Tier != lexicon.Listed || whole.Pada > lexicon.CostListed) {
		return
	}
	one := 0
	for one < n && lat.Via[lat.From[end+one]] != ViaStart {
		one++
	}
	if one == n {
		return
	}
	best := 0
	if one == 0 {
		best = 1
	}
	if !beatsChance(lat.Cost[end+best], w) {
		return
	}
	var path Path
	lat.trace(end+best, &lat.Steps)
	lat.write(lx, w, k, &lat.Steps, &path)
	if !lat.isSurerDivision(lx, &path, !listed) {
		return
	}
	// Another reading as near to the division as ParseToken would abstain for (parse.go) leaves the word in its place.
	var rival Path
	for q := best + 1; q < n; q++ {
		gap := lat.Cost[end+q] - lat.Cost[end+best]
		if gap >= Margin {
			break
		}
		if q == one {
			continue
		}
		lat.trace(end+q, &lat.Other)
		if lat.sameReading(&lat.Steps, &lat.Other) {
			continue
		}
		lat.write(lx, w, k, &lat.Other, &rival)
		if gap < TwinMargin || !isTwin(&path, &rival) {
			return
		}
	}
	from := lat.From[end+one]
	cost := max(lat.Cost[end+one], lat.Cost[end+best]+Margin)
	for q := one + 1; q < n; q++ {
		lat.move(end+q, end+q-1)
	}
	lat.Count[st] = uint8(n - 1)
	lat.keep(k, st, cost, from, ViaEnd, whole.Kind)
}
