// The choice of rerank.go: it sees what the trainer saw, and changes only what it is sure of.

package verify

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/rerank"
)

type parityReading struct {
	Cost   int      `json:"cost"`
	Gap    int      `json:"gap"`
	Kinds  string   `json:"kinds"`
	Pieces []string `json:"pieces"`
	Score  int      `json:"score"`
}

type parityRow struct {
	Verse    string          `json:"verse"`
	Surface  string          `json:"surface"`
	Prev     string          `json:"prev"`
	Next     string          `json:"next"`
	AtStart  bool            `json:"at_start"`
	AtEnd    bool            `json:"at_end"`
	Readings []parityReading `json:"readings"`
}

func parityRows(t *testing.T) []parityRow {
	t.Helper()
	text, err := os.ReadFile("../rerank/parity.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var rows []parityRow
	for line := range strings.Lines(string(text)) {
		var row parityRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	return rows
}

// ../rerank/parity.jsonl has rows that panini-train scored with the weights it wrote (../train/README.md, Shipping a
// scorer). The shipped scorer gives each reading of a row the trainer's exact score.
func TestTheShippedScorerScoresAsItsTrainerDid(t *testing.T) {
	seen := 0
	for _, v := range parityRows(t) {
		x := rerank.Context{
			Surface:  v.Surface,
			Prev:     v.Prev,
			Next:     v.Next,
			AtStart:  v.AtStart,
			AtEnd:    v.AtEnd,
			Readings: len(v.Readings),
			Gap2:     v.Readings[1].Gap,
			Pieces1:  len(v.Readings[0].Pieces),
		}
		for k, r := range v.Readings {
			one := rerank.Reading{Rank: k + 1, Cost: r.Cost, Gap: r.Gap, Kinds: r.Kinds, Pieces: r.Pieces}
			eq(t, rerank.ScoreCandidate(&x, &one), r.Score)
			seen++
		}
	}
	must(t, seen > 50)
}

// Whether the readings just weighed are those of a row: the same costs, kinds and pieces in the same order.
func areOf(rr *Reranker, rs *lattice.Readings, row []parityReading) bool {
	if len(rr.reads) != len(row) {
		return false
	}
	for k, r := range rr.reads {
		want := row[k]
		if rs.Cost[r.path] != want.Cost || rs.Gap(r.path) != want.Gap {
			return false
		}
		if string(rr.kinds[r.first:r.first+r.pieces]) != want.Kinds || r.pieces != len(want.Pieces) {
			return false
		}
		for i := range r.pieces {
			if rr.piece(r.first+i) != want.Pieces[i] {
				return false
			}
		}
	}
	return true
}

// From the verse alone, the compiler comes to the trainer's neighbors, readings and exact scores. A row whose readings
// the lattice now costs otherwise than when it was collected is no fault here; when most are, it is time to train again.
func TestAVerseIsScoredAsTheTrainerScoredIt(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var rr Reranker
	var ts TokenScratch
	var parts SplitParts
	var slp []byte
	rows, placed, same := 0, 0, 0
	for _, v := range parityRows(t) {
		rows++
		comp := grammar.CompileText(lx, v.Verse, &cfg)
		verse := string(comp.Text)
		rr.Begin()
		near, scored := false, false
		for _, tok := range comp.Tokens {
			if !tok.IsWord || verse[tok.Start:tok.End] != v.Surface {
				continue
			}
			x := rr.around(verse, tok.Start, tok.End)
			if x.Prev != v.Prev || x.Next != v.Next {
				continue
			}
			eq(t, x.AtStart, v.AtStart)
			eq(t, x.AtEnd, v.AtEnd)
			near = true
			SplitWordMulti(lx, x.Surface, tok.AfterPada, &cfg, &ts, &parts, &slp)
			spelling(&ts, &parts, slp, &rr.word)
			if !rr.list(lx, string(rr.word), &ts) || !areOf(&rr, &ts.parse.Rs, v.Readings) {
				continue
			}
			rr.weigh(&ts.parse.Rs, &x)
			for k := range v.Readings {
				eq(t, rr.scores[k], v.Readings[k].Score)
			}
			scored = true
		}
		if near {
			placed++
		}
		if scored {
			same++
		}
	}
	t.Logf("%d rows, %d with the trainer's neighbors, %d with its readings and scores", rows, placed, same)
	must(t, placed == rows && same*2 > rows)
}

func tokenized(lx *lexicon.Lexicon, text string, noRerank bool) string {
	cfg := grammar.DefaultConfig()
	cfg.NoRerank = noRerank
	var out []byte
	TokenizeSanskritText(lx, text, &cfg, &out)
	return string(out)
}

const (
	she   = "संसारबंधहेतुश्च सैव सर्वेश्वरेश्वरी"
	where = "यत्पदं प्रेप्सवो दीनाः शक्राद्याः सर्वदेवताः"
)

func TestTheWordsAroundATokenChooseItsReading(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	must(t, strings.Contains(tokenized(lx, she, false), " सा एव "))
	must(t, strings.Contains(tokenized(lx, where, false), " शक्र आद्याः "))
	// The lattice alone is sure of the first reading of the one, and finds two of the other too close to show any.
	must(t, strings.Contains(tokenized(lx, she, true), " स एव "))
	must(t, strings.Contains(tokenized(lx, where, true), " शक्राद्याः "))
}

// analyze says that a token was reranked, and candidates shows the same division beside every reading.
func TestARerankedTokenIsMarked(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var cs CandidateScratch
	var out []byte
	FormatAnalyzeJSON(lx, where, &cfg, false, &out)
	must(t, strings.Contains(string(out), `"parts":["शक्र","आद्याः"]`) && strings.Contains(string(out), `"confident":true,"reranked":true`))
	out = out[:0]
	FormatCandidatesJSON(lx, where, &cfg, DefaultCandidateOpts(), &cs, &out)
	must(t, strings.Contains(string(out), `"confident":true,"reranked":true,"margin":16,"parts":["शक्र","आद्याः"]`))
	cfg.NoRerank = true
	out = out[:0]
	FormatAnalyzeJSON(lx, where, &cfg, false, &out)
	FormatCandidatesJSON(lx, where, &cfg, DefaultCandidateOpts(), &cs, &out)
	must(t, !strings.Contains(string(out), "reranked"))
}

// The tokenizer remembers the division of a word: never one that its neighbors chose, nor one made without the choice
// where it is asked for.
func TestAChoiceIsNotRememberedForAnotherVerse(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	texts := []string{she, "सैव", where, "शक्राद्याः शक्राद्याः"}
	for range 2 {
		for _, text := range texts {
			for _, off := range []bool{true, false} {
				fresh := lexicon.LoadCoreLexicon()
				eq(t, tokenized(lx, text, off), tokenized(fresh, text, off))
			}
		}
	}
}
