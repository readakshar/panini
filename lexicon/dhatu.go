// Package lexicon: compact SLP1 Sanskrit lexicons (Dhātupāṭha, Avyaya, Upasarga, Pratyaya)
// held in WordMaps for O(1) lookup with zero per-word allocations.

package lexicon

import "strings"

// Lexicon holds the tables a word is looked up in, and what the lookups remember (memo, reach, the reading of the
// last token). It is not safe for use by several goroutines at once: give each goroutine its own, from
// LoadCoreLexicon or LoadLexicon. The package-level tables are never written.
type Lexicon struct {
	Dhatus            WordMap
	DhatuTakes        []byte  // per root stem: the ending groups its grade is open to (root_grades.go)
	Nizwa             WordMap // participle stems in -ta/-na that no root + suffix rule gives
	Avyayas           WordMap
	Upasargas         WordMap
	Sarvanamas        WordMap
	Closed            WordMap // avyayas + sarvanamas
	Stems             WordMap
	Known             WordMap     // unified avyayas + sarvanamas + stems for 1-probe O(1) lookup
	Samasa            WordMap     // corpus stems, most frequent first: compound members and declension heads
	MemberCount       int         // entries of samasa that may stand inside a compound; oblique bases follow them
	OcrAt             int         // the first of the members that only the OCR corpus shows (ocr_stems.go)
	RootPrefix        []uint64    // bit per three-letter beginning of a root stem and what follows it (root_grades.go)
	StemPrefix        []uint64    // bit per three-letter beginning of a short corpus stem (noun_stems.go)
	StemHead          []uint64    // the same for the first four letters of a longer one
	Pron              WordMap     // pronominal a-stems (sarva, anya, eka, ...)
	VerbForms         WordMap     // irregular forms of the verb tables, finite or not
	NonFinite         WordMap     // those of them that are no finite verb (NON_FINITE_FORMS)
	Vikarana          WordMap     // roots that take no ending of the present by themselves (VIKARANA_ROOTS)
	ShortFinite       WordMap     // finite verbs that may be joined to a noun in spite of their length
	Sup               SuffixIndex // of SUP_ENDS, TIN_ENDS, KRT_ENDS
	Tin               SuffixIndex
	Sure              SuffixIndex // of the personal endings of a finite verb for certain (tinanta_sure.go): by id,
	SureEnds          []byte      // their letters, one ending after another (_sure_end),
	SureAt            []uint32    // where each begins there, plus the end of the last,
	SureKinds         []byte      // the kind of each (_ending_kind),
	SureTails         []uint64    // and the last two letters of every finite verb for certain (_has_tail)
	VerbTails         []uint64    // the last two letters of the endings that only a finite verb has (_ends_as_sure_verb)
	UpaSecond         []uint64    // per first letter of an upasarga: bit per second letter of those of UPA_SURFACES
	PrefixSecond      []uint64    // the same of NOMINAL_PREFIXES
	Krt               SuffixIndex
	Tad               SuffixIndex // of ABSTRACT_ENDS, KA_ENDS
	Ka                SuffixIndex
	UpaLo             []int // first-byte buckets into UPA_SURFACES
	UpaHi             []int
	Memo              WordMap // remembered verdicts (memo.go)
	MemoVerdict       []byte
	Padas             TextMemo // printed word -> its padaccheda, for the tokenizer
	Prior             WordMap  // words the corpus has three times or more (priors.go: a word's id is its place in PADA_COSTS)
	ShortWords        WordMap  // short words that the OCR corpus has as printed tokens (ocr_priors.go)
	Veda              WordMap  // words of the Veda alone (veda_forms.go), and the kind of each
	VedaKinds         []byte
	VedaStems         WordMap // of the Vedic editions alone (veda_mined.go)
	VedaWords         WordMap
	VedaWordCosts     []byte
	VedaWordKinds     []byte
	VedaTails         []uint64 // the last letters of what veda_derived.go reads
	VedaLoaded        bool
	Fused             WordMap // table entries that are two words in sandhi (caiva), which the lattice divides
	Lyap              WordMap // gerunds in -ya without their upasarga (lyap.go)
	WholeWords        WordMap // short words read as a printed token only (whole_words.go)
	NoPiece           WordMap // spellings that later Sanskrit has as no piece of a token (misread.go)
	Upapada           WordMap // forms that only close a compound: -kṛt, -bhāk, -stha (kvip.go)
	Printed           WordMap // table entries that are a printed form of another stem, and decline no further (table_forms.go)
	FormEnd           int     // set by _declines_from: the entry of SUP_ENDS by which the word declined
	FormKin           bool    // and whether the stem it declined from is the participle of a verb spelled so (_is_verb_kin)
	TableStem         WordMap // stems of the hand-written tables whose own forms the corpus prints (priors.go, as prior)
	Names             WordMap // proper names (samjna.go)
	Readings          WordMap // pieces the sandhi lattice has asked about, each with its packed Reading (reading.go)
	ReadingBits       []uint64
	OpenFloors        bool       // a piece of a token is read as the same letters printed alone are (reading.go): set it before the first reading
	Token             TokenRead  // the printed token read last (reading.go)
	ReachBits         []uint64   // bit per beginning of a word, stem, root or ending of the tables (reach.go)
	ReachShort        []uint64   // the same for the beginnings of one and two letters
	ReachOn           bool       // the tables are such that the index describes every word the analysis reads
	ReachBareKrt      bool       // some kṛt suffix is all a final that a case ending replaces (-at, -in)
	ReachReduplicated int        // letters of the longest reduplicated verb
	ReachBuild        ReachBuild // what load_reach added last
	Walk              ReachWalk  // buffers of one walk over that index (reach_walk.go)
	Pausa             []byte     // the pausa forms of the piece that read_final_piece is reading, and where each ends
	PausaEnds         []int
	Form              []byte   // word under test, for the length of one table lookup
	KnownStems        []uint64 // bit per id of `known` that _add_stems gave: a word of `stems` too
}

