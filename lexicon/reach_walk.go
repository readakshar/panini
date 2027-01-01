// How many letters of a text can be the beginning of one word that the analysis reads: the walk over the index of
// reach.go. A piece of a token that shares more letters than that with the text is no word, whatever it ends in,
// and the lattice does not ask about it.
//
// The walk follows every way the analysis takes a word apart, and asks of each part only that the tables begin so:
// behind up to MAX_PREFIXES prefixes a word or stem of the tables with the endings of a noun after it, or a root
// with a formant, a personal ending, or a kṛt suffix and the endings of a noun. Where the analysis changes a letter
// that the tables do not show, the walk allows what the change can give at most: the vowel an upasarga swallowed,
// the grades of a reduplicated root, the final of an interrogative before -cit.

package lexicon

import "strings"

const MaxPrefixes = 4 // before a base: the negative, two upasargas, and the ā that one of them may hide

const PrefixLevels = 5 // none to MAX_PREFIXES of them

const ReachLetters = 60 // letters of a text that a walk looks at; no piece has more than MAX_PIECE_BYTES

const IndefiniteTail = 6 // a changed final of two letters and -cana

// One walk, in buffers the lexicon keeps.
type ReachWalk struct {
	Best      int                  // letters of the text that some word may begin with
	N         int                  // letters of the text that the walk looks at
	Stops     uint64               // bit per number of letters of the text after which a stem of the tables stops for its ending,
	Kstops    uint64               // or a kṛt suffix does, or a stem of the tables behind a prefix
	Nominal   uint64               // bit per place from which the endings of a noun were followed
	Finite    uint64               // the same for the endings of a finite verb,
	Krt       uint64               // for the kṛt suffixes,
	Formant   uint64               // and for the formants
	Seen      [PrefixLevels]uint64 // per number of prefixes: bit per place where a base was looked for behind so many
	Token     []byte               // the printed token walked last, how far it went and what was seen of it (token_reach)
	Reach     int
	TokenSeen Seen
	Other     []byte // a token in the other spelling of its nasals
	Plain     []byte // a text with its anusvāras before stops resolved (anusvara.go)
}

// Follows the strings of `class` from place `d` to where the last of them stops beginning so.
func (lx *Lexicon) reachRun(t string, d int, class uint64) {
	h := class
	i := d
	for i < lx.Walk.N {
		h = reachStep(h, t[i])
		if lx.reachPair(h) == 0 {
			break
		}
		i += 1
	}
	lx.Walk.Best = max(lx.Walk.Best, i)
}

func (lx *Lexicon) reachNominal(t string, d int) {
	if d >= lx.Walk.N || (lx.Walk.Nominal>>(uint64(d)))&1 == 1 {
		return
	}
	lx.Walk.Nominal = lx.Walk.Nominal | bit(d)
	lx.reachRun(t, d, NominalClass)
}

func (lx *Lexicon) reachFinite(t string, d int) {
	if d >= lx.Walk.N || (lx.Walk.Finite>>(uint64(d)))&1 == 1 {
		return
	}
	lx.Walk.Finite = lx.Walk.Finite | bit(d)
	lx.reachRun(t, d, FiniteClass)
}

// A kṛt suffix from place `d`, and the endings of a noun wherever it may stop.
func (lx *Lexicon) reachKrt(t string, d int) {
	if d >= lx.Walk.N || (lx.Walk.Krt>>(uint64(d)))&1 == 1 {
		return
	}
	lx.Walk.Krt = lx.Walk.Krt | bit(d)
	if lx.ReachBareKrt {
		lx.Walk.Kstops = lx.Walk.Kstops | bit(d)
		lx.reachNominal(t, d)
	}
	h := KrtClass
	i := d
	for i < lx.Walk.N {
		h = reachStep(h, t[i])
		pair := lx.reachPair(h)
		if pair == 0 {
			break
		}
		i += 1
		if pair&Stops != 0 {
			lx.Walk.Kstops = lx.Walk.Kstops | bit(i)
			lx.reachNominal(t, i)
		}
	}
	lx.Walk.Best = max(lx.Walk.Best, i)
}

// What follows a verbal stem that ends at place `d`: a personal ending, a kṛt suffix, or a formant and one of these.
func (lx *Lexicon) reachAfterRoot(t string, d int) {
	lx.reachFinite(t, d)
	lx.reachKrt(t, d)
	if d >= lx.Walk.N || (lx.Walk.Formant>>(uint64(d)))&1 == 1 {
		return
	}
	lx.Walk.Formant = lx.Walk.Formant | bit(d)
	h := FormantClass
	i := d
	for i < lx.Walk.N {
		h = reachStep(h, t[i])
		pair := lx.reachPair(h)
		if pair == 0 {
			break
		}
		i += 1
		if pair&Stops != 0 {
			lx.reachFinite(t, i)
			lx.reachKrt(t, i)
		}
	}
	lx.Walk.Best = max(lx.Walk.Best, i)
}

