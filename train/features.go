package train

// The reranker's feature extractor: a reading of a token, in its context, to integer
// features hashed into a weight table. The trainer uses this file, and embeds it so that
// export.go writes it unchanged into the exported scorers, with letters.go: both compute the
// same features.
// What becomes of a feature is for put to say: the trainer lists them (sink.go), and an
// exported scorer adds their weights up.

const (
	MaxPieces = 12
	TierA0    = 0
	TierS     = 1
	// PriorBytes is tier S's table of piece and piece-pair frequencies: a 4-bit log2 count
	// per slot.
	PriorBytes = 32768
)

// Context is what surrounds the token, and what the analyzer said of its readings as a list.
type Context struct {
	Surface  string
	Prev     string // the word before, "" if there is none
	Next     string // the word after, "" if there is none
	AtStart  bool   // the first word of the verse, or after a danda
	AtEnd    bool   // the last word of the verse, or before a danda
	Readings int    // how many readings the analyzer gave
	Gap2     int    // the cost of the second reading less that of the first
	Pieces1  int    // the pieces of the first reading
}

// Reading is one reading, as the analyzer shows it. Rank counts from 1; Kinds has a letter
// per piece.
type Reading struct {
	Rank   int
	Cost   int
	Gap    int
	Kinds  string
	Pieces []string
}

// PreparedContext is what the features need of the words of a context, the same for every
// reading of the token.
type PreparedContext struct {
	Before Shape
	After  Shape
	Head   uint64 // of the first three letters and signs of the token,
	Tail   uint64 // and of the last three
}

func PrepareContext(x *Context) PreparedContext {
	return PreparedContext{
		Before: shape(x.Prev),
		After:  shape(x.Next),
		Head:   TextHash(head(x.Surface, 3)),
		Tail:   TextHash(tail(x.Surface, 3)),
	}
}

// The slot of feature h in a table of so many weights.
func slot(h, slots uint64) int {
	return int((mix(h, 0x5bd1e995) >> 16) % slots)
}

// Feature a, b, c, d of template t.
func add(f *Features, t, a, b, c, d int) {
	h := mix(mix(mix(mix(mix(17, uint64(t)), uint64(a)), uint64(b)), uint64(c)), uint64(d))
	put(f, h, 1)
}

// Feature (text hash a, b, c) of template t.
func addText(f *Features, t int, a, b uint64, c int) {
	put(f, mix(mix(mix(mix(29, uint64(t)), a), b), uint64(c)), 1)
}

func PairHash(a, b uint64) uint64 {
	return mix(mix(0x7f4a7c15, a), b)
}

// PriorSlot is the slot of h in the frequency table.
func PriorSlot(h uint64) int {
	return int(mix(h, 0x2545F491)>>20) & (2*PriorBytes - 1)
}

// PriorAt is the count there.
func PriorAt(prior []int8, h uint64) int {
	k := PriorSlot(h)
	return int(prior[k/2]) >> (k % 2 * 4) & 15
}

func bucket(v int) int {
	c := max(v, 0)
	if c < 32 {
		return (c + 7) / 8
	}
	return min(5+(c-32)/24, 9)
}