func (lx *Lexicon) IsDhatu(slp1 string) bool {
	return lx.Dhatus.Has(slp1)
}

func (lx *Lexicon) IsAvyaya(slp1 string) bool {
	return lx.Avyayas.Has(slp1)
}

func (lx *Lexicon) IsUpasarga(slp1 string) bool {
	return lx.Upasargas.Has(slp1)
}

func (lx *Lexicon) IsSarvanama(slp1 string) bool {
	return lx.Sarvanamas.Has(slp1)
}

func (lx *Lexicon) IsStem(slp1 string) bool {
	return lx.Stems.Has(slp1)
}

func lookupNormalized(lx *Lexicon, slp1 string, allowUpasarga bool, extended bool) bool {
	if len(slp1) == 0 {
		return false
	}
	if lx.Known.Has(slp1) {
		return true
	}
	if allowUpasarga && lx.IsUpasarga(slp1) {
		return true
	}
	// Check normalized final M -> m (anusvāra variant)
	if slp1[len(slp1)-1] == 'M' {
		lx.Form = lx.Form[:0]
		lx.Form = append(lx.Form, slp1[0:len(slp1)-1]...)
		lx.Form = append(lx.Form, 'm')
		if lx.Known.Has(string(lx.Form)) {
			return true
		}
	}
	// Check stem + pratyaya (strictly separating nominal Subanta vs verbal Tinanta/Krt!)
	pkind, suf := MatchPratyaya(slp1)
	if pkind != PratyayaKindNone && len(slp1) > len(suf)+1 {
		base := slp1[0 : len(slp1)-len(suf)]
		var prefixes int
		if isIn(UpasargaHeads, base[0]) {
			prefixes = len(CoreUpasargas)
		} else {
			prefixes = 0
		}
		isVerbal := pkind == PratyayaKindTinanta || pkind == PratyayaKindVedicTinanta || pkind == PratyayaKindKrt
		if isVerbal {
			if clashesWithT(base, suf) || (suf == "na" && !takesNa(base[len(base)-1])) {
				return extended && lx.IsSubantaForm(slp1)
			}
			// -ta and -tam are a participle or a personal ending.
			var needs byte
			if pkind == PratyayaKindKrt {
				needs = krtNeeds(suf)
			} else if suf[0] == 't' {
				needs = finiteNeeds(suf) | krtNeeds(suf)
			} else {
				needs = finiteNeeds(suf)
			}
			if len(suf) >= 2 && lx.IsRootFor(base, needs) {
				return true
			}
			// Upasarga + dhātu + verbal suffix (e.g. pra + budD + ati)
			if len(suf) >= 2 {
				for i := 0; i < prefixes; i++ {
					up := CoreUpasargas[i]
					if base[0] == up[0] && len(base) > len(up)+1 && strings.HasPrefix(base, up) {
						tail := base[len(up):]
						if lx.IsRootFor(tail, needs) && upasargaJoins(up, tail) {
							return true
						}
					}
				}
			}
		} else {
			// Nominal Subanta / VedicSubanta: match against nominal stems only (never bare dhātus!)
			if len(base) >= 2 && lx.IsStem(base) {
				return true
			}
			// Try thematic 'a' stem (e.g. dev + asya -> deva)
			if len(base) >= 2 {
				lx.Form = lx.Form[:0]
				lx.Form = append(lx.Form, base...)
				lx.Form = append(lx.Form, 'a')
				if lx.IsStem(string(lx.Form)) {
					return true
				}
			}
			// Upasarga + nominal stem + subanta (e.g. vi + deva + asya)
			for i := 0; i < prefixes; i++ {
				up := CoreUpasargas[i]
				if base[0] == up[0] && len(base) > len(up)+2 && strings.HasPrefix(base, up) {
					tail := base[len(up):]
					if lx.IsStem(tail) && upasargaJoins(up, tail) {
						return true
					}
				}
			}
		}
	}
	// Full declension / conjugation analysis (all stem classes, upasargas, augment, perfect).
	return extended && !HasHiatus(slp1) && (lx.IsSubantaForm(slp1) || lx.IsTinantaForm(slp1))
}

