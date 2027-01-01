// Which spellings of one token are one reading, and where a token yields to its words: the anusvāra printed for the
// nasal of a stop, the two spellings of a final, listed fused phrases, and words beside words of the closed classes.

package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

// Each token has the division beside it, with confidence; one that stands beside itself is a whole word.
func assertDivisions(t *testing.T, lx *lexicon.Lexicon, tokens, want []string) {
	t.Helper()
	var lat Lattice
	var p Parse
	must(t, len(tokens) == len(want))
	for i := range tokens {
		ParseToken(lx, tokens[i], false, &lat, &p)
		got := spell(&p.Best)
		if !p.Confident || got != want[i] {
			t.Errorf("%s: %s confident=%v, expected %s", tokens[i], got, p.Confident, want[i])
		}
		must(t, p.Verified && p.Confident && got == want[i])
	}
}

func assertUnproven(t *testing.T, lx *lexicon.Lexicon, tokens []string) {
	t.Helper()
	var lat Lattice
	var p Parse
	for _, w := range tokens {
		ParseToken(lx, w, false, &lat, &p)
		if p.Verified {
			t.Errorf("%s is verified", w)
		}
		must(t, !p.Verified)
	}
}

// havante printed havaṃte is that verb (8.3.24, 8.4.58) and no havam te; what is printed stays printed, and an
// anusvāra in the wrong place or before the wrong stop makes no word.
func TestAnusvaraBeforeAStopIsItsNasal(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	tokens := []string{"havaMte", "yaMtu", "BavaMtu", "saMti", "paSyaMti", "BavaMtyanye", "gacCaMto'pi"}
	want := []string{"havaMte", "yaMtu", "BavaMtu", "saMti", "paSyaMti", "BavaMti anye", "gacCaMtaH api"}
	assertDivisions(t, lx, tokens, want)
	refused := []string{"BavaMwi", "daDAMnoti", "saMmavetA"}
	assertUnproven(t, lx, refused)
}

// -o before an avagraha and -r before a voiced sound are the visarga of the same word: the margin is that to the
// next other reading. A vocative in -o (guro) is a word of its own.
func TestTwoSpellingsOfAFinalAreNoRivals(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	tokens := []string{"SradDAmayo'yaM", "punareva", "sandeho'tra", "guro'haM"}
	want := []string{"SradDAmayaH ayaM", "punaH eva", "sandehaH atra", "guro ahaM"}
	assertDivisions(t, lx, tokens, want)
	var lat Lattice
	var p Parse
	ParseToken(lx, "SradDAmayo'yaM", false, &lat, &p)
	must(t, p.Margin >= Margin && spell(&p.Second) != "SradDAmayo ayaM")
	ParseToken(lx, "sandeho'tra", false, &lat, &p)
	must(t, p.Margin >= Margin && p.Margin < NoRival && spell(&p.Second) == "san dehaH atra")
}

// A listed phrase yields to its words; a compound, a derived word and a word the corpus has do not.
func TestListedPhrasesYieldToTheirWords(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	phrases := []string{"cEnaM", "namaste", "yaste", "SrIBagavAnuvAca", "tAmasamudAhftam", "mAnApamAnayoH"}
	words := []string{"ca enaM", "namaH te", "yaH te", "SrI BagavAn uvAca", "tAmasam udAhftam", "mAna apamAnayoH"}
	assertDivisions(t, lx, phrases, words)
	whole := []string{"tatparaH", "mAsAM", "BavAnyA", "vastu"}
	assertDivisions(t, lx, whole, whole)
}

// A noun before enclitics, a verb behind a closed-class word and eti are read as printed alone; coalesced vowels
// (bhinnaś ca + eti), endings spelled like enclitics (aviklin-naḥ) and
// verbs known by their letters alone (śaknāvaḥ) prove nothing.
func TestWordsLeanOnClosedClasses(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	tokens := []string{"kfpaSca", "taTAhi", "sidDimeti", "tvamuttizWa", "punarAgamaH", "ravAvapi", "heyamiti"}
	want := []string{"kfpaH ca", "taTA hi", "sidDim eti", "tvam uttizWa", "punaH AgamaH", "ravO api", "heyam iti"}
	assertDivisions(t, lx, tokens, want)
	refused := []string{"aviklinnaH", "pavaste", "SamavetA", "BinnaScEti", "SaknAvastu"}
	assertUnproven(t, lx, refused)
}

// The floors are open on request only, and then chance divides (mahāvāhuḥ, a misprint of mahābāhuḥ, is no
// mahau + āhuḥ).
func TestOpenFloorsAreOptIn(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	tokens := []string{"mahAvAhuH"}
	assertUnproven(t, lx, tokens)
	lx.OpenFloors = true
	lx.ClearCaches()
	want := []string{"mahO AhuH"}
	assertDivisions(t, lx, tokens, want)
}
