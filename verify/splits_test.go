package verify

import (
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

// Fragments that passed for stems (kalpantā, vāta + tamāḥ, bhaya + ānaka) and the readings they hid.
func TestNoSplitOnFragmentStems(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	words := []string{
		"भयानकाः", "यमुनातीरम्", "यमुनातीरे", "नावलोकयन्", "नावज्ञेयो", "सर्वाश्चर्य", "कल्पन्तामग्नयः", "देववाततमाः",
		"जैत्रमिंद्र", "पुण्यतमं", "देवताः", "दुरात्मना", "आदिदेवम्", "भार्य्या", "सर्वाश्चर्य्य", "प्रमादेति", "श्रियाभितप्ताः",
	}
	parts := []string{
		"भयानकाः", "यमुना तीरम्", "यमुना तीरे", "न अवलोकयन्", "न अवज्ञेयो", "सर्व आश्चर्य", "कल्पन्ताम् अग्नयः",
		"देव वाततमाः", "जैत्रम् इंद्र", "पुण्यतमं", "देवताः", "दुरात्मना", "आदि देवम्", "भार्या", "सर्व आश्चर्य", "प्रमाद इति",
		"श्रिया अभितप्ताः",
	}
	for i := range words {
		expectSplit(t, lx, words[i], parts[i])
	}
	// A verb of three or four letters that the classical corpus does not print by itself (agāt) is no piece of a
	// longer token, which is left alone; asi is one of the few that are (display_members.go), and so is eti at
	// the end behind a consonant (lattice/lean.go).
	expectWhole(t, lx, "सिद्धिमगात्")
	expectSplit(t, lx, "ग्रामादेति", "ग्रामात् एति")
	expectSplit(t, lx, "तत्त्वमसि", "तत्त्वम् असि")
}

// A stop voiced before a vowel (8.2.39): a pronoun at the head of a token keeps its -d, other padas are restored
// to -t; before an augmented verb tadā is the adverb, before āsīt it may as well be tad; an avagraha admits a
// short word.
func TestJunctionsBeforeAVowel(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	words := []string{
		"तदमृतं", "ततस्तदमृतं", "त्वदर्थम्", "तदाभवत्", "तदोवाच", "जगदम्बिका", "किंचिदपि", "स्थितोऽभवत्", "लोकेऽस्मिन्",
		"नासीत्", "मदच्युतं", "चाच्युतः",
	}
	parts := []string{
		"तद् अमृतं", "ततः तत् अमृतं", "त्वद् अर्थम्", "तदा अभवत्", "तदा उवाच", "जगत् अम्बिका", "किंचित् अपि",
		"स्थितः अभवत्", "लोके अस्मिन्", "न आसीत्", "मद च्युतं", "च अच्युतः",
	}
	for i := range words {
		expectSplit(t, lx, words[i], parts[i])
	}
	expectWhole(t, lx, "तदासीत्")
	expectWhole(t, lx, "तदाकर्ण्य")
	// -d- inside a compound is no junction (सूक्ष्मत् + अर्शिनः).
	var out []byte
	cfg := grammar.DefaultConfig()
	TokenizeSanskritText(lx, "सूक्ष्मदर्शिनः श्रीजयदेवभणितम्", &cfg, &out)
	must(t, string(out) == "सूक्ष्म दर्शिनः श्री जयदेव भणितम्")
}

// A contracted -ā- after an indeclinable: a- where that word is attested (acyuta) or the verb is augmented, ā- where
// only the word in ā- is, or a- would be an augment before an ending that takes none (*a-gamiṣyati).
func TestLongOrShortAAfterAnIndeclinable(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	words := []string{"चाच्युतः", "नायातः", "नायासि", "तत्रागतः", "इहागतः", "नागमिष्यति", "नार्हसि", "मादित्या", "तत्राजघान"}
	parts := []string{
		"च अच्युतः", "न आयातः", "न आयासि", "तत्र आगतः", "इह आगतः", "न आगमिष्यति", "न अर्हसि", "मा आदित्या", "तत्र आजघान",
	}
	for i := range words {
		expectSplit(t, lx, words[i], parts[i])
	}
	// A perfect the corpus does not print, known by its reduplication alone, is too weak a piece.
	expectWhole(t, lx, "तत्राववौ")
}

// parā- keeps its feminine in names (parā-śakti); before a word in ā- or a- it is para-, and paramā- never stands
// inside a compound (6.3.34).
func TestFeminineParaInCompounds(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	words := []string{"पराशक्तिः", "पराभक्तिः", "पराप्रकृतिः", "परमात्मना", "परात्मना"}
	parts := []string{"परा शक्तिः", "परा भक्तिः", "परा प्रकृतिः", "परम आत्मना", "पर आत्मना"}
	for i := range words {
		expectSplit(t, lx, words[i], parts[i])
	}
	// parama + advaitaṃ stands too close to paramā + dvaitaṃ.
	expectWhole(t, lx, "परमाद्वैतं")
	// Inflections of deva, jana and ratha are no feminine stems.
	spurious := []string{"devA", "janA", "raTA", "aSvA", "pAtu"}
	for i := range spurious {
		must(t, !lx.IsMemberStem(spurious[i]))
	}
}

// A short finite verb before a noun, which the Veda has and classical verse does not, and a genitive plural
// before a noun; a letter off is neither.
func TestVerbOrGenitiveJoinedToANoun(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	words := []string{"यात्यर्यमा", "देवानाममृतस्य", "पात्वंहसः", "पात्वग्निः"}
	parts := []string{"याति अर्यमा", "देवानाम् अमृतस्य", "पातु अंहसः", "पातु अग्निः"}
	for i := range 2 {
		expectSplit(t, lx, words[i], parts[i])
	}
	cfg := grammar.DefaultConfig()
	cfg.Dialect = grammar.DialectChandasa
	var out []byte
	for i := range words {
		out = out[:0]
		TokenizeSanskritText(lx, words[i], &cfg, &out)
		must(t, string(out) == parts[i] && grammar.CompileText(lx, words[i], &cfg).VerifiedWords == 1)
	}
	junk := []string{"पात्वंहमः", "पात्वग्मिः", "षात्वंहसः", "देवानामशक्षो", "देवातामशक्यो"}
	for i := range junk {
		r := grammar.CompileText(lx, junk[i], &cfg)
		if r.VerifiedWords != 0 {
			t.Logf("%v is verified", junk[i])
		}
		must(t, r.VerifiedWords == 0)
	}
}

// What the lattice refuses is shown as printed and is unverified: a compound closed by a verb, a join that sandhi
// would have changed. What sandhi did join divides, a denominative is one word, and of two readings within the
// margin neither is shown.
func TestRefusedJoinsStayWhole(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	cfg.Dialect = grammar.DialectArsa
	refused := []string{"सुन्दरकरोति", "महागच्छति", "धर्मपश्यति", "रामःच", "धर्मछाया", "तत्च"}
	for i := range refused {
		expectWhole(t, lx, refused[i])
		if grammar.CompileText(lx, refused[i], &cfg).VerifiedWords != 0 {
			t.Logf("%v is verified", refused[i])
		}
		must(t, grammar.CompileText(lx, refused[i], &cfg).VerifiedWords == 0)
	}
	expectSplit(t, lx, "रामश्च", "रामः च")
	expectSplit(t, lx, "धर्मच्छाया", "धर्म छाया")
	expectSplit(t, lx, "नमस्यन्तश्च", "नमस्यन्तः च")
	expectSplit(t, lx, "तपस्यसि", "तपस्यसि")
	expectWhole(t, lx, "देवार्थेन्द्र")
	must(t, grammar.CompileText(lx, "देवार्थेन्द्र", &cfg).VerifiedWords == 1)
}
