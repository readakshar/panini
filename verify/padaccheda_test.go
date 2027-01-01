package verify

import (
	"strings"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
)

// Words the core tables know whole are not cut into stems that happen to fit (प्रया + अन्ति, देव + तानां,
// जुष + स्व, कर + वाणि, विद्या + अधरान्).
func TestKnownWordsStayWhole(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	whole := []string{
		"प्रयान्ति", "करवाणि", "जुषस्व", "समभवद्", "देवतानां", "यथावत्", "दधानीति", "व्याजहार", "सेनयोः",
		"विदेहानां", "पदातीनां", "उपधार्य", "विधत्स्व", "चातुर्वर्ण्य", "प्रियतमं", "नरसिंहाय", "पराशरः", "वासुदेवाय",
		"स्वरूपायाः", "अस्माभिः", "विद्याधरान्",
	}
	for i := range whole {
		got := tokenize(lx, whole[i], &cfg, &out)
		if got != whole[i] {
			t.Logf("%v: %v", whole[i], got)
		}
		must(t, got == whole[i])
		must(t, grammar.CompileText(lx, whole[i], &cfg).VerifiedWords == 1)
	}
}

// Negative participles and nouns, augmented verbs and leṭ are one pada (not अकुरु + अतः, अनया + आनाम्),
// known to the compiler or not.
func TestNegatedAndVerbalWordsStayWhole(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	whole := []string{
		"अकुर्वतः", "अनयानाम्", "अजानतः", "अयुध्यमानः", "अनागतस्य", "अव्याहृतं", "अधारयः", "वर्धयामसि", "वावृधाति",
	}
	for i := range whole {
		got := tokenize(lx, whole[i], &cfg, &out)
		if got != whole[i] {
			t.Logf("%v: %v", whole[i], got)
		}
		must(t, got == whole[i])
	}
}

// A token that no path of grammatical pieces covers stays whole, however clear one of its junctions looks: the
// verdict and the division are one parse. What a path covers divides: ca and na before antaḥ, madhura- before
// svara (no madhu- + ra-), devān before the future, not inside it.
func TestUnverifiedTokensStayWhole(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	words := []string{
		"ऊर्द्ध्वमूलमधःशाखमश्वत्थं", "वह्निसमद्युतिच्छम्", "सौम्येति", "अश्वत्थमेनं", "नान्तो", "चार्च्यते", "मधुरस्वराम्", "देवान्गमिष्यति",
	}
	parts := []string{
		"ऊर्द्ध्वमूलमधःशाखमश्वत्थं", "वह्निसमद्युतिच्छम्", "सौम्य इति", "अश्वत्थम् एनं", "न अन्तो", "च अर्च्यते", "मधुर स्वराम्", "देवान् गमिष्यति",
	}
	for i := range words {
		got := tokenize(lx, words[i], &cfg, &out)
		if got != parts[i] {
			t.Logf("%v: %v, expected %v", words[i], got, parts[i])
		}
		must(t, got == parts[i])
		must(t, grammar.CompileText(lx, words[i], &cfg).VerifiedWords == oneFrom(i, 2))
	}
}

// Two readings within the margin are not chosen between (mada- or mad- + ājñayā, asya + adya or asyāt + ya,
// lokāt or lokān + na, tad or tadā + ātmānam), and a word the corpus has is not divided into members less sure than itself: the token
// is verified and shown as printed, the first kind without confidence.
func TestCloseReadingsAreLeftWhole(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	whole := []string{
		"मदाज्ञया", "अस्याद्य", "लोकान्नोद्विजते", "परमात्मेत्युदाहृतः", "यदादित्यगतं", "तदात्मानं", "नराधिपः", "प्रभावः",
	}
	for i := range whole {
		got := tokenize(lx, whole[i], &cfg, &out)
		if got != whole[i] {
			t.Logf("%v: %v", whole[i], got)
		}
		must(t, got == whole[i])
		out = out[:0]
		FormatAnalyzeJSON(lx, whole[i], &cfg, false, &out)
		js := string(out)
		must(t, strings.Contains(string(js), "\"verified\":true"))
		must(t, strings.Contains(string(js), "\"confident\":false") == (i < 6))
	}
	// An unverified token has no confidence either: a Vedic ending in Laukika, the 19th-century slip mahāvāhuḥ.
	refused := []string{"देवासः", "महावाहुः", "शमवेता"}
	for i := range refused {
		out = out[:0]
		FormatAnalyzeJSON(lx, refused[i], &cfg, false, &out)
		js := string(out)
		must(t, strings.Contains(string(js), "\"verified\":false") && strings.Contains(string(js), "\"confident\":false"))
		must(t, tokenize(lx, refused[i], &cfg, &out) == refused[i])
	}
}

// A token over the segmentation limit stays whole, and no junction is generated for it.
func TestLongTokensStayWholeWithoutJunctions(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var word []byte
	for range 2000 {
		word = append(word, "rAmA"...)
	}
	word = append(word, "Kk"...)
	var ts TokenScratch
	lattice.ParseToken(lx, string(word), false, &ts.lat, &ts.parse)
	must(t, !ts.parse.Verified && ts.lat.Flat.Count() == 0 && ts.parse.Best.Count() == 0)
}

