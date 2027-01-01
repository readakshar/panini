package grammar

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/sandhi"
)

// must fails the test where Fox's assert would.
func must(t *testing.T, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("assertion failed")
	}
}

func TestDialectLayeringLaukikaVsChandasaVsArsa(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()

	// Vedic form `देवासः` (devāsaḥ, 7.1.50 āj jaser asuk)
	cfgLauk := DefaultConfig()
	cfgLauk.Dialect = DialectLaukika
	rLauk := CompileText(lx, "देवासः", &cfgLauk)
	must(t, !rLauk.Passed())
	must(t, rLauk.ErrorCount == 1)

	cfgVed := DefaultConfig()
	cfgVed.Dialect = DialectChandasa
	cfgVed.Shakha = sandhi.ShakhaRigveda
	rVed := CompileText(lx, "देवासः", &cfgVed)
	must(t, rVed.Passed())

	// Epic/Ārṣa gerund `प्राप्त्वा` (upasarga pra + -tvā): error in Laukika, warning in Arsa!
	rGl := CompileText(lx, "प्राप्त्वा", &cfgLauk)
	must(t, !rGl.Passed())

	cfgArsa := DefaultConfig()
	cfgArsa.Dialect = DialectArsa
	rGa := CompileText(lx, "प्राप्त्वा", &cfgArsa)
	must(t, rGa.Passed())
	must(t, rGa.WarningCount == 1)
}

func TestRealVedicAndGitaPassWhileOCRErrorsFail(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()

	// Bhagavad Gītā 1.1 under Ārṣa dialect -> passes + exact 32-syllable Anuṣṭubh!
	cfgGita := DefaultConfig()
	cfgGita.Dialect = DialectArsa
	rg := CompileText(lx, "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः । मामकाः पाण्डवाश्चैव किमकुर्वत सञ्जय ॥", &cfgGita)
	must(t, rg.Passed())
	must(t, rg.Meter.Exact)
	must(t, rg.Meter.Syllables == 32)

	// Ṛgveda 1.1.1 under Chāndasa/Rigveda -> passes + exact 24-syllable Gāyatrī!
	cfgRv := DefaultConfig()
	cfgRv.Dialect = DialectChandasa
	cfgRv.Shakha = sandhi.ShakhaRigveda
	rrv := CompileText(lx, "अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् । होता॑रं रत्न॒धात॑मम् ॥", &cfgRv)
	must(t, rrv.Passed())
	must(t, rrv.Meter.Exact)
	must(t, rrv.Meter.Syllables == 24)

	// 19th-century print `धर्म्मः` -> info (passes!) when allow_19c_ortho=true
	r19 := CompileText(lx, "धर्म्मः", &cfgGita)
	must(t, r19.Passed())
	must(t, r19.InfoCount == 1)

	// Corrupted OCR: illegal padānta + voicing clash + stacked Samaveda loop -> HARD ERRORS!
	rbad := CompileText(lx, "धर्म्ख् अग्त्द त्व꣡꣢꣣꣤", &cfgRv)
	must(t, !rbad.Passed())
	must(t, rbad.ErrorCount >= 3)
}

func TestRealCorpusHardeningRegression(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()

	// Bhagavad Gītā & Bhāgavatam attested forms:
	// - `यज्ज्ञात्वा` (j+j+ñ = geminate stop + nasal)
	// - `जीर्णान्य् अन्यानि` (mid-sentence yaṇ-sandhi final -y)
	// - `कार्त्स्न्यम्` (5-consonant Sanskrit cluster r-t-s-n-y)
	// - `तेꣷहसोऽखिलात्` (U+A8F7 candrabindu avagraha)
	// - `ॐ` (U+0950 Om)
	cfgArsa := DefaultConfig()
	cfgArsa.Dialect = DialectArsa
	cfgArsa.CheckMeter = false
	rg := CompileText(lx, "ॐ यज्ज्ञात्वा जीर्णान्य् अन्यानि कार्त्स्न्यम् तेꣷहसोऽखिलात् ॥", &cfgArsa)
	must(t, rg.Passed())
	must(t, rg.ErrorCount == 0)

	// 19th-century hyphenated line break + Müller superscript page header + etymological `मद्च्युतं॑`
	cfgRv := DefaultConfig()
	cfgRv.Dialect = DialectChandasa
	cfgRv.Shakha = sandhi.ShakhaRigveda
	cfgRv.CheckMeter = false
	rrv := CompileText(lx, "१६–२३¹ पिप्पलादमुप-\nसन्नाः मद्च्युतं॑ आ॒दि॒त्येभ्य॑स्त्वा ।", &cfgRv)
	must(t, rrv.Passed())
	must(t, rrv.ErrorCount == 0)

	// Real OCR corruptions discovered in Chandogya / Weber (Arabic/Bengali/Latin injection + voicing clash + ञ्ग)
	rcorrupt := CompileText(lx, "खراط् परमात्मोपाসনसाधनं जा॒ग्तेभ्यः॒ ओमितिञ्गायति", &cfgRv)
	must(t, !rcorrupt.Passed())
	must(t, rcorrupt.ErrorCount >= 4)

	// Internal vowel hiatus: error in strict Laukika, warning in Arsa/Chandasa; ऋ allowed per 6.1.128 (ब्रह्मऋषेः)!
	cfgLauk := DefaultConfig()
	cfgLauk.Dialect = DialectLaukika
	cfgLauk.CheckMeter = false
	rhBad := CompileText(lx, "तेआण्डम्", &cfgLauk)
	must(t, !rhBad.Passed())

	rhR := CompileText(lx, "ब्रह्मऋषेः", &cfgLauk)
	must(t, rhR.Passed())
	must(t, rhR.WarningCount == 0)

	rhVed := CompileText(lx, "प्रउगम्", &cfgRv)
	must(t, rhVed.Passed())
	must(t, rhVed.WarningCount == 1)

	// Hallucinated Vedic tone mark in unaccented Upanishad/Arsa text (`मनसाऽभिक्लि᳕प्तो`) -> caught!
	rStrayTone := CompileText(lx, "मनसाऽभिक्लि᳕प्तो", &cfgArsa)
	must(t, !rStrayTone.Passed())
	must(t, rStrayTone.ErrorCount >= 1)

	// Hyphen-separated philosophical compounds + multi-consonant yaṇ monosyllables (`स्त्र्य्`, `ऽस्त्व्`) + Laukika `विदित्वा`
	rHyph := CompileText(lx, "जहत्-अजहत्-जहदजहद्भेदात् आट्-ग्रहणं ह्य् स्त्र्य् ऽस्त्व् एतत्", &cfgArsa)
	must(t, rHyph.Passed())
	must(t, rHyph.ErrorCount == 0)

	rVid := CompileText(lx, "विदित्वा", &cfgLauk)
	must(t, rVid.Passed())
	must(t, rVid.WarningCount == 0)
}

