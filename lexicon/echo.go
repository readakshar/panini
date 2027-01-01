// A word and its negation as one dvandva (kāryākārye, priyāpriyaḥ, lābhālābhau, siddhyasiddhyoḥ): a stem, the
// privative a- run into its final vowel, and the stem again in its form. Letters do not fall into that shape by
// chance, so the stem itself is all the evidence the negation needs.

package lexicon

import "strings"

const MinEchoBase = 3 // letters of the stem before its final vowel

// Whether `tail` is a case ending of a stem in the vowel `fin`, or that vowel and no ending.
func (lx *Lexicon) isEndingOf(word string, tail string, fin byte) bool {
	if len(tail) == 1 && tail[0] == fin {
		return true
	}
	from, to := lx.Sup.Range(word)
	for k := from; k < to; k++ {
		i := lx.Sup.Ids[k]
		if len(SupFinals[i]) == 1 && SupFinals[i][0] == fin && SupEnds[i] == tail {
			return true
		}
	}
	return false
}

// Where the second word of the echo `p` begins after its a- (the kārye of kāryākārye), or -1 when `p` is none.
// What stands before the junction, with the vowel it swallowed, must be a stem the corpus inflects, and what
// stands after the a- a form of that same stem (kalākalāpa is no kala + akalāpa).
func (lx *Lexicon) EchoAt(p string) int {
	k := MinEchoBase
	for 2*k+2 <= len(p) {
		long := p[k] == 'A'
		glide := p[k+1] == 'a' && (p[k] == 'y' || p[k] == 'v')
		at := k + (func() int {
			if long {
				return 1
			} else {
				return 2
			}
		}())
		if (long || glide) && !isSlpVowel(p[k-1]) && len(p) > at+k && strings.HasPrefix(p[at:], p[0:k]) {
			var fin byte
			if long {
				fin = 'a'
			} else if p[k] == 'y' {
				fin = 'i'
			} else {
				fin = 'u'
			}
			var stem []byte
			stem = append(stem, p[0:k]...)
			stem = append(stem, fin)
			known := lx.IsMemberStem(string(stem)) || lx.TableStemPrior(string(stem), true) != NoPrior
			if known && lx.isEndingOf(p, p[at+k:], fin) {
				return at
			}
		}
		k += 1
	}
	return -1
}

// Reads the echo `p` into r.nominal and r.stem: it costs what its second word does, read as a printed word is.
func (lx *Lexicon) readEcho(p string, vedic bool, scratch *[]byte, r *Reading) {
	at := lx.EchoAt(p)
	if at < 0 {
		return
	}
	rd := lx.read(p[at:], vedic, true, NoSeen(), scratch)
	if rd.Nominal+CostForm < r.Nominal {
		r.Nominal = rd.Nominal + CostForm
		r.Tier = Compound
	}
	if rd.Stem+CostForm < r.Stem {
		r.Stem = rd.Stem + CostForm
	}
}

// The first word of the echo `p` whose second begins at `at`, as its stem, into `out`.
func EchoStem(p string, at int, out *[]byte) {
	long := p[at-1] == 'A'
	var k int
	if long {
		k = at - 1
	} else {
		k = at - 2
	}
	*out = (*out)[:0]
	*out = append(*out, p[0:k]...)
	*out = append(*out, func() byte {
		if long {
			return 'a'
		} else if p[k] == 'y' {
			return 'i'
		} else {
			return 'u'
		}
	}())
}
