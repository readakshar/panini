// Full Sanskrit verse/passage compiler combining NFC norm + Prātiśākhya + morphology + chandas.

package grammar

import (
	"github.com/readakshar/panini/chandas"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
	"github.com/readakshar/panini/sandhi"
)

// CompileResult is what the compiler says of a text.
type CompileResult struct {
	Dialect       Dialect
	Text          []byte  // the normalized text that was compiled
	Tokens        []Token // its tokens, each word with the compiler's verdict
	WordCount     int
	ValidWords    int
	VerifiedWords int
	ErrorCount    int
	WarningCount  int
	InfoCount     int
	Meter         chandas.MeterMatch
	Diags         []Diagnostic
}

// Passed reports whether there is no error.
func (r *CompileResult) Passed() bool {
	return r.ErrorCount == 0
}

// CompileText compiles a Sanskrit line, verse, or passage under the given layered dialect config. The lexicon is not
// safe for use by several goroutines.
func CompileText(lx *lexicon.Lexicon, rawText string, cfg *CompilerConfig) CompileResult {
	var ws WordScratch
	return CompileTextWith(lx, rawText, cfg, &ws)
}

// CompileTextWith is CompileText with word buffers the caller keeps from text to text.
func CompileTextWith(lx *lexicon.Lexicon, rawText string, cfg *CompilerConfig, ws *WordScratch) CompileResult {
	res := CompileResult{Dialect: cfg.Dialect}
	ReadTokens(rawText, cfg, &res.Text, &res.Tokens)
	text := string(res.Text)
	ws.Runes = ws.Runes[:0]
	phonetics.PushRunes(text, &ws.Runes)
	if cfg.CheckMeter {
		res.Meter = chandas.AnalyzeMeterRunes(text, ws.Runes, chandas.MeterOpts{Vedic: cfg.Dialect != DialectLaukika, Verse: cfg.Verse})
	}

	// 1. Run Prātiśākhya & Devanagari orthography checks first (on already-NFC text)
	// For Laukika/Arsa with Generic shakha, enforce Unaccented (catch stray hallucinated Vedic tones like ᳕)
	effShakha := cfg.Shakha
	if cfg.Dialect != DialectChandasa && cfg.Shakha == sandhi.ShakhaGeneric {
		effShakha = sandhi.ShakhaUnaccented
	}
	var pIssues []sandhi.PratisakhyaIssue
	sandhi.CheckPratisakhyaRunes(ws.Runes, effShakha, &pIssues)
	for i := range pIssues {
		var sev DiagSeverity
		switch pIssues[i].Severity {
		case sandhi.IssueSeverityError:
			sev = DiagSeverityError
		case sandhi.IssueSeverityWarning:
			sev = DiagSeverityWarning
		case sandhi.IssueSeverityInfo:
			sev = DiagSeverityInfo
		}
		PushDiag(&res.Diags, sev, pIssues[i].Code, "pratisakhya", string(pIssues[i].Word), string(pIssues[i].Message))
	}

	// 2. Compile the words among the tokens.
	count := len(res.Tokens)
	last := -1
	for i := 0; i < count; i++ {
		if !res.Tokens[i].IsWord {
			continue
		}
		res.WordCount++
		last = i
	}
	for i := 0; i < count; i++ {
		t := res.Tokens[i]
		if !t.IsWord {
			continue
		}
		pos := WordPosition{IsLast: i == last, IsContinuation: t.IsContinuation, AfterPada: t.AfterPada}
		wOk, wVer := CompileWordMemo(lx, text[t.Start:t.End], pos, cfg, &res.Diags, ws)
		if wOk {
			res.ValidWords++
		}
		if wVer {
			res.VerifiedWords++
		}
		res.Tokens[i].Verified = wVer
	}

	for di := range res.Diags {
		switch res.Diags[di].Severity {
		case DiagSeverityError:
			res.ErrorCount++
		case DiagSeverityWarning:
			res.WarningCount++
		case DiagSeverityInfo:
			res.InfoCount++
		}
	}
	return res
}
