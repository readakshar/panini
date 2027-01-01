package sandhi

import (
	"testing"

	"github.com/readakshar/panini/phonetics"
)

func checkJoin(t *testing.T, a, b, want, wantSutra string) {
	t.Helper()
	var out []byte
	res := JoinDevanagari(a, b, &out)
	if !res.Applied || res.Sutra != wantSutra || string(out) != want {
		t.Errorf("%s + %s = %s (%v %s), want %s (%s)", a, b, out, res.Applied, res.Sutra, want, wantSutra)
	}
}

func TestForwardSandhiSvaraHalVisarga(t *testing.T) {
	// Ac-sandhi
	checkJoin(t, "देव", "आलयः", "देवालयः", "6.1.101")
	checkJoin(t, "महा", "इन्द्रः", "महेन्द्रः", "6.1.87")
	checkJoin(t, "सूर्य", "उदयः", "सूर्योदयः", "6.1.87")
	checkJoin(t, "एक", "एकम्", "एकैकम्", "6.1.88")
	checkJoin(t, "इति", "आदि", "इत्यादि", "6.1.77")
	checkJoin(t, "ते", "अपि", "तेऽपि", "6.1.109")
	checkJoin(t, "ते", "एते", "त एते", "8.3.19")
	checkJoin(t, "पाद", "छेदनम्", "पादच्छेदनम्", "6.1.73")

	// Hal-sandhi
	checkJoin(t, "वाक्", "ईशः", "वागीशः", "8.2.39")
	checkJoin(t, "सत्", "चित्", "सच्चित्", "8.4.40")
	checkJoin(t, "तत्", "लीनः", "तल्लीनः", "8.4.60")
	checkJoin(t, "हरिम्", "वन्दे", "हरिंवन्दे", "8.3.23")
	checkJoin(t, "कर्तव्यम्", "इति", "कर्तव्यमिति", "hal-ac")
	checkJoin(t, "सन्", "अस्ति", "सन्नस्ति", "8.3.32")
	checkJoin(t, "पिशाचान्", "च", "पिशाचांश्च", "8.3.7")
	checkJoin(t, "स्नायात्", "शीतेन", "स्नायाच्छीतेन", "8.4.63")
	checkJoin(t, "तत्", "मे", "तन्मे", "8.4.45")
	checkJoin(t, "एतत्", "हि", "एतद्धि", "8.4.62")

	// Visarga-sandhi
	checkJoin(t, "रामः", "च", "रामश्च", "8.3.34")
	checkJoin(t, "नमः", "ते", "नमस्ते", "8.3.34")
	checkJoin(t, "कः", "अपि", "कोऽपि", "6.1.113")
	checkJoin(t, "कृष्णः", "उवाच", "कृष्ण उवाच", "8.3.19")
	checkJoin(t, "पुनः", "इति", "पुनरिति", "8.2.66")
	checkJoin(t, "प्रातः", "विप्राय", "प्रातर्विप्राय", "8.2.66")
}

func hasSplitSLP(word, l, r string) bool {
	var f FlatSplits
	GenerateSplitsFlatMeta(word, &f)
	for i := range f.Count() {
		if f.LeftAt(i) == l && f.RightAt(i) == r {
			return true
		}
	}
	return false
}

func hasSplit(word, wantL, wantR string) bool {
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagari(word, &seq)
	var cands []SplitCandidate
	GenerateSplits(seq, &cands)
	for i := range cands {
		if string(cands[i].Left) == wantL && string(cands[i].Right) == wantR {
			return true
		}
	}
	return false
}

func TestInverseSandhiSplitter(t *testing.T) {
	for _, c := range [][3]string{
		{"इत्यादि", "iti", "Adi"},
		{"तदैव", "tadA", "eva"},
		{"कर्तव्यमिति", "kartavyam", "iti"},
		{"पिशाचांश्च", "piSAcAn", "ca"},
		{"स्नायाच्छीतेन", "snAyAt", "SItena"},
		{"पुनरिति", "punaH", "iti"},
		{"द्रौपद्युवाच", "drOpadI", "uvAca"},
		{"भरतर्षभ", "Barata", "fzaBa"},
		{"व्यवसायाच्च", "vyavasAyAt", "ca"},
		{"तन्मे", "tat", "me"},
		{"सुतावपि", "sutO", "api"},
		{"तेऽपि", "te", "api"},
		{"एतद्धि", "etat", "hi"},
		{"पादच्छेदनम्", "pAda", "Cedanam"},
	} {
		if !hasSplit(c[0], c[1], c[2]) {
			t.Errorf("no split %s -> %s + %s", c[0], c[1], c[2])
		}
	}
}

