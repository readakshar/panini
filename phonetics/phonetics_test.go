package phonetics

import (
	"strings"
	"testing"
)

func check(t *testing.T, ok bool, what string) {
	t.Helper()
	if !ok {
		t.Error("assertion failed: " + what)
	}
}

func eq(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPratyaharaBitmasksAndFeatures(t *testing.T) {
	check(t, InPratyahara(VarnaA, PratyaharaAc()), "a in ac")
	check(t, InPratyahara(VarnaAu, PratyaharaAc()), "au in ac")
	check(t, !InPratyahara(VarnaKa, PratyaharaAc()), "ka not in ac")
	check(t, InPratyahara(VarnaKa, PratyaharaHal()), "ka in hal")
	check(t, InPratyahara(VarnaYa, PratyaharaYan()), "ya in yan")
	check(t, InPratyahara(VarnaGa, PratyaharaJas()), "ga in jas")
	check(t, InPratyahara(VarnaDda, PratyaharaJas()), "dda in jas")
	check(t, InPratyahara(VarnaTta, PratyaharaKhar()), "tta in khar")
	check(t, !InPratyahara(VarnaDda, PratyaharaKhar()), "dda not in khar")
	check(t, PratyaharaByName("ac") == PratyaharaAc(), "by name ac")
	check(t, PratyaharaByName("hal") == PratyaharaHal(), "by name hal")

	check(t, IsSavarnaVowel(VarnaA, VarnaAa), "a aa")
	check(t, IsSavarnaVowel(VarnaR, VarnaL), "r l")
	check(t, !IsSavarnaVowel(VarnaA, VarnaI), "a i")
	check(t, YanOf(VarnaI) == VarnaYa, "yan i")
	check(t, YanOf(VarnaU) == VarnaVa, "yan u")
	check(t, GunaOf(VarnaI) == VarnaE, "guna i")
	check(t, VrddhiOf(VarnaO) == VarnaAu, "vrddhi o")
	check(t, ToJas(VarnaTta) == VarnaDda, "jas t")
	check(t, ToCar(VarnaDda) == VarnaTta, "car d")
	check(t, HomorganicNasal(VarnaKa) == VarnaNga, "nasal k")
	check(t, HomorganicNasal(VarnaPa) == VarnaMa, "nasal p")
}

func TestDevanagariRoundtripAndVedicAccents(t *testing.T) {
	gita := "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः"
	var seq []Phoneme
	DecodeDevanagari(gita, &seq)

	var back []byte
	EncodeDevanagari(seq, &back)
	eq(t, back, gita)

	var slp []byte
	EncodeSLP1(seq, &slp)
	eq(t, slp, "Darmakzetre kurukzetre samavetA yuyutsavaH")

	var iast []byte
	EncodeIAST(seq, &iast)
	eq(t, iast, "dharmakṣetre kurukṣetre samavetā yuyutsavaḥ")

	// Rigveda 1.1.1 with Vedic accents (udātta/anudātta/svarita) + Vedic ळ
	rv := "अ॒ग्निमी॑ळे पु॒रोहि॑तम्"
	seq = seq[:0]
	DecodeDevanagari(rv, &seq)
	back = back[:0]
	EncodeDevanagari(seq, &back)
	eq(t, back, rv)
}

func TestIASTDecodeRoundtrip(t *testing.T) {
	sample := "dharmakṣetre kurukṣetre samavetā yuyutsavaḥ"
	var seq []Phoneme
	DecodeIAST(sample, &seq)

	var deva []byte
	EncodeDevanagari(seq, &deva)
	eq(t, deva, "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः")

	var iast []byte
	EncodeIAST(seq, &iast)
	eq(t, iast, sample)

	// Test ṛ, ñ, ṅ, ṭ, ḍ, ṇ, ś, ṃ, avagraha
	seq = seq[:0]
	DecodeIAST("ṛgvedaḥ sañjayaḥ śaṅkhaṃ te'pi", &seq)
	deva = deva[:0]
	EncodeDevanagari(seq, &deva)
	eq(t, deva, "ऋग्वेदः सञ्जयः शङ्खं तेऽपि")
}
func assertRoman(t *testing.T, src, expected string, resolveYan bool) {
	t.Helper()
	var out, err []byte
	ok := RomanizeSanskritIAST(src, resolveYan, &out, &err)
	check(t, ok, src)
	eq(t, out, expected)
}

func TestVedicAufrechtRomanizeRigvedaYajurvedaSamaveda(t *testing.T) {
	// Rigveda 1.1.1 + hemistich reset + digits
	assertRoman(t, "अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् ।", "agnímīḻe puróhitaṃ yajñásya devámṛtvíjam ।", false)
	assertRoman(t, "होता॑रं रत्न॒धात॑मम् ॥ १ ॥", "hótāraṃ ratnadhā́tamam ॥ 1 ॥", false)
	// Successive udāttas & independent svaritas
	assertRoman(t, "एकं॒ सद्विप्रा॑ बहु॒धा व॑दन्त्य॒ग्निं य॒मं मा॑त॒रिश्वा॑नमाहुः ॥", "ékaṃ sádvíprā bahudhā́ vadantyagníṃ yamáṃ mātaríśvānamāhuḥ ॥", false)
	assertRoman(t, "क्व॑ वो॒ गावो॒ न र॑ण्यन्ति ॥", "kvà vo gā́vo ná raṇyanti ॥", false)
	assertRoman(t, "दि॒वी॑व॒ चक्षु॒रात॑तम् ॥", "divī̀va cákṣurā́tatam ॥", false)
	// Rigveda kampa & pluta
	assertRoman(t, "म॒क्ष्वि१॒॑त्था धि॒या न॑रा ॥", "makṣvìtthā́ dhiyā́ narā ॥", false)
	assertRoman(t, "यो रा॒यो॒३॒॑ऽवनि॑र्म॒हान्त्सु॑पा॒रः सु॑न्व॒तः सखा॑ ।", "yó rāyò'vánirmahā́ntsupāráḥ sunvatáḥ sákhā ।", false)
	assertRoman(t, "ति॒र॒श्चीनो॒ वित॑तो र॒श्मिरे॑षाम॒धः स्वि॑दा॒सी३दु॒परि॑ स्विदासी३त् ।", "tiraścī́no vítato raśmíreṣāmadháḥ svidāsī́3dupári svidāsī3t ।", false)
	// Weber Vājasaneyi independent svaritas below (U+1CD6 hook & U+1CD5 aggravated curl)
	assertRoman(t, "द्यौर॑सि पृथि॒व्य᳖सि ।", "dyaúrasi pṛthivyàsi ।", false)
	assertRoman(t, "उ॒र्व᳕न्तरि॑क्ष॒मन्वे॑मि ॥ ७ ॥", "urvàntárikṣamánvemi ॥ 7 ॥", false)
	assertRoman(t, "पाशै॒र्यो᳕ऽस्मान्द्वेष्टि॒ ।", "pā́śairyò'smā́ndvéṣṭi ।", false)
	// Benfey Sāmaveda numerals + 2r + 3k + 2u + kampa
	assertRoman(t, "अ꣢ग्न꣣ आ꣡ या꣢हि वी꣣त꣡ये꣢ गृणा꣣नो꣢ ह꣣व्य꣡दा꣢तये ।", "ágna ā́ yāhi vītáye gṛṇānó havyádātaye ।", false)
	assertRoman(t, "पु꣣नाने꣡ त꣣꣬न्वा꣢꣯ मि꣣थः꣢꣫ स्वेन꣣ द꣡क्षे꣢ण राजथः ।", "punāné tanvā̀ mitháḥ svéna dákṣeṇa rājathaḥ ।", false)
	assertRoman(t, "क्व꣢ऽ३स्य꣡ वृ꣢ष꣣भो꣡ युवा꣢꣯ तुवि꣣ग्री꣢वो꣣ अ꣡ना꣢नतः ।", "kvà'syá vṛṣabhó yúvā tuvigrī́vo ánānataḥ ।", false)
	assertRoman(t, "क्वे꣡꣢꣯यथ꣣ क्वे꣡द꣢सि ॥ ओ꣡३म् ॥ अ꣡ग्ने꣢ मृ꣣ड़꣢", "kvèyatha kvédasi ॥ ó3m ॥ ágne mṛḻá", false)
	assertRoman(t, "प्रा॒णो य॒॰ । नमउक्तिं । न॒मउ॑क्तिं", "prāṇó ya… । nama-uktiṃ । namá-uktiṃ", false)
	assertRoman(t, "च॒म्व१ः॒॑ सुपू॑र्णाः । ह॒रीणां॑ र॒थ्य१ं॒॑ विव्र॑तानां", "camvàḥ súpūrṇāḥ । harī́ṇāṃ rathyàṃ vívratānāṃ", false)
	// Diphthongs & ळ/ऌ & Vedic signs
	assertRoman(t, "द्यौर्न प्र॑थि॒ना शवः॑ ॥", "dyaúrná prathinā́ śávaḥ ॥", false)
	assertRoman(t, "स꣡ꣳहः अ꣡ꣲ प꣣ᳵक त꣣ᳶप मा꣡ᳪं᳭सो", "sáṃháḥ áṃ paẖka taḫpa mā́ṃsó", false)
	// Optional Pāṇini 8.2.4 yaṇ-sandhi independent svarita recovery (RV 1.8.8a: evā́ hy àsya!)
	assertRoman(t, "ए॒वा ह्य॑स्य सू॒नृता॑ विर॒प्शी गोम॑ती म॒ही ।", "evā́ hyasya sūnṛ́tā virapśī́ gómatī mahī́ ।", false)
	assertRoman(t, "ए॒वा ह्य॑स्य सू॒नृता॑ विर॒प्शी गोम॑ती म॒ही ।", "evā́ hyàsya sūnṛ́tā virapśī́ gómatī mahī́ ।", true)

	// Unsupported/mixed marks must be refused cleanly
	var out, err []byte
	check(t, !RomanizeSanskritIAST("अ॒ग्न꣡", false, &out, &err), "mixed")
	check(t, strings.Contains(string(err), "together"), "together")
	out, err = out[:0], err[:0]
	check(t, !RomanizeSanskritIAST("अ꣢ग्न꣡꣯ आ꣡", false, &out, &err), "1r")
	check(t, strings.Contains(string(err), "1r"), "1r message")
}

func TestRomanizeNeverLeaksDevanagari(t *testing.T) {
	// Orphan virama / mātrā / nukta and the edition letters ऱ ऩ must not reach the IAST output.
	srcs := []string{"निद्रयापहृतो ्भृशम्", "सु्क्लृप्ताः", "युतावपि ां", "ध॒ऱ्षा मानु॑षः लोकाऩ्"}
	for _, src := range srcs {
		var out, err []byte
		check(t, RomanizeSanskritIAST(src, false, &out, &err), src)
		for _, c := range string(out) {
			check(t, c < 0x900 || c > 0x97F || c == 0x964 || c == 0x965, src)
		}
	}
	var o2, e2 []byte
	check(t, RomanizeSanskritIAST("ध॒ऱ्षा", false, &o2, &e2), "romanize")
	check(t, strings.Contains(string(o2), "rṣ"), "rṣ")
}

func rt(deva string, toSLP bool) bool {
	var seq []Phoneme
	DecodeDevanagariText(deva, &seq)
	var roman []byte
	if toSLP {
		EncodeSLP1Text(seq, &roman)
	} else {
		EncodeIASTText(seq, &roman)
	}
	var backSeq []Phoneme
	if toSLP {
		DecodeSLP1Text(string(roman), &backSeq)
	} else {
		DecodeIASTText(string(roman), &backSeq)
	}
	var back []byte
	EncodeDevanagariText(backSeq, &back)
	var want []byte
	NormalizeNFC(deva, &want)
	return string(back) == string(want)
}

// Round 2: `convert` is lossless deva -> iast/slp1 -> deva (accents, svaras, nukta, र्ऋ, digits,
// newlines, candrabindu + anudatta, hiatus, ॐ all survive).
func TestLosslessTransliterationRoundtrip(t *testing.T) {
	cases := []string{
		"अ॒ग्निमी॑ळे पु॒रोहि॑तं ॥ 1.1.1 ॥",
		"अ꣡ग्न꣢ आ꣡ या꣢हि वी꣡त꣢ये ॥१॥",
		"दे॒वेभि॑र्ऋ॒तावा निर्ऋ॑तिं वाक्हरि",
		"म॒रुत्वाँ॒ अव॑ सोऽहम् चँद्र",
		"गरुड़इव निगूढ़ान्तर प्रउग",
		"ॐ नमः\nशिवाय\tनमः",
		"बर्॒हिः न्॒ यत्",
		"सꣳहिता꣡ यजुः",
		"ऐ औ ऋ ॠ ऌ ळ्ह",
	}
	for _, c := range cases {
		check(t, rt(c, false), "iast "+c)
		check(t, rt(c, true), "slp1 "+c)
	}
	// IAST candrabindu (m̐) reads back as candrabindu, also in the analysis decoder.
	var seq []Phoneme
	DecodeIAST("cam̐dra", &seq)
	check(t, seq[2].V == VarnaCandrabindu, "candrabindu")
}

// Round 2: edition letters (ऱ ऩ ऴ) read as r, n, ḻ for analysis instead of vanishing.
func TestEditionLettersDecodeForAnalysis(t *testing.T) {
	var slp []byte
	DevanagariToSLP1("पर्याप्तुमऱ्हति", &slp)
	eq(t, slp, "paryAptumarhati")
}

// क्लृ is k and the vocalic ḷ of kḷp; लृ elsewhere (लृट्) stays l and ṛ. `convert` keeps both as printed.
func TestVocalicLAfterK(t *testing.T) {
	var slp []byte
	DevanagariToSLP1("क्लृप्तम् लृट्", &slp)
	eq(t, slp, "kxptam lfw")
	check(t, rt("क्लृप्तम् लृट्", false) && rt("क्लृप्तम् लृट्", true), "roundtrip")
}

// Round 2: untrusted input is reduced to valid UTF-8 without stray controls.
func TestSanitizeUntrustedInput(t *testing.T) {
	var out []byte
	bad := []byte{0xE0, 0xA4, 0x95, 0xFF, 0x01, 'a'}
	SanitizeInput(string(bad), &out)
	eq(t, out, "क\uFFFD a")
	out = out[:0]
	SanitizeInput("राम\tसीता\n", &out)
	eq(t, out, "राम\tसीता\n")
}

// NFCOf leaves alone just the texts that NFC would: marks in the order of their classes are such.
func TestTextsInNFCAreKnownAsSuch(t *testing.T) {
	cases := []string{"तत्व॒॑र्या", "तत्व॒॑र्या", "क्॑", "क्॑", "क॒᳭", "क़ख", "न्या॒᳚"}
	for _, c := range cases {
		var want []byte
		NormalizeNFC(c, &want)
		var buf []byte
		check(t, NFCOf(c, &buf) == string(want), c)
		check(t, needsNFC(c) || c == string(want), c)
	}
	check(t, !needsNFC(cases[0]), "first")
}

// One syllable of agním has the udātta, and the marks before and after it are none of their own (6.1.158, 8.4.66); a
// line without marks has no accents that are known.
func TestAccentsAreReadOnlyWhereATextHasThem(t *testing.T) {
	var a Accents
	var marks []uint8
	text := "अ॒ग्निमी॑ळे"
	ReadAccents(text, &a)
	a.OfRange(0, len(text), &marks)
	want := []uint8{AccentMarkNone, AccentMarkUdatta, AccentMarkNone, AccentMarkNone}
	if len(marks) != 4 {
		t.Fatalf("marks: %v", marks)
	}
	for i := range want {
		check(t, marks[i] == want[i], "mark")
	}
	ReadAccents("अग्निमीळे", &a)
	check(t, len(a.At) == 0, "unmarked")
}
