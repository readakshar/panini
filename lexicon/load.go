// Fills a Lexicon from the tables.

package lexicon

type LexiconOpts struct {
	StrictProvenance bool // only what the CC0 books attest and grammar derives: no legacy_stems.go
}

func LoadCoreLexicon() *Lexicon {
	return LoadLexicon(LexiconOpts{})
}

func addStems(lx *Lexicon, tbl []string) {
	for i := 0; i < len(tbl); i++ {
		lx.Stems.Add(tbl[i])
		markID(&lx.KnownStems, lx.Known.AddSeeded(tbl[i], 0))
	}
}

func addWords(lx *Lexicon, tbl []string) {
	for i := 0; i < len(tbl); i++ {
		lx.Known.Add(tbl[i])
	}
}

// A closed-class word, and beside -m its spelling with anusvāra (evam, evaṃ; 8.3.23).
func addClosed(lx *Lexicon, w string) {
	lx.Closed.Add(w)
	lx.Known.Add(w)
	if len(w) < 3 || w[len(w)-1] != 'm' {
		return
	}
	var nasal []byte
	nasal = append(nasal, w[0:len(w)-1]...)
	nasal = append(nasal, 'M')
	lx.Closed.Add(string(nasal))
}

func addAvyaya(lx *Lexicon, w string) {
	lx.Avyayas.Add(w)
	addClosed(lx, w)
}

func addSarvanama(lx *Lexicon, w string) {
	lx.Sarvanamas.Add(w)
	addClosed(lx, w)
}

// Irregular forms of the verb tables are valid padaccheda pieces, so they are known words too.
func addVerbForms(lx *Lexicon, tbl []string) {
	for i := 0; i < len(tbl); i++ {
		lx.VerbForms.Add(tbl[i])
		lx.Known.Add(tbl[i])
	}
}

