package train

import "strings"

// The labeled examples of tracks A and C, in flat tables that own their text.

type Span struct {
	Off int32
	Len int32
}

type Piece struct {
	Text Span
	Kind byte
}

type Cand struct {
	Cost   int32
	Gap    int32
	Piece0 int32
	Pieces int32
}

type Example struct {
	Track   byte // 'A' or 'C'
	Split   byte
	Book    int32
	Cand0   int32
	Cands   int32
	Gold    int32
	Surface Span
	Prev    Span
	Next    Span
	AtStart bool
	AtEnd   bool
	Hiatus  bool // track A: some reading cuts between a/aa and a vowel (README.md)
	Twin    bool // the gold and the first reading differ only in writing -ah or -o
	Verse   uint64
	Text    Span // the verse itself, of a track C row held out of training
}

// Dataset is filled by one goroutine; once loaded it is only read.
type Dataset struct {
	Text      []byte
	Pieces    []Piece
	Cands     []Cand
	Exs       []Example
	Books     []string
	BookSplit []byte
	Single    int             // rows with fewer than two readings
	Unlabeled int             // track C rows whose teacher answer did not parse
	Torn      int             // last lines cut short by a writer still at work
	Unplaced  int             // tokens not found in their verse: no neighbors
	Dropped   int             // training rows whose verse is also in val or test
	Barred    map[uint64]bool // hashes of the slugs of --exclude-list, whose files are never opened
	Skipped   int             // files of those books
}

func (d *Dataset) Str(s Span) string {
	return string(d.Text[s.Off : s.Off+s.Len])
}

func (d *Dataset) Keep(s string) Span {
	off := len(d.Text)
	d.Text = append(d.Text, s...)
	return Span{Off: int32(off), Len: int32(len(s))}
}

func (d *Dataset) Piece(c Cand, i int) string {
	return d.Str(d.Pieces[int(c.Piece0)+i].Text)
}

// Context is the context of example e, as the feature extractor takes it.
func (d *Dataset) Context(e Example) Context {
	c := d.Cands[e.Cand0]
	return Context{
		Surface:  d.Str(e.Surface),
		Prev:     d.Str(e.Prev),
		Next:     d.Str(e.Next),
		AtStart:  e.AtStart,
		AtEnd:    e.AtEnd,
		Readings: int(e.Cands),
		Gap2:     int(d.Cands[e.Cand0+1].Gap),
		Pieces1:  int(c.Pieces),
	}
}

// Reading is reading k of example e as the extractor takes it: a view of pieces and kinds,
// which it fills.
func (d *Dataset) Reading(e Example, k int, pieces *[]string, kinds *[]byte) Reading {
	c := d.Cands[int(e.Cand0)+k]
	*pieces = (*pieces)[:0]
	*kinds = (*kinds)[:0]
	for i := range int(c.Pieces) {
		*pieces = append(*pieces, d.Piece(c, i))
		*kinds = append(*kinds, d.Pieces[int(c.Piece0)+i].Kind)
	}
	return Reading{Rank: k + 1, Cost: int(c.Cost), Gap: int(c.Gap), Kinds: string(*kinds), Pieces: *pieces}
}

// Mark marks what README.md calls suspect: labels the way the data was made may have got
// wrong. Neither mark says which reading is the gold, so leaving marked rows out takes no
// side.
func (d *Dataset) Mark(e *Example) {
	e.Hiatus = false
	e.Twin = false
	one := d.Cands[e.Cand0]
	for k := range int(e.Cands) {
		c := d.Cands[int(e.Cand0)+k]
		for i := range int(c.Pieces) - 1 {
			a := shape(d.Piece(c, i)).Last
			b := shape(d.Piece(c, i+1)).First
			if e.Track == 'A' && (a == 1 || a == 2) && b >= 1 && b <= 11 {
				e.Hiatus = true
			}
		}
		if k > 0 && (e.Gold == 0 || int(e.Gold) == k) && isTwin(d, one, c) {
			e.Twin = true
		}
	}
}

// Whether a and b are the same pieces, but that one writes -ah where the other writes -o.
func isTwin(d *Dataset, a, b Cand) bool {
	if a.Pieces != b.Pieces {
		return false
	}
	diffs := 0
	for i := range int(a.Pieces) {
		s := d.Piece(a, i)
		t := d.Piece(b, i)
		if s == t {
			continue
		}
		diffs++
		same := len(s) == len(t) && len(s) > 3 && s[:len(s)-3] == t[:len(t)-3]
		ah := strings.HasSuffix(s, "ः") && strings.HasSuffix(t, "ो")
		o := strings.HasSuffix(s, "ो") && strings.HasSuffix(t, "ः")
		if !same || !(ah || o) {
			return false
		}
	}
	return diffs == 1
}
