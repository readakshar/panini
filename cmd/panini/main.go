// panini: Aṣṭādhyāyī-inspired Sanskrit grammar, sandhi, chandas, and OCR verifier CLI.
//
// `panini` without arguments prints the commands and their options (usage).
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
	"github.com/readakshar/panini/sandhi"
	"github.com/readakshar/panini/verify"
)

const usageText = `panini — Sanskrit grammar, sandhi, chandas & OCR verifier
Commands:
  panini check    [options] [--json] <text>
  panini batch    [options] [--explain-unverified] < stdin
  panini analyze  [options] [--resolve-yan] <text>
  panini batch-analyze [options] [--resolve-yan] < stdin
  panini tiebreak [options] [--json] <cand1> <cand2> [...]
  panini meter    [--dialect=...] [--verse] [--json] <text>
  panini sandhi   <left> <right>
  panini split    <word>
  panini convert  [--from=deva|iast|slp1] [--to=iast|slp1|deva] [--accented] [--resolve-yan] <text>
  panini romanize [--resolve-yan] <text>
  panini batch-romanize [--resolve-yan] < stdin
  panini tokenize [--no-rerank] <text>
  panini parse    [options] <text>  the lattice parse of each word: verdict, margin, best two readings
  panini candidates [options] [--band=N] [--max=N] [--kept=N|parse] [--open-floors] [--json] <text>  every reading it kept
  panini batch-candidates [options] [--band=N] [--max=N] [--kept=N|parse] [--open-floors] < stdin
  panini batch-tokenize [--no-rerank] < stdin
Options:
  --dialect=laukika|chandasa|arsa   --shakha=rigveda|yajurveda|samaveda
  --neural-model=PATH   opt-in Model C proposals (or PANINI_NEURAL_MODEL)
  --neural-sha256=HEX   optional 64-hex SHA-256 pin for --neural-model
  --neural-margin=0.04718 --neural-damage=0.02822 --neural-width=16
  --neural-verified-damage=0.3  damage budget of words the prover verified but left whole
                        (--neural-damage alone sets both; also PANINI_NEURAL_MARGIN, _DAMAGE, _VERIFIED_DAMAGE)
  --neural-apply        apply to unverified/withheld tokens; skips confident verses/tokens
  --neural-annotate-all emit proposal JSON on confident tokens too under --neural-apply
  --jobs=1             ordered batch-analyze workers
  --strict-19c          no 19th-century print spellings
  --no-meter            skip the metre
  --no-rerank           divide words by the lattice alone, without the trained choice between readings
  --no-accents          analyze: divide Vedic words by their letters alone, whatever accents they have
  --verse               the text is known to be verse: name near-miss metres
  --strict-provenance   only stems the CC0 books attest and grammar derives
  --domain=chandas      a treatise on metre: accept gaṇa strings (म्सौ, नजौ)
  --print=bengali       a Bengali press: read व also as ब
  --explain-unverified  (batch) what is known of each word that failed the lexicon
`

// Standard output is unbuffered: the commands that print much gather their lines into blocks themselves.
var stdout io.Writer = os.Stdout

func write(b []byte)            { stdout.Write(b) }
func printLine(s string)        { io.WriteString(stdout, s+"\n") }
func printf(f string, a ...any) { fmt.Fprintf(stdout, f, a...) }
func eprintln(s string)         { io.WriteString(os.Stderr, s+"\n") }

// appendArg adds arg to the text, which the arguments make up with a space between each two.
func appendArg(text []byte, arg string) []byte {
	if len(text) > 0 {
		text = append(text, ' ')
	}
	return append(text, arg...)
}

func cmdCheck(args []string) int {
	o := defaultOptions()
	asJSON := false
	var text []byte
	for _, arg := range args[2:] {
		switch {
		case o.read(arg):
		case arg == "--json":
			asJSON = true
		default:
			text = appendArg(text, arg)
		}
	}
	if len(text) == 0 {
		eprintln("panini check: missing input text")
		return 2
	}

	lx := lexicon.LoadLexicon(o.lex)
	res := grammar.CompileText(lx, string(text), &o.cfg)

	if asJSON {
		var out []byte
		verify.FormatReportJSON(&res, &out)
		printLine(string(out))
	} else {
		status := "FAIL"
		if res.Passed() {
			status = "OK"
		}
		sc := verify.ScoreResult(&res)
		printf("[%s] dialect=%s score=%.3f words=%d/%d errors=%d warnings=%d meter=%s (%d syl)\n", status,
			grammar.DialectName(res.Dialect), sc, res.ValidWords, res.WordCount, res.ErrorCount, res.WarningCount,
			res.Meter.Name, res.Meter.Syllables)
		for i := range res.Diags {
			d := &res.Diags[i]
			printf("  %s [%s] %s: %s\n", grammar.SeverityName(d.Severity), d.Code, d.Word, d.Message)
		}
	}
	if res.Passed() {
		return 0
	}
	return 1
}

func cmdSandhi(args []string) int {
	if len(args) < 4 {
		eprintln("panini sandhi: expected <left> <right>")
		return 2
	}
	var out []byte
	res := sandhi.JoinDevanagari(args[2], args[3], &out)
	if res.Applied {
		printf("%s  (%s, sūtra %s)\n", out, res.Rule, res.Sutra)
	} else {
		printf("%s  (no sandhi)\n", out)
	}
	return 0
}

