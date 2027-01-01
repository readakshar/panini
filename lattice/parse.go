// Package lattice is the one parse of a printed token. Its junctions (junctions.go) and the typed readings of its
// pieces (lexicon/reading.go) make a lattice; the decoder (decode.go) finds its cheapest paths. A token is
// verified when a path of grammatical pieces covers every letter of it, and its padaccheda is the cheapest such
// path: the verdict and the division are two views of the same parse and cannot disagree.
package lattice

import "github.com/readakshar/panini/lexicon"

const Margin = 25     // tenths of a nat by which the best reading must beat the next one to be shown
const TwinMargin = 12 // the same against a reading that differs only in the length of a restored vowel
const NoRival = 9999
const NoBand = -1 // no readings beside the parse

// A division proves a token only when it costs less than letters put together by chance would: so much for a token,
// and so much more for each of its letters. Short tokens divide into two short words too easily (dadhānoti is
// no dadhāna + uti), and a path of many weak pieces is no better than none.
const ChanceBase = 76
const ChancePerLetter = 27
const MaxDepth = 3 // compounds inside compounds that are divided

// Parse is what ParseToken tells of a token. The zero value is ready.
type Parse struct {
	Verified  bool // a path of grammatical pieces covers every letter
	Confident bool // and no other reading comes within MARGIN of it
	Margin    int  // cost of the best competing reading above that of the best; NoRival when nothing competes
	Best      Path
	Second    Path // the best competing reading, empty when there is none
	Whole     Path // the best path before its compounds were divided; of an unverified token, the path that
	// did not beat chance, if it has one
	Members Path // one more path: a rival under comparison, the members of one word
	Word    []byte
	Verdict int      // what IsGrammatical says of the token, 1 or 0, where the decode of the parse tells it; else -1
	Kept    int      // paths a state kept in the decode it was read from, 0 where there was none
	Rs      Readings // of ParseWithReadings
}

// Clear empties p (but not p.Rs).
func (p *Parse) Clear() {
	p.Kept = 0
	p.Verdict = -1
	p.Verified = false
	p.Confident = false
	p.Margin = 0
	p.Best.Clear()
	p.Second.Clear()
	p.Whole.Clear()
}

func beatsChance(cost int, w string) bool {
	return cost <= ChanceBase+ChancePerLetter*len(w)
}

// Two vowels that stand beside each other are a junction in the Veda alone (sandhi/veda.go).
func mayDivide(w string, vedic bool) bool {
	return len(w) >= 4 && len(w) <= lexicon.MaxSegmentBytes && (vedic || !lexicon.HasHiatus(w))
}

// IsGrammatical reports whether `w` has a grammatical parse: it is one word, or a path of words and compound members
// covers it. The verdict of ParseToken without the paths, for the dialect lat.Vedic.
func IsGrammatical(lx *lexicon.Lexicon, w string, lat *Lattice) bool {
	if len(w) == 0 || len(w) > lexicon.MaxSegmentBytes {
		return false
	}
	if lat.Vedic {
		lx.LoadVeda()
	}
	if lx.IsTokenWord(w, lat.Vedic, &lat.Scratch) {
		return true
	}
	if mayDivide(w, lat.Vedic) {
		lat.Load(w)
		lat.Decode(lx, w, 1, ChanceBase+ChancePerLetter*len(w))
		end := lat.End(w)
		if lat.Count[end] > 0 && beatsChance(lat.Cost[end], w) {
			lx.ForgetToken()
			return true
		}
	}
	return lx.IsTokenOtherwise(w, lat.Vedic, &lat.Scratch)
}

func sameButLength(x, y byte) bool {
	return x == y || (x == 'a' && y == 'A') || (x == 'A' && y == 'a') || (x == 'i' && y == 'I') || (x == 'I' && y == 'i') || (x == 'u' && y == 'U') || (x == 'U' && y == 'u')
}

// Whether two paths cut the token at the same places into the same pieces but for the length of a vowel that a
// junction restored at the edge of a piece (na + akṛtena beside na + ākṛtena): one division, read two ways.
func isTwin(a, b *Path) bool {
	if a.Count() != b.Count() {
		return false
	}
	for i := 0; i < a.Count(); i++ {
		x := a.At(i)
		y := b.At(i)
		if len(x) != len(y) || !sameButLength(x[0], y[0]) || !sameButLength(x[len(x)-1], y[len(y)-1]) {
			return false
		}
		if len(x) > 2 && x[1:len(x)-1] != y[1:len(y)-1] {
			return false
		}
	}
	return true
}

// Whether the vowel that begins piece `k` of `path` is one the token does not show: the stem before it ends in the
// same vowel long by itself, and the piece may as well begin after it (vidyādhara is no vidyā + adhara, where
// himācala must be hima + acala).
func hidesVowel(path *Path, k int) bool {
	left := path.At(k - 1)
	c := left[len(left)-1]
	return path.Heads[k] != 0 && (c == 'A' || c == 'I' || c == 'U') && sameButLength(c, path.Heads[k])
}

