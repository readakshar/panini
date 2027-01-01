// CLI handlers for `panini tokenize`, `panini batch-tokenize`, and `panini analyze`.

package main

import (
	"strings"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/verify"
)

func cmdTokenize(args []string) int {
	if !neuralDisabled(args) {
		return cmdNeuralTokenize(args)
	}
	cfg := grammar.DefaultConfig()
	var text []byte
	for _, arg := range args[2:] {
		if strings.HasPrefix(arg, "--dialect=") || strings.HasPrefix(arg, "--shakha=") || arg == noNeuralFlag || strings.EqualFold(arg, "--neural-model=none") {
			continue
		}
		if arg == noRerank {
			cfg.NoRerank = true
			continue
		}
		text = appendArg(text, arg)
	}
	if len(text) == 0 {
		eprintln("panini tokenize: missing input text")
		return 2
	}
	lx := lexicon.LoadCoreLexicon()
	var out []byte
	verify.TokenizeSanskritText(lx, string(text), &cfg, &out)
	printLine(string(out))
	return 0
}

// `panini parse [options] <text>`: the lattice parse of every word, with its best two readings.
func cmdParse(args []string) int {
	o := defaultOptions()
	var text []byte
	for _, arg := range args[2:] {
		if o.read(arg) {
			continue
		}
		if strings.HasPrefix(arg, "--") {
			eprintln("panini parse: unknown option " + arg)
			return 2
		}
		text = appendArg(text, arg)
	}
	if len(text) == 0 {
		eprintln("panini parse: missing input text")
		return 2
	}
	lx := lexicon.LoadLexicon(o.lex)
	var out []byte
	verify.FormatParseTrace(lx, string(text), &o.cfg, &out)
	write(out)
	return 0
}

func cmdBatchTokenize(args []string) int {
	cfg := grammar.DefaultConfig()
	for _, arg := range args[2:] {
		if arg == noRerank {
			cfg.NoRerank = true
		}
	}
	raw := readStdinClean()
	lx := lexicon.LoadCoreLexicon()
	var sc verify.TextScratch
	var out, block []byte
	eachLine(raw, func(line string) {
		id, text, tabbed := idAndText(line)
		out = out[:0]
		verify.TokenizeTextWith(lx, text, &cfg, &sc, &out)
		if tabbed {
			block = append(block, id...)
			block = append(block, '\t')
		}
		block = append(block, out...)
		endLine(&block)
	})
	flush(&block)
	return 0
}

func cmdAnalyze(args []string) int {
	o := defaultOptions()
	resolveYan := false
	var text []byte
	for _, arg := range args[2:] {
		switch {
		case o.read(arg):
		case arg == "--resolve-yan":
			resolveYan = true
		case arg == "--json":
			// analyze always emits JSON
		default:
			text = appendArg(text, arg)
		}
	}
	if len(text) == 0 {
		eprintln("panini analyze: missing input text")
		return 2
	}
	lx := lexicon.LoadLexicon(o.lex)
	var out []byte
	model, err := loadNeural(&o)
	if err != nil {
		eprintln("panini: " + err.Error())
		return 2
	}
	var sc verify.TextScratch
	analyzeOptional(lx, string(text), &o, resolveYan, &sc, &out, model)
	printLine(string(out))
	return 0
}

func cmdBatchAnalyze(args []string) int {
	o := defaultOptions()
	resolveYan := false
	for _, arg := range args[2:] {
		if o.read(arg) {
			continue
		}
		if arg == "--resolve-yan" {
			resolveYan = true
		}
	}
	model, err := loadNeural(&o)
	if err != nil {
		eprintln("panini: " + err.Error())
		return 2
	}
	return batchAnalyzeOrdered(readStdinClean(), &o, resolveYan, model)
}
