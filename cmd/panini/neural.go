package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/neural"
	"github.com/readakshar/panini/verify"
)

// Sets one gate threshold. `--neural-damage` alone is one flat gate for every word, as it was before the two budgets.
func setThreshold(o *options, name, text string) {
	n, ok := parseFloat(text)
	if !ok || n < 0.0 || (name != "margin" && n > 1.0) {
		o.invalidNeural = true
		return
	}
	switch name {
	case "margin":
		o.neural.Margin = n
	case "damage":
		o.neural.Damage = n
		if !o.verifiedDamageSet {
			o.neural.VerifiedDamage = n
		}
	default:
		o.neural.VerifiedDamage = n
		o.verifiedDamageSet = true
	}
}

// The environment sets the thresholds that no flag sets.
func readNeuralEnv(o *options) {
	for _, v := range [][2]string{{"margin", "PANINI_NEURAL_MARGIN"}, {"damage", "PANINI_NEURAL_DAMAGE"}, {"verified-damage", "PANINI_NEURAL_VERIFIED_DAMAGE"}} {
		if text := os.Getenv(v[1]); len(text) > 0 {
			setThreshold(o, v[0], text)
		}
	}
	o.verifiedDamageSet = false
}

func readNeural(o *options, arg string) bool {
	if arg == noNeuralFlag {
		o.noNeural = true
		o.modelPath = ""
		return true
	}
	if path, ok := strings.CutPrefix(arg, "--neural-model="); ok {
		if strings.EqualFold(path, "none") {
			o.noNeural = true
			o.modelPath = ""
			return true
		}
		o.noNeural = false
		o.modelPath = path
		if len(path) == 0 {
			o.invalidNeural = true
		}
		return true
	}
	if arg == "--neural-apply" {
		o.neural.Apply = true
		return true
	}
	if arg == "--neural-annotate-all" {
		o.neural.AnnotateAll = true
		return true
	}
	if sha, ok := strings.CutPrefix(arg, "--neural-sha256="); ok {
		o.modelSHA256 = sha
		if len(sha) != 64 {
			o.invalidNeural = true
		}
		return true
	}
	for _, flag := range []string{"--neural-margin=", "--neural-damage=", "--neural-verified-damage="} {
		if !strings.HasPrefix(arg, flag) {
			continue
		}
		setThreshold(o, flag[len("--neural-"):len(flag)-1], arg[len(flag):])
		return true
	}
	for _, flag := range []string{"--neural-width=", "--jobs="} {
		if !strings.HasPrefix(arg, flag) {
			continue
		}
		most := 64
		if flag == "--jobs=" {
			most = 256
		}
		n, ok := parseInt(arg[len(flag):])
		switch {
		case !ok || n < 1 || n > most:
			o.invalidNeural = true
		case flag == "--jobs=":
			o.jobs = n
		default:
			o.neural.Width = n
		}
		return true
	}
	if strings.HasPrefix(arg, "--neural-") {
		o.invalidNeural = true
		return true
	}
	return false
}

func neuralDisabled(args []string) bool {
	if os.Getenv("PANINI_NO_NEURAL") == "1" || strings.EqualFold(os.Getenv("PANINI_NEURAL_MODEL"), "none") {
		return true
	}
	for _, a := range args {
		if a == noNeuralFlag || strings.EqualFold(a, "--neural-model=none") {
			return true
		}
	}
	return false
}

// loadNeural loads the requested external checkpoint or defaults to the compiled-in embedded Model C.
// Returns nil only when neural is explicitly disabled (--no-neural / PANINI_NO_NEURAL=1).
func loadNeural(o *options) (*neural.Model, error) {
	if o.invalidNeural {
		return nil, errors.New("invalid neural option, PANINI_NEURAL_* threshold or jobs count")
	}
	if o.noNeural {
		return nil, nil
	}
	if len(o.modelPath) == 0 {
		if len(o.modelSHA256) > 0 && o.modelSHA256 != neural.ModelSHA256 {
			return nil, errors.New("--neural-sha256 does not match embedded Model C SHA-256")
		}
		return neural.Embedded()
	}
	return neural.Load(o.modelPath, o.modelSHA256)
}

func analyzeOptional(lx *lexicon.Lexicon, text string, o *options, yan bool, sc *verify.TextScratch, out *[]byte, model *neural.Model) {
	if model != nil {
		text = string(neural.SanskritText(text))
	}
	verify.AnalyzeTextWith(lx, text, &o.cfg, yan, sc, out, model, o.neural)
}

func cmdNeuralTokenize(args []string) int {
	o := defaultOptions()
	var text []byte
	for _, arg := range args[2:] {
		if o.read(arg) {
			continue
		}
		text = appendArg(text, arg)
	}
	if len(text) == 0 {
		eprintln("panini tokenize: missing input text")
		return 2
	}
	model, err := loadNeural(&o)
	if err != nil {
		eprintln("panini: " + err.Error())
		return 2
	}
	lx := lexicon.LoadLexicon(o.lex)
	var sc verify.TextScratch
	var out []byte
	analyzeOptional(lx, string(text), &o, false, &sc, &out, model)
	var doc struct {
		Tokenized string `json:"tokenized"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		panic(err)
	}
	printLine(doc.Tokenized)
	return 0
}
