// What a Vedic text reads and no other does (vedic.go, lexicon/vedic_finals.go, lexicon/veda_forms.go), and the
// participles whose visarga a following vowel took.

package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

func reads(t *testing.T, lx *lexicon.Lexicon, lat *Lattice, p *Parse, w string, vedic bool, want string) bool {
	ParseToken(lx, w, vedic, lat, p)
	got := ""
	if p.Verified {
		got = spell(&p.Best)
	}
	if got != want {
		t.Errorf("%s (vedic %v): %s, expected %s", w, vedic, got, want)
	}
	return got == want
}

// A form that stands for a classical one is one word in the Veda: a long final vowel (6.3.133-137), -masi (7.1.46),
// -ebhiḥ (7.1.10), a nasal vowel for -ān (8.3.9), ṣ- for s- (8.3.106), ḷ for ḍ, -adhyai (3.4.9).
func TestVedicFormsStandForClassicalOnes(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	for _, w := range []string{"cakfmA", "gfRImasi", "viSveBiH", "vidvA~", "zIdati", "ILate", "yajaDyE", "pibatam", "akAri"} {
		ParseToken(lx, w, true, &lat, &p)
		if !p.Verified || p.Best.Count() != 1 {
			t.Errorf("%s is no word", w)
		}
		must(t, p.Verified && p.Best.Count() == 1)
	}
	ParseToken(lx, "cakfmA", false, &lat, &p)
	must(t, !p.Verified)
}

// An upasarga is a word of the Veda behind the word it goes with and before one that it makes no word with (1.4.81-82);
// not where the token is one word (saṃvidam), nor where its letters are an ending (duvasyati).
func TestUpasargasStandFreeInTheVeda(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	tokens := []string{"yonimA", "yajYamupa", "tasminnA", "samindra", "saMvidam", "duvasyati", "tvazwA"}
	parts := []string{"yonim A", "yajYam upa", "tasmin A", "sam indra", "saMvidam", "duvasyati", "tvazwA"}
	for i := range tokens {
		must(t, reads(t, lx, &lat, &p, tokens[i], true, parts[i]))
	}
	ParseToken(lx, "yonimA", false, &lat, &p)
	must(t, p.Best.Count() < 2)
}

// -anta before a vowel is the participle in -antaḥ (8.3.17-19) and no word anta; and yathā + abhavat has the augment
// alone, not ā before it as well.
func TestAParticipleIsNoNounAndAnta(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	for v := 0; v < 2; v++ {
		must(t, reads(t, lx, &lat, &p, "maDumanta", v == 1, "maDumanta"))
		must(t, reads(t, lx, &lat, &p, "gavyanta", v == 1, "gavyanta"))
		must(t, reads(t, lx, &lat, &p, "tanvanta", v == 1, "tanvanta"))
	}
	must(t, reads(t, lx, &lat, &p, "yastastamBa", true, "yaH tastamBa"))
	must(t, reads(t, lx, &lat, &p, "yaTABavat", true, "yaTA aBavat"))
}
