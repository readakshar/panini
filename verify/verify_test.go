package verify

import (
	"strings"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/sandhi"
)

func TestTiebreakResolvesRealOcrDisagreements(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()

	cfg := grammar.DefaultConfig()
	cfg.Dialect = grammar.DialectChandasa
	cfg.Shakha = sandhi.ShakhaRigveda

	// Model A: clean Rigveda 1.1.1 (exact 24-syllable Gāyatrī, 0 errors)
	// Model B: OCR corrupted padānta + dropped syllable
	// Model C: OCR Samaveda stacked accent loop hallucination
	cands := []string{
		"अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् । होता॑रं रत्न॒धात॑मम् ॥",
		"अ॒ग्निमी॑ळे पु॒रोहि॑त्ख् य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् । होता॑रं रत्न॒धात॑म् ॥",
		"अ॒ग्निमी॑ळे त्व꣡꣢꣣꣤ पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् ॥",
	}
	dec := Tiebreak(lx, cands, &cfg)
	must(t, dec.BestIndex == 0)
	must(t, !dec.NeedsEscalation)
	must(t, dec.BestScore >= 0.99)

	// When ALL models emit hard Pāṇini errors -> must escalate!
	all_bad := []string{"धर्म्ख् अग्त्द", "किा त्व꣡꣢꣣꣤"}
	dec2 := Tiebreak(lx, all_bad, &cfg)
	must(t, dec2.NeedsEscalation)

	var jbuf []byte
	FormatTiebreakJSON(&dec, &jbuf)
	must(t, strings.Contains(string(jbuf), "\"best_index\":0"))
}

func TestLevel4LexicalAndSvaraTiebreaking(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()

	cfg := grammar.DefaultConfig()
	cfg.Dialect = grammar.DialectChandasa
	cfg.Shakha = sandhi.ShakhaShuklaYajurveda

	// 1. Sarvanāma tie-break: real `त्वयि` beats phonotactically valid OCR confusion `त्वथि`
	p1 := []string{"त्वथि", "त्वयि"}
	d1 := Tiebreak(lx, p1, &cfg)
	must(t, d1.BestIndex == 1)

	// 2. Canonical stem tie-break: `छन्दः॑` beats `हन्दः॑`
	p2 := []string{"हन्दः॑", "छन्दः॑"}
	d2 := Tiebreak(lx, p2, &cfg)
	must(t, d2.BestIndex == 1)

	// 3. Padaccheda tie-break: `ब्रह्मेति` (ब्रह्म + इति) beats `ब्रम्ह्येति`
	p3 := []string{"ब्रम्ह्येति", "ब्रह्मेति"}
	d3 := Tiebreak(lx, p3, &cfg)
	must(t, d3.BestIndex == 1)

	// 4. Vedic svara transition (8.2.4): clean `अ॒पां` beats `अ॒पां॑`
	p4 := []string{"अ॒पां॑", "अ॒पां"}
	d4 := Tiebreak(lx, p4, &cfg)
	must(t, d4.BestIndex == 1)

	// 5. Vedic candrabindu (`अन्नꣳ`) and leading avagraha (`ऽथ`) both lexically verify!
	r_ved := grammar.CompileText(lx, "अन्नꣳ ऽथ", &cfg)
	must(t, r_ved.Passed())
	must(t, r_ved.VerifiedWords == 2)
}

