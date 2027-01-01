// What the Vedic junctions, spellings, tables and accents read in a Veda, and in no other text.

package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

// Each reads so in a Veda; a classical text has no such word or junction.
func TestAVedaHasWordsAndJunctionsOfItsOwn(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	tokens := []string{
		"naundate", "nahizma", "agniMrakzaH", "apahatyE", "BUyAsam", "gAyatriyE", "arizwatAtaye", "marmfjyante", "tAvAneva", "raTezvA",
	}
	parts := []string{
		"na undate", "nahi sma", "agnim rakzaH", "apahatyE", "BUyAsam", "gAyatriyE", "arizwatAtaye", "marmfjyante", "tAvAn eva", "raTezu A",
	}
	for i := range tokens {
		must(t, reads(t, lx, &lat, &p, tokens[i], true, parts[i]))
	}
	for _, w := range []string{"apahatyE", "BUyAsam", "gAyatriyE", "arizwatAtaye", "marmfjyante", "nahizma"} {
		ParseToken(lx, w, false, &lat, &p)
		if p.Verified {
			t.Errorf("%s is read in a classical text", w)
		}
		must(t, !p.Verified)
	}
}
