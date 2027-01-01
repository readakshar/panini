// Words of later Sanskrit by the rules of kvip.go, misread.go, lost_avagraha.go and the short openers: what they
// let in, and the false words and cuts that each let in with it at first.

package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

func TestLaterSanskritDividesAndMisprintsDoNot(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	// An avagraha left out; a last member that is no word alone; an opener of four letters.
	tokens := []string{"yaTAsTAnaM", "sopi", "namostu", "tattvadfk", "suKakAriRI", "kuruSrezWa", "SivAjYayA", "sarvayozitaH"}
	want := []string{"yaTAsTAnaM", "saH api", "namaH astu", "tattva dfk", "suKa kAriRI", "kuru SrezWa", "Siva AjYayA", "sarva yozitaH"}
	assertDivisions(t, lx, tokens, want)
	// Their letters also spell SAMta nava, saBA AryaH, samA rUQaH and kam saH.
	whole := []string{"SAMtanavaH", "saBAryaH", "samArUQaH", "kaMsaH", "palAyanaM", "kurutaH"}
	assertDivisions(t, lx, whole, whole)
	// 6.1.103, 8.4.17, -ezo misread for -ezu, and a last member of kvip.go standing alone.
	refused := []string{"agnIH", "hetUH", "pranipatya", "devezo", "gohaM", "BAjo"}
	assertUnproven(t, lx, refused)
}