func TestPadacchedaTokenizerAndUnifiedAnalyzeJson(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()

	var tok []byte
	TokenizeSanskritText(lx, "ब्रह्मेति तेऽपि", ptr(grammar.DefaultConfig()), &tok)
	must(t, string(tok) == "ब्रह्म इति ते अपि")

	cfg := grammar.DefaultConfig()
	cfg.Dialect = grammar.DialectChandasa
	cfg.Shakha = sandhi.ShakhaRigveda
	var jout []byte
	FormatAnalyzeJSON(lx, "अ॒ग्निमी॑ळे पु॒रोहि॑तम् ।", &cfg, false, &jout)
	js := string(jout)
	must(t, strings.Contains(js, "\"roman\":\"agnímīḻe puróhitam ।\""))
	must(t, strings.Contains(js, "\"prosody\":"))
	must(t, strings.Contains(js, "\"udatta\""))
	must(t, strings.Contains(js, "\"anudatta\""))
	must(t, strings.Contains(js, "\"compile\":"))
	must(t, strings.Contains(js, "\"grammar\":"))
	must(t, strings.Contains(js, "\"part_details\":"))

	// Recursive multi-way padaccheda + samāsa + upasarga/ayādi guard
	var tok2 []byte
	TokenizeSanskritText(lx, "धर्मक्षेत्रे पाण्डवाश्चैव समवेता किमकुर्वत", ptr(grammar.DefaultConfig()), &tok2)
	t2 := string(tok2)
	must(t, strings.Contains(t2, "धर्म क्षेत्रे"))
	must(t, strings.Contains(t2, "पाण्डवाः च एव"))
	must(t, strings.Contains(t2, "किम् अकुर्वत"))
	must(t, !strings.Contains(t2, "समो एता"))

	// Vocative -pate (7.3.108) and avagraha-consuming padaccheda (reject broken u' splits)
	var j2 []byte
	cfg_l := grammar.DefaultConfig()
	FormatAnalyzeJSON(lx, "वाचस्पते वसोष्पते यतोऽन्वयादितरतश्चार्थेष्वभिज्ञः", &cfg_l, false, &j2)
	js2 := string(j2)
	must(t, strings.Contains(js2, "\"grammar\":\"voc.sg\""))
	must(t, !strings.Contains(js2, "उऽन्वयादित"))
	// No path covers the long token: it is left whole and unverified, not cut at the avagraha alone.
	must(t, strings.Contains(js2, "\"parts\":[\"यतोऽन्वयादितरतश्चार्थेष्वभिज्ञः\"],"))
}

func TestAnalyzeSkipsNumbersAndRestoresSandhiFinals(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var j []byte
	FormatAnalyzeJSON(lx, "जानन्त्य् अप्य् अतुलं चाप्य् ॥ 1.24.7 ॥", &cfg, false, &j)
	js := string(j)
	must(t, !strings.Contains(js, "\"surface\":\"1.24.7\""))
	must(t, strings.Contains(js, "\"parts\":[\"च\",\"अपि\"]"))
	must(t, strings.Contains(js, "\"parts\":[\"अपि\"]"))
	must(t, !strings.Contains(js, "\"verified\":false"))
}

// Round 2: a one-letter OCR slip in a long clean verse is decided on the disputed word (the clamped
// whole-verse score tied before); a dropped visarga alone is escalated, not auto-decided.
func TestTiebreakJudgesDisputedTokens(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	cands := []string{
		"धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सबः । मामकाः पाण्डवाश्चैव किमकुर्वत सञ्जय ॥",
		"धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः । मामकाः पाण्डवाश्चैव किमकुर्वत सञ्जय ॥",
	}
	dec := Tiebreak(lx, cands, &cfg)
	must(t, dec.BestIndex == 1)
	must(t, !dec.NeedsEscalation)
	must(t, dec.BestScore <= 1.0)

	marks := []string{"रामः वनं गच्छति", "राम वनं गच्छति"}
	dec2 := Tiebreak(lx, marks, &cfg)
	must(t, dec2.NeedsEscalation)
}

// Round 2: JSON output stays valid for any input (controls, U+2028, malformed bytes).
func TestJsonEscapeIsAlwaysValid(t *testing.T) {
	var out []byte
	raw := []byte{'"', '\\', 0x01, 0x7F, 0xE2, 0x80, 0xA8, 0xFF, 'x'}
	JSONEscape(&out, string(raw))
	must(t, string(out) == "\"\\\"\\\\\\u0001\\u007f\\u2028\\ufffdx\"")
}

// Round 2: padaccheda work is bounded on pathological input (a 1,200-letter run of one word
// took ~2 s through the 1-step lookahead); such a token is not decomposed.
func TestPadacchedaBoundedOnLongTokens(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var text []byte
	for range 400 {
		text = append(text, "राम"...)
	}
	var out []byte
	TokenizeSanskritText(lx, string(text), ptr(grammar.DefaultConfig()), &out)
	must(t, string(out) == string(text))
}

// Round 2: duplicates of the winning reading do not zero the margin.
func TestTiebreakMarginIgnoresDuplicateWinners(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	cands := []string{"युयुत्सबः", "युयुत्सवः", "युयुत्सवः"}
	dec := Tiebreak(lx, cands, &cfg)
	must(t, dec.BestIndex == 1)
	must(t, dec.Margin > 0.05)
}

