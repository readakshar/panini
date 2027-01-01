package train

import (
	"fmt"
	"strings"
	"testing"

	"github.com/readakshar/panini/internal/splitmix"
)

// Made-up rows for the tests, as the files have them.

type fake struct {
	split int
	track byte
	n     int
	seed  uint64
}

var stems = [6]string{"राम", "देव", "वन", "गज", "फल", "जन"}
var ends = [4]string{"इति", "एव", "अपि", "उवाच"}

// n rows whose gold is the reading of kinds "nv", first or second by chance: the kinds
// alone decide, and the analyzer's order says nothing.
func fakeRows(f fake) string {
	rng := splitmix.New(f.seed)
	var out strings.Builder
	key, surface := "candidates", "surface"
	if f.track == 'A' {
		key, surface = "readings", "fused_surface"
	}
	for i := range f.n {
		a := stems[rng.Below(6)]
		b := ends[rng.Below(4)]
		gold := int(rng.Below(2))
		long := a + "ा"
		kinds, left := [2]string{"nv", "nn"}, [2]string{a, long}
		if gold != 0 {
			kinds, left = [2]string{"nn", "nv"}, [2]string{long, a}
		}
		first := fmt.Sprintf(`{"rank":1,"cost":200,"gap":0,"shown_deva":["%s","%s"],"shown_kinds":"%s"}`, left[0], b, kinds[0])
		second := fmt.Sprintf(`{"rank":2,"cost":220,"gap":20,"shown_deva":["%s","%s"],"shown_kinds":"%s"}`, left[1], b, kinds[1])
		verse := fmt.Sprintf("अत्र %s %s %s तत्र॥ %s%s%s", a, b, Splits[f.split], stems[i%6], stems[i/6%6], stems[i/36%6])
		fmt.Fprintf(&out, `{"id":"x__v%d__s01","slug":"book%d","bucket":"%s","verse":"%s","%s":"%s%s","gold_parts":["%s","%s"],"gold_idx":%d,"%s":[%s,%s]}`+"\n",
			i, f.split, Splits[f.split], verse, surface, a, b, a, b, gold, key, first, second)
	}
	return out.String()
}

func loadText(t testing.TB, d *Dataset, text string, track byte, split int, slug string) {
	t.Helper()
	if _, err := LoadText(d, text, track, split, slug, "fake"); err != nil {
		t.Fatal(err)
	}
}

func addFake(t testing.TB, d *Dataset, f fake) {
	t.Helper()
	loadText(t, d, fakeRows(f), f.track, f.split, fmt.Sprintf("book%d", f.split))
}

func fakeDataset(t testing.TB) *Dataset {
	t.Helper()
	d := &Dataset{}
	addFake(t, d, fake{split: Train, track: 'C', n: 300, seed: 1})
	addFake(t, d, fake{split: Val, track: 'C', n: 60, seed: 2})
	addFake(t, d, fake{split: Test, track: 'C', n: 60, seed: 3})
	return d
}
