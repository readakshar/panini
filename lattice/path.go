// A path through the lattice as the pieces it reads, and the test of whether two paths are one reading.

package lattice

import "github.com/readakshar/panini/lexicon"

// Path is one path through the lattice.
type Path struct {
	Cost     int
	Buf      []byte // the pieces in SLP1, one after another
	Ends     []int
	Kinds    []byte   // per piece: KindStem, or the kind of pada (lexicon.Kind*)
	Sutras   []string // per piece: the junction after it, "" after the last
	Rules    []string
	Costs    []int  // per piece: what it and the junction after it add to the cost of the path
	Ats      []int  // per piece, while the lattice holds its token: where it begins there,
	Heads    []byte // the letter restored before it (0 if none),
	Vias     []int  // and the junction after it (ViaEnd after the last)
	Restored bool   // the last piece is the pausa form of what is printed (ity -> iti)
}

// Clear empties p, keeping its storage.
func (p *Path) Clear() {
	p.Cost = 0
	p.Buf = p.Buf[:0]
	p.Ends = p.Ends[:0]
	p.Kinds = p.Kinds[:0]
	p.Sutras = p.Sutras[:0]
	p.Rules = p.Rules[:0]
	p.Costs = p.Costs[:0]
	p.Ats = p.Ats[:0]
	p.Heads = p.Heads[:0]
	p.Vias = p.Vias[:0]
	p.Restored = false
}

// Count is the number of pieces.
func (p *Path) Count() int {
	return len(p.Ends)
}

// At is piece i in SLP1.
func (p *Path) At(i int) string {
	a := 0
	if i > 0 {
		a = p.Ends[i-1]
	}
	return string(p.Buf[a:p.Ends[i]])
}

func (p *Path) push(piece string, kind byte, sutra, rule string, cost int) {
	p.Costs = append(p.Costs, cost)
	p.Buf = append(p.Buf, piece...)
	p.Ends = append(p.Ends, len(p.Buf))
	p.Kinds = append(p.Kinds, kind)
	p.Sutras = append(p.Sutras, sutra)
	p.Rules = append(p.Rules, rule)
}

func (p *Path) pushFrom(src *Path, i int) {
	p.push(src.At(i), src.Kinds[i], src.Sutras[i], src.Rules[i], src.Costs[i])
	p.place(src.Ats[i], src.Heads[i], src.Vias[i])
}

// Pushes the two words of the echo `word` (lexicon/echo.go), whose second begins at `at`: the stem, and its
// negation as what the echo was, before the junction that stood after it.
func (p *Path) pushEcho(word string, at int, kind byte, sutra, rule string, cost int, buf *[]byte) {
	long := word[at-1] == 'A'
	lexicon.EchoStem(word, at, buf)
	if long {
		p.push(string(*buf), KindStem, "6.1.101", "savarna-dirgha", 0)
	} else {
		p.push(string(*buf), KindStem, "6.1.77", "yan", 0)
	}
	p.place(0, 0, ViaStart)
	*buf = append((*buf)[:0], 'a')
	*buf = append(*buf, word[at:]...)
	p.push(string(*buf), kind, sutra, rule, cost)
	p.place(0, 0, ViaStart)
}

func (p *Path) place(at int, head byte, via int) {
	p.Ats = append(p.Ats, at)
	p.Heads = append(p.Heads, head)
	p.Vias = append(p.Vias, via)
}

// CopyFrom makes p a copy of src.
func (p *Path) CopyFrom(src *Path) {
	p.Clear()
	p.Cost = src.Cost
	p.Restored = src.Restored
	for i := 0; i < src.Count(); i++ {
		p.pushFrom(src, i)
	}
}

// The kept paths that kept path `entry` extends, the last piece first.
func (lat *Lattice) trace(entry int, steps *[]int) {
	s := (*steps)[:0]
	for e := entry; lat.Via[e] != ViaStart; e = lat.From[e] {
		s = append(s, e)
	}
	*steps = s
}

// Writes the pieces of the traced path `steps` of the loaded token `w`, decoded with `k` paths a state.
func (lat *Lattice) write(lx *lexicon.Lexicon, w string, k int, steps *[]int, out *Path) {
	out.Clear()
	if len(*steps) == 0 {
		return
	}
	out.Cost = lat.Cost[(*steps)[0]]
	for i := len(*steps) - 1; i >= 0; i-- {
		e := (*steps)[i]
		source := lat.From[e] / k / 2
		at := source / Heads
		head := headLetter(source % Heads)
		j := lat.Via[e]
		step := lat.Cost[e] - lat.Cost[lat.From[e]]
		if j != ViaEnd {
			out.push(piece(&lat.Piece, head, lat.LeftAt(j), at), lat.Kind[e], lat.Flat.Sutras[j], lat.Flat.Rules[j], step)
			out.place(at, head, j)
			continue
		}
		out.push(lat.lastText(lx, piece(&lat.Piece, head, w, at), &out.Restored), lat.Kind[e], "", "", step)
		out.place(at, head, j)
	}
}

// The last piece of a token as it is shown. A final that sandhi with the next word made stays as printed when it
// can end a word (-o), and gives way to its pausa form when it cannot (ity, tatas); `restored` says which.
func (lat *Lattice) lastText(lx *lexicon.Lexicon, printed string, restored *bool) string {
	lat.readFinal(lx, printed, len(printed), lexicon.NoSeen())
	*restored = len(lat.Tail) > 0 && !isVowel(printed[len(printed)-1])
	if *restored {
		return string(lat.Tail)
	}
	return printed
}

// Where junction `j` stands in the token, whatever letters it restores on either side.
func (lat *Lattice) site(j int) int {
	if lat.Head[j] != 0 {
		return lat.Next[j] - 1
	}
	return lat.Next[j]
}

// Whether a boundary of one path that the other lacks is inside a compound: the piece before it is a stem.
func (lat *Lattice) isInner(e int) bool {
	return lat.Kind[e] == KindStem
}

// Whether two traced paths are one reading: they agree on every boundary between padas, and one of them only divides
// compounds that the other reads whole (parama + ātmā beside paramātmā). Two paths that cut the same letters into
// different words, or one compound into different members, are two readings.
func (lat *Lattice) sameReading(a, b *[]int) bool {
	i := len(*a)
	j := len(*b)
	aMore := false
	bMore := false
	for i > 0 || j > 0 {
		ja, jb := ViaEnd, ViaEnd
		if i > 0 {
			ja = lat.Via[(*a)[i-1]]
		}
		if j > 0 {
			jb = lat.Via[(*b)[j-1]]
		}
		if ja == jb {
			i--
			j--
			continue
		}
		sa, sb := 1<<30, 1<<30
		if ja != ViaEnd {
			sa = lat.site(ja)
		}
		if jb != ViaEnd {
			sb = lat.site(jb)
		}
		if sa == sb {
			return false
		}
		if sa < sb {
			if !lat.isInner((*a)[i-1]) {
				return false
			}
			aMore = true
			i--
		} else {
			if !lat.isInner((*b)[j-1]) {
				return false
			}
			bMore = true
			j--
		}
	}
	return !(aMore && bMore)
}
