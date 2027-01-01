// The corpus priors at run time (priors.go, ocr_priors.go): what a free-standing pada, a corpus stem and a sandhi junction cost, in
// tenths of a nat. The sandhi lattice adds them along a path; nothing here decides whether a word exists. The costs
// are arrays of numbers that tools/gen_priors.py writes in the order of their words, stems, endings and junction
// codes: nothing but the words is read at start-up.

package lexicon

const NoPrior = -1

// Junctions as tools/gen_priors.py names them, by the letters they restore.
const JPlain = 0 // V|C: no letter changes

const JVisargaKept = 1 // H|k

const JMVowel = 2 // m+V

const JNVowel = 3 // n+V

const JMCons = 4 // m+C: anusvāra

const JYan = 5 // i+V

const JAyadi = 6 // O+V

const JPurvarupa = 7 // e+a: avagraha

const JUtva = 8 // aH+a: o + avagraha

const JRutva = 9 // H+g

const JVisarga = 10 // H+c

const JJastvaVowel = 11 // t+V

const JJastva = 12 // t+g

const JCartva = 13 // t+k

const JAnunasika = 14 // t+N

const JScutva = 15 // t+c

const JVowels = 16 // x+y, two vowels that coalesce: J_VOWELS + 11 * (x in aAiIuU) + (y in aAiIuUfeEoO)

const Junctions = 82

var junctionKeys = [16]string{"V|C", "H|k", "m+V", "n+V", "m+C", "i+V", "O+V", "e+a", "aH+a", "H+g", "H+c", "t+V", "t+g", "t+k", "t+N", "t+c"}

const leftVowels = "aAiIuU"

const rightVowels = "aAiIuUfeEoO"

func indexIn(set string, c byte) int {
	for i := 0; i < len(set); i++ {
		if set[i] == c {
			return i
		}
	}
	return -1
}

// The code of the coalescence of a final `x` with an initial `y`, or -1 when the two do not coalesce.
func VowelJunction(x byte, y byte) int {
	a := indexIn(leftVowels, x)
	b := indexIn(rightVowels, y)
	if a < 0 || b < 0 {
		return -1
	} else {
		return JVowels + a*11 + b
	}
}

const NoClassical byte = 255 // in a classical cost: a word that only the Vedas have

// Adds the words of `rows`, `count` of them, to `words` in their order: the id of a word is its place in the arrays of
// costs that priors.go lists beside its table, which are read where they stand.
func loadWords(rows []string, count int, words *WordMap) {
	words.Reserve(words.Len() + count)
	for i := 0; i < len(rows); i++ {
		row := rows[i]
		a := 0
		for k := 0; k < len(row)+1; k++ {
			if k == len(row) || row[k] == ' ' {
				if k > a {
					words.AddNew(row[a:k], 0)
				}
				a = k + 1
			}
		}
	}
}

// The words that only the OCR corpus has (ocr_priors.go) stand behind those of priors.go: their ids go on from
// PADA_COSTS.len. `strict`: without legacy_stems.go, and so without what the books say of its entries (legacy_priors.go), which
// stands after the clean tables: a legacy stem's id is its place there behind TABLE_STEM_COSTS.len.
func LoadPriors(lx *Lexicon, strict bool) {
	loadWords(PadaWords[:], len(PadaCosts), &lx.Prior)
	loadWords(OcrPadaWords[:], len(OcrPadaCosts), &lx.Prior)
	loadWords(OcrShortWords[:], 0, &lx.ShortWords)
	loadWords(TableStems[:], len(TableStemCosts), &lx.TableStem)
	loadWords(FusedWords[:], 0, &lx.Fused)
	if !strict {
		loadWords(LegacyTableStems[:], len(LegacyTableStemCosts), &lx.TableStem)
		loadWords(LegacyFusedWords[:], 0, &lx.Fused)
	}
	lx.Prior.IndexShapes()
	lx.ShortWords.IndexShapes()
	lx.TableStem.IndexShapes()
	lx.Fused.IndexShapes()
}

// The pausa spelling the priors are listed in: a final anusvāra as -m, and the -d of a pronoun before a vowel
// (tad, yad, etad) as -t.
func (lx *Lexicon) priorID(w string) int {
	var last byte
	if len(w) >= 2 {
		last = w[len(w)-1]
	} else {
		last = 0
	}
	var id int
	if last != 'M' {
		id = lx.Prior.FindListed(w)
	} else {
		id = -1
	}
	if id >= 0 || (last != 'M' && last != 'd') {
		return id
	}
	lx.Form = lx.Form[:0]
	lx.Form = append(lx.Form, w[0:len(w)-1]...)
	lx.Form = append(lx.Form, func() byte {
		if last == 'M' {
			return 'm'
		} else {
			return 't'
		}
	}())
	return lx.Prior.Find(string(lx.Form))
}

// Cost of `w` as a free-standing word of the corpus, or NO_PRIOR for one it has under three times. With `vedic` the
// text is a Veda; in any other, a word that only the Vedas have costs VEDIC_ONLY_COST more than it does there.
func (lx *Lexicon) PadaPrior(w string, vedic bool) int {
	return lx.priorOf(lx.priorID(w), vedic)
}

const CostLaterWord = 30

