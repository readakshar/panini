// Sanskrit phonotactic, padānta (8.2.23 / 8.2.39), and morphological word compiler.

package grammar

import (
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

// IsValidPadanta reports whether v is a legal Sanskrit padānta (word-final) phoneme in pause or before space
// (8.2.23 / 8.2.39). A Sanskrit word cannot end in an aspirate (kh/gh/ch/jh/ṭh/ḍh/th/dh/ph/bh), palatal stop,
// or sibilant/h (except before sandhi assimilation).
func IsValidPadanta(v phonetics.Varna) bool {
	if phonetics.IsVowel(v) {
		return true
	}
	switch v {
	case phonetics.VarnaAnusvara, phonetics.VarnaVisarga, phonetics.VarnaCandrabindu:
		return true
	case phonetics.VarnaKa, phonetics.VarnaGa, phonetics.VarnaNga, phonetics.VarnaTa, phonetics.VarnaDa, phonetics.VarnaNna,
		phonetics.VarnaTta, phonetics.VarnaDda, phonetics.VarnaNa, phonetics.VarnaPa, phonetics.VarnaBa, phonetics.VarnaMa,
		phonetics.VarnaLa, phonetics.VarnaRa:
		return true
	default:
		return false
	}
}

func isNonPalatalObstruent(v phonetics.Varna) bool {
	switch v {
	case phonetics.VarnaKa, phonetics.VarnaKha, phonetics.VarnaGa, phonetics.VarnaGha, phonetics.VarnaTa, phonetics.VarnaTha,
		phonetics.VarnaDa, phonetics.VarnaDha, phonetics.VarnaTta, phonetics.VarnaTtha, phonetics.VarnaDda,
		phonetics.VarnaDdha, phonetics.VarnaPa, phonetics.VarnaPha, phonetics.VarnaBa, phonetics.VarnaBha:
		return true
	default:
		return false
	}
}

// Checks whether a phoneme sequence contains phonologically impossible Sanskrit stop clusters,
// non-homorganic palatal nasals (ञ् + non-palatal stop), or word-internal vowel hiatus.
func hasIllegalCluster(lx *lexicon.Lexicon, seq []phonetics.Phoneme, cfg *CompilerConfig, word string, diags *[]Diagnostic, ws *WordScratch) bool {
	bad := false
	for i := range seq {
		if seq[i].V == phonetics.VarnaUnknown {
			PushDiag(diags, DiagSeverityError, "non-sanskrit-char", "", word, "Unexpected non-Devanagari or malformed character")
			bad = true
			break
		}
	}
	// Pairwise checks across the entire word (including final two phonemes)
	for p := 0; p+1 < len(seq); p++ {
		x := seq[p].V
		y := seq[p+1].V
		// Palatal nasal ञ् before non-palatal obstruent stop (e.g. ञ्ग in ओमितिञ्गायति, ञ्भ in सञ्भवति, ञ्क) — impossible in Sanskrit (8.4.58)
		if x == phonetics.VarnaNya && isNonPalatalObstruent(y) {
			PushDiag(diags, DiagSeverityError, "palatal-nasal-clash", "8.4.58", word, "Palatal nasal ञ् cannot precede a non-palatal stop")
			bad = true
		}
		// Word-internal vowel hiatus (e.g. तेआण्ड, मर्कटजन्मआरम्भ) — Pāṇini 6.1.101 (except before ऋ/ॠ per 6.1.128 ṛtyakaḥ)
		if phonetics.IsVowel(x) && phonetics.IsVowel(y) && y != phonetics.VarnaR && y != phonetics.VarnaRr {
			if cfg.Dialect == DialectLaukika && cfg.Allow19cOrtho && isJoinedHiatus(lx, seq, p, cfg, ws) {
				PushDiag(diags, DiagSeverityInfo, "print-joined-hiatus", "8.3.19", word, "Two padas with a regular hiatus between them, printed as one word (e.g. अतएव)")
			} else if cfg.Dialect == DialectLaukika {
				PushDiag(diags, DiagSeverityError, "internal-hiatus", "6.1.101", word, "Unresolved vowel hiatus inside a single word (missing space or sandhi)")
				bad = true
			} else {
				PushDiag(diags, DiagSeverityWarning, "internal-hiatus", "6.1.101", word, "Word-internal vowel hiatus (dropped space or archaic Vedic hiatus)")
			}
		}
	}
	// Check 19th-century print doubling after repha (e.g. धर्म्म = r + m + m, कर्म्म)
	i := 0
	for i+2 < len(seq) {
		a := seq[i].V
		b := seq[i+1].V
		c := seq[i+2].V
		if a == phonetics.VarnaRa && phonetics.IsConsonant(b) && b == c {
			sev := DiagSeverityWarning
			if cfg.Allow19cOrtho {
				sev = DiagSeverityInfo
			}
			PushDiag(diags, sev, "19c-repha-doubling", "8.4.46", word, "Doubled consonant after repha (e.g. धर्म्म; 19c print convention)")
			i += 3
			continue
		}
		// Illegal geminate of an aspirated stop (e.g., ख्ख, घ्घ, ध्ध — Pāṇini 8.4.53 jhalāṃ jaś jhaśi requires unaspirated first!)
		if phonetics.IsConsonant(a) && a == b {
			switch a {
			case phonetics.VarnaKha, phonetics.VarnaGha, phonetics.VarnaCha, phonetics.VarnaJha, phonetics.VarnaTha,
				phonetics.VarnaDha, phonetics.VarnaTtha, phonetics.VarnaDdha, phonetics.VarnaPha, phonetics.VarnaBha:
				PushDiag(diags, DiagSeverityError, "illegal-aspirate-geminate", "8.4.53", word, "Aspirated stop cannot geminate before itself")
				bad = true
			}
		}
		// Illegal voiced+voiceless or voiceless+voiced obstruent stop clash inside a single word (8.4.55 / 8.2.39)
		if phonetics.IsStop(a) && !phonetics.IsNasal(a) && phonetics.IsStop(b) && !phonetics.IsNasal(b) {
			if phonetics.IsVoiced(a) != phonetics.IsVoiced(b) {
				// 19th-century Vedic editions (Müller, Weber) print etymological d + voiceless (e.g. मद्च्युतं, तद्पश्यति)
				if a == phonetics.VarnaDda && (cfg.Dialect == DialectChandasa || (cfg.Dialect == DialectArsa && cfg.Allow19cOrtho)) {
					PushDiag(diags, DiagSeverityWarning, "etymological-padanta-d", "8.4.55", word, "Etymological voiced 'd' before voiceless stop (19c Vedic print sandhi)")
				} else if cfg.Allow19cOrtho && isUnsandhiedJunction(lx, seq, i, cfg, ws) {
					PushDiag(diags, DiagSeverityWarning, "unsandhied-junction", "8.2.39", word, "Two padas joined in print without the sandhi of their stops (e.g. पृथक्भूते)")
				} else {
					PushDiag(diags, DiagSeverityError, "voicing-clash", "8.4.55", word, "Voiced/voiceless stop clash violates hal-sandhi")
					bad = true
				}
			}
		}
		// Suspicious stop-geminate + non-nasal stop clash like `क्क्क` or `त्त्प`
		// (geminate stop + nasal like `ज्ज्ञ` = j+j+ñ in `यज्ज्ञात्वा` is valid via 8.4.40)
		if phonetics.IsStop(a) && !phonetics.IsNasal(a) && a == b && phonetics.IsStop(c) && !phonetics.IsNasal(c) {
			PushDiag(diags, DiagSeverityError, "illegal-triple-stop", "8.4.65", word, "Three-stop cluster with geminate is invalid in Sanskrit")
			bad = true
		}
		i++
	}
	return bad
}

func isMidSentenceSandhiFinal(v phonetics.Varna) bool {
	if phonetics.IsSibilant(v) {
		return true
	}
	switch v {
	// Mid-sentence external sandhi finals when editors insert a space after sandhi:
	// yaṇ-sandhi (-y/-v, e.g. जीर्णान्य् अन्यानि), ścutva (-ñ/-c/-j, e.g. अश्वमेधाञ् शतम्).
	case phonetics.VarnaYa, phonetics.VarnaVa, phonetics.VarnaNya, phonetics.VarnaCa, phonetics.VarnaJa:
		return true
	default:
		return false
	}
}

// WordPosition says where a word stands in its line.
type WordPosition struct {
	IsLast         bool
	IsContinuation bool // hyphenated line break: the word goes on in the next token
	AfterPada      bool // another word precedes it
}

// WordScratch holds buffers reused across the words of a text. The zero value is ready.
type WordScratch struct {
	Runes   []uint32 // of the text
	Seq     []phonetics.Phoneme
	Slp     []byte
	Regular []byte
	Lat     lattice.Lattice
	Parse   lattice.Parse
}

// SurfaceMode is the memo mode for printed words under `cfg` (lexicon/memo.go): everything CompileWord and the
// padaccheda of a word depend on beside its letters.
func SurfaceMode(cfg *CompilerConfig, pos WordPosition) byte {
	var m byte = 128
	switch cfg.Dialect {
	case DialectChandasa:
		m += 1
	case DialectArsa:
		m += 2
	}
	if cfg.Allow19cOrtho {
		m += 4
	}
	if pos.IsLast {
		m += 8
	}
	if pos.IsContinuation {
		m += 16
	}
	if pos.AfterPada {
		m += 32
	}
	return m
}

// CompileWordMemo is CompileWord, remembering the outcome of words that draw no diagnostic.
func CompileWordMemo(lx *lexicon.Lexicon, wordDeva string, pos WordPosition, cfg *CompilerConfig, diags *[]Diagnostic, ws *WordScratch) (bool, bool) {
	// The opt-in profiles have no mode of their own.
	if len(wordDeva) > lexicon.MaxMemoSurface || cfg.GanaTerms || cfg.VaForBa {
		return CompileWord(lx, wordDeva, pos, cfg, diags, ws)
	}
	mode := SurfaceMode(cfg, pos)
	seen := lx.MemoGet(wordDeva, mode)
	if seen >= 0 {
		return seen&1 == 1, seen&2 == 2
	}
	before := len(*diags)
	ok, verified := CompileWord(lx, wordDeva, pos, cfg, diags, ws)
	if len(*diags) == before {
		var code byte
		if ok {
			code = 1
		}
		if verified {
			code += 2
		}
		lx.MemoPutCode(wordDeva, mode, code)
	}
	return ok, verified
}

// CompileWord compiles and validates a single Devanagari word (already NFC-normalized) under cfg.
// It returns (phonotactically_ok, lexically_verified).
func CompileWord(lx *lexicon.Lexicon, wordDeva string, pos WordPosition, cfg *CompilerConfig, diags *[]Diagnostic, ws *WordScratch) (bool, bool) {
	ws.Seq = ws.Seq[:0]
	phonetics.DecodeDevanagariNFC(wordDeva, &ws.Seq)
	if len(ws.Seq) == 0 {
		return true, false
	}
	ws.Slp = ws.Slp[:0]
	phonetics.EncodeSLP1(ws.Seq, &ws.Slp)
	seq := ws.Seq

	wellFormed := !hasIllegalCluster(lx, seq, cfg, wordDeva, diags, ws)
	ok := wellFormed

	// 1. Check padānta legality (8.2.23 / 8.2.39) — skipped for hyphenated line-break continuations
	if !pos.IsContinuation {
		lastIdx := len(seq) - 1
		// Strip trailing danda/avagraha/space boundary markers before checking padānta
		for lastIdx >= 0 && (seq[lastIdx].V == phonetics.VarnaDanda || seq[lastIdx].V == phonetics.VarnaDoubleDanda || seq[lastIdx].V == phonetics.VarnaAvagraha || seq[lastIdx].V == phonetics.VarnaSpace) {
			lastIdx--
		}
		if lastIdx >= 0 {
			last := seq[lastIdx].V
			if last != phonetics.VarnaUnknown && !IsValidPadanta(last) {
				if pos.IsLast || !isMidSentenceSandhiFinal(last) {
					PushDiag(diags, DiagSeverityError, "invalid-padanta", "8.2.39", wordDeva, "Illegal word-final consonant for a Sanskrit pada")
					ok = false
				}
			}
		}
	}

	slp := string(ws.Slp)

	// 2. Check ārṣa gerund pattern: upasarga + ... + tvA (7.1.37 samāse'nañpūrve ktvo lyap requires -ya!)
	// Only a proven one is an Error: upasargas before the gerund of a known root.
	shape := lx.GerundShape(slp)
	if shape == lexicon.GerundShapePrefixed || shape == lexicon.GerundShapeDoubtful {
		if cfg.Dialect == DialectLaukika {
			proven := shape == lexicon.GerundShapePrefixed
			sev := DiagSeverityWarning
			if proven {
				sev = DiagSeverityError
			}
			PushDiag(diags, sev, "non-laukika-gerund", "7.1.37", wordDeva, "Upasarga + -tvā violates 7.1.37 (lyap required in Laukika)")
			if proven {
				return false, false
			}
		} else {
			PushDiag(diags, DiagSeverityWarning, "arsa-gerund", "7.1.37", wordDeva, "Epic/Vedic upasarga + -tvā (ārṣa/chāndasa license)")
		}
	}

	// 3. Pratyaya dialect check (Vedic endings rejected in strict Laukika, warned in Arsa). A nominal ending is that
	// of the last pada where the token is several (yad + ebhiḥ). A verb that the classifier holds for a subjunctive
	// is one whatever else its letters spell (bhavāsi is no bhava + asi): it has weighed the nouns already.
	vedic := lexicon.PratyayaKindNone
	if cfg.Dialect != DialectChandasa {
		vedic = lx.VedicEnding(slp)
	}
	if vedic == lexicon.PratyayaKindVedicTinanta || (vedic == lexicon.PratyayaKindVedicSubanta && !IsSeveralPadas(lx, slp, &ws.Lat, &ws.Parse)) {
		if cfg.Dialect == DialectLaukika {
			PushDiag(diags, DiagSeverityError, "non-laukika-vedic", "7.1.50", wordDeva, "Vedic (chāndasa) inflectional ending is invalid in strict Laukika")
			return false, false
		}
		PushDiag(diags, DiagSeverityWarning, "chandasa-in-arsa", "7.1.50", wordDeva, "Vedic inflectional ending appearing in Epic/Purāṇic text")
	}

	// 4. Lexical verification.
	if IsWordVerified(lx, slp, pos.AfterPada, cfg, &ws.Lat, &ws.Regular) {
		// An illegal final is a fault of the word's place in the line (jātās before a pause), not of its spelling.
		return ok, wellFormed
	}
	if lexicon.HasHiatus(slp) {
		return ok, false
	}

	// 5. Fallback: check vowelless OCR fragments; otherwise phonotactically ok (unverified stem).
	consCount := 0
	vowelCount := 0
	for i := range seq {
		if phonetics.IsVowel(seq[i].V) {
			vowelCount++
		}
		if phonetics.IsConsonant(seq[i].V) {
			consCount++
		}
	}
	if vowelCount == 0 && consCount >= 2 {
		// Allow mid-sentence yaṇ-sandhi vowel-elided words like `ह्य्`, `त्व्`, `त्र्य्`, `स्त्र्य्`, `ऽस्त्व्`, `ऽह्न्य्`
		lastV := seq[len(seq)-1].V
		isYanMono := !pos.IsLast && consCount <= 4 && (lastV == phonetics.VarnaYa || lastV == phonetics.VarnaVa)
		if !isYanMono {
			PushDiag(diags, DiagSeverityError, "vowelless-token", "", wordDeva, "Consonant cluster with no vowel (probable OCR fragmentation)")
			return false, false
		}
	}
	return ok, false
}
