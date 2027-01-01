// What no parse of the lattice may be: a compound closed by a verb (apadaṃ na prayuñjīta), a join that the forward
// sandhi would have changed, a margin that leaves out a rival crowded from the kept paths, a denominative cut into
// a noun and a verb.

package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

func refuses(t *testing.T, lx *lexicon.Lexicon, lat *Lattice, p *Parse, w string) bool {
	ParseToken(lx, w, false, lat, p)
	if p.Verified {
		t.Errorf("%s is verified", w)
	}
	return !p.Verified && !p.Confident && p.Best.Count() == 0 && !IsGrammatical(lx, w, lat)
}

func divides(t *testing.T, lx *lexicon.Lexicon, lat *Lattice, p *Parse, w, want string) bool {
	ParseToken(lx, w, false, lat, p)
	if spell(&p.Best) != want {
		t.Errorf("%s: %s, expected %s", w, spell(&p.Best), want)
	}
	return p.Verified && p.Confident && stemsAreBound(&p.Best) && spell(&p.Best) == want
}

// A finite verb, gerund or infinitive is a pada of its own. A word that the tables list is a nominal only where it
// declines, and the form of a nominal that a verb's letters also spell (kṛtvā of kṛtvan, kartum of a stem kartu,
// gacchati of gacchat) is that verb: no stem stands before it.
func TestNoCompoundClosesWithAVerb(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	var scratch []byte
	refused := []string{
		"sundarakaroti", "mahAgacCati", "DarmapaSyati", "devaBavati", "lokagacCanti", "Darmakurvate", "DarmakftvA", "DarmajYAtvA", "mahAkartum",
		"camarAgacCati", "mahAkarizyati",
	}
	for _, w := range refused {
		must(t, refuses(t, lx, &lat, &p, w))
	}
	for _, v := range []string{"karoti", "gacCati", "paSyati", "Bavati", "kftvA", "jYAtvA"} {
		r := lx.ReadPiece(v, false, &scratch)
		if r.Nominal < lexicon.NoCost || r.Stem < lexicon.NoCost {
			t.Errorf("%s is read as a nominal", v)
		}
		must(t, r.Kind == lexicon.KindVerb && r.Pada < lexicon.NoCost && r.Nominal == lexicon.NoCost && r.Stem == lexicon.NoCost)
	}
	// The locative of mahat is a nominal for all its ending, and a noun in -tu has an accusative in -tum; a listed
	// form of a listed stem closes a compound as before. The negative stands before a noun in -ti and before no
	// finite verb (a-pravṛtti; a-gacchati and a-kariṣyati above).
	must(t, lx.ReadPiece("mahati", false, &scratch).Nominal < lexicon.NoCost)
	must(t, lx.ReadPiece("apravftti", false, &scratch).Nominal < lexicon.NoCost)
	must(t, lx.ReadPiece("agacCati", false, &scratch).Nominal == lexicon.NoCost)
	words := []string{"devastutiH", "prARavAyuH", "Darmakzetre", "mahADAtum", "parvatavIruDaH", "guRakarmaviBAgaSaH"}
	members := []string{"deva stutiH", "prARa vAyuH", "Darma kzetre", "mahA DAtum", "parvata vIruDaH", "guRa karma viBAgaSaH"}
	for i := range words {
		must(t, divides(t, lx, &lat, &p, words[i], members[i]))
	}
}

// The lattice is offered a join only where the forward sandhi leaves the letters so (sandhi/unchanged.go): what
// it would have changed is no word, and what it did change divides.
func TestATokenDividesOnlyAsSandhiJoins(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	for _, w := range []string{"rAmaHca", "rAmaHtatra", "DarmaCAyA", "vfkzaCAyA", "tatca", "tatSivaH"} {
		must(t, refuses(t, lx, &lat, &p, w))
	}
	tokens := []string{"rAmaSca", "rAmastatra", "DarmacCAyA", "vfkzacCAyA", "tacca", "tacCivaH", "rAmaHkaroti", "lakzmIcCAyA"}
	pieces := []string{"rAmaH ca", "rAmaH tatra", "Darma CAyA", "vfkza CAyA", "tat ca", "tat SivaH", "rAmaH karoti", "lakzmI CAyA"}
	for i := range tokens {
		must(t, divides(t, lx, &lat, &p, tokens[i], pieces[i]))
	}
	// The c before ch is an augment and no letter of either member: dharma- is the stem of a compound there.
	ParseToken(lx, "DarmacCAyA", false, &lat, &p)
	must(t, p.Best.Kinds[0] == KindStem)
}

