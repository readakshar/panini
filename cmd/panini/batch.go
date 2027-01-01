// Batch verification mode: reads newline-delimited texts (or id\ttext) from stdin
// and emits one JSON report per line with a single lexicon load.

package main

import (
	"io"
	"os"
	"strings"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
	"github.com/readakshar/panini/sandhi"
	"github.com/readakshar/panini/verify"
)

func unescapePayload(s string, out *[]byte) {
	i := 0
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			var c byte
			switch s[i+1] {
			case 'n':
				c = '\n'
			case 't':
				c = '\t'
			case '\\':
				c = '\\'
			}
			if c != 0 {
				*out = append(*out, c)
				i += 2
				continue
			}
		}
		*out = append(*out, s[i])
		i++
	}
}

// Output is written in blocks: a corpus is ten thousand short lines, and a system call for each shows.
const outBlock = 65536

func flush(out *[]byte) {
	if len(*out) == 0 {
		return
	}
	write(*out)
	*out = (*out)[:0]
}

func endLine(out *[]byte) {
	*out = append(*out, '\n')
	if len(*out) >= outBlock {
		flush(out)
	}
}

// Reads all of stdin as sanitized text (valid UTF-8, no stray control bytes). What was read before an error is kept.
func readStdinClean() string {
	raw, _ := io.ReadAll(os.Stdin)
	s := string(raw)
	var out []byte
	phonetics.SanitizeInput(s, &out)
	return string(out)
}

// eachLine calls f with every line of raw that is not empty, without its newline and one carriage return.
func eachLine(raw string, f func(line string)) {
	for pos := 0; pos < len(raw); {
		line := raw[pos:]
		if n := strings.IndexByte(line, '\n'); n >= 0 {
			line = line[:n]
			pos += n + 1
		} else {
			pos = len(raw)
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if len(line) > 0 {
			f(line)
		}
	}
}

// idAndText splits `id<TAB>text`; a line without a tab is all text.
func idAndText(line string) (id, text string, tabbed bool) {
	if tab := strings.IndexByte(line, '\t'); tab >= 0 {
		return line[:tab], line[tab+1:], true
	}
	return "", line, false
}

func cmdBatch(args []string) int {
	o := defaultOptions()
	for _, arg := range args[2:] {
		o.read(arg)
	}
	raw := readStdinClean()
	lx := lexicon.LoadLexicon(o.lex)

	var ws grammar.WordScratch
	var payload, rep, block []byte
	eachLine(raw, func(line string) {
		id, text, _ := idAndText(line)
		if strings.IndexByte(text, '\\') >= 0 {
			payload = payload[:0]
			unescapePayload(text, &payload)
			text = string(payload)
		}
		res := grammar.CompileTextWith(lx, text, &o.cfg, &ws)
		rep = rep[:0]
		verify.FormatReportJSON(&res, &rep)
		if o.explain {
			verify.AppendUnverifiedJSON(lx, &res, &rep)
		}
		if len(id) > 0 && len(rep) > 1 && rep[0] == '{' {
			block = append(block, `{"id":`...)
			verify.JSONEscape(&block, id)
			block = append(block, ',')
			block = append(block, rep[1:]...)
		} else {
			block = append(block, rep...)
		}
		endLine(&block)
	})
	flush(&block)
	return 0
}

// Batch forward sandhi: reads `left\tright` Devanagari pairs from stdin, emits `joined\tsutra\trule`.
func cmdBatchSandhi() int {
	var joined []byte
	eachLine(readStdinClean(), func(line string) {
		left, right, tabbed := idAndText(line)
		if !tabbed {
			return
		}
		joined = joined[:0]
		res := sandhi.JoinDevanagari(left, right, &joined)
		printf("%s\t%s\t%s\n", joined, res.Sutra, res.Rule)
	})
	return 0
}

// Batch inverse split: reads one Devanagari word per line, emits tab-separated `left+right` SLP1 candidates.
func cmdBatchSplit() int {
	var seq []phonetics.Phoneme
	var outLine []byte
	eachLine(readStdinClean(), func(line string) {
		seq = seq[:0]
		phonetics.DecodeDevanagari(line, &seq)
		var cands []sandhi.SplitCandidate
		sandhi.GenerateSplits(seq, &cands)
		outLine = outLine[:0]
		for i := range cands {
			if i > 0 {
				outLine = append(outLine, '\t')
			}
			outLine = append(outLine, cands[i].Left...)
			outLine = append(outLine, '+')
			outLine = append(outLine, cands[i].Right...)
		}
		outLine = append(outLine, '\n')
		write(outLine)
	})
	return 0
}

// Batch Aufrecht Vedic/Classical IAST romanization: reads `id\tdevanagari` lines, emits `id\troman` (or
// `id\tERR\tmsg`).
func cmdBatchRomanize(args []string) int {
	resolveYan := false
	for _, arg := range args[2:] {
		if arg == "--resolve-yan" {
			resolveYan = true
		}
	}
	var roman, err []byte
	eachLine(readStdinClean(), func(line string) {
		id, text, tabbed := idAndText(line)
		roman, err = roman[:0], err[:0]
		switch ok := phonetics.RomanizeSanskritIAST(text, resolveYan, &roman, &err); {
		case ok && tabbed:
			printf("%s\t%s\n", id, roman)
		case ok:
			printLine(string(roman))
		case tabbed:
			printf("%s\tERR\t%s\n", id, err)
		default:
			eprintln("ERR: " + string(err))
		}
	})
	return 0
}