func TestPratisakhyaCatchesRealOCRCorruption(t *testing.T) {
	var issues []PratisakhyaIssue

	// Valid accented Rigveda 1.1.1 -> 0 issues!
	CheckPratisakhya("अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् ।", ShakhaRigveda, &issues)
	if len(issues) != 0 {
		t.Fatalf("got %d issues", len(issues))
	}

	// Real v2 Samaveda OCR loop hallucination (`꣡꣢꣣꣤`) -> caught immediately!
	CheckPratisakhya("त्व꣡꣢꣣꣤꣡꣢꣣꣤", ShakhaSamaveda, &issues)
	if len(issues) < 1 || issues[0].Code != "stacked-accent-loop" {
		t.Fatalf("got %+v", issues)
	}

	// Double matra & double halanta -> caught immediately!
	issues = issues[:0]
	CheckPratisakhya("किा क््क", ShakhaGeneric, &issues)
	if len(issues) != 2 {
		t.Fatalf("got %+v", issues)
	}
}

func TestPratisakhyaRealCorpusEdgeCases(t *testing.T) {
	var issues []PratisakhyaIssue
	check := func(text string, shakha Shakha, n int) {
		t.Helper()
		issues = issues[:0]
		CheckPratisakhya(text, shakha, &issues)
		if len(issues) != n {
			t.Fatalf("%s: got %+v, want %d issues", text, issues, n)
		}
	}

	// Attested Benfey Samaveda 4-mark distinct musical stack + candrabindu virama (U+A8F3) -> 0 issues!
	check("त्वꣳ मे꣢꣯꣣꣬ष्यः꣢꣯ ।", ShakhaSamaveda, 0)

	// Attested Shukla Yajurveda Vedic anusvara antargomukha (U+1CE9) + svarita -> 0 issues!
	check("अ॒ग्नेर्ᳩ सु॒प्रती॑को", ShakhaShuklaYajurveda, 0)

	// Attested Rigveda anudatta+svarita kampa (U+0952+U+0951) -> 0 issues!
	check("अ॒ग्नि॒॑मीळे", ShakhaRigveda, 0)

	// Real OCR bugs observed in Weber & Chandogya:
	// 1. accent-before-matra (`इन्द्र॑ाय` instead of `इन्द्रा॑य`) + word pinpointing
	check("सः इन्द्र॑ाय ददाति", ShakhaShuklaYajurveda, 1)
	if issues[0].Code != "accent-before-matra" || string(issues[0].Word) != "इन्द्र॑ाय" {
		t.Fatalf("got %+v", issues)
	}

	// 2. double-anusvara (`भि॒षजंᳩ` instead of `भि॒षज॑ᳩ`)
	check("भि॒षजंᳩ", ShakhaShuklaYajurveda, 1)
	if issues[0].Code != "double-anusvara" {
		t.Fatalf("got %+v", issues)
	}

	// 3. orphan-halanta after vowel/anusvara (`अ्रोतः`, `अदा॑ᳩ्य`)
	check("अ्रोतः अदा॑ᳩ्य", ShakhaShuklaYajurveda, 2)
	if issues[0].Code != "orphan-halanta" {
		t.Fatalf("got %+v", issues)
	}

	// 4. zero-as-abbrev warning (`दे०` instead of `दे॰`)
	check("दे०", ShakhaShuklaYajurveda, 1)
	if issues[0].Code != "zero-as-abbrev" || issues[0].Severity != IssueSeverityWarning {
		t.Fatalf("got %+v", issues)
	}

	// 5. Vedic svara transition (8.2.4 anudatta-before-svarita):
	// `अ॒पां॑` has anudātta directly before non-yaṇ svarita -> warning!
	check("अ॒पां॑", ShakhaShuklaYajurveda, 1)
	if issues[0].Code != "anudatta-before-svarita" || issues[0].Severity != IssueSeverityWarning {
		t.Fatalf("got %+v", issues)
	}

	// Valid Vedic patterns: plain anudātta, intervening udātta, yaṇ-sandhi syllable, avagraha elision -> 0 warnings!
	check("अ॒पां अ॒ग्निमी॑ळे अ॒श्व्यं॑ ते॒ऽव॑न्तु", ShakhaRigveda, 0)
}

