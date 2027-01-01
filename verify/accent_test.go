// The accents of a token choose between its readings (lattice/accent.go), and say nothing where the text has none.

package verify

import (
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

func TestAccentsDivideAndTheirAbsenceDoesNot(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	cfg.Dialect = grammar.DialectChandasa
	var out, plain []byte
	marked := []string{"न॒दीना॒मा", "क॒विमृ॒तस्य॑", "भ॒द्राग्निर्म॒ही"}
	bare := []string{"नदीनामा", "कविमृतस्य", "भद्राग्निर्मही"}
	for i := range marked {
		must(t, tokenize(lx, marked[i], &cfg, &out) != marked[i])
		must(t, tokenize(lx, bare[i], &cfg, &plain) == bare[i])
		cfg.NoAccents = true
		must(t, tokenize(lx, marked[i], &cfg, &out) == marked[i])
		cfg.NoAccents = false
	}
}
