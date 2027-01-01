package grammar

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

// Whether the first finding on `word` has this severity and code; "" for no finding.
func finds(lx *lexicon.Lexicon, word string, dialect Dialect, ortho bool, sev DiagSeverity, code string) bool {
	cfg := DefaultConfig()
	cfg.Dialect = dialect
	cfg.Allow19cOrtho = ortho
	r := CompileText(lx, word, &cfg)
	if len(r.Diags) == 0 {
		return len(code) == 0
	}
	return r.Diags[0].Severity == sev && r.Diags[0].Code == code
}

// 7.1.37: an Error in Laukika when an upasarga before a known root proves it, else a Warning.
func TestPrefixedGerundsByDialect(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	for _, w := range []string{"संभूत्वा", "प्रहसित्वा", "संस्थापयित्वा", "समर्पयित्वा", "आराधयित्वा"} {
		must(t, finds(lx, w, DialectLaukika, true, DiagSeverityError, "non-laukika-gerund"))
		must(t, finds(lx, w, DialectArsa, true, DiagSeverityWarning, "arsa-gerund"))
	}
	must(t, finds(lx, "प्रटुलित्वा", DialectLaukika, true, DiagSeverityWarning, "non-laukika-gerund"))
	must(t, finds(lx, "सुप्त्वा", DialectLaukika, true, DiagSeverityInfo, ""))
	must(t, finds(lx, "अनुक्त्वा", DialectLaukika, true, DiagSeverityInfo, ""))
}

// अतएव keeps its hiatus by rule; one inside a word is still a fault.
func TestJoinedPadasWithAHiatus(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	must(t, finds(lx, "अतएव", DialectLaukika, true, DiagSeverityInfo, "print-joined-hiatus"))
	must(t, finds(lx, "अतएव", DialectLaukika, false, DiagSeverityError, "internal-hiatus"))
	must(t, finds(lx, "तेआण्ड", DialectLaukika, true, DiagSeverityError, "internal-hiatus"))
}

// Two known padas left without sandhi; त्भ for त्म is a misread letter, not a junction.
func TestJoinedPadasWithAStopClash(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	must(t, finds(lx, "पृथक्भूते", DialectLaukika, true, DiagSeverityWarning, "unsandhied-junction"))
	must(t, finds(lx, "पृथक्भूते", DialectLaukika, false, DiagSeverityError, "voicing-clash"))
	must(t, finds(lx, "सच्चित्घने", DialectLaukika, true, DiagSeverityWarning, "unsandhied-junction"))
	must(t, finds(lx, "आत्भजः", DialectLaukika, true, DiagSeverityError, "voicing-clash"))
	must(t, finds(lx, "महात्भानः", DialectLaukika, true, DiagSeverityError, "voicing-clash"))
}
