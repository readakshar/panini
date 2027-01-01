// Unified Sanskrit padaccheda tokenizer and one-shot JSON analyzer (for OCR, embeddings,
// TTS prosody conditioning, Knowledge Discovery, and ReadAkshar live popovers).

package verify

import (
	"fmt"

	"github.com/readakshar/panini/chandas"
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/neural"
	"github.com/readakshar/panini/phonetics"
)

func pratyayaName(k lexicon.PratyayaKind) string {
	switch k {
	case lexicon.PratyayaKindSubanta:
		return "subanta"
	case lexicon.PratyayaKindTinanta:
		return "tinanta"
	case lexicon.PratyayaKindKrt:
		return "krt"
	case lexicon.PratyayaKindVedicSubanta:
		return "vedic_subanta"
	case lexicon.PratyayaKindVedicTinanta:
		return "vedic_tinanta"
	}
	return "none"
}

// Appends the SLP1 text `slp` to `out` in Devanagari.
func slp1ToDeva(slp string, seq *[]phonetics.Phoneme, out *[]byte) {
	*seq = (*seq)[:0]
	phonetics.DecodeSLP1(slp, seq)
	phonetics.EncodeDevanagari(*seq, out)
}

// TextScratch holds the buffers of the tokenizer and the analyzer, which a caller keeps from text to text. The zero
// value is ready.
type TextScratch struct {
	neuralContext neural.Context
	neuralCursor  int
	neuralBegun   bool
	ws            grammar.WordScratch
	ts            TokenScratch
	rr            Reranker
	parts         SplitParts
	text          []byte
	toks          []grammar.Token
	slp           []byte
	deva          []byte
	line          []byte
	key           []byte
	seq           []phonetics.Phoneme
	tokenized     []byte
	tokens        []byte
	roman         []byte
	err           []byte
	pitches       []byte
}

func pushSpaced(out *[]byte, word string) {
	if len(*out) > 0 {
		*out = append(*out, ' ')
	}
	*out = append(*out, word...)
}

// Appends the padas of one split token to a space-separated line; an undivided one stays as printed.
func appendPadas(surface string, parts *SplitParts, seq *[]phonetics.Phoneme, deva, out *[]byte) {
	if parts.Count() <= 1 && !parts.Restored {
		pushSpaced(out, surface)
		return
	}
	for k := range parts.Count() {
		*deva = (*deva)[:0]
		slp1ToDeva(parts.PartAt(k), seq, deva)
		pushSpaced(out, string(*deva))
	}
}

// Beside the bits of grammar.SurfaceMode: the padaccheda remembered is that of the lattice alone.
const padasOfLattice byte = 64

// TokenizeSanskritText produces space-separated recursive padaccheda-tokenized Devanagari text for embeddings &
// translation.
func TokenizeSanskritText(lx *lexicon.Lexicon, raw string, cfg *grammar.CompilerConfig, out *[]byte) {
	var sc TextScratch
	TokenizeTextWith(lx, raw, cfg, &sc, out)
}

// TokenizeTextWith is TokenizeSanskritText with buffers the caller keeps from text to text. Appends to `out`, which it
// takes empty.
func TokenizeTextWith(lx *lexicon.Lexicon, raw string, cfg *grammar.CompilerConfig, sc *TextScratch, out *[]byte) {
	grammar.ReadTokens(raw, cfg, &sc.text, &sc.toks)
	text := string(sc.text)
	sc.rr.Begin()
	sc.ts.Begin(text, cfg)
	for i := range sc.toks {
		t := sc.toks[i]
		surface := text[t.Start:t.End]
		if !t.IsWord {
			pushSpaced(out, surface)
			continue
		}
		mode := grammar.SurfaceMode(cfg, grammar.WordPosition{AfterPada: t.AfterPada})
		if cfg.NoRerank {
			mode += padasOfLattice
		}
		if len(*out) > 0 {
			*out = append(*out, ' ')
		}
		sc.ts.AtToken(t)
		// What is remembered of a printed word holds for one with the same accents.
		sc.key = append(append(sc.key[:0], surface...), sc.ts.lat.Marks...)
		custom := customPolicy(cfg)
		if !custom && lx.Padas.AppendTo(string(sc.key), mode, out) {
			continue
		}
		SplitWordMulti(lx, surface, t.AfterPada, cfg, &sc.ts, &sc.parts, &sc.slp)
		chosen := sc.rr.decide(lx, text, t.Start, t.End, cfg, &sc.ts, sc.slp, &sc.parts)
		sc.line = sc.line[:0]
		appendPadas(surface, &sc.parts, &sc.seq, &sc.deva, &sc.line)
		*out = append(*out, sc.line...)
		// A choice made by the words around the token holds for this place alone.
		if !chosen && !custom {
			lx.Padas.Put(string(sc.key), mode, string(sc.line))
		}
	}
}

