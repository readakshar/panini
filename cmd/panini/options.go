// The flags `check`, `batch`, `analyze`, `batch-analyze` and `tiebreak` share.

package main

import (
	"os"
	"strings"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/neural"
)

// `--no-rerank`: the padaccheda of the lattice alone, without the trained choice between its readings.
const noRerank = "--no-rerank"

// `--no-accents`: a Vedic text is divided by its letters alone, whatever accents it has.
const noAccents = "--no-accents"

// `--no-neural`: run the deterministic grammar + Tier-S reranker without the embedded Model C proposer.
const noNeuralFlag = "--no-neural"

type options struct {
	modelPath         string
	modelSHA256       string
	noNeural          bool
	neural            neural.Options
	verifiedDamageSet bool // given on its own, so `--neural-damage` leaves it alone
	jobs              int
	invalidNeural     bool
	cfg               grammar.CompilerConfig
	lex               lexicon.LexiconOpts
	explain           bool // report what of each unverified word is known
}

func defaultOptions() options {
	o := options{
		cfg:       grammar.DefaultConfig(),
		modelPath: os.Getenv("PANINI_NEURAL_MODEL"),
		noNeural:  os.Getenv("PANINI_NO_NEURAL") == "1" || strings.EqualFold(os.Getenv("PANINI_NEURAL_MODEL"), "none"),
		neural:    neural.DefaultOptions(),
		jobs:      1,
	}
	o.neural.Apply = true
	if strings.EqualFold(o.modelPath, "none") {
		o.modelPath = ""
	}
	readNeuralEnv(&o)
	return o
}

// read reads one flag into o; false if arg is none of them.
func (o *options) read(arg string) bool {
	if readNeural(o, arg) {
		return true
	}
	for _, flag := range []string{"--rerank-band=", "--override-margin=", "--rescue-margin="} {
		if !strings.HasPrefix(arg, flag) {
			continue
		}
		n, ok := parseInt(arg[len(flag):])
		if !ok || n < 1 || n > 1000000 {
			return false
		}
		switch flag {
		case "--rerank-band=":
			o.cfg.RerankBand = n
		case "--override-margin=":
			o.cfg.OverrideMargin = n
		default:
			o.cfg.RescueMargin = n
		}
		return true
	}
	if name, ok := strings.CutPrefix(arg, "--dialect="); ok {
		o.cfg.Dialect = grammar.ParseDialect(name)
		return true
	}
	if name, ok := strings.CutPrefix(arg, "--shakha="); ok {
		o.cfg.Shakha = grammar.ParseShakha(name)
		return true
	}
	switch arg {
	case "--strict-19c":
		o.cfg.Allow19cOrtho = false
	case "--no-meter":
		o.cfg.CheckMeter = false
	case "--verse":
		o.cfg.Verse = true
	case "--domain=chandas":
		o.cfg.GanaTerms = true
	case "--print=bengali":
		o.cfg.VaForBa = true
	case "--strict-provenance":
		o.lex.StrictProvenance = true
	case noRerank:
		o.cfg.NoRerank = true
	case noAccents:
		o.cfg.NoAccents = true
	case "--explain-unverified":
		o.explain = true
	default:
		return false
	}
	return true
}
