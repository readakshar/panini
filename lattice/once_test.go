// What one decode tells beside the parse it was made for: the verdict, and the readings that verify/rerank.go chooses
// from.

package lattice

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

// The words of some printed verses, and each fused with the next as a misprint would.
func TestAParseTellsTheVerdictAndTheReadings(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	text, err := os.ReadFile("../rerank/parity.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var lat Lattice
	var p Parse
	var rs Readings
	var seq []phonetics.Phoneme
	var verse []byte // the words in SLP1, one after another
	var ends []int
	var told [3]int // verdicts: none, no, yes
	closeOnes := 0
	for line := range strings.Lines(string(text)) {
		var doc struct{ Verse string }
		if err := json.Unmarshal([]byte(line), &doc); err != nil {
			t.Fatal(err)
		}
		verse = verse[:0]
		ends = append(ends[:0], 0)
		for _, one := range strings.Split(doc.Verse, " ") {
			seq = seq[:0]
			phonetics.DecodeDevanagari(one, &seq)
			phonetics.EncodeSLP1(seq, &verse)
			ends = append(ends, len(verse))
		}
		for i := 0; i < len(ends)-1; i++ {
			for n := 1; n < 3; n++ {
				if i+n >= len(ends) {
					continue
				}
				w := string(verse)[ends[i]:ends[i+n]]
				for _, vedic := range []bool{false, true} {
					ParseWithReadings(lx, w, vedic, Band, &lat, &p)
					told[p.Verdict+1]++
					if p.Verdict >= 0 {
						lx.ForgetToken()
						must(t, IsGrammatical(lx, w, &lat) == (p.Verdict == 1))
					}
					if p.Margin > Band {
						continue
					}
					TokenReadings(lx, w, vedic, MaxKept, Band, MaxReadings, &lat, &rs)
					must(t, p.Rs.Distinct == rs.Distinct)
					must(t, slices.Equal(p.Rs.Cost, rs.Cost) && slices.Equal(p.Rs.Of, rs.Of) && slices.Equal(p.Rs.Via, rs.Via) && slices.Equal(p.Rs.Kind, rs.Kind))
					if rs.Distinct > 1 {
						closeOnes++
					}
				}
			}
		}
	}
	t.Logf("verdicts %d left open, %d no, %d yes; %d tokens with a choice", told[0], told[1], told[2], closeOnes)
	must(t, told[1] > 50 && told[2] > 50 && closeOnes > 50)
}