func LoadLexicon(opts LexiconOpts) *Lexicon {
	lx := &Lexicon{}
	lx.Stems.Reserve(len(CoreStems) + len(LegacyStems) + len(EpicStems) + len(LegacyLemmas))
	lx.Known.Reserve(len(CoreStems) + len(LegacyStems) + len(EpicStems) + len(LegacyLemmas))
	lx.Samasa.Reserve((len(CorpusStems) + len(OcrStems)) * 16)
	addRoots(lx, DhatuStems[:], AnyEnding)
	addRoots(lx, ThematicStems[:], ThematicRoot)
	addRoots(lx, VrddhiStems[:], VrddhiRoot)
	addRoots(lx, PresentStems[:], PresentStem)
	addRoots(lx, CausativeStems[:], CausativeStem)
	addRoots(lx, ReduplicatedStems[:], PerfectStem)
	addRoots(lx, ParticipleStems[:], NoEnding)
	addRoots(lx, SetDhatus[:], SetRoot)
	addRoots(lx, Class6Dhatus[:], Class6Root)
	addRoots(lx, WeakDhatus[:], WeakRoot)
	addRoots(lx, GunaDhatus[:], GunaRoot)
	addRoots(lx, VrddhiDhatus[:], VrddhiRoot)
	addRoots(lx, AthematicDhatus[:], AthematicStem)
	addRoots(lx, PresentDhatus[:], PresentStem)
	addRoots(lx, DerivedDhatus[:], DerivedStem)
	addRoots(lx, AniwStems[:], Tum)
	addRoots(lx, YakStems[:], PresentStem)
	addRoots(lx, NamaDhatus[:], NamaStem)
	addRoots(lx, VedaSet[:], SetRoot)
	addRoots(lx, VedaWeak[:], WeakRoot)
	addRoots(lx, VedaGuna[:], GunaRoot)
	addRoots(lx, VedaPresent[:], PresentStem)
	addRoots(lx, VedaAthematic[:], AthematicStem)
	addRoots(lx, VedaPerfect[:], PerfectStem)
	addRoots(lx, VedaNama[:], NamaStem)
	loadVeda(lx)
	for i := 0; i < len(NizwaStems); i++ {
		lx.Nizwa.Add(NizwaStems[i])
	}
	for i := 0; i < len(VikaranaRoots); i++ {
		lx.Vikarana.Add(VikaranaRoots[i])
	}
	for i := 0; i < len(CoreUpasargas); i++ {
		lx.Upasargas.Add(CoreUpasargas[i])
	}
	for i := 0; i < len(CoreAvyayas); i++ {
		addAvyaya(lx, CoreAvyayas[i])
	}
	for i := 0; i < len(ExtraAvyayas); i++ {
		addAvyaya(lx, ExtraAvyayas[i])
	}
	for i := 0; i < len(GanaAvyayas); i++ {
		addAvyaya(lx, GanaAvyayas[i])
	}
	addWords(lx, VedicParticles[:])
	for i := 0; i < len(CoreSarvanamas); i++ {
		addSarvanama(lx, CoreSarvanamas[i])
	}
	for i := 0; i < len(ExtraSarvanamas); i++ {
		addSarvanama(lx, ExtraSarvanamas[i])
	}
	for i := 0; i < len(SankhyaForms); i++ {
		addSarvanama(lx, SankhyaForms[i])
	}
	addStems(lx, CoreStems[:])
	addStems(lx, EpicStems[:])
	addWords(lx, CoreWords[:])
	if !opts.StrictProvenance {
		addStems(lx, LegacyStems[:])
		addStems(lx, LegacyLemmas[:])
		addWords(lx, LegacyWords[:])
	}
	LoadNounStems(lx, opts.StrictProvenance)
	for i := 0; i < len(VerbParticles); i++ {
		lx.Closed.Add(VerbParticles[i])
	}
	for i := 0; i < len(FixedNominals); i++ {
		lx.Closed.Add(FixedNominals[i])
		lx.Known.Add(FixedNominals[i])
	}
	for i := 0; i < len(PronStems); i++ {
		lx.Pron.Add(PronStems[i])
	}
	addVerbForms(lx, VerbForms[:])
	addVerbForms(lx, GanaVerbForms[:])
	addVerbForms(lx, VedicVerbForms[:])
	addVerbForms(lx, NonFiniteForms[:])
	for i := 0; i < len(NonFiniteForms); i++ {
		lx.NonFinite.Add(NonFiniteForms[i])
	}
	for i := 0; i < len(ShortFinite); i++ {
		lx.ShortFinite.Add(ShortFinite[i])
	}
	addVerbForms(lx, ShortFinite[:])
	for i := 0; i < len(ShortPredicates); i++ {
		lx.ShortFinite.Add(ShortPredicates[i])
		lx.NonFinite.Add(ShortPredicates[i])
	}
	addVerbForms(lx, ShortPredicates[:])
	lx.Closed.IndexShapes()
	lx.Dhatus.IndexShapes()
	lx.Nizwa.IndexShapes()
	lx.Vikarana.IndexShapes()
	lx.VerbForms.IndexShapes()
	lx.NonFinite.IndexShapes()
	lx.ShortFinite.IndexShapes()
	lx.Avyayas.IndexShapes()
	lx.Sarvanamas.IndexShapes()
	lx.Stems.IndexShapes()
	lx.Known.IndexShapes()
	lx.Samasa.IndexShapes()
	lx.Names.IndexShapes()
	lx.Sup.Build(SupEnds[:])
	lx.Tin.Build(TinEnds[:])
	lx.indexSureEndings()
	lx.Krt.Build(KrtEnds[:])
	lx.Tad.Build(AbstractEnds[:])
	lx.Ka.Build(KaEnds[:])
	BuildFirstByteBuckets(UpaSurfaces[:], &lx.UpaLo, &lx.UpaHi)
	BuildSecondLetters(UpaSurfaces[:], &lx.UpaSecond)
	BuildSecondLetters(NominalPrefixes[:], &lx.PrefixSecond)
	LoadPriors(lx, opts.StrictProvenance)
	loadPrintedForms(lx)
	for i := 0; i < len(LyapForms); i++ {
		lx.Lyap.Add(LyapForms[i])
	}
	lx.Lyap.IndexShapes()
	loadKvip(lx)
	loadMisread(lx)
	loadWholeWords(lx)
	LoadReach(lx)
	return lx
}
