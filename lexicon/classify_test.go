package lexicon

import (
	"testing"
)

func expectIn(t *testing.T, lx *Lexicon, words []string, vedic bool, kind PratyayaKind, tag string) {
	for i := 0; i < len(words); i++ {
		k, suf := lx.ClassifyWord(words[i], vedic)
		en, _ := DescribePratyaya(k, suf, false, false)
		if k != kind || !(en == tag) {
			t.Logf("%v: %v, expected %v", words[i], en, tag)
		}
		assertAt(t, k == kind && en == tag)
	}
}

func expect(t *testing.T, lx *Lexicon, words []string, kind PratyayaKind, tag string) {
	expectIn(t, lx, words, false, kind, tag)
}

// -āti: laṭ of class 9, ā-roots and reduplicated stems against leṭ of thematic and root stems.
func TestAtiPresentVsSubjunctive(t *testing.T) {
	lx := LoadCoreLexicon()
	present := [28]string{
		"gfhRAti", "jAnAti", "dadAti", "daDAti", "jahAti", "krIRAti", "punAti", "lunAti", "baDnAti", "aSnAti",
		"mfnAti", "stfnAti", "vfnAti", "yAti", "BAti", "pAti", "vAti", "AyAti", "prayAti", "viBAti",
		"vijAnAti", "pratigfhRAti", "vidaDAti", "upayAti", "nAyAti", "muzRAti", "maTnAti", "snAti",
	}
	expect(t, lx, present[:], PratyayaKindTinanta, "3sg.pres.act")
	// A long reduplicant (vāvṛdh-, sīṣadh-) makes no laṭ in -āti, so these are leṭ in any dialect.
	subjunctive := [20]string{
		"BavAti", "gamAti", "hanAti", "karAti", "asAti", "yajAti", "patAti", "jIvAti", "vadAti", "pibAti",
		"kalpayAti", "sUdayAti", "vAvfDAti", "sIzaDAti", "cIkxpAti", "cIklfpAti", "suvAti", "prasuvAti", "antastizWAti", "patirjIvAti",
	}
	expect(t, lx, subjunctive[:], PratyayaKindVedicTinanta, "3sg.subj.ved")
	nominal := [6]string{"dvijAti", "arAti", "cakArAti", "saMpAti", "sampAti", "senApati"}
	expect(t, lx, nominal[:], PratyayaKindNone, "")
	// The prefix ati after another pada.
	fusedAti := [7]string{"viSezeRAti", "suKenAti", "nAmnAti", "BUtvAti", "rAjaputrAti", "pApmAti", "prajajvAlAti"}
	expect(t, lx, fusedAti[:], PratyayaKindNone, "")
	afterPada := [1]string{"pASErbaDnAti"}
	for i := 0; i < len(afterPada); i++ {
		k, _ := lx.ClassifyWord(afterPada[i], false)
		assertAt(t, k != PratyayaKindVedicTinanta)
	}
	vedic := [2]string{"tirAti", "daBAti"}
	expectIn(t, lx, vedic[:], true, PratyayaKindVedicTinanta, "3sg.subj.ved")
}

// Other Vedic endings need a verbal stem or an a-stem before them.
func TestVedicEndingsNeedTheirStem(t *testing.T) {
	lx := LoadCoreLexicon()
	masi := [3]string{"BarAmasi", "gfRImasi", "nayAmasi"}
	expect(t, lx, masi[:], PratyayaKindVedicTinanta, "1pl.pres.act.ved")
	tvamAsi := [1]string{"tvamasi"}
	expect(t, lx, tvamAsi[:], PratyayaKindTinanta, "2sg.pres.act")
	tana := [3]string{"daDAtana", "juhotana", "kartana"}
	expectIn(t, lx, tana[:], true, PratyayaKindVedicTinanta, "2pl.impv.ved")
	// In Laukika -tana is the verbal noun of a root in -t, in either spelling.
	nouns := [5]string{"kartana", "karttana", "kIrttana", "narttana", "granTana"}
	expect(t, lx, nouns[:], PratyayaKindNone, "")
	ebhih := [3]string{"tEreBiH", "mantrEreBiH", "pratyekameBiH"}
	expect(t, lx, ebhih[:], PratyayaKindNone, "")
	stems := [2]string{"sanAtana", "Ayatana"}
	expect(t, lx, stems[:], PratyayaKindNone, "")
	asah := [2]string{"devAsaH", "janAsaH"}
	expect(t, lx, asah[:], PratyayaKindVedicSubanta, "nom/voc.pl.ved")
	nominative := [7]string{"vyAsaH", "nivAsaH", "awwahAsaH", "AyAsaH", "kftopavAsaH", "maMtrAByAsaH", "taruvAsaH"}
	expect(t, lx, nominative[:], PratyayaKindSubanta, "nom.sg")
}

// The lexical tests try every suffix of a word: a token of 24 KB in -thaḥ took quadratic time.
func TestLongWordsAreReadByTheirLetters(t *testing.T) {
	lx := LoadCoreLexicon()
	ends := [5]string{"TaH", "tana", "Tana", "AsaH", "Ati"}
	for i := 0; i < len(ends); i++ {
		var w []byte
		for i_ := 0; i_ < MaxSegmentBytes; i_++ {
			w = append(w, 'k')
		}
		w = append(w, ends[i]...)
		k, _ := lx.ClassifyWord(string(w), true)
		assertAt(t, k == PratyayaKindSubanta || k == PratyayaKindNone)
		assertAt(t, lx.Memo.Len() == 0)
	}
}