func writePieceMorph(lx *lexicon.Lexicon, slp string, vedic bool, out *[]byte) {
	pk, suf := lx.ClassifyWord(slp, vedic)
	tagEn, tagSa := lexicon.DescribePratyaya(pk, suf, lx.IsAvyaya(slp), lx.IsSarvanama(slp) || lexicon.IsNasalizedPronoun(slp))
	*out = append(*out, `,"pratyaya":`...)
	JSONEscape(out, pratyayaName(pk))
	*out = append(*out, `,"grammar":`...)
	JSONEscape(out, tagEn)
	*out = append(*out, `,"grammar_sa":`...)
	JSONEscape(out, tagSa)
}

// One word of the text with its padas and their grammar. `verified` is the compiler's verdict on it.
func writeTokenJSON(lx *lexicon.Lexicon, surface, slp string, parts *SplitParts, verified, vedic bool, seq *[]phonetics.Phoneme, deva, out *[]byte) {
	single := parts.Count() <= 1 && !parts.Restored
	*out = append(*out, `{"surface":`...)
	JSONEscape(out, surface)
	*out = append(*out, `,"slp1":`...)
	JSONEscape(out, slp)
	*out = append(*out, `,"parts":[`...)
	if single {
		JSONEscape(out, surface)
	} else {
		for k := range parts.Count() {
			if k > 0 {
				*out = append(*out, ',')
			}
			*deva = (*deva)[:0]
			slp1ToDeva(parts.PartAt(k), seq, deva)
			JSONEscape(out, string(*deva))
		}
	}
	*out = append(*out, `],"part_details":[`...)
	tailSLP := slp
	if single {
		*out = append(*out, `{"deva":`...)
		JSONEscape(out, surface)
		*out = append(*out, `,"slp1":`...)
		JSONEscape(out, slp)
		writePieceMorph(lx, tailSLP, vedic, out)
		*out = append(*out, `,"sutra":"","rule":""}`...)
	} else {
		for k := range parts.Count() {
			if k > 0 {
				*out = append(*out, ',')
			}
			pslp := parts.PartAt(k)
			*deva = (*deva)[:0]
			slp1ToDeva(pslp, seq, deva)
			*out = append(*out, `{"deva":`...)
			JSONEscape(out, string(*deva))
			*out = append(*out, `,"slp1":`...)
			JSONEscape(out, pslp)
			writePieceMorph(lx, pslp, vedic, out)
			*out = append(*out, `,"sutra":`...)
			JSONEscape(out, parts.Sutras[k])
			*out = append(*out, `,"rule":`...)
			JSONEscape(out, parts.Rules[k])
			*out = append(*out, '}')
		}
		tailSLP = parts.PartAt(parts.Count() - 1)
	}
	firstSutra, firstRule := "", ""
	if parts.Count() > 1 {
		firstSutra, firstRule = parts.Sutras[0], parts.Rules[0]
	}
	*out = append(*out, `],"verified":`...)
	*out = appendBool(*out, verified)
	*out = append(*out, `,"confident":`...)
	*out = appendBool(*out, parts.Confident && verified)
	if parts.Reranked {
		*out = append(*out, `,"reranked":true`...)
	}
	*out = append(*out, `,"sutra":`...)
	JSONEscape(out, firstSutra)
	*out = append(*out, `,"rule":`...)
	JSONEscape(out, firstRule)
	writePieceMorph(lx, tailSLP, vedic, out)
	*out = append(*out, '}')
}

// FormatAnalyzeJSON is the one-shot unified JSON analysis: romanization, recursive padaccheda, grammar tags, meter,
// prosody, compile.
func FormatAnalyzeJSON(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, resolveYan bool, out *[]byte) {
	var sc TextScratch
	AnalyzeTextWith(lx, text, cfg, resolveYan, &sc, out, nil, neural.Options{})
}

