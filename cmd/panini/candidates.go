// CLI handlers for `panini candidates` and `panini batch-candidates`: the readings the lattice kept for each word,
// for inspection and for measuring what a choice between them could gain. Neither changes what any other command
// prints.

package main

import (
	"strings"

	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/verify"
)

// `--open-floors`: the lattice reads a piece of a word as it reads the same letters printed alone, without the length
// and the evidence that a piece must have elsewhere (lexicon/reading.go). An experiment of these two commands: the
// verdict and the parts they print are then those of the open lattice, not what `analyze` gives.
const openFloors = "--open-floors"

// Reads `--band=N`, `--max=N` or `--kept=N|parse` into `opts`; false if `arg` is none of them or N is no number.
func readCandidateFlag(arg string, opts *verify.CandidateOpts) bool {
	switch arg {
	case "--policy-scores":
		opts.PolicyScores = true
		return true
	case "--with-assumed":
		opts.WithAssumed = true
		return true
	case "--open-arcs":
		opts.OpenArcs = true
		return true
	case "--kept=parse":
		opts.Width = lattice.AsParsed
		return true
	}
	if v, found := strings.CutPrefix(arg, "--band="); found {
		n, ok := parseInt(v)
		if ok && n >= 0 {
			opts.Band = n
		}
		return ok && n >= 0
	}
	if v, found := strings.CutPrefix(arg, "--max="); found {
		n, ok := parseInt(v)
		if ok && n >= 1 {
			opts.Limit = n
		}
		return ok && n >= 1
	}
	if v, found := strings.CutPrefix(arg, "--kept="); found {
		n, ok := parseInt(v)
		ok = ok && n >= 1 && n <= lattice.MaxWidth
		if ok {
			opts.Width = n
		}
		return ok
	}
	return false
}

// `panini candidates [options] [--band=N] [--max=N] [--kept=N|parse] [--open-floors] [--json] <text>`
func cmdCandidates(args []string) int {
	o := defaultOptions()
	opts := verify.DefaultCandidateOpts()
	asJSON, open := false, false
	var text []byte
	for _, arg := range args[2:] {
		if o.read(arg) || readCandidateFlag(arg, &opts) {
			continue
		}
		if arg == openFloors {
			open = true
			continue
		}
		if arg == "--json" {
			asJSON = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			eprintln("panini candidates: unknown option " + arg)
			return 2
		}
		text = appendArg(text, arg)
	}
	if len(text) == 0 {
		eprintln("panini candidates: missing input text")
		return 2
	}
	o.cfg.CheckMeter = false // the verdict on a word does not look at the metre
	lx := lexicon.LoadLexicon(o.lex)
	lx.OpenFloors = open
	var cs verify.CandidateScratch
	var out []byte
	if asJSON {
		verify.FormatCandidatesJSON(lx, string(text), &o.cfg, opts, &cs, &out)
		printLine(string(out))
	} else {
		verify.FormatCandidates(lx, string(text), &o.cfg, opts, &cs, &out)
		write(out)
	}
	return 0
}

// `panini batch-candidates [options] [--band=N] [--max=N] [--kept=N|parse] [--open-floors] < stdin`: one JSON object
// a line, for lines of text or of `id<TAB>text`, as batch-analyze reads them.
func cmdBatchCandidates(args []string) int {
	o := defaultOptions()
	opts := verify.DefaultCandidateOpts()
	open := false
	for _, arg := range args[2:] {
		if arg == openFloors {
			open = true
			continue
		}
		if o.read(arg) || readCandidateFlag(arg, &opts) {
			continue
		}
		eprintln("panini batch-candidates: unknown option " + arg)
		return 2
	}
	o.cfg.CheckMeter = false
	raw := readStdinClean()
	lx := lexicon.LoadLexicon(o.lex)
	lx.OpenFloors = open
	var cs verify.CandidateScratch
	var out, block []byte
	eachLine(raw, func(line string) {
		tab := strings.IndexByte(line, '\t')
		out = out[:0]
		verify.FormatCandidatesJSON(lx, line[tab+1:], &o.cfg, opts, &cs, &out)
		block = append(block, line[:tab+1]...)
		block = append(block, out...)
		endLine(&block)
	})
	flush(&block)
	return 0
}