func flag01(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Extract gives the features of reading r, one by one to put. c is PrepareContext of x.
func Extract(tier int, prior []int8, x *Context, c *PreparedContext, r *Reading, f *Features) {
	np := min(len(r.Pieces), MaxPieces)
	if np == 0 || len(r.Kinds) < np {
		return
	}
	var shapes [MaxPieces]Shape
	syl, shortest, longest, shorts := 0, 99, 0, 0
	for i := range np {
		shapes[i] = shape(r.Pieces[i])
		syl += shapes[i].Syl
		shortest = min(shortest, shapes[i].Letters)
		longest = max(longest, shapes[i].Letters)
		shorts += flag01(shapes[i].Letters <= 2)
	}
	first := int(r.Kinds[0])
	last := int(r.Kinds[np-1])
	end := shapes[np-1].Last

	// The analyzer's own judgment.
	if r.Rank == 1 {
		add(f, 1, 0, 0, 0, 0)
		add(f, 2, min(x.Readings, 5), 0, 0, 0)
		add(f, 3, bucket(x.Gap2), 0, 0, 0)
	}
	put(f, mix(31, 4), min(r.Gap, 255)/8)
	add(f, 5, bucket(r.Gap), 0, 0, 0)
	add(f, 6, bucket(r.Gap), np, 0, 0)
	add(f, 7, min(r.Cost/max(syl, 1)/8, 20), 0, 0, 0)

	// Cuts and lengths.
	turn := max(min(np-x.Pieces1, 3), -3)
	add(f, 10, np, 0, 0, 0)
	add(f, 11, turn, 0, 0, 0)
	add(f, 12, np, min(syl, 12), 0, 0)
	add(f, 13, min(shorts, 4), np, 0, 0)
	add(f, 14, min(shortest, 6), 0, 0, 0)
	add(f, 15, min(longest, 9), 0, 0, 0)
	add(f, 16, min(shortest, 4), turn, 0, 0)

	// Kinds, junctions, and the ends of the pieces.
	seq, verbs, stems := 0, 0, 0
	for i := range np {
		k := int(r.Kinds[i])
		s := shapes[i]
		seq = seq*31 + k
		verbs += flag01(k == 'v' && i+1 < np)
		stems += flag01(k == 's')
		add(f, 20, k, min(s.Letters, 6), 0, 0)
		add(f, 21, k, s.Last, 0, 0)
		add(f, 22, k, s.Last, flag01(i+1 == np), min(s.Syl, 4))
		if i+1 < np {
			k2 := int(r.Kinds[i+1])
			t := shapes[i+1]
			add(f, 23, k, k2, 0, 0)
			add(f, 24, s.Last, t.First, 0, 0)
			add(f, 25, s.Last, t.First, k, k2)
			add(f, 26, s.Last, k, k2, 0)
			add(f, 27, s.Last, t.Last, k, k2)
		}
	}
	add(f, 30, seq, 0, 0, 0)
	add(f, 31, first, 0, 0, 0)
	add(f, 32, last, 0, 0, 0)
	add(f, 33, first, last, np, 0)
	add(f, 34, min(verbs, 2), 0, 0, 0)
	add(f, 35, min(stems, 4), np, 0, 0)

	// The verse around the token: its edges, and endings that may agree.
	add(f, 40, flag01(x.AtStart), first, 0, 0)
	add(f, 41, flag01(x.AtEnd), last, end, 0)
	add(f, 42, min(c.Before.Syl, 5), first, 0, 0)
	add(f, 43, min(c.After.Syl, 5), last, 0, 0)
	add(f, 44, c.Before.Last, first, shapes[0].Last, 0)
	add(f, 45, c.After.Last, last, end, 0)
	add(f, 46, c.Before.Last, last, end, 0)
	add(f, 47, c.After.First, last, end, 0)

	if tier == TierS {
		lexical(prior, c, r, shapes[:np], f)
	}
}

// Tier S's features: the pieces themselves, their pairs, their endings and frequencies.
func lexical(prior []int8, c *PreparedContext, r *Reading, shapes []Shape, f *Features) {
	np := len(shapes)
	addText(f, 60, c.Head, 0, int(r.Kinds[0]))
	addText(f, 61, c.Tail, 0, int(r.Kinds[np-1]))
	rarest := 15
	for i := range np {
		k := int(r.Kinds[i])
		h := shapes[i].Hash
		end := TextHash(tail(r.Pieces[i], 2))
		addText(f, 62, h, 0, 0)
		addText(f, 63, h, 0, k)
		addText(f, 64, end, 0, k)
		addText(f, 65, TextHash(tail(r.Pieces[i], 3)), 0, k)
		seen := PriorAt(prior, h)
		rarest = min(rarest, seen)
		add(f, 70, k, seen, 0, 0)
		put(f, mix(31, 71), seen)
		if i+1 < np {
			h2 := shapes[i+1].Hash
			addText(f, 66, h, h2, 0)
			addText(f, 67, h2, end, 0)
			addText(f, 68, h, 0, int(r.Kinds[i+1]))
			add(f, 72, PriorAt(prior, PairHash(h, h2)), 0, 0, 0)
		}
	}
	add(f, 73, rarest, np, 0, 0)
}
