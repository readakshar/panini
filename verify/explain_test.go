package verify

import (
	"strings"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

// The report keeps its fields and gains one entry per unverified word, verified ones left out.
func TestUnverifiedWordsAreExplained(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	r := grammar.CompileText(lx, "रामः चतुष्पाद्वाक्यम्", &cfg)
	var out []byte
	FormatReportJSON(&r, &out)
	AppendUnverifiedJSON(lx, &r, &out)
	must(t, strings.HasSuffix(string(out), `],"unverified":[{"word":"चतुष्पाद्वाक्यम्","slp1":"catuzpAdvAkyam","prefix":"","middle":"catuzpAd","suffix":"vAkyam"}]}`))
}