// A root stem from place `b`, behind the letter `v` when that is not 0.
func (lx *Lexicon) reachRoot(t string, b int, v byte) {
	h := RootClass
	i := b
	if v != 0 {
		h = reachStep(h, v)
		pair := lx.reachPair(h)
		if pair == 0 {
			return
		}
		if pair&Stops != 0 {
			lx.reachAfterRoot(t, i)
		}
	}
	for i < lx.Walk.N {
		h = reachStep(h, t[i])
		pair := lx.reachPair(h)
		if pair == 0 {
			break
		}
		i += 1
		if pair&Stops != 0 {
			lx.reachAfterRoot(t, i)
		}
	}
	lx.Walk.Best = max(lx.Walk.Best, i)
}

// The echo of the stem t[0..d] (echo.go): the a- that its final vowel ran into, the same letters again, and an
// ending.
func (lx *Lexicon) reachEcho(t string, d int) {
	n := lx.Walk.N
	if d < MinEchoBase || d >= n {
		return
	}
	at := 0
	if t[d] == 'A' {
		at = d + 1
	} else if d+1 < n && t[d+1] == 'a' && (t[d] == 'y' || t[d] == 'v') {
		at = d + 2
	} else {
		return
	}
	k := 0
	for k < d && at+k < n && t[at+k] == t[k] {
		k += 1
	}
	lx.Walk.Best = max(lx.Walk.Best, at+k)
	if k < d {
		return
	}
	// The vowel of the stem and no ending, or a case ending.
	lx.Walk.Best = max(lx.Walk.Best, min(n, at+d+1))
	lx.reachNominal(t, at+d)
}

// A word or stem of the tables from place `b`, behind the letter `v` when that is not 0, with what may follow a stem.
func (lx *Lexicon) reachBase(t string, b int, v byte) {
	n := lx.Walk.N
	h := BaseClass
	i := b
	if v != 0 {
		h = reachStep(h, v)
		pair := lx.reachPair(h)
		if pair == 0 {
			return
		}
		if pair&Stops != 0 {
			lx.Walk.Kstops = lx.Walk.Kstops | bit(i)
			lx.reachNominal(t, i)
		}
	}
	for i < n {
		h = reachStep(h, t[i])
		pair := lx.reachPair(h)
		if pair == 0 {
			break
		}
		i += 1
		if pair&Stops == 0 {
			continue
		}
		if b == 0 && v == 0 {
			lx.Walk.Stops = lx.Walk.Stops | bit(i)
		} else {
			lx.Walk.Kstops = lx.Walk.Kstops | bit(i)
		}
		lx.reachNominal(t, i)
		// The final a stem has before the next member (mano-, manaḥ-, tat-), and a taddhita after that.
		if i < n && (t[i] == 'o' || t[i] == 'H' || t[i] == 't') {
			lx.reachNominal(t, i+1)
		}
		if b == 0 && v == 0 {
			lx.reachEcho(t, i)
		}
	}
	lx.Walk.Best = max(lx.Walk.Best, i)
	// An indefinite is an interrogative, its final as sandhi leaves it, and -cit or -cana (reading_verbal.go).
	if b == 0 && v == 0 && t[0] == 'k' {
		lx.Walk.Best = max(lx.Walk.Best, min(n, i+IndefiniteTail))
	}
}

// The letter at place `k` of what begins at `b` behind `v`; 0 beyond the text.
func reachLetter(t string, b int, v byte, n int, k int) byte {
	if v != 0 {
		if k == 0 {
			return v
		}
		if b+k-1 < n {
			return t[b+k-1]
		} else {
			return 0
		}
	}
	if b+k < n {
		return t[b+k]
	} else {
		return 0
	}
}

// A reduplicated stem (tinanta.go, classify.go): a consonant, a vowel and the consonant that it repeats, or s- and
// the ṣ of the root, or the stop behind the sibilant of the root. The root may stand in a grade that no table has,
// so that only the length of such a word is known.
func (lx *Lexicon) reachReduplicated(t string, b int, v byte) {
	n := lx.Walk.N
	c0 := reachLetter(t, b, v, n, 0)
	c2 := reachLetter(t, b, v, n, 2)
	if c2 == 0 || !isSlpVowel(reachLetter(t, b, v, n, 1)) {
		return
	}
	behind := (c2 == 's' || c2 == 'S') && reduplicantOf(reachLetter(t, b, v, n, 3)) == c0
	if reduplicantOf(c2) != c0 && !(c0 == 's' && c2 == 'z') && !behind {
		return
	}
	var from int
	if v != 0 {
		from = b - 1
	} else {
		from = b
	}
	lx.Walk.Best = max(lx.Walk.Best, min(n, from+lx.ReachReduplicated))
}