// A token over the segmentation limit is refused before any junction is generated for it: 8,000 letters
// took 160 MB.
func TestLongTokensGenerateNoJunctions(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	word := strings.Repeat("rAmA", 2000) + "Kk"
	var sg lattice.Lattice
	var regular []byte
	cfg := DefaultConfig()
	must(t, !IsWordVerified(lx, word, true, &cfg, &sg, &regular))
	must(t, sg.Flat.Count() == 0)
}

// One token list with a verdict each: punctuation belongs to no word, and only a Sanskrit word counts as
// the pada whose sandhi final a print carries over.
func TestTokensCarryTheVerdict(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := DefaultConfig()
	for _, w := range []string{"देवासः!", "\"देवासः\"", "“देवासः”", "{देवासः}", "देवासः:", "देवासः?", "(देवासः)"} {
		cfg.Dialect = DialectLaukika
		l := CompileText(lx, w, &cfg)
		must(t, l.WordCount == 1 && l.VerifiedWords == 0 && l.ErrorCount == 1)
		cfg.Dialect = DialectChandasa
		c := CompileText(lx, w, &cfg)
		must(t, c.WordCount == 1 && c.VerifiedWords == 1 && c.ErrorCount == 0)
	}
	cfg.Dialect = DialectLaukika
	for _, w := range []string{"a र्गच्छति", "1 र्गच्छति", "॥ र्गच्छति", "र्गच्छति"} {
		must(t, CompileText(lx, w, &cfg).VerifiedWords == 0)
	}
	must(t, CompileText(lx, "रामः र्गच्छति", &cfg).VerifiedWords == 2)
}

// Leṭ forms are an error in Laukika and verified words in Chandasa, also when one lexicon serves both and has
// the word in memory.
func TestSubjunctivesByDialect(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := DefaultConfig()
	words := []string{"चीकॢपाति", "सुवाति", "प्रसुवाति", "अन्तस्तिष्ठाति", "विभजासि", "भवासि", "जीवासि"}
	for i := 0; i < len(words)*2; i++ {
		w := words[i%len(words)]
		cfg.Dialect = DialectLaukika
		l := CompileText(lx, w, &cfg)
		must(t, l.VerifiedWords == 0 && l.ErrorCount == 1 && l.Diags[0].Code == "non-laukika-vedic")
		cfg.Dialect = DialectChandasa
		c := CompileText(lx, w, &cfg)
		must(t, c.VerifiedWords == 1 && len(c.Diags) == 0)
	}
	// Presents in -āsi and the periphrastic future are Laukika, and so is a noun or particle and asi (vidyā + asi,
	// tattvam + asi), which is no subjunctive: but no division unmakes one (bhavāsi and jīvāsi above).
	cfg.Dialect = DialectLaukika
	r := CompileText(lx, "नायासि गृह्णासि ददासि यासि वेत्तासि", &cfg)
	must(t, r.VerifiedWords == r.WordCount && len(r.Diags) == 0)
	joined := CompileText(lx, "विद्यासि सहासि मायासि तत्त्वमसि त्वमसि", &cfg)
	must(t, joined.VerifiedWords == joined.WordCount)
	for i := range joined.Diags {
		must(t, joined.Diags[i].Code != "non-laukika-vedic")
	}
}

// Every fault of a long token quotes at most 128 bytes of it, cut between letters.
func TestQuotedWordsAreBounded(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	word := strings.Repeat("कि\u093F", 1000)
	cfg := DefaultConfig()
	r := CompileText(lx, word, &cfg)
	must(t, len(r.Diags) >= 1000)
	for i := range r.Diags {
		q := string(r.Diags[i].Word)
		must(t, len(q) <= 128 && strings.HasSuffix(q, "…"))
		must(t, utf8.ValidString(q) && !strings.ContainsRune(q, '\uFFFD'))
	}
}
