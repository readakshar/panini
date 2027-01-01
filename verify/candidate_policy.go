// Optional candidate-command instrumentation; no analyze/batch schema change.

package verify

import "github.com/readakshar/panini/choice"

func jsonPolicy(rr *Reranker, out *[]byte) {
	d := choice.Choose(rr.scores)
	jsonKey(out, "policy", false)
	*out = append(*out, '{')
	jsonInt(out, "best", d.Best, true)
	jsonInt(out, "second", d.Second, false)
	jsonInt(out, "lead", d.Lead, false)
	jsonKey(out, "candidates", false)
	*out = append(*out, '[')
	for k, score := range rr.scores {
		if k > 0 {
			*out = append(*out, ',')
		}
		*out = append(*out, '{')
		jsonInt(out, "score", score, true)
		jsonKey(out, "parts", false)
		*out = append(*out, '[')
		r := rr.reads[k]
		for i := range r.pieces {
			if i > 0 {
				*out = append(*out, ',')
			}
			JSONEscape(out, rr.piece(r.first+i))
		}
		*out = append(*out, "]}"...)
	}
	*out = append(*out, "]}"...)
}
