package train

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/readakshar/panini/choice"
	"github.com/readakshar/panini/train/ranker"
)

func testScorer(tier, slots int) *Scorer {
	s := &Scorer{Tier: tier, Q: ranker.Quantized{Scale: 0.01}, Margin: 5}
	s.Q.W = make([]int8, slots)
	for i := range s.Q.W {
		s.Q.W[i] = -127
	}
	return s
}

func TestTheTablesFitTheirTiers(t *testing.T) {
	if !(TableBytes(TierA0) <= 10*1024 && TableBytes(TierS) <= 128*1024) {
		t.Fatal("tables")
	}
	p := NoPriors()
	for _, tier := range []int{TierA0, TierS} {
		text, err := SourceOf(testScorer(tier, SlotsOf(tier)), p.Table(Folds))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(text), "func ScoreCandidate(x *Context, r *Reading) int") ||
			!strings.Contains(string(text), fmt.Sprintf("var weights = [%d]int8", SlotsOf(tier))) {
			t.Fatal("source")
		}
	}
}

func TestATableOverItsTierIsNotWritten(t *testing.T) {
	p := NoPriors()
	if _, err := SourceOf(testScorer(TierA0, 10*1024+1), p.Table(Folds)); err == nil {
		t.Fatal("a0")
	}
	if _, err := SourceOf(testScorer(TierS, 128*1024), p.Table(Folds)); err == nil {
		t.Fatal("s")
	}
}

// The exporter joins these files' bodies after one package clause, so they may import
// nothing, and the clause must be their first line.
func TestTheEmbeddedSourcesCanBeJoined(t *testing.T) {
	for _, src := range []string{lettersSource, extractorSource, wordsSource, choice.Source} {
		if !strings.HasPrefix(src, "package ") {
			t.Fatal("the package clause is not first")
		}
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ImportsOnly)
		if err != nil || len(f.Imports) != 0 {
			t.Fatal(err, "an embedded source imports something")
		}
	}
}

func TestAReadingKeepsWithinTheFeatureTable(t *testing.T) {
	f := &Features{Slots: SlotsOf(TierS)}
	p := NoPriors()
	pieces := make([]string, 40)
	for i := range pieces {
		pieces[i] = "रामः"
	}
	x := Context{Surface: "रामः", AtStart: true, AtEnd: true, Readings: 2, Gap2: 1, Pieces1: 40}
	r := Reading{Rank: 1, Cost: 9, Gap: 0, Kinds: strings.Repeat("n", 40), Pieces: pieces}
	ListFeatures(TierS, p.Table(Folds), &x, &r, f)
	if !(f.N > 100 && f.N < MaxFeatures) {
		t.Fatal(f.N)
	}
	for i := range f.N {
		if !(f.Idx[i] >= 0 && int(f.Idx[i]) < f.Slots) {
			t.Fatal(i)
		}
	}
}

func FuzzAnyTextHasFeatures(f *testing.F) {
	for _, s := range []string{"", "रामः", "अ॒ग्निमी॑ळे", "abc", "\xe0\x80", "क्"} {
		f.Add(s)
	}
	p := NoPriors()
	f.Fuzz(func(t *testing.T, word string) {
		features := &Features{Slots: SlotsOf(TierS)}
		x := Context{Surface: word, Prev: word, Next: word, AtEnd: true, Readings: 2, Gap2: 1, Pieces1: 1}
		r := Reading{Rank: 2, Cost: 9, Gap: 3, Kinds: "nv", Pieces: []string{word, word}}
		ListFeatures(TierS, p.Table(Folds), &x, &r, features)
		var ws []Word
		var ends []bool
		Words(word, &ws, &ends)
		if len(ws) != len(ends) {
			t.Fatal(len(ws), len(ends))
		}
	})
}
