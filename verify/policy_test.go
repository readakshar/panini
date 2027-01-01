package verify

import (
	"testing"

	"github.com/readakshar/panini/choice"
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

func TestWinnerRunnerUpAndAbstentionAreSeparate(t *testing.T) {
	d := choice.Choose([]int{0, 100, 99})
	eq(t, d.Best, 1)
	eq(t, d.Second, 2)
	eq(t, d.Lead, 1)
	cfg := grammar.DefaultConfig()
	cfg.OverrideMargin = 10
	cfg.RescueMargin = 20
	eq(t, rerankAction(d, true, true, &cfg), keep)
	zero := choice.Choose([]int{100, 50, 99})
	eq(t, zero.Best, 0)
	eq(t, zero.Second, 2)
	eq(t, rerankAction(zero, true, false, &cfg), keep)
	clearly := choice.Choose([]int{100, 80, 0})
	eq(t, rerankAction(clearly, true, false, &cfg), resolve)
	eq(t, rerankAction(clearly, true, true, &cfg), keep)
	eq(t, rerankAction(clearly, false, false, &cfg), keep)
	cfg.RescueMargin = 0
	eq(t, rerankAction(clearly, true, false, &cfg), keep)
	eq(t, rerankAction(choice.Choose([]int{3, 3}), true, false, &cfg), keep)
	eq(t, rerankAction(choice.Choose([]int{3}), true, false, &cfg), keep)
	eq(t, choice.Choose(nil).Best, -1)
}

func TestExperimentalPolicyDoesNotReuseAnotherPoliciesTokenCache(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	for _, band := range []int{60, 100, 120, 60} {
		fresh := lexicon.LoadCoreLexicon()
		cfg := grammar.DefaultConfig()
		cfg.RerankBand = band
		if band != 60 {
			cfg.RescueMargin = 1
		}
		var a, b []byte
		TokenizeSanskritText(lx, "यत्पदं प्रेप्सवो दीनाः शक्राद्याः सर्वदेवताः", &cfg, &a)
		TokenizeSanskritText(fresh, "यत्पदं प्रेप्सवो दीनाः शक्राद्याः सर्वदेवताः", &cfg, &b)
		eq(t, string(a), string(b))
	}
}