// AnalyzeTextWith is FormatAnalyzeJSON with buffers the caller keeps from text to text. With a model, which may be
// shared between goroutines, tokens get neural proposals under neuralOpts (neural.DefaultOptions); without one (nil)
// neuralOpts is not read.
func AnalyzeTextWith(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, resolveYan bool, sc *TextScratch, out *[]byte, model *neural.Model, neuralOpts neural.Options) {
	comp := grammar.CompileTextWith(lx, text, cfg, &sc.ws)
	verseText := chandas.StripSpeakerLabel(text)
	vedic := cfg.Dialect == grammar.DialectChandasa
	speakerStripped := len(verseText) != len(text)

	sc.roman = sc.roman[:0]
	sc.err = sc.err[:0]
	if !phonetics.RomanizeSanskritIAST(text, resolveYan, &sc.roman, &sc.err) {
		sc.roman = sc.roman[:0]
		sc.seq = sc.seq[:0]
		phonetics.DecodeDevanagari(text, &sc.seq)
		phonetics.EncodeIAST(sc.seq, &sc.roman)
	}

	// Padaccheda and grammar of the words the compiler read, each with the compiler's own verdict.
	sc.tokenized = sc.tokenized[:0]
	sc.tokens = sc.tokens[:0]
	sc.rr.Begin()
	compText := string(comp.Text)
	sc.ts.Begin(compText, cfg)
	sc.neuralCursor = 0
	sc.neuralBegun = false
	for i := range comp.Tokens {
		t := comp.Tokens[i]
		surface := compText[t.Start:t.End]
		if !t.IsWord {
			pushSpaced(&sc.tokenized, surface)
			continue
		}
		sc.ts.AtToken(t)
		SplitWordMulti(lx, surface, t.AfterPada, cfg, &sc.ts, &sc.parts, &sc.slp)
		slp := string(sc.slp)
		// A word the compiler refuses is shown as printed, whatever the lattice made of its letters.
		if !t.Verified && (sc.parts.Count() > 1 || sc.parts.Restored) {
			sc.parts.KeepWhole(slp)
		}
		if t.Verified {
			sc.rr.decide(lx, compText, t.Start, t.End, cfg, &sc.ts, sc.slp, &sc.parts)
		}
		eligible := IsNeuralEligible(t.Verified, sc.parts.Confident)
		var proposal neural.Proposal
		proposed := false
		if model != nil {
			if neuralOpts.Apply && !neuralOpts.AnnotateAll && !eligible {
				advanceNeuralCursor(text, surface, sc)
			} else {
				proposal, proposed = proposeToken(model, lx, text, surface, slp, vedic, neuralOpts.ForToken(t.Verified), sc)
			}
		}
		applied := false
		if proposed && neuralOpts.Apply && proposal.Accepted && eligible {
			applyProposal(&proposal, &sc.parts, slp)
			applied = true
		}
		appendPadas(surface, &sc.parts, &sc.seq, &sc.deva, &sc.tokenized)
		if len(sc.tokens) > 0 {
			sc.tokens = append(sc.tokens, ',')
		}
		writeTokenJSON(lx, surface, slp, &sc.parts, t.Verified && !applied, vedic, &sc.seq, &sc.deva, &sc.tokens)
		if proposed {
			sc.tokens = sc.tokens[:len(sc.tokens)-1]
			proposalJSON(&proposal, sc, &sc.tokens)
			if applied {
				sc.tokens = append(sc.tokens, `,"proposed":true`...)
			}
			sc.tokens = append(sc.tokens, '}')
		}
	}

	// Extract pitches from the exact speaker-stripped verse scanned by comp.Meter so
	// prosody.matra[] and prosody.pitch[] stay strictly length-aligned! With --no-meter both are empty.
	sc.pitches = sc.pitches[:0]
	phonetics.ExtractVedicPitches(verseText, resolveYan, &sc.pitches)
	if cfg.CheckMeter && len(sc.pitches) != len(comp.Meter.Pattern) {
		grammar.PushDiag(&comp.Diags, grammar.DiagSeverityWarning, "prosody-misaligned", "", "",
			fmt.Sprintf("%d pitches for %d syllables; pitch[] is padded or cut", len(sc.pitches), len(comp.Meter.Pattern)))
		comp.WarningCount++
	}

	*out = append(*out, `{"roman":`...)
	JSONEscape(out, string(sc.roman))
	*out = append(*out, `,"slp1":`...)
	sc.seq = sc.seq[:0]
	phonetics.DecodeDevanagari(text, &sc.seq)
	sc.slp = sc.slp[:0]
	phonetics.EncodeSLP1(sc.seq, &sc.slp)
	JSONEscape(out, string(sc.slp))
	*out = append(*out, `,"tokenized":`...)
	JSONEscape(out, string(sc.tokenized))

	*out = append(*out, `,"tokens":[`...)
	*out = append(*out, sc.tokens...)
	*out = append(*out, ']')

	writeProsody(&comp.Meter, sc.pitches, speakerStripped, out)

	// Full compiler report (meter, score, dialect, verified_words, diagnostics)
	*out = append(*out, `,"compile":`...)
	FormatReportJSON(&comp, out)
	*out = append(*out, '}')
}

// Prosody block for TTS conditioning & Reader Chanting Mode (strictly aligned matra[] & pitch[])
func writeProsody(meter *chandas.MeterMatch, pitches []byte, speakerStripped bool, out *[]byte) {
	pat := meter.Pattern
	*out = append(*out, `,"prosody":{"schema_version":1,"speaker_stripped":`...)
	*out = appendBool(*out, speakerStripped)
	*out = append(*out, `,"pattern":`...)
	JSONEscape(out, string(pat))
	*out = append(*out, `,"yati":[`...)
	*out = append(*out, meter.Yati...)
	*out = append(*out, `],"yati_source":`...)
	JSONEscape(out, meter.YatiSource)
	*out = append(*out, `,"matra":[`...)
	for k := range pat {
		if k > 0 {
			*out = append(*out, ',')
		}
		matra := byte('1')
		if pat[k] == 'G' {
			matra = '2'
		}
		*out = append(*out, matra)
	}
	*out = append(*out, `],"pitch":[`...)
	for k := range pat {
		if k > 0 {
			*out = append(*out, ',')
		}
		var code byte
		if k < len(pitches) {
			code = pitches[k]
		}
		switch code {
		case 1:
			*out = append(*out, `"udatta"`...)
		case 2:
			*out = append(*out, `"svarita"`...)
		case 3:
			*out = append(*out, `"anudatta"`...)
		default:
			*out = append(*out, `"neutral"`...)
		}
	}
	*out = append(*out, "]}"...)
}