// Checks whether an SLP1 word is lexically verified via direct lexicon hit or stem + pratyaya.
// Normalizes Vedic candrabindu/anusvāra (~ -> M) and leading avagraha (' -> a, 6.1.109).
// Cheap check: lexicon entry, avyaya/sarvanāma/upasarga, or the core stem + pratyaya rules.
func (lx *Lexicon) IsAttestedWord(slp1 string) bool {
	return lx.isKnownInner(slp1, true, false)
}

func (lx *Lexicon) IsKnownWord(slp1 string) bool {
	return lx.memoAnalyze(slp1, 'w')
}

// Avyaya or sarvanāma.
func (lx *Lexicon) IsClosedClass(slp1 string) bool {
	return len(slp1) <= MaxClosedBytes && lx.Closed.Has(slp1)
}

// Checks a separately printed pada whose final (or initial ch-) shows external sandhi
// (`ity`, `tatas`, `rAjann`, `vo`, `Crutva`) by looking up its pausa forms.
func (lx *Lexicon) IsKnownPadaFinal(slp1 string) bool {
	var cands []byte
	var ends []int
	PadantaCandidates(slp1, &cands, &ends)
	a := 0
	for k := 0; k < len(ends); k++ {
		c := string(cands[a:ends[k]])
		a = ends[k]
		if len(c) > 0 && !HasHiatus(c) && lx.IsKnownForm(c) {
			return true
		}
	}
	return false
}

// Stricter check for padaccheda split halves: rejects bare upasargas and 1-char fragments.
func (lx *Lexicon) IsKnownSplitPart(slp1 string) bool {
	if len(slp1) < 2 {
		return false
	}
	return lx.isKnownInner(slp1, false, false)
}

// Whole-word check with full declension/conjugation analysis but no sandhi-final restoration.
func (lx *Lexicon) IsKnownForm(slp1 string) bool {
	return lx.memoAnalyze(slp1, 'f')
}

func (lx *Lexicon) isKnownInner(slp1 string, allowUpasarga bool, extended bool) bool {
	if len(slp1) == 0 {
		return false
	}
	if HasHiatus(slp1) {
		// Hiatus inside one word (हत्वाअः) never comes from sandhi: only an attested entry passes.
		return lx.Known.Has(slp1)
	}
	if lookupNormalized(lx, slp1, allowUpasarga, extended) {
		return true
	}
	// Check if normalization is needed: Vedic candrabindu (~ -> M) or leading avagraha (' -> a)
	needsNorm := slp1[0] == '\''
	if !needsNorm {
		for i := 0; i < len(slp1); i++ {
			if slp1[i] == '~' {
				needsNorm = true
				break
			}
		}
	}
	if needsNorm {
		var normBuf []byte
		start := 0
		if slp1[0] == '\'' {
			normBuf = append(normBuf, 'a')
			start = 1
		}
		for i := start; i < len(slp1); i++ {
			c := slp1[i]
			if c == '~' {
				normBuf = append(normBuf, 'M')
			} else {
				normBuf = append(normBuf, c)
			}
		}
		if lookupNormalized(lx, string(normBuf), allowUpasarga, extended) {
			return true
		}
	}
	// Anusvāra vs. homorganic nasal before a stop (saṃjaya / sañjaya, liṃga / liṅga, 8.4.59).
	var nas []byte
	if extended && swapNasals(slp1, &nas) && lookupNormalized(lx, string(nas), allowUpasarga, extended) {
		return true
	}
	return false
}