// pada_prior and is_attested of the word that _prior_id gave `id` for. The OCR corpus is mostly classical: in a Veda a
// word that it alone has is a word, and a rarer one.
func (lx *Lexicon) priorOf(id int, vedic bool) int {
	if id < 0 {
		return NoPrior
	}
	ocr := id - len(PadaCosts)
	if ocr >= 0 {
		return (int(OcrPadaCosts[ocr])) + (func() int {
			if vedic {
				return CostLaterWord
			} else {
				return 0
			}
		}())
	}
	if vedic {
		return int(PadaCosts[id])
	}
	c := PadaClassicalCosts[id]
	if c != NoClassical {
		return int(c)
	} else {
		return (int(PadaCosts[id])) + VedicOnlyCost
	}
}

func (lx *Lexicon) isAttestedID(id int, vedic bool) bool {
	if id >= len(PadaCosts) {
		return true
	}
	return id >= 0 && (vedic || PadaClassicalCosts[id] != NoClassical)
}

// Whether the word of `id` has its cost from the audited books. One that only the OCR corpus has is a word, and priced as a
// rare one where weak evidence reads it; what a known stem or a table gives keeps its cost, and with it the margins
// between known words.
func isAudited(id int) bool {
	return id >= 0 && id < len(PadaCosts)
}

// Whether the OCR corpus has the short word `w` as a printed token.
func (lx *Lexicon) isShortWord(w string) bool {
	if len(w) < 3 || w[len(w)-1] != 'M' {
		return lx.ShortWords.Has(w)
	}
	lx.Form = lx.Form[:0]
	lx.Form = append(lx.Form, w[0:len(w)-1]...)
	lx.Form = append(lx.Form, 'm')
	return lx.ShortWords.Has(string(lx.Form))
}

// Whether the corpus prints `w` by itself three times or more: in all its books for a Vedic text, outside the Vedas
// for any other.
func (lx *Lexicon) IsAttested(w string, vedic bool) bool {
	return lx.isAttestedID(lx.priorID(w), vedic)
}

// Whether `w` is a closed-class entry that is two words in sandhi.
func (lx *Lexicon) IsFused(w string) bool {
	if len(w) >= 2 && w[len(w)-1] == 'M' {
		lx.Form = lx.Form[:0]
		lx.Form = append(lx.Form, w[0:len(w)-1]...)
		lx.Form = append(lx.Form, 'm')
		return lx.Fused.Has(string(lx.Form))
	}
	return lx.Fused.Has(w)
}

// Whether the stem of rank `rank` is one that only the OCR corpus has.
func (lx *Lexicon) IsOcrStem(rank int) bool {
	return lx.ocrStem(rank) >= 0
}

// Whether the stem of rank `rank` is no corpus stem and no name: one listed by hand, or one of the OCR corpus.
func (lx *Lexicon) IsUnauditedStem(rank int) bool {
	return rank >= len(StemCosts) && !lx.Names.Has(lx.Samasa.Word(rank))
}

// Place in ocr_stems.go of the stem of rank `rank`, or -1 for a stem that the audited tables have.
func (lx *Lexicon) ocrStem(rank int) int {
	at := rank - lx.OcrAt
	if at >= 0 && at < len(OcrStemCosts) {
		return at
	} else {
		return -1
	}
}

// Whether the stem of rank `rank` may stand before another member: a short one that only the OCR corpus has must be
// common there, for its few letters begin many a word. In a Veda none of that corpus does.
func (lx *Lexicon) MayOpen(rank int, vedic bool) bool {
	ocr := lx.ocrStem(rank)
	return ocr < 0 || (!vedic && OcrStemOpens[ocr] == 1)
}

// Cost of the corpus stem of rank `rank` (Lexicon.stem_rank) in a Vedic text or in any other; a stem listed by hand
// costs what one seen once does, and one of the OCR corpus what priors.go says of it as a stem of the hand-written
// tables, else its own cost.
func (lx *Lexicon) StemPrior(rank int, vedic bool) int {
	ocr := lx.ocrStem(rank)
	if ocr >= 0 {
		listed := lx.TableStemPrior(lx.Samasa.Word(rank), vedic)
		if listed != NoPrior {
			return listed
		} else {
			return int(OcrStemCosts[ocr])
		}
	}
	if rank < 0 || rank >= len(StemCosts) {
		return PriorHapaxCost
	}
	if vedic {
		return int(VedicStemCosts[rank])
	} else {
		return int(StemCosts[rank])
	}
}

// Cost of the hand-table stem `stem` by the forms of its own that the corpus prints, or NO_PRIOR when it prints none.
func (lx *Lexicon) TableStemPrior(stem string, vedic bool) int {
	if !lx.TableStem.Has(stem) {
		return NoPrior
	}
	id := lx.TableStem.Find(stem)
	legacy := id - len(TableStemCosts)
	if legacy >= 0 {
		if vedic {
			return int(LegacyTableStemCosts[legacy])
		} else {
			return int(LegacyTableStemClassicalCosts[legacy])
		}
	}
	if vedic {
		return int(TableStemCosts[id])
	} else {
		return int(TableStemClassicalCosts[id])
	}
}

// What the ending of entry `i` of SUP_ENDS costs above a common one: a dual or a rare case is less likely there.
func (lx *Lexicon) RareEndingCost(i int) int {
	return max(0, (int(SupEndCosts[i]))-CostForm)
}

// Whether the corpus stem of rank `rank` is a compound of two stems more frequent than itself.
func (lx *Lexicon) IsCompoundStem(rank int) bool {
	return rank >= 0 && rank < len(StemIsCompound) && StemIsCompound[rank] == 1
}

// Cost of junction `code` between two padas, or inside a compound.
func (lx *Lexicon) JunctionPrior(code int, inCompound bool) int {
	if inCompound {
		return int(SamasaJunctionCosts[code])
	} else {
		return int(PadaJunctionCosts[code])
	}
}
