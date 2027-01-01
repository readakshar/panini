// The junctions of one token: every place where sandhi may have joined two padas or two members of a compound, with
// where the right part begins, the letter the junction restores before it, and the corpus prior of the junction.

package lattice

import (
	"slices"

	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/sandhi"
)

const Heads = 17 // letters a junction may restore before its right part, and none
const HeadLetters = "?aAiIuUfeEoOSstnh"

// Lattice holds the buffers of one token's parse, kept by the caller from token to token. The zero value is ready. It
// is not safe for use by several goroutines.
type Lattice struct {
	Vedic       bool   // the text is a Veda: its own words cost what the corpus says (lexicon.PadaPrior)
	Members     uint8  // the token is one word to be divided into the members of a compound: Members* (decode.go)
	Leaning     bool   // the second pass over a token: a word beside closed-class words is read as printed (lean.go)
	ClosedFirst bool   // the first pass came through a closed-class word that may begin the token so
	WholeKnown  bool   // the token reads as one word (decode.go)
	Bent        bool   // a decode that keeps another number of paths may find another cheapest one (decode.go)
	Crowded     bool   // the paths DecodeReadings kept may hide a rival of the best
	Held        []byte // the text whose junctions these are, and whether a final vowel of the Veda is among them (Load)
	HeldVedic   bool
	Flat        sandhi.FlatSplits
	Next        []int  // per junction: where its right part begins in the token
	Head        []byte // per junction: the letter restored before the right part, 0 if none
	Shared      []int  // per junction: letters of its left part that stand so in the token
	Order       []int  // the junctions by where their right parts begin (order)
	First       []int  // per place: where in `Order` the junctions begin whose right parts begin after it
	Least       []int  // per entry of `Order`: the least `Shared` from it on
	Arrived     []byte // per place and head: 1 where `Arrivals` holds what is known of it (arrive.go)
	Arrivals    []Arrival
	Late        []int   // the places and heads whose last piece is still to be read, for a verdict
	Reached     []byte  // per place: 1 where some path has come to (decode.go)
	Count       []uint8 // per state: paths kept (decode.go)
	Cost        []int   // per kept path: its cost
	From        []int   // the kept path it extends
	Via         []int   // the junction it came through
	Kind        []byte  // what its last piece was read as
	Steps       []int   // kept paths of one reading, last piece first (path.go)
	Other       []int
	Piece       []byte
	Scratch     []byte
	Tail        []byte
	Marks       []byte // per vowel of the printed token: its accent (phonetics.Accent*); empty where none is known. The caller's
	Accents     []byte // the same per letter of the token under parse (accent.go)
	Text        []byte // what stands after the place a path has come to, behind the letter restored there

	flatText string // Flat.Buf as it was when the token was loaded: the parts of its junctions are slices of it
}

// LeftAt is the left part of junction j of the loaded token.
func (lat *Lattice) LeftAt(j int) string {
	return lat.flatText[lat.Flat.Spans[j*4]:lat.Flat.Spans[j*4+1]]
}

// RightAt is the right part of junction j of the loaded token.
func (lat *Lattice) RightAt(j int) string {
	return lat.flatText[lat.Flat.Spans[j*4+2]:lat.Flat.Spans[j*4+3]]
}

// s with n entries, those it grows by set to v; it grows in place where it can.
func resize[T any](s []T, n int, v T) []T {
	have := len(s)
	if n <= have {
		return s[:n]
	}
	s = slices.Grow(s, n-have)[:n] // one allocation at most, not one for each doubling
	for i := have; i < n; i++ {
		s[i] = v
	}
	return s
}

// s with n entries, all zero.
func zeroed[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	s = s[:n]
	clear(s)
	return s
}

func headCode(c byte) int {
	for i := 1; i < Heads; i++ {
		if HeadLetters[i] == c {
			return i
		}
	}
	if c == 0 {
		return 0
	}
	return Heads - 1
}

func headLetter(code int) byte {
	if code == 0 {
		return 0
	}
	return HeadLetters[code]
}

func isVowel(c byte) bool {
	return lexicon.VowelJunction('a', c) >= 0
}

// The prior of a junction by the rule that undid it and the letters it restored: `x` ends the left part and `y`
// begins the right one.
func junctionCode(rule string, x, y byte) int {
	switch rule {
	case "savarna-dirgha", "guna", "guna-ar", "vrddhi":
		if v := lexicon.VowelJunction(x, y); v >= 0 {
			return v
		}
		return lexicon.JYan
	// The c that a short vowel takes before ch (6.1.73) is no letter of either part: the two meet as they are.
	case "samasa", "tuk-agama":
		return lexicon.JPlain
	case "visarga-kept":
		return lexicon.JVisargaKept
	case "yan":
		return lexicon.JYan
	case "ayadi":
		return lexicon.JAyadi
	case "purvarupa":
		return lexicon.JPurvarupa
	case "utva-purvarupa":
		return lexicon.JUtva
	case "hal-join-split", "namut":
		// A final n kept before a consonant is the plain join of a consonant and the next word.
		if !isVowel(y) {
			return lexicon.JCartva
		}
		if x == 'm' {
			return lexicon.JMVowel
		}
		return lexicon.JNVowel
	case "anunasika":
		return lexicon.JAnunasika
	case "scutva", "chatva":
		return lexicon.JScutva
	case "satva-veda":
		return lexicon.JPlain
	case "torli":
		return lexicon.JJastva
	case "r-lopa":
		return lexicon.JRutva
	case "jastva", "purvasavarna":
		if isVowel(y) {
			return lexicon.JJastvaVowel
		}
		return lexicon.JJastva
	case "cartva", "hal-join":
		return lexicon.JCartva
	case "anusvara", "rutva-sibilant", "parasavarna":
		return lexicon.JMCons
	case "rutva", "r-pada":
		return lexicon.JRutva
	default:
		return lexicon.JVisarga
	}
}