// The junction read is the one between attested or more frequent words.
func TestSplitsChooseTheAttestedReading(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	words := []string{
		"अस्माभिर्", "पर्वतवीरुधः", "त्वयोक्तः", "यतिरयं", "शिवाज्ञया", "हिमाचलः", "महेन्द्रेण", "सुरादयः", "कोऽस्ति", "धर्मक्षेत्रे",
		"हिरण्याक्षः", "नाभिपद्येत", "योऽर्च्यते", "त्यजेत्पुत्रः", "भवेदिति", "समाधिमथ", "विषादिभिः", "मदर्थे", "मद्भक्तः", "मत्परः",
		"नासीत्",
	}
	parts := []string{
		"अस्माभिः", "पर्वत वीरुधः", "त्वया उक्तः", "यतिः अयं", "शिव आज्ञया", "हिमाचलः", "महा इन्द्रेण", "सुर आदयः", "कः अस्ति",
		"धर्म क्षेत्रे", "हिरण्य अक्षः", "न अभिपद्येत", "यः अर्च्यते", "त्यजेत् पुत्रः", "भवेत् इति", "समाधिम् अथ", "विष आदिभिः", "मद् अर्थे",
		"मत् भक्तः", "मत् परः", "न आसीत्",
	}
	for i := range words {
		got := tokenize(lx, words[i], &cfg, &out)
		if got != parts[i] {
			t.Logf("%v: %v, expected %v", words[i], got, parts[i])
		}
		must(t, got == parts[i])
		must(t, grammar.CompileText(lx, words[i], &cfg).VerifiedWords == 1)
	}
}

// A token's `verified` is the compiler's verdict: the corrupted दधानोति is not दधान + ऊति, a Vedic ending is
// refused in Laukika, and a line-final चाप्य् is known if misplaced.
func TestTokenAndCompilerAgree(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	refused := []string{
		"दधानोति", "देवासः", "देवासः!", "“देवासः”", "{देवासः}", "देवासः:", "देवासः?", "वावृधाति",
		"सीषधाति",
	}
	for i := range refused {
		out = out[:0]
		FormatAnalyzeJSON(lx, refused[i], &cfg, false, &out)
		js := string(out)
		must(t, strings.Contains(string(js), "\"verified\":false") && strings.Contains(string(js), "\"verified_words\":0"))
	}
	// The label is no pada, so the carried r- stays and the word is refused.
	out = out[:0]
	FormatAnalyzeJSON(lx, "a र्गच्छति", &cfg, false, &out)
	labelled := string(out)
	must(t, !strings.Contains(labelled, "\"verified\":true") && strings.Contains(labelled, "\"verified_words\":0"))
	must(t, strings.Contains(labelled, "\"parts\":[\"र्गच्छति\"]"))
	out = out[:0]
	FormatAnalyzeJSON(lx, "चाप्य्", &cfg, false, &out)
	js := string(out)
	must(t, strings.Contains(string(js), "\"verified\":true") && strings.Contains(string(js), "\"verified_words\":1") && strings.Contains(string(js), "invalid-padanta"))
}

// A sandhi consonant carried over from the pada before is a print convention: it needs a pada before it
// and the 19th-century layer.
func TestCarriedSandhiNeedsPrintLayerAndAPadaBefore(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	carried := []string{"स्तदा", "र्गच्छति"}
	after := []string{"रामः स्तदा", "अग्नि र्गच्छति"}
	for i := range carried {
		must(t, grammar.CompileText(lx, carried[i], &cfg).VerifiedWords == 0)
		must(t, grammar.CompileText(lx, after[i], &cfg).VerifiedWords == 2)
	}
	cfg.Allow19cOrtho = false
	for i := range after {
		must(t, grammar.CompileText(lx, after[i], &cfg).VerifiedWords == 1)
	}
}

// Meghadūta 1-3 in the 1850 Calcutta spelling: exact Mandākrāntā without errors, and its compounds and
// doubled spellings read.
func TestMeghadutaMandakranta(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	verses := []string{
		"कश्चित् कान्ताविरहगुरुणा स्वाधिकारप्रमत्तः शापेनास्तंगमितमहिमा वर्षभोग्येण भर्त्तुः । यक्षश्चक्रे जनकतनयास्नानपुण्योदकेषु स्निग्धच्छायातरुषु वसतिं रामगिर्य्याश्रमेषु ॥",
		"तस्मिन्नद्रौ कतिचिदबलाविप्रयुक्तः स कामी नीत्वा मासान् कनकवलयभ्रंशरिक्तप्रकोष्ठः । आषाढस्य प्रथमदिवसे मेघमाश्लिष्टसानुं वप्रक्रीडापरिणतगजप्रेक्षणीयं ददर्श ॥",
		"तस्य स्थित्वा कथमपि पुरः कौतुकाधानहेतो रन्तर्वाष्पश्चिरमनुचरोराजराजस्य दध्यौ । मेघालोके भवति सुखिनोऽप्यन्यथावृत्ति चेतः कण्ठाश्लेषप्रणयिनि जने किं पुनर्दूरसंस्थे ॥",
	}
	for i := range verses {
		r := grammar.CompileText(lx, verses[i], &cfg)
		must(t, r.Meter.Name == "Mandākrāntā" && r.Meter.Exact)
		must(t, r.ErrorCount == 0 && r.ValidWords == r.WordCount)
	}
	words := []string{"भर्त्तुः", "यक्षश्चक्रे", "प्रथमदिवसे", "ददर्श"}
	for i := range words {
		n := grammar.CompileText(lx, words[i], &cfg).VerifiedWords
		if n != 1 {
			t.Logf("%v is not verified", words[i])
		}
		must(t, n == 1)
	}
}

// oneFrom is 0 before index n and 1 from it on.
func oneFrom(i, n int) int {
	if i < n {
		return 0
	}
	return 1
}