func cmdSplit(args []string) int {
	if len(args) < 3 {
		eprintln("panini split: expected <word>")
		return 2
	}
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagari(args[2], &seq)
	var cands []sandhi.SplitCandidate
	sandhi.GenerateSplits(seq, &cands)
	for i := range cands {
		var lseq, rseq []phonetics.Phoneme
		var ldev, rdev []byte
		phonetics.DecodeSLP1(string(cands[i].Left), &lseq)
		phonetics.DecodeSLP1(string(cands[i].Right), &rseq)
		phonetics.EncodeDevanagari(lseq, &ldev)
		phonetics.EncodeDevanagari(rseq, &rdev)
		printf("%s + %s  (%s, sūtra %s)\n", ldev, rdev, cands[i].Rule, cands[i].Sutra)
	}
	return 0
}

func cmdConvert(args []string) int {
	source, target := "", "iast"
	accented, resolveYan := false, false
	var text []byte
	for _, arg := range args[2:] {
		switch {
		case strings.HasPrefix(arg, "--from="):
			source = arg[7:]
		case strings.HasPrefix(arg, "--to="):
			target = arg[5:]
		case arg == "--accented":
			accented = true
		case arg == "--resolve-yan":
			resolveYan = true
		default:
			text = appendArg(text, arg)
		}
	}
	if len(text) == 0 {
		eprintln("panini convert: missing input text")
		return 2
	}
	var out []byte
	if accented && (source == "" || source == "deva") && target == "iast" {
		var err []byte
		if !phonetics.RomanizeSanskritIAST(string(text), resolveYan, &out, &err) {
			eprintln("panini convert: " + string(err))
			return 1
		}
		printLine(string(out))
		return 0
	}
	var seq []phonetics.Phoneme
	// Lossless transliteration: whitespace, digits, punctuation and Vedic marks survive
	// deva -> iast/slp1 -> deva (see phonetics/translit.go for the mark conventions).
	switch {
	case source == "iast":
		phonetics.DecodeIASTText(string(text), &seq)
	case source == "slp1" || (source == "" && target == "deva"):
		phonetics.DecodeSLP1Text(string(text), &seq)
	default:
		phonetics.DecodeDevanagariText(string(text), &seq)
	}
	switch target {
	case "slp1":
		phonetics.EncodeSLP1Text(seq, &out)
	case "deva":
		phonetics.EncodeDevanagariText(seq, &out)
	default:
		phonetics.EncodeIASTText(seq, &out)
	}
	printLine(string(out))
	return 0
}

func cmdRomanize(args []string) int {
	resolveYan := false
	var text []byte
	for _, arg := range args[2:] {
		if arg == "--resolve-yan" {
			resolveYan = true
		} else {
			text = appendArg(text, arg)
		}
	}
	if len(text) == 0 {
		eprintln("panini romanize: missing input text")
		return 2
	}
	var out, err []byte
	if !phonetics.RomanizeSanskritIAST(string(text), resolveYan, &out, &err) {
		eprintln("panini romanize: " + string(err))
		return 1
	}
	printLine(string(out))
	return 0
}

func cmdTiebreak(args []string) int {
	o := defaultOptions()
	asJSON := false
	var cands []string
	for _, arg := range args[2:] {
		switch {
		case o.read(arg):
		case arg == "--json":
			asJSON = true
		default:
			cands = append(cands, arg)
		}
	}
	if len(cands) < 2 {
		eprintln("panini tiebreak: provide at least 2 candidate readings")
		return 2
	}
	lx := lexicon.LoadLexicon(o.lex)
	dec := verify.Tiebreak(lx, cands, &o.cfg)
	if asJSON {
		var out []byte
		verify.FormatTiebreakJSON(&dec, &out)
		printLine(string(out))
	} else {
		esc := "AUTO"
		if dec.NeedsEscalation {
			esc = "ESCALATE"
		}
		printf("winner=#%d score=%.3f margin=%.3f action=%s\n", dec.BestIndex, dec.BestScore, dec.Margin, esc)
		if dec.BestIndex >= 0 {
			printLine(cands[dec.BestIndex])
		}
	}
	return 0
}

// sanitized is the arguments as valid UTF-8 without stray control bytes.
func sanitized(raw []string) []string {
	args := make([]string, len(raw))
	var buf []byte
	for i, a := range raw {
		buf = buf[:0]
		phonetics.SanitizeInput(a, &buf)
		args[i] = string(buf)
	}
	return args
}

func run(args []string) int {
	if len(args) < 2 {
		io.WriteString(stdout, usageText)
		return 0
	}
	switch args[1] {
	case "check":
		return cmdCheck(args)
	case "batch":
		return cmdBatch(args)
	case "batch-sandhi":
		return cmdBatchSandhi()
	case "batch-split":
		return cmdBatchSplit()
	case "meter":
		return cmdMeter(args)
	case "sandhi":
		return cmdSandhi(args)
	case "split":
		return cmdSplit(args)
	case "convert":
		return cmdConvert(args)
	case "romanize":
		return cmdRomanize(args)
	case "batch-romanize":
		return cmdBatchRomanize(args)
	case "tokenize":
		return cmdTokenize(args)
	case "parse":
		return cmdParse(args)
	case "candidates":
		return cmdCandidates(args)
	case "batch-candidates":
		return cmdBatchCandidates(args)
	case "batch-tokenize":
		return cmdBatchTokenize(args)
	case "analyze":
		return cmdAnalyze(args)
	case "batch-analyze":
		return cmdBatchAnalyze(args)
	case "tiebreak":
		return cmdTiebreak(args)
	}
	io.WriteString(stdout, usageText)
	return 2
}

func main() {
	// Untrusted argv (live tool calls): sanitize to valid UTF-8 once, before any command runs.
	os.Exit(run(sanitized(os.Args)))
}