// Load lists the junctions of `w`; every later call on the lattice is about this `w`. The verdict, the parse and the
// readings of a token each load it, and a lattice that still holds it has nothing to do.
func (lat *Lattice) Load(w string) {
	vedic := lat.Vedic && lat.Members == MembersOff
	if len(w) > 0 && lat.HeldVedic == vedic && string(lat.Held) == w {
		return
	}
	lat.Held = append(lat.Held[:0], w...)
	lat.HeldVedic = vedic
	sandhi.GenerateJunctionsFlat(w, &lat.Flat)
	if vedic {
		sandhi.AddFinalVowelFlat(w, &lat.Flat)
		sandhi.AddVedaJunctionsFlat(w, &lat.Flat)
	}
	if lat.Members == MembersOff {
		sandhi.AddLostAvagrahaFlat(w, &lat.Flat)
	}
	lat.flatText = string(lat.Flat.Buf)
	lat.Next = lat.Next[:0]
	lat.Head = lat.Head[:0]
	lat.Shared = lat.Shared[:0]
	count := lat.Flat.Count()
	for i := 0; i < count; i++ {
		l := lat.LeftAt(i)
		r := lat.RightAt(i)
		at := len(w) - len(r)
		if at >= 0 && w[at] == r[0] {
			lat.Next = append(lat.Next, at)
			lat.Head = append(lat.Head, 0)
		} else {
			lat.Next = append(lat.Next, at+1)
			lat.Head = append(lat.Head, r[0])
		}
		// A junction changes the last letter or two of its left part at most.
		same := len(l)
		if same > len(w) || l[same-1] != w[same-1] {
			same--
		}
		if same >= len(l)-1 && same >= 1 && len(l) >= 2 && l[len(l)-2] != w[len(l)-2] {
			same = len(l) - 2
		}
		lat.Shared = append(lat.Shared, same)
	}
	lat.order(len(w))
}

// Orders the junctions of a token of `n` letters by where their right parts begin, those of one place as they were
// listed: a path that has come to a place takes the junctions after it and no other, and of two paths into one
// state that cost the same the one listed first still stands first.
func (lat *Lattice) order(n int) {
	count := len(lat.Next)
	lat.First = zeroed(lat.First, n+2)
	for j := 0; j < count; j++ {
		lat.First[max(0, lat.Next[j])+1]++
	}
	for p := 1; p < n+2; p++ {
		lat.First[p] += lat.First[p-1]
	}
	// First[p] is now where the junctions of place p begin; filling them in moves it on to those of the next.
	if len(lat.Order) < count {
		lat.Order = resize(lat.Order, count, 0)
	}
	for j := 0; j < count; j++ {
		p := max(0, lat.Next[j])
		lat.Order[lat.First[p]] = j
		lat.First[p]++
	}
	if len(lat.Least) <= count {
		lat.Least = resize(lat.Least, count+1, 0)
	}
	lat.Least[count] = NoLimit
	for q := count - 1; q >= 0; q-- {
		lat.Least[q] = min(lat.Least[q+1], lat.Shared[lat.Order[q]])
	}
}

// head + body[at..]: a slice of `body` where nothing was restored, else written to `buf` and copied from there. It is
// kept small enough to be inlined, so that the copy of a piece that goes no further stays on the caller's stack: the
// decoder makes one per junction.
func piece(buf *[]byte, head byte, body string, at int) string {
	if head != 0 {
		return string(restoredPiece(buf, head, body, at))
	}
	if at < len(body) {
		return body[at:]
	}
	return ""
}

//go:noinline
func restoredPiece(buf *[]byte, head byte, body string, at int) []byte {
	b := append((*buf)[:0], head)
	if at < len(body) {
		b = append(b, body[at:]...)
	}
	// A dental that became cerebral took the stop behind it along (8.4.41 ṣṭunā ṣṭuḥ): vi ṣṭhāḥ, of sthāḥ.
	if head == 's' && len(b) > 1 {
		switch b[1] {
		case 'w':
			b[1] = 't'
		case 'W':
			b[1] = 'T'
		case 'R':
			b[1] = 'n'
		}
	}
	*buf = b
	return b
}