// The paths kept in a state are its cheapest different cuts: one cut typed in several ways holds one place, so
// that deva- + artha- + indra, which four typings spell, does not hide devā + artha- + indra behind it.
func TestARivalIsNotCrowdedOut(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	ParseToken(lx, "devArTendra", false, &lat, &p)
	must(t, p.Verified && !p.Confident && p.Margin < TwinMargin)
	must(t, spell(&p.Best) == "devA arTa indra")
	must(t, spell(&p.Second) == "deva arTa indra")
}

// tapasyati and namasyati are verbs of the denominative stems tapasya- (3.1.15) and namasya- (3.1.19), and
// namasyantaḥ their participle: no tapasi + asi, no namasi + antaḥ. The finite asi still stands after a word.
func TestDenominativesAreWholeWords(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	tokens := []string{"tapasyasi", "namasyanti", "namasyantaSca", "tattvamasi", "tvamasi"}
	pieces := []string{"tapasyasi", "namasyanti", "namasyantaH ca", "tattvam asi", "tvam asi"}
	for i := range tokens {
		must(t, divides(t, lx, &lat, &p, tokens[i], pieces[i]))
	}
	ParseToken(lx, "tapasyasi", false, &lat, &p)
	must(t, p.Best.Kinds[0] == lexicon.KindVerb)
}

// A finite verb of any tense, mood and voice closes no compound: the middle, the optative, the dual, the perfect
// and the forms that the tables list, as the active present does. What an analysis of the letters or a table alone
// makes of them is that verb read twice (brūte of a participle brūta, kuryāt and vidyāt of a gerundive, japati of
// the participle japat, caranti of its feminine, mimīte of the optative mimīta that the tables have as a stem).
func TestNoFiniteVerbClosesACompound(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	refused := []string{
		"sundarabrUte", "DarmakuryAt", "DarmavidyAt", "mahABavet", "DarmasyAt", "sundarakurute", "mahAjAnIte", "sundarakaroti",
		"mahAgacCati", "DarmapaSyati", "sundarajapati", "Darmacaranti", "sundarabiBrati", "sundaramimIte", "Darmavidma",
		"sundaraBUyAt", "DarmabrUtam", "sundarakurutaH", "DarmayuNktaH", "DarmacakAra", "sundaracintaye", "DarmagacCataH",
		"sundaradaDe", "DarmaBavatam", "sundaravetsyate", "mahAkuryuH",
	}
	for _, w := range refused {
		must(t, refuses(t, lx, &lat, &p, w))
	}
	// A nominal by itself, and a negated participle, stay words; so does the verb.
	for _, w := range []string{"mahati", "anicCataH", "anicCati", "apravftti", "DarmAt", "loke", "brUte", "kuryAt"} {
		ParseToken(lx, w, false, &lat, &p)
		if !p.Verified {
			t.Errorf("%s is not verified", w)
		}
		must(t, p.Verified)
	}
	// The same letters are a nominal where the corpus declines the stem (cakre of cakra beside the perfect, śiṣyāt of
	// śiṣya beside the optative), and the participle in -ta of a root that takes its endings with nothing between
	// is one beside the dual (hataḥ, upetaḥ, khyātaḥ; dattaḥ of dā).
	tokens := []string{"Darmacakre", "guruSizyAt", "DarmahataH", "guRopetaH", "lokaviKyAtaH", "agnidattaH", "ekatvamanupaSyataH"}
	pieces := []string{"Darma cakre", "guru SizyAt", "Darma hataH", "guRa upetaH", "loka viKyAtaH", "agni dattaH", "ekatvam anupaSyataH"}
	for i := range tokens {
		must(t, divides(t, lx, &lat, &p, tokens[i], pieces[i]))
	}
}
