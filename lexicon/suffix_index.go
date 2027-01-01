// Entries of an ending table by the last two letters of a word, so that a lookup visits only the endings the
// word can have.

package lexicon

import "strings"

type SuffixIndex struct {
	Ids     []int
	From    []int    // per pair of letters: its first place in ids, plus the end of the last pair
	Lengths []uint64 // and a bit per length of its entries
}

// `tbl` is sorted by the last letter of its entries.
func (x *SuffixIndex) Build(tbl []string) {
	for last := 64; last < 128; last++ {
		lo := 0
		for lo < len(tbl) && (int(tbl[lo][len(tbl[lo])-1])) != last {
			lo += 1
		}
		hi := lo
		for hi < len(tbl) && (int(tbl[hi][len(tbl[hi])-1])) == last {
			hi += 1
		}
		for second := 64; second < 128; second++ {
			x.From = append(x.From, len(x.Ids))
			lengths := uint64(0)
			for i := lo; i < hi; i++ {
				e := tbl[i]
				if len(e) > 1 && (int(e[len(e)-2])) != second {
					continue
				}
				x.Ids = append(x.Ids, i)
				lengths = lengths | bit(len(e))
			}
			x.Lengths = append(x.Lengths, lengths)
		}
	}
	x.From = append(x.From, len(x.Ids))
}

// Range of ids for `w`, of two letters or more. An entry of one or two letters is a suffix of `w`; a longer
// one is still to be compared.
func (x *SuffixIndex) Range(w string) (int, int) {
	at := bits6(w[len(w)-1])*64 + bits6(w[len(w)-2])
	return x.From[at], x.From[at+1]
}

// Whether an entry that `w`, of two letters or more, may end in begins where a stem stops (`stops`: Seen).
func (x *SuffixIndex) MayEnd(w string, stops uint64) bool {
	if stops == NoStops {
		return true
	}
	rest := x.Lengths[bits6(w[len(w)-1])*64+bits6(w[len(w)-2])]
	at := len(w)
	for rest != 0 && at >= 0 {
		if rest&1 == 1 && stopsAt(stops, at) {
			return true
		}
		rest = rest >> 1
		at -= 1
	}
	return false
}

func endsAs(w string, e string) bool {
	return len(e) <= 2 || strings.HasSuffix(w, e)
}

// A set of last-letter pairs: per last letter, a bit per letter before it. A spelling whose last two letters no
// entry of a table ends in ends in none of its entries.
func noteTail(tails *[]uint64, e string) {
	if len(*tails) == 0 {
		*tails = resize(*tails, 64, 0)
	}
	at := bits6(e[len(e)-1])
	var before uint64
	if len(e) < 2 {
		before = 0xFFFFFFFFFFFFFFFF
	} else {
		before = (uint64(1)) << (uint64(bits6(e[len(e)-2])))
	}
	(*tails)[at] = (*tails)[at] | before
}

func noteTails(tails *[]uint64, tbl []string) {
	for i := 0; i < len(tbl); i++ {
		noteTail(tails, tbl[i])
	}
}

// Whether `w`, of two letters or more, ends as some entry noted in `tails` does.
func hasTail(tails *[]uint64, w string) bool {
	return ((*tails)[bits6(w[len(w)-1])]>>(uint64(bits6(w[len(w)-2]))))&1 == 1
}
