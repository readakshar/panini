// The avyayībhāva of prati, anu and yathā (2.1.6 avyayaṃ vibhakti-, yathārthe): the noun closes it in -am (2.4.83 nāvyayībhāvād
// ato 'm tv apañcamyāḥ) and the whole is an adverb: pratikṣaṇam, anudinam, yathāśāstram.

package lexicon

import "strings"

const MinAvyayibhavaNoun = 4

func (lx *Lexicon) IsAvyayibhava(p string) bool {
	n := len(p)
	if n < 8 || p[n-2] != 'a' || (p[n-1] != 'm' && p[n-1] != 'M') {
		return false
	}
	k := 0
	if strings.HasPrefix(p, "yaTA") {
		k = 4
	} else if strings.HasPrefix(p, "prati") {
		k = 5
	} else if strings.HasPrefix(p, "anu") {
		k = 3
	}
	return k > 0 && lx.ClosesAvyayibhava(p[k:])
}

// Whether `rest` is a noun in -am that closes such an adverb.
func (lx *Lexicon) ClosesAvyayibhava(rest string) bool {
	n := len(rest)
	if n <= MinAvyayibhavaNoun || rest[n-2] != 'a' || (rest[n-1] != 'm' && rest[n-1] != 'M') || !isSlpCons(rest[0]) {
		return false
	}
	rank := lx.StemRank(rest[0 : n-1])
	return rank >= 0 && rank < lx.MemberCount
}