// Audio P0: speaker-labeled verse keeps prosody.matra[] and prosody.pitch[] strictly aligned and emits yati.
func TestAnalyzeProsodySpeakerLabelAlignsMatraAndPitch(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	FormatAnalyzeJSON(lx, "अर्जुन उवाच । कर्मण्येवाधिकारस्ते मा फलेषु कदाचन । मा कर्मफलहेतुर्भूर्मा ते सङ्गोऽस्त्वकर्मणि ॥", &cfg, false, &out)
	js := string(out)
	must(t, strings.Contains(js, "\"schema_version\":1"))
	must(t, strings.Contains(js, "\"speaker_stripped\":true"))
	must(t, strings.Contains(js, "\"yati\":[8]"))
	// Count commas inside matra:[...] vs pitch:[...] to assert exact equal length
	mIdx := strings.Index(js, "\"matra\":[")
	pIdx := strings.Index(js, "\"pitch\":[")
	must(t, mIdx >= 0 && pIdx > mIdx)
	mCommas := 0
	i := mIdx + 9
	for i < len(js) && js[i] != ']' {
		if js[i] == ',' {
			mCommas += 1
		}
		i += 1
	}
	pCommas := 0
	j := pIdx + 9
	for j < len(js) && js[j] != ']' {
		if js[j] == ',' {
			pCommas += 1
		}
		j += 1
	}
	must(t, mCommas == pCommas)
	must(t, mCommas == 31)
}

// Flywheel wave 1: tags and diagnostics as `panini analyze` prints them.
func TestAnalyzeFlywheelWave1Words(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var out []byte
	present := []string{"गृह्णाति", "जानाति", "ददाति"}
	for i := range present {
		js := analyzed(lx, present[i], grammar.DialectLaukika, &out)
		must(t, strings.Contains(js, "\"grammar\":\"3sg.pres.act\"") && strings.Contains(js, "\"errors\":0"))
		must(t, strings.Contains(js, "\"verified\":true"))
	}
	// Genuine leṭ keeps its tag in every dialect and stays an error in Laukika.
	must(t, strings.Contains(analyzed(lx, "भवाति", grammar.DialectChandasa, &out), "3sg.subj.ved"))
	must(t, strings.Contains(analyzed(lx, "भवाति", grammar.DialectChandasa, &out), "\"errors\":0"))
	must(t, strings.Contains(analyzed(lx, "भवाति", grammar.DialectLaukika, &out), "non-laukika-vedic"))
	reduplicated := []string{"वावृधाति", "सीषधाति"}
	for i := range reduplicated {
		must(t, strings.Contains(analyzed(lx, reduplicated[i], grammar.DialectChandasa, &out), "\"grammar\":\"3sg.subj.ved\""))
		must(t, strings.Contains(string(out), "\"errors\":0"))
		must(t, strings.Contains(analyzed(lx, reduplicated[i], grammar.DialectLaukika, &out), "non-laukika-vedic"))
	}
	stems := []string{"ब्रह्मन्", "आत्मन्", "कर्मन्"}
	for i := range stems {
		js := analyzed(lx, stems[i], grammar.DialectLaukika, &out)
		must(t, strings.Contains(js, "\"pratyaya\":\"subanta\"") && !strings.Contains(js, "past/impf"))
	}
	must(t, strings.Contains(analyzed(lx, "व॑र्षयथो॒", grammar.DialectChandasa, &out), "\"grammar\":\"2du.pres.act\""))
	js := analyzed(lx, "व्रजगोपनम्", grammar.DialectLaukika, &out)
	must(t, strings.Contains(js, "\"parts\":[\"व्रज\",\"गोपनम्\"]") && strings.Contains(js, "\"verified\":true"))
	// -ave/-aye dative singular on u/i stems and tail-piece classification after sandhi split.
	datJS := analyzed(lx, "असवे", grammar.DialectLaukika, &out)
	must(t, strings.Contains(datJS, "\"grammar\":\"dat.sg\""))
	splitPron := analyzed(lx, "वेश्यासौ", grammar.DialectLaukika, &out)
	must(t, strings.Contains(splitPron, "\"grammar\":\"pron\"") && !strings.Contains(splitPron, "nom/acc.du"))
}
