package verify

import (
	"strings"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func must(t *testing.T, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("assertion failed")
	}
}

func tokenize(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, out *[]byte) string {
	*out = (*out)[:0]
	TokenizeSanskritText(lx, text, cfg, out)
	return string(*out)
}

func config(d grammar.Dialect) grammar.CompilerConfig {
	cfg := grammar.DefaultConfig()
	cfg.Dialect = d
	return cfg
}

func ptr[T any](v T) *T { return &v }

// `text` tokenizes to `parts`, the second time from memory, and all of it is verified.
func expectSplit(t *testing.T, lx *lexicon.Lexicon, text, parts string) {
	t.Helper()
	cfg := config(grammar.DialectArsa)
	var out []byte
	for range 2 {
		got := tokenize(lx, text, &cfg, &out)
		if got != parts {
			t.Logf("%s: %s, expected %s", text, got, parts)
		}
		must(t, got == parts)
	}
	r := grammar.CompileText(lx, text, &cfg)
	if r.VerifiedWords != r.WordCount {
		t.Logf("%s is not verified", text)
	}
	must(t, r.VerifiedWords == r.WordCount)
}

// `text` is shown as printed: no path covers it, or two readings of it are too close to choose between.
func expectWhole(t *testing.T, lx *lexicon.Lexicon, text string) {
	t.Helper()
	cfg := config(grammar.DialectArsa)
	var out []byte
	got := tokenize(lx, text, &cfg, &out)
	if got != text {
		t.Logf("%s: %s, expected whole", text, got)
	}
	must(t, got == text)
}

// `rows` are "token = its padas". A token is divided as the row says or left as printed: the lattice abstains where
// it cannot verify a token or cannot choose between two readings, and never shows another division. At most
// `abstained` rows may come back whole.
func expectPadas(t *testing.T, rows []string, abstained int) {
	t.Helper()
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	wrong, whole := 0, 0
	for _, row := range rows {
		eqAt := strings.IndexByte(row, '=')
		got := tokenize(lx, row[:eqAt-1], &cfg, &out)
		if got == row[eqAt+2:] {
			continue
		}
		if got == row[:eqAt-1] {
			whole++
			continue
		}
		t.Logf("%s: got %s", row, got)
		wrong++
	}
	if whole > abstained {
		t.Logf("%d rows left whole, %d allowed", whole, abstained)
	}
	must(t, wrong == 0 && whole <= abstained)
}

// analyzed is the analysis of `word` in `dialect`.
func analyzed(lx *lexicon.Lexicon, word string, dialect grammar.Dialect, out *[]byte) string {
	cfg := config(dialect)
	*out = (*out)[:0]
	FormatAnalyzeJSON(lx, word, &cfg, false, out)
	return string(*out)
}
