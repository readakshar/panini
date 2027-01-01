package train

import "github.com/readakshar/panini/train/ranker"

// Which examples train a scorer, and which slices measure it.

const MaxCands = 32

type UseA uint8

const (
	UseANone UseA = iota
	UseANatural
	UseAAll
)

// Recipe is what a configuration trains on.
type Recipe struct {
	A UseA    // track A's rows: none, those not marked hiatus, or all
	C float32 // the weight of a track C row (A's is 1); 0 leaves them out
}

func UseName(a UseA) string {
	return [...]string{UseANone: "none", UseANatural: "natural", UseAAll: "all"}[a]
}

// Recipes is the recipes of the sweep.
func Recipes() []Recipe {
	var out []Recipe
	for _, a := range []UseA{UseAAll, UseANatural, UseANone} {
		for _, c := range []float32{0.5, 1.0, 2.0} {
			out = append(out, Recipe{A: a, C: c})
		}
	}
	return out
}

// TrainRows is the training rows of a recipe. Every way training gets its rows is this
// function: val and test cannot come in.
func TrainRows(d *Dataset, use Recipe) []ranker.Row {
	var out []ranker.Row
	for i, e := range d.Exs {
		if e.Split != Train || e.Twin || e.Cands > MaxCands {
			continue
		}
		if e.Track == 'A' && (use.A == UseANone || use.A == UseANatural && e.Hiatus) {
			continue
		}
		if e.Track == 'C' && use.C <= 0 {
			continue
		}
		weight := float32(1.0)
		if e.Track == 'C' {
			weight = use.C
		}
		out = append(out, ranker.Row{Group: int32(i), Weight: weight})
	}
	return out
}

// FoldsOf is each example's fold in cross-validation, that of its book; -1 for val and test.
func FoldsOf(d *Dataset) []int32 {
	var books []int32
	for i := range d.Books {
		fold := int32(-1)
		if d.BookSplit[i] == Train {
			fold = int32(FoldOf(d.Books[i]))
		}
		books = append(books, fold)
	}
	var out []int32
	for _, e := range d.Exs {
		out = append(out, books[e.Book])
	}
	return out
}

// Part is a slice of the rows. PartReal is the rows most like a token met in a text: not the
// hiatus pairs of track A, which no text fuses, nor the twins of track C, whose labels go
// either way.
type Part uint8

const (
	PartAll Part = iota
	PartTrackA
	PartTrackC
	PartHiatus
	PartNatural
	PartTwin
	PartClean
	PartReal
)

func PartName(p Part) string {
	return [...]string{"all", "track A", "track C", "A, hiatus", "A, natural", "C, -ah/-o twins", "C, no twins", "realistic"}[p]
}

func RowsOf(d *Dataset, split int, part Part) []int32 {
	var out []int32
	for i, e := range d.Exs {
		a := e.Track == 'A'
		var ok bool
		switch part {
		case PartAll:
			ok = true
		case PartTrackA:
			ok = a
		case PartTrackC:
			ok = !a
		case PartHiatus:
			ok = a && e.Hiatus
		case PartNatural:
			ok = a && !e.Hiatus
		case PartTwin:
			ok = !a && e.Twin
		case PartClean:
			ok = !a && !e.Twin
		case PartReal:
			if a {
				ok = !e.Hiatus
			} else {
				ok = !e.Twin
			}
		}
		if int(e.Split) == split && ok {
			out = append(out, int32(i))
		}
	}
	return out
}