// -n: consonant stems (and compounds in them), augmented pasts, śatṛ nominatives, plural accusatives.
func TestFinalNStemVsPast(t *testing.T) {
	lx := LoadCoreLexicon()
	stems := [32]string{
		"brahman", "Atman", "karman", "nAman", "rAjan", "Bagavan", "DAman", "janman", "mahiman", "preman",
		"varman", "carman", "SArman", "sAman", "vyoman", "sIman", "grAvan", "aDvan", "yajvan", "pUzan",
		"aryaman", "paramAtman", "mahArAjan", "viSvakarman", "parabrahman", "puRyakarman", "akarman", "yogin", "hastin", "maGavan",
		"parijman", "vftrahan",
	}
	expect(t, lx, stems[:], PratyayaKindSubanta, "voc.sg/stem")
	past := [10]string{
		"agacCan", "aBavan", "upAgacCan", "akurvan", "pratyagacCan", "Asan", "agaman", "anaman", "atakzan", "abruvan",
	}
	expect(t, lx, past[:], PratyayaKindTinanta, "past/impf")
	// nu-class pasts, a fused particle before the augment, and unaugmented Vedic injunctives.
	nuPast := [8]string{"akfRvan", "astuvan", "aSaknuvan", "ihAgaman", "cABavan", "gman", "daBan", "vocan"}
	expect(t, lx, nuPast[:], PratyayaKindTinanta, "past/impf")
	nuParticiple := [4]string{"kfRvan", "stuvan", "tanvan", "lihan"}
	expect(t, lx, nuParticiple[:], PratyayaKindKrt, "pres.part.act.nom.sg")
	// etat before a nasal, and a perfect: no participle.
	neither := [2]string{"etan", "jagan"}
	expect(t, lx, neither[:], PratyayaKindNone, "")
	participle := [6]string{"kurvan", "gacCan", "Bavan", "paSyan", "SfRvan", "prahasan"}
	expect(t, lx, participle[:], PratyayaKindKrt, "pres.part.act.nom.sg")
	plural := [3]string{"ripUn", "agnIn", "pitFn"}
	expect(t, lx, plural[:], PratyayaKindSubanta, "acc.pl.m")
}

// -aḥ and its sandhi form -o: finite duals/plurals and participles against a-stem nominatives.
func TestFinalOVerbalVsNominative(t *testing.T) {
	lx := LoadCoreLexicon()
	dual2 := [5]string{"varzayaTo", "varzayaTaH", "gacCaTo", "BavaTo", "nayaTo"}
	expect(t, lx, dual2[:], PratyayaKindTinanta, "2du.pres.act")
	dual3 := [3]string{"gacCato", "paSyataH", "tizWato"}
	expect(t, lx, dual3[:], PratyayaKindTinanta, "3du.pres.act/pres.part.abl-gen.sg")
	plural1 := [5]string{"BavAmo", "gacCAmaH", "gamizyAmo", "vatsyAmaH", "kurmo"}
	expect(t, lx, plural1[:], PratyayaKindTinanta, "1pl.pres.act")
	ppp := [3]string{"patito", "kupitaH", "rakzito"}
	expect(t, lx, ppp[:], PratyayaKindKrt, "past.part.nom.sg")
	nouns := [12]string{
		"devo", "raTo", "manoraTo", "daSaraTaH", "parvato", "Barato", "rAmo", "saMgrAmaH", "praBAvo", "gato",
		"lohito", "manoraTaH",
	}
	expect(t, lx, nouns[:], PratyayaKindSubanta, "nom.sg")
	// tasil adverbs (5.3.7) on nouns, also on -i stems, are neither duals nor participles.
	tasil := [9]string{
		"samAsataH", "vicArataH", "prasAdataH", "kramataH", "arTataH", "kAmato", "SaktitaH", "yuktitaH", "jAtitaH",
	}
	expect(t, lx, tasil[:], PratyayaKindNone, "indecl")
	vocative := [1]string{"duhitaH"}
	expect(t, lx, vocative[:], PratyayaKindSubanta, "voc.sg")
	rareDual2 := [4]string{"jinvaTaH", "nizIdaTaH", "muYcaTaH", "BakzayizyaTaH"}
	expect(t, lx, rareDual2[:], PratyayaKindTinanta, "2du.pres.act")
	fused := [1]string{"SrotumicCAmaH"}
	expect(t, lx, fused[:], PratyayaKindTinanta, "1pl.pres.act")
	uIDat := [3]string{"asave", "pataye", "haraye"}
	expect(t, lx, uIDat[:], PratyayaKindSubanta, "dat.sg")
}

func TestNineteenthCenturySpelling(t *testing.T) {
	var out []byte
	assertAt(t, UndoubleRepha("Darmma", &out) && string(out) == "Darma")
	assertAt(t, UndoubleRepha("arDDa", &out) && string(out) == "arDa")
	assertAt(t, UndoubleRepha("mUrdDan", &out) && string(out) == "mUrDan")
	assertAt(t, !UndoubleRepha("Darma", &out))
	assertAt(t, HasCarriedSandhi("rdrakzyasi") && HasCarriedSandhi("Scakita") && !HasCarriedSandhi("SrImat"))
}