// The members of the one word `word` into out.Members, as the cheapest path of stems and a last member that is a
// declined nominal, or with `ofStem` a stem too; false when the word has none, or when another division of it
// comes within MARGIN of that one (vidyādharān is vidyā + dharān as well as vidyā + adharān). A word that only the
// tables have (`tier` Listed) divides only into stems the corpus has and a last member that is more than a listed
// spelling, none of them less sure than the word, which costs `own`, is by itself (prabhāvaḥ is no prabhā + avaḥ),
// and at junctions the token shows.
func findMembers(lx *lexicon.Lexicon, word string, ofStem bool, tier byte, own int, lat *Lattice, out *Parse) bool {
	if !mayDivide(word, false) {
		return false
	}
	lat.Members = MembersOfWord
	if ofStem {
		lat.Members = MembersOfStem
	}
	lat.Load(word)
	kept := lat.DecodeReadings(lx, word)
	end := lat.End(word) * kept
	found := int(lat.Count[lat.End(word)])
	clearly := found > 0 && !lat.Crowded
	if found > 0 {
		lat.trace(end, &lat.Steps)
		lat.write(lx, word, kept, &lat.Steps, &out.Members)
	}
	for q := 1; q < found; q++ {
		lat.trace(end+q, &lat.Other)
		if !lat.sameReading(&lat.Steps, &lat.Other) && lat.Cost[end+q]-lat.Cost[end] < Margin {
			clearly = false
		}
	}
	lat.Members = MembersOff
	// A stem and its suffix are no two members.
	last := out.Members.Count() - 1
	if !clearly || lexicon.IsSuffixForm(out.Members.At(last)) {
		return false
	}
	if tier == lexicon.Compound {
		return true
	}
	for k := 0; k < last; k++ {
		if lx.ReadPiece(out.Members.At(k), lat.Vedic, &lat.Scratch).Stem >= min(own, lexicon.CostTableForm) {
			return false
		}
	}
	for k := 1; k < last+1; k++ {
		if hidesVowel(&out.Members, k) {
			return false
		}
	}
	rd := lx.ReadPiece(out.Members.At(last), lat.Vedic, &lat.Scratch)
	if rd.Kind == lexicon.KindPronoun {
		return false // bhavānyā is no bhava + anyā
	}
	return rd.Nominal <= own && rd.Nominal < lexicon.CostListed
}

// Divides the compounds among the pieces of the best path into their members: a form of a stem that the corpus has
// as a compound of two more frequent stems (paramātmā), and a word that only the tables have when it is made of
// surer ones. A word that a derivation gives (a participle under its upasargas, a taddhita) is never divided. The
// members are a second parse of the one word by the same lattice. Returns whether any word was divided: a member
// may be a compound in its turn (sarvabhūta-hite).
func divideCompounds(lx *lexicon.Lexicon, lat *Lattice, out *Parse) bool {
	divided := false
	out.Whole.CopyFrom(&out.Best)
	out.Best.Clear()
	out.Best.Cost = out.Whole.Cost
	out.Best.Restored = out.Whole.Restored
	for i := 0; i < out.Whole.Count(); i++ {
		word := out.Whole.At(i)
		out.Word = append(out.Word[:0], word...)
		kind := out.Whole.Kinds[i]
		tier := lexicon.Sure
		own := lexicon.NoCost
		echo := -1
		if kind == KindStem || kind == lexicon.KindNominal {
			echo = lx.EchoAt(word)
		}
		if echo >= 0 {
			out.Best.pushEcho(word, echo, kind, out.Whole.Sutras[i], out.Whole.Rules[i], out.Whole.Costs[i], &lat.Piece)
			divided = true
			continue
		}
		if kind == KindStem {
			if lx.IsCompoundStem(lx.MemberRank(word, &lat.Scratch)) {
				tier = lexicon.Compound
			}
		} else if kind == lexicon.KindNominal {
			rd := lx.ReadPiece(word, lat.Vedic, &lat.Scratch)
			if rd.Nominal < lexicon.NoCost {
				tier = rd.Tier
				own = rd.Nominal
			} else if rd.Kind == lexicon.KindNominal && rd.Pada == lexicon.CostListed {
				tier = lexicon.Listed // a spelling the tables list, of no known kind
				own = rd.Pada
			}
		}
		if tier == lexicon.Sure || tier == lexicon.Derived || !findMembers(lx, word, kind == KindStem, tier, own, lat, out) {
			out.Best.pushFrom(&out.Whole, i)
			continue
		}
		divided = true
		for k := 0; k < out.Members.Count(); k++ {
			out.Best.pushFrom(&out.Members, k)
		}
		// The last member is what the word was, and the junction after it stays.
		last := out.Best.Count() - 1
		out.Best.Kinds[last] = kind
		out.Best.Sutras[last] = out.Whole.Sutras[i]
		out.Best.Rules[last] = out.Whole.Rules[i]
	}
	return divided
}

