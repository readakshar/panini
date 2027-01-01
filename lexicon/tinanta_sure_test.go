package lexicon

import (
	"testing"
)

func allSure(t *testing.T, lx *Lexicon, words []string, want bool) bool {
	ok := true
	for i := 0; i < len(words); i++ {
		if lx.IsSureFinite(words[i]) != want {
			t.Logf("%v: is_sure_finite is %v", words[i], !want)
			ok = false
		}
	}
	return ok
}

// A finite verb for certain: every tense, mood and voice, by the analysis of stem and ending and by the tables.
func TestFiniteVerbsAreCertain(t *testing.T) {
	lx := LoadCoreLexicon()
	verbs := [30]string{
		"brUte", "kuryAt", "vidyAt", "syAt", "astu", "Bavet", "kuryuH", "Bavanti", "kurute", "jAnIte",
		"vetti", "karoti", "gacCati", "paSyati", "manye", "kurvate", "yuNktaH", "brUtaH", "cakAra", "jagAma",
		"aBavat", "agacCat", "apaSyam", "gacCataH", "caranti", "biBrati", "japati", "cintaye", "upEti", "pratyeti",
	}
	assertAt(t, allSure(t, lx, verbs[:], true))
}

// No verb for certain: a case form that only looks like one, a participle, gerund or infinitive of the verb tables,
// and the letters that a noun shares with a verb by the grammar itself.
func TestNominalsAreNoCertainVerbs(t *testing.T) {
	lx := LoadCoreLexicon()
	nominals := [30]string{
		// a past ending without the augment (6.4.71); the locative and the stem of the noun in -a
		"caraH", "saMSayam", "gacCan", "loke", "Darme", "udaye", "avasare", "Alayam",
		// the participle in -ta beside the dual and plural of a root with no vikaraṇa (3.2.102)
		"kftaH", "smftaH", "prApte", "hataH", "yAtam", "upetaH", "viKyAtam", "dattaH",
		// no perfect: the reduplicant has the vowel of the root (7.4.59, 7.4.66)
		"vivare", "vivAde",
		// the negated noun behind a- (2.2.6); su- before a noun (1.4.94)
		"aBedaH", "aBede", "svasTaH",
		// listed beside the verbs, and none
		"kurvan", "AsInam", "SayAnaH", "sati", "gatvA", "dAtum", "rudan", "jAnan", "santam",
	}
	assertAt(t, allSure(t, lx, nominals[:], false))
}

// The bounds that the tests of a finite verb go by hold for their tables.
func TestClass9StemsFitTheirBound(t *testing.T) {
	for i := 0; i < len(Class9); i++ {
		assertAt(t, len(Class9[i]) <= MaxClass9Stem)
	}
	for i := 0; i < len(TasiEnds); i++ {
		last := TasiEnds[i][len(TasiEnds[i])-1]
		assertAt(t, last == 'i' || last == 'H' || last == 'a')
	}
}
