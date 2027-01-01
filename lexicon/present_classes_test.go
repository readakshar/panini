package lexicon

import (
	"testing"
)

// Endings no stem table joins to its stem: class 9 -nā-/-nī-/-n- under any upasarga, the reduplicated class 3,
// and the periphrastic future on an agent noun.
func TestClass9Class3AndPeriphrasticFuture(t *testing.T) {
	lx := LoadCoreLexicon()
	forms := [38]string{
		"gfhRAsi", "gfhRAmi", "gfhRIte", "gfhRIzva", "gfhRIyAt", "agfhRAt", "pratigfhRAsi", "jAnAsi", "punAsi", "krIRAsi",
		"baDnAsi", "aSnAsi", "muzRAsi", "vijAnIze", "daDAsi", "vidaDAsi", "dadAsi", "pradadAsi", "jahAsi", "vijahAsi",
		"juhozi", "biBarzi", "vettAsi", "BavitAsi", "AgamitAsi", "kartAsmi",
		"stfRAsi", "stfRAti", "stfRIhi", "stfRanti", "stfRantu", "stfRAni", "gfhRanti", "gfhRAni", "punantu", "minanti",
		"maTnanti", "upastfRanti",
	}
	for i := 0; i < len(forms); i++ {
		if !lx.IsTinantaForm(forms[i]) {
			t.Logf("%v is not finite", forms[i])
		}
		assertAt(t, lx.IsTinantaForm(forms[i]))
	}
	// A misprinted stem or ending, a short stem before a short ending, and -tāsi on no root.
	junk := [11]string{"gfhRozi", "gfhnAsi", "vidaDAzi", "upAsinAH", "DUnAH", "mfne", "GawtAsi", "vandTa", "stfnRanti", "stfRanmi", "sfRanti"}
	for i := 0; i < len(junk); i++ {
		if lx.IsTinantaForm(junk[i]) {
			t.Logf("%v is finite", junk[i])
		}
		assertAt(t, !lx.IsTinantaForm(junk[i]))
	}
}

// The augment stands only before the endings of the past (6.4.71).
func TestNoAugmentOnPresentEndings(t *testing.T) {
	lx := LoadCoreLexicon()
	wrong := [5]string{"agamyate", "agamizyati", "ajagAma", "adadyAt", "ayAsi"}
	for i := 0; i < len(wrong); i++ {
		assertAt(t, lx.IsMisaugmented(wrong[i]))
	}
	right := [6]string{"aBavat", "agacCan", "arhati", "avfRIta", "aDIyIta", "acyutaH"}
	for i := 0; i < len(right); i++ {
		assertAt(t, !lx.IsMisaugmented(right[i]))
	}
}

// Leṭ in -āsi as in -āti; a present in -āsi is not one.
func TestSubjunctivesInAsi(t *testing.T) {
	lx := LoadCoreLexicon()
	subjunctive := [4]string{"viBajAsi", "jIvAsi", "suvAti", "cIkxpAti"}
	for i := 0; i < len(subjunctive); i++ {
		assertAt(t, lx.IsSubjunctive(subjunctive[i]))
	}
	other := [4]string{"jAnAsi", "daDAsi", "yAsi", "gfhRAti"}
	for i := 0; i < len(other); i++ {
		assertAt(t, !lx.IsSubjunctive(other[i]))
	}
}
