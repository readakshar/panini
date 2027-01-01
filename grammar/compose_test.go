package grammar

import (
	"testing"

	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
)

func expectWords(t *testing.T, lx *lexicon.Lexicon, words []string, want bool) {
	t.Helper()
	var sg lattice.Lattice
	for _, w := range words {
		if isSpellingVerified(lx, w, &sg) != want {
			t.Errorf("%s: expected %v", w, want)
		}
		must(t, isSpellingVerified(lx, w, &sg) == want)
	}
}

// Each derivation and junction the tables do not list: abstracts, adverbs, -ka, -ādi, prefixed nominals, finite verbs
// and enclitics written together with a noun, two words over a consonant, upasargas in sandhi. None of them takes the
// one-letter corruption printed below it.
func TestDerivedAndJoinedWords(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	sound := []string{
		"satyatvam", "vivekatA", "jYAnavat", "suKAdikam", "nirmalaH", "anAyAsena", "evaYca", "syAdiha", "sidDimavApnuyAt",
		"BavetsvacCandaH", "taccintayet", "SanErgrasedamftaM", "devAnAmaBavat", "udDfta", "ucCrita", "vicCinna", "kArayitvA", "samarpya",
		"rAmeRa", "devena", "pramARena", "paRqitatayA",
	}
	corrupt := []string{
		"vivekitAm", "suKAdikyam", "evaMyca", "syAdiGa", "sidDimavApnuyAd'", "BavetsvacCanGaH", "SanErgrasedamfqaM",
		"uddfta", "gacCDvam", "gaRyana", "tfpna", "garaMDa", "devaRa", "devAnAmaBavaH'",
	}
	expectWords(t, lx, sound, true)
	expectWords(t, lx, corrupt, false)
}

// A root stem takes only the endings of its own grade: duṣ- has duṣṭa, dūṣ- dūṣita and dūṣayati; no form joins the
// grade of one with the ending of the other, alone or as part of a joined word.
func TestEndingsFitTheGradeOfTheRoot(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	sound := []string{
		"duzwatvaM", "dUzita", "dUzayati", "trasati", "cinoti", "tudati", "todayati", "sidDyati", "vaktum", "uktvA", "mumukzate", "samavetA", "tIrRa", "kfta",
	}
	crossed := []string{"dUzwatvaM", "mUQasi", "trAsti", "dUzwa", "cinoati", "vaktita", "SamavetA"}
	expectWords(t, lx, sound, true)
	expectWords(t, lx, crossed, false)
}

// --strict-provenance leaves out the words no CC0 book attests, and nothing else.
func TestStrictProvenance(t *testing.T) {
	full := lexicon.LoadCoreLexicon()
	strict := lexicon.LoadLexicon(lexicon.LexiconOpts{StrictProvenance: true})
	legacy := []string{"ErAvata", "yAjYaseni"}
	attested := []string{"Darmakzetre", "gacCati", "tasya"}
	expectWords(t, full, legacy, true)
	expectWords(t, strict, legacy, false)
	expectWords(t, full, attested, true)
	expectWords(t, strict, attested, true)
	// Without the legacy nouns in -āsa a nominative must not turn into the Vedic plural in -āsaḥ.
	cfg := DefaultConfig()
	for _, w := range []string{"विश्वासः", "पादन्यासः"} {
		r := CompileText(strict, w, &cfg)
		must(t, r.ErrorCount == 0)
	}
}

func verified(lx *lexicon.Lexicon, text string, cfg *CompilerConfig) int {
	return CompileText(lx, text, cfg).VerifiedWords
}

// The reader's profiles are off unless asked for: gaṇa strings, and a Bengali press's व for ब.
func TestOptInProfiles(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	plain := DefaultConfig()
	chandasCfg := DefaultConfig()
	chandasCfg.GanaTerms = true
	bengali := DefaultConfig()
	bengali.VaForBa = true
	must(t, verified(lx, "म्सौ नजौ", &plain) == 0 && verified(lx, "म्सौ नजौ", &chandasCfg) == 2)
	must(t, verified(lx, "शव्द वहु", &plain) == 0 && verified(lx, "शव्द वहु", &bengali) == 2)
	// Each v may stand for b or for itself, alone or with the others of the word.
	must(t, verified(lx, "बालबुद्धिः बालवुद्धिः वालबुद्धिः वालवुद्धिः", &bengali) == 4)
	must(t, verified(lx, "म्सौ", &bengali) == 0 && verified(lx, "शव्द", &chandasCfg) == 0)
}

// The unexplained middle is what no verified beginning or end covers.
func TestResidueOfAnUnknownWord(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var ws WordScratch
	end := FindResidue(lx, "catuzpAdvAkyam", &ws)
	must(t, end.Prefix == 0 && end.Suffix == 8)
	none := FindResidue(lx, "Gqvazwu", &ws)
	must(t, none.Prefix == 0 && none.Suffix == 7)
}
