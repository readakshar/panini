// A Lexicon behind a lock, lent to one goroutine after another: how a server holds one (an engine pool).

package verify

import (
	"sync"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

// What a server asks of its lexicon: a line compiled, a word divided and classified, the report, and to forget.
func serve(lx *lexicon.Lexicon) int {
	cfg := grammar.DefaultConfig()
	cfg.CheckMeter = false
	res := grammar.CompileText(lx, "धर्मक्षेत्रे कुरुक्षेत्रे", &cfg)
	verified := 0
	for i := range res.Tokens {
		if res.Tokens[i].IsWord && res.Tokens[i].Verified {
			verified++
		}
	}
	var parts SplitParts
	var scratch TokenScratch
	var slp []byte
	SplitWordMulti(lx, "रामश्च", false, &cfg, &scratch, &parts, &slp)
	kind, _ := lx.ClassifyWord(parts.PartAt(0), false)
	var report []byte
	FormatAnalyzeJSON(lx, "रामो गच्छति", &cfg, false, &report)
	lx.ClearCaches()
	n := verified*100 + parts.Count()*10
	if kind == lexicon.PratyayaKindSubanta && lx.IsKnownWord("ca") && len(report) > 0 {
		n++
	}
	return n
}

func TestALexiconBehindALockServesAnotherGoroutine(t *testing.T) {
	var mu sync.Mutex
	lx := lexicon.LoadCoreLexicon()
	serveShared := func() int {
		mu.Lock()
		defer mu.Unlock()
		return serve(lx)
	}
	here := serveShared()
	eq(t, here, 221) // two words verified, rāmaḥ + ca, a nominal and a report
	there := make(chan int)
	go func() { there <- serveShared() }()
	eq(t, <-there, here)
}
