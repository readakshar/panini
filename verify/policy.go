// Display thresholds are separate from score ranking and grammatical proof.

package verify

import (
	"github.com/readakshar/panini/choice"
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/rerank"
)

const (
	keep     uint8 = 0
	override uint8 = 1
	resolve  uint8 = 2
)

func rerankAction(d choice.Decision, verified, confident bool, cfg *grammar.CompilerConfig) uint8 {
	if !verified || d.Best < 0 || d.Second < 0 || d.Lead <= 0 {
		return keep
	}
	threshold := rerank.Margin
	if cfg.OverrideMargin > 0 {
		threshold = cfg.OverrideMargin
	}
	if confident {
		if d.Best > 0 && d.Lead >= threshold {
			return override
		}
		return keep
	}
	// Preserve the legacy nonzero rescue route; candidate zero requires explicit calibration.
	if d.Best == 0 && cfg.RescueMargin <= 0 {
		return keep
	}
	rescue := rerank.Margin
	if cfg.RescueMargin > 0 {
		rescue = cfg.RescueMargin
	}
	if d.Lead >= rescue {
		return resolve
	}
	return keep
}

func customPolicy(cfg *grammar.CompilerConfig) bool {
	return cfg.RerankBand != RerankBand || cfg.RescueMargin != 0 || cfg.OverrideMargin != 0
}