// ParseToken parses the SLP1 token `w`: the verdict, the best path, the best path of another reading, and the margin
// between them. `vedic`: the text is a Veda, whose own words are as frequent as the corpus has them.
func ParseToken(lx *lexicon.Lexicon, w string, vedic bool, lat *Lattice, out *Parse) {
	parseToken(lx, w, vedic, NoBand, lat, out)
}

// ParseWithReadings is ParseToken, and where a rival comes within `band` of the best path, or no path proves the
// token, what TokenReadings gives of it at the width MaxKept, in out.Rs: read off the decode of the parse, so that
// nothing is decoded twice.
func ParseWithReadings(lx *lexicon.Lexicon, w string, vedic bool, band int, lat *Lattice, out *Parse) {
	out.Rs.Clear()
	parseToken(lx, w, vedic, band, lat, out)
}

func parseToken(lx *lexicon.Lexicon, w string, vedic bool, band int, lat *Lattice, out *Parse) {
	out.Clear()
	lat.Vedic = vedic
	if vedic {
		lx.LoadVeda()
	}
	lat.WholeKnown = false
	if len(w) == 0 || len(w) > lexicon.MaxSegmentBytes {
		return
	}
	if !mayDivide(w, vedic) {
		if lx.ReadToken(w, vedic, &lat.Scratch).Pada >= lexicon.NoCost {
			return
		}
		out.Verified = true
		out.Confident = true
		out.Margin = NoRival
		// A short word is shown in pausa as a longer one is (apy -> api).
		restored := false
		text := w
		if len(w) < 4 {
			text = lat.lastText(lx, w, &restored)
		}
		out.Best.push(text, lexicon.KindNominal, "", "", 0)
		out.Best.place(0, 0, ViaEnd)
		out.Best.Restored = restored
		return
	}
	lat.Load(w)
	lat.DecodeForReadings(lx, w, MaxKept)
	// The token is grammatical when it reads as one word, and else when a path proves it.
	proved := lat.Count[lat.End(w)] > 0 && beatsChance(lat.Cost[lat.End(w)*MaxKept], w)
	if lx.ReadToken(w, vedic, &lat.Scratch).Pada < lexicon.NoCost {
		out.Verdict = 1
	} else if !lat.Bent {
		out.Verdict = 0
		if proved {
			out.Verdict = 1
		}
	}
	kept := MaxWidened
	if lat.spreadMarks(w) {
		// The accents weigh the readings that the letters allow: more of them are kept for that.
		lat.DecodeForReadings(lx, w, kept)
		lat.weighAccents(lx, w, kept)
		lat.Crowded = false
		if band >= 0 {
			lat.ReadReadings(w, kept, band, MaxKept, &out.Rs)
		}
	} else {
		if band >= 0 && lat.isCrowded(w, MaxKept) {
			lat.ReadReadings(w, MaxKept, band, MaxReadings, &out.Rs)
		}
		kept = lat.widen(lx, w)
	}
	end := lat.End(w) * kept
	found := int(lat.Count[lat.End(w)])
	if found == 0 {
		return
	}
	out.Kept = kept
	lat.trace(end, &lat.Steps)
	lat.write(lx, w, kept, &lat.Steps, &out.Whole)
	// A division that does not beat chance proves nothing: the token stands as one word if it reads as one.
	proven := proved || out.Whole.Count() == 1 || beatsChance(lat.Cost[end], w)
	if !proven && lx.ReadToken(w, vedic, &lat.Scratch).Pada >= lexicon.NoCost {
		if band >= 0 && kept == MaxKept {
			lat.ReadReadings(w, kept, band, MaxReadings, &out.Rs)
		}
		return
	}
	out.Verified = true
	out.Confident = proven && !lat.Crowded
	out.Margin = NoRival
	for q := 1; q < found; q++ {
		lat.trace(end+q, &lat.Other)
		if lat.sameReading(&lat.Steps, &lat.Other) {
			continue
		}
		gap := lat.Cost[end+q] - lat.Cost[end]
		lat.write(lx, w, kept, &lat.Other, &out.Members)
		if out.Second.Count() == 0 {
			out.Second.CopyFrom(&out.Members)
			out.Margin = gap
		}
		margin := Margin
		if isTwin(&out.Whole, &out.Members) {
			margin = TwinMargin
		}
		if gap < margin {
			out.Confident = false
		}
	}
	if kept == MaxKept && out.Margin <= band {
		lat.ReadReadings(w, kept, band, MaxReadings, &out.Rs)
	}
	lat.joinKnown(lx, w, &out.Whole, &out.Best)
	// Last, for it loads the lattice with the words of the best path.
	if out.Confident {
		divideAll(lx, lat, out)
	}
}

func divideAll(lx *lexicon.Lexicon, lat *Lattice, out *Parse) {
	for depth := 0; depth < MaxDepth && divideCompounds(lx, lat, out); depth++ {
	}
}

// ShowBest leaves in out.Best the best path of a verified token as ParseToken shows one that it is sure of, whether
// or not it was.
func ShowBest(lx *lexicon.Lexicon, lat *Lattice, out *Parse) {
	if !out.Confident {
		divideAll(lx, lat, out)
	}
}