// Everything that may begin at place `b` of `t` behind `level` prefixes. `v`: a vowel that the prefix before it
// swallowed, or the consonant its sandhi changed, which stands before t[b..]; 0 for none.
func (lx *Lexicon) reachFrom(t string, b int, v byte, level int) {
	n := lx.Walk.N
	if b > n {
		return
	}
	if v == 0 {
		lower := uint64(0)
		for l := 0; l < PrefixLevels; l++ {
			if l <= level {
				lower = lower | lx.Walk.Seen[l]
			}
		}
		if (lower>>(uint64(b)))&1 == 1 {
			return
		}
		if level <= MaxPrefixes {
			lx.Walk.Seen[level] = lx.Walk.Seen[level] | bit(b)
		}
	}
	lx.Walk.Best = max(lx.Walk.Best, b)
	first := reachLetter(t, b, v, n, 0)
	if first == 0 {
		return
	}
	// Once all of the text may begin a word there is no more to learn.
	lx.reachBase(t, b, v)
	if lx.Walk.Best >= n {
		return
	}
	lx.reachRoot(t, b, v)
	lx.reachReduplicated(t, b, v)
	if level > MaxPrefixes || lx.Walk.Best >= n {
		return
	}
	// The augment of the past (tinanta.go): a-, or the vowel it made with the first of the root.
	var rest int
	if v != 0 {
		rest = b
	} else {
		rest = b + 1
	}
	if first == 'a' {
		lx.reachFrom(t, rest, 0, MaxPrefixes+1)
	}
	var alts string
	if first == 'A' {
		alts = "aA"
	} else if first == 'E' {
		alts = "iIe"
	} else if first == 'O' {
		alts = "uUo"
	} else {
		alts = ""
	}
	for k := 0; k < len(alts); k++ {
		lx.reachFrom(t, rest, alts[k], MaxPrefixes+1)
	}
	if level == MaxPrefixes {
		return
	}
	// An upasarga in one of its sandhi shapes, and what it may have swallowed or changed.
	second := reachLetter(t, b, v, n, 1)
	// One begins with these two letters, or none does.
	some := (lx.UpaSecond[int(first)]>>(uint64(bits6(second))))&1 == 1
	for i := (func() int {
		if some {
			return lx.UpaLo[int(first)]
		} else {
			return 0
		}
	}()); i < (func() int {
		if some {
			return lx.UpaHi[int(first)]
		} else {
			return 0
		}
	}()); i++ {
		u := UpaSurfaces[i]
		if lx.Walk.Best >= n {
			return
		}
		if len(u) > 1 && u[1] != second {
			continue
		}
		var own string
		if v != 0 {
			own = u[1:]
		} else {
			own = u
		}
		if b+len(own) > n || !strings.HasPrefix(t[b:n], own) {
			continue
		}
		nb := b + len(own)
		lx.reachFrom(t, nb, 0, level+1)
		rs := UpaRestores[i]
		for k := 0; k < len(rs); k++ {
			if rs[k] != '+' {
				lx.reachFrom(t, nb, rs[k], level+1)
			}
		}
		if nb >= n {
			continue
		}
		last := u[len(u)-1]
		if t[nb] == 'D' && last == 'd' {
			lx.reachFrom(t, nb+1, 'h', MaxPrefixes)
		}
		if t[nb] == 'C' && last == 'c' {
			lx.reachFrom(t, nb+1, 'S', MaxPrefixes)
		}
		// The changes that satva.go undoes; that of ṣṭ- and ṣṭh- is of two letters, and no walk follows it.
		if t[nb] == 'R' {
			lx.reachFrom(t, nb+1, 'n', level+1)
		}
		var sat int
		if t[nb] == 'a' && nb+1 < n && t[nb+1] == 'z' {
			sat = nb + 1
		} else {
			sat = nb
		}
		if t[sat] == 'z' && causesSatva(u) {
			if sat+1 < n && (t[sat+1] == 'w' || t[sat+1] == 'W' || t[sat+1] == 'R') {
				lx.Walk.Best = n
				return
			}
			lx.reachFrom(t, sat+1, 's', MaxPrefixes)
		}
		if t[nb] == 'c' && nb+1 < n && t[nb+1] == 'C' {
			lx.reachFrom(t, nb+1, 0, level+1)
		}
	}
	if v != 0 || (lx.PrefixSecond[int(first)]>>(uint64(bits6(second))))&1 == 0 {
		return
	}
	// The negative and the prefixes of a nominal (derived.go, whole_word.go).
	for i := 0; i < len(NominalPrefixes); i++ {
		p := NominalPrefixes[i]
		if p[0] == first && b+len(p) <= n && strings.HasPrefix(t[b:n], p) {
			lx.reachFrom(t, b+len(p), 0, level+1)
		}
	}
}