// Round 2: every split candidate re-joins to the word (sandhi(split(w)) == w); inverses that the
// forward rules would never produce are not offered.
func TestSplitCandidatesRejoinConsistently(t *testing.T) {
	for _, c := range [][3]string{
		{"pravara", "pro", "ara"},                // o + a is pūrvarūpa (pro'ra), not av
		{"BagaruciraH", "BagaH", "uciraH"},       // aḥ never becomes r
		{"SakuntalA", "Sakun", "talA"},           // n + t is ṃst (8.3.7)
		{"candanakuNkuma", "candan", "akuNkuma"}, // ṅamuṭ would double the n
		{"atiSayita", "atiSi", "ita"},            // i + i is ī, never yi
	} {
		if hasSplitSLP(c[0], c[1], c[2]) {
			t.Errorf("unwanted split %s -> %s + %s", c[0], c[1], c[2])
		}
	}
	if !hasSplitSLP("svargate", "svar", "gate") { // r-final pada keeps r
		t.Error("svargate")
	}
	if !hasSplitSLP("haririti", "hariH", "iti") { // iḥ + vowel -> ir
		t.Error("haririti")
	}
	checkJoin(t, "पुनर्", "अपि", "पुनरपि", "hal-ac")
}

// The rule of the junction of `word` that leaves `l` and `r`, or "" where the lattice is offered none.
func junctionRule(word, l, r string) string {
	var f FlatSplits
	GenerateJunctionsFlat(word, &f)
	for i := range f.Count() {
		if f.LeftAt(i) == l && f.RightAt(i) == r {
			return f.Rules[i]
		}
	}
	return ""
}

// A letter stands unchanged at a junction only where no rule that must apply would have changed it: a visarga
// before c, ṭ or t is ś, ṣ or s (8.3.34), a t before a palatal is c (8.4.40), and ch takes c before it after a short
// vowel (6.1.73), so that rāmaḥca, tatca and dharmachāyā are no joins and rāmaś ca, tac ca, dharmacchāyā are.
func TestUnchangedJoinsAreThoseSandhiLeaves(t *testing.T) {
	for _, c := range [][4]string{
		{"rAmaHca", "rAmaH", "ca", ""},
		{"rAmaHtatra", "rAmaH", "tatra", ""},
		{"rAmaHwIkA", "rAmaH", "wIkA", ""},
		{"tatca", "tat", "ca", ""},
		{"tatSivaH", "tat", "SivaH", ""},
		{"DarmaCAyA", "Darma", "CAyA", ""},
		{"rAmaSca", "rAmaH", "ca", "visarga"},
		{"rAmastatra", "rAmaH", "tatra", "visarga"},
		{"tacca", "tat", "ca", "scutva"},
		{"tacCivaH", "tat", "SivaH", "chatva"},
		{"DarmacCAyA", "Darma", "CAyA", "tuk-agama"},
		{"lakzmIcCAyA", "lakzmI", "CAyA", "tuk-agama"},
		// Kept before k, kh, p, ph (8.3.37) and a sibilant (8.3.36), and before a stop that a sibilant follows
		// (8.3.35); after a long vowel the c before ch is an option (6.1.76).
		{"rAmaHkaroti", "rAmaH", "karoti", "visarga-kept"},
		{"rAmaHSete", "rAmaH", "Sete", "visarga-kept"},
		{"puruzaHtsaruH", "puruzaH", "tsaruH", "visarga-kept"},
		{"tatkaroti", "tat", "karoti", "cartva"},
		{"lakzmICAyA", "lakzmI", "CAyA", "samasa"},
	} {
		if got := junctionRule(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%s -> %s + %s: rule %q, want %q", c[0], c[1], c[2], got, c[3])
		}
	}
}
