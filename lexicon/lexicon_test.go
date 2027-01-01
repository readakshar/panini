package lexicon

import "testing"

func TestLexiconLookupsAndPratyaya(t *testing.T) {
	lx := LoadCoreLexicon()

	assertAt(t, lx.IsDhatu("BU"))
	assertAt(t, lx.IsDhatu("kf"))
	assertAt(t, lx.IsDhatu("gacC"))
	assertAt(t, lx.IsAvyaya("ca"))
	assertAt(t, lx.IsAvyaya("iti"))
	assertAt(t, lx.IsUpasarga("pra"))
	assertAt(t, lx.IsUpasarga("prati"))
	assertAt(t, lx.IsSarvanama("aham"))
	assertAt(t, lx.IsSarvanama("tasya"))
	assertAt(t, !lx.IsDhatu("xyz"))

	k1, s1 := MatchPratyaya("devAsaH")
	assertAt(t, k1 == PratyayaKindVedicSubanta && s1 == "AsaH")
	k2, s2 := MatchPratyaya("gacCati")
	assertAt(t, k2 == PratyayaKindTinanta && s2 == "ati")
	k3, s3 := MatchPratyaya("Darmasya")
	assertAt(t, k3 == PratyayaKindSubanta && s3 == "asya")
}

func TestPadantaRestorationAndMorphology(t *testing.T) {
	lx := LoadCoreLexicon()

	// Separately printed sandhi finals (ह्य्, इत्य्, ततस्, राजन्न्, वो, तैर्) and chatva (छ्रुत्वा).
	finals := [8]string{"hy", "ity", "tatas", "rAjann", "vo", "tEr", "CrutvA", "tac"}
	for i := 0; i < len(finals); i++ {
		assertAt(t, lx.IsKnownWord(finals[i]))
	}
	// Declension, conjugation (augment, perfect, upasarga + sandhi), kṛt participles.
	forms := [9]string{"pARqavEH", "aBavat", "jagAma", "vivyADa", "uktaH", "arhasi", "saMprekzya", "abravIt", "BrAtfBiH"}
	for i := 0; i < len(forms); i++ {
		assertAt(t, lx.IsKnownWord(forms[i]))
	}
	// Gibberish and impossible hiatus stay unverified.
	junk := [4]string{"Gqvazwu", "priyaMaH", "kzrapUwaGo", "hatvAaH"}
	for i := 0; i < len(junk); i++ {
		assertAt(t, !lx.IsKnownWord(junk[i]))
	}
	assertAt(t, HasHiatus("priyaMaH"))
	assertAt(t, !HasHiatus("Darma"))
}

// A caller that lives long forgets what it was asked about, and the lexicon reads on as before.
func TestClearCachesForgetsEveryAnswer(t *testing.T) {
	lx := LoadCoreLexicon()
	var scratch []byte
	before := lx.ReadPiece("DarmakzetraM", false, &scratch)
	token := lx.ReadToken("gacCati", false, &scratch)
	assertAt(t, lx.IsKnownWord("pARqavEH"))
	lx.Padas.Put("x", 128, "y")
	assertAt(t, lx.Readings.Len() > 0 && lx.Memo.Len() > 0 && lx.Padas.Words.Len() == 1 && len(lx.Token.Text) > 0)
	lx.ClearCaches()
	assertAt(t, lx.Readings.Len() == 0 && len(lx.ReadingBits) == 0)
	assertAt(t, lx.Memo.Len() == 0 && len(lx.MemoVerdict) == 0)
	assertAt(t, lx.Padas.Words.Len() == 0 && len(lx.Padas.Text) == 0 && len(lx.Padas.Ends) == 0)
	assertAt(t, len(lx.Token.Text) == 0 && len(lx.Walk.Token) == 0)
	assertAt(t, pack(lx.ReadPiece("DarmakzetraM", false, &scratch)) == pack(before))
	assertAt(t, pack(lx.ReadToken("gacCati", false, &scratch)) == pack(token))
	assertAt(t, lx.IsKnownWord("pARqavEH") && lx.Readings.Len() > 0)
}

// The costs of priors.go are arrays read where they stand: each is as long as the table it is listed beside, and
// a junction has a cost under every code. What the books say of legacy_stems.go is no part of priors.go, and is
// not loaded without that table.
func TestPriorsStandBesideTheirTables(t *testing.T) {
	lx := LoadCoreLexicon()
	strict := LoadLexicon(LexiconOpts{StrictProvenance: true})
	assertAt(t, strict.Prior.Len() == len(PadaCosts)+len(OcrPadaCosts) && len(PadaClassicalCosts) == len(PadaCosts))
	assertAt(t, len(OcrStemOpens) == len(OcrStemCosts))
	assertAt(t, strict.TableStem.Len() == len(TableStemCosts) && len(TableStemClassicalCosts) == len(TableStemCosts))
	assertAt(t, lx.TableStem.Len() == len(TableStemCosts)+len(LegacyTableStemCosts))
	assertAt(t, len(LegacyTableStemClassicalCosts) == len(LegacyTableStemCosts))
	var stems WordMap
	loadWords(CorpusStems[:], 0, &stems)
	assertAt(t, len(StemCosts) == stems.Len() && len(VedicStemCosts) == stems.Len() && len(StemIsCompound) == stems.Len())
	assertAt(t, lx.StemRank("deva") == 0 && lx.StemRank(stems.Word(stems.Len()-1)) == stems.Len()-1)
	var ocr WordMap
	loadWords(OcrStems[:], 0, &ocr)
	assertAt(t, ocr.Len() == len(OcrStemCosts) && lx.MemberCount == lx.OcrAt+ocr.Len() && strict.MemberCount == strict.OcrAt+ocr.Len())
	assertAt(t, len(SupEndCosts) == len(SupEnds))
	assertAt(t, len(PadaJunctionCosts) == Junctions && len(SamasaJunctionCosts) == Junctions)
	assertAt(t, len(junctionKeys) == JVowels && JVowels+len(leftVowels)*len(rightVowels) == Junctions)
	assertAt(t, lx.IsFused("cEva") && strict.IsFused("cEva"))
	assertAt(t, lx.IsFused("juhomyasO") && !strict.IsFused("juhomyasO"))
	assertAt(t, lx.Fused.Len() > strict.Fused.Len() && strict.Fused.Len() > 0)
}
