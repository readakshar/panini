// CLI handler for `panini meter`.

package main

import (
	"strings"

	"github.com/readakshar/panini/chandas"
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/verify"
)

// Reads text as Vedic (metres by syllable count) unless --dialect or, without it, --verse asks for the classical
// catalog. The order of the flags does not matter.
func cmdMeter(args []string) int {
	asJSON, verse := false, false
	dialect := ""
	var text []byte
	for _, arg := range args[2:] {
		switch {
		case arg == "--json":
			asJSON = true
		case arg == "--verse":
			verse = true
		case strings.HasPrefix(arg, "--dialect="):
			dialect = arg[10:]
		default:
			text = appendArg(text, arg)
		}
	}
	if len(text) == 0 {
		eprintln("panini meter: missing input text")
		return 2
	}
	vedic := !verse
	if len(dialect) > 0 {
		vedic = grammar.ParseDialect(dialect) != grammar.DialectLaukika
	}
	m := chandas.AnalyzeMeterOpts(string(text), chandas.MeterOpts{Vedic: vedic, Verse: verse})
	if asJSON {
		var js []byte
		verify.FormatMeterJSON(&m, &js)
		printLine(string(js))
	} else {
		tag := "approx"
		if m.Exact {
			tag = "exact"
		}
		printf("%s [%s, %s] (%d syllables): %s\n", m.Name, m.Family, tag, m.Syllables, m.Pattern)
	}
	return 0
}
