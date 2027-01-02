package neural

import (
	"slices"

	"github.com/readakshar/panini/internal/libm"
	"github.com/readakshar/panini/seqenc"
)

// States is the model's working memory. Every owner is allocated at setup; EncodeStates and CostTable only write these
// slices.
type States struct {
	X            []float32
	Y1           []float32
	Y2           []float32
	Grouped      []float32
	Counts       []int
	Word         []float32
	Fused        []float32
	H            []float32
	Prefix       []float32
	Token        []float32
	Features     []float32
	PathFeatures []float32
	Work         []float32
	PathScore    []float32
	None         []float32
	MLM          []float32
	Accent       []float32
	Boundary     []float32
	Damage       []float32
	Arc          []float32
	Candidate    []float32
	Costs        []int
	CostScores   []float32
	gru          seqenc.GRUScratch
	attn         seqenc.AttnScratch
	prefixReady  bool
}

// resized is s with n elements: those it had, and zeros after them.
func resized[T any](s []T, n int) []T {
	if n <= cap(s) {
		had := len(s)
		s = s[:n]
		if n > had {
			clear(s[had:])
		}
		return s
	}
	had := len(s)
	s = slices.Grow(s, n-had)[:n]
	clear(s[had:])
	return s
}

func reuse[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	return s[:n]
}

// Setup allocates the states for b.
func Setup(b *Input) *States {
	s := SetupInto(b, nil, true)
	return s
}

// SetupInto resizes s in place for b (allocating s if nil), reusing backing slices.
func SetupInto(b *Input, s *States, auxiliary bool) *States {
	if s == nil {
		s = &States{}
	}
	n := len(b.IDs)
	words := len(b.WordMask)
	s.X = reuse(s.X, n*112)
	s.Y1 = reuse(s.Y1, n*512)
	s.Y2 = reuse(s.Y2, n*512)
	s.Grouped = reuse(s.Grouped, words*512)
	s.Counts = reuse(s.Counts, words)
	s.Word = reuse(s.Word, words*256)
	s.Fused = reuse(s.Fused, n*768)
	s.H = reuse(s.H, n*128)
	s.Prefix = reuse(s.Prefix, (n+1)*128)
	seqenc.EnsureGRUScratch(&s.gru, n, 256)
	seqenc.EnsureAttnScratch(&s.attn, words, 256, 512)
	s.prefixReady = false
	prepareHeads(b, s, auxiliary)
	return s
}

// EncodeStates runs the encoder over the window of b.
func EncodeStates(m *Model, b *Input, s *States) {
	weights := m.weights
	n := len(b.IDs)
	for t := range n {
		seqenc.EmbeddingLookup(weights, m.phoneme, b.IDs[t], s.X[t*112:t*112+96])
		seqenc.EmbeddingLookup(weights, m.accent, b.Acc[t], s.X[t*112+96:(t+1)*112])
		if !b.Mask[t] {
			clear(s.X[t*112 : (t+1)*112])
		}
	}
	seqenc.Bigru(weights, m.gru[0], s.X, b.Length, s.Y1, &s.gru)
	seqenc.Bigru(weights, m.gru[1], s.Y1, b.Length, s.Y2, &s.gru)
	seqenc.ScatterMean(s.Y2, 512, b.WordIDs, b.Mask, s.Grouped, s.Counts)
	apply(weights, m.word, s.Grouped, s.Word)
	seqenc.SinusoidalPos(s.Word, 256, 0)
	for t := range b.WordMask {
		if !b.WordMask[t] {
			clear(s.Word[t*256 : (t+1)*256])
		}
	}
	for i := range 2 {
		seqenc.PrenormMha(weights, m.attn[i], s.Word, b.WordMask, &s.attn)
	}
	for t := range n {
		copy(s.Fused[t*768:t*768+512], s.Y2[t*512:(t+1)*512])
		copy(s.Fused[t*768+512:(t+1)*768], s.Word[b.WordIDs[t]*256:][:256])
	}
	apply(weights, m.fuse, s.Fused, s.H)
	for t := range n {
		if !b.Mask[t] {
			clear(s.H[t*128 : (t+1)*128])
		}
	}
	seqenc.PrefixSum(s.H, 128, s.Prefix)
	s.prefixReady = true
}

// ScoreHeads scores the tokens and candidates of b over the encoded window; auxiliary adds the training heads.
func ScoreHeads(m *Model, b *Input, s *States, auxiliary bool) {
	w := m.weights
	if auxiliary {
		apply(w, m.mlm, s.H, s.MLM)
		apply(w, m.accentHead, s.H, s.Accent)
		apply(w, m.boundary, s.H, s.Boundary)
	}
	if !s.prefixReady {
		seqenc.PrefixSum(s.H, 128, s.Prefix)
		s.prefixReady = true
	}
	var feature [384]float32
	for t := range len(b.TokenSpans) / 3 {
		if b.TokenSpans[t*3] != 0 {
			panic("neural: token of another batch")
		}
		seqenc.PrefixSpanPool(s.H, s.Prefix, 128, b.TokenSpans[t*3+1], b.TokenSpans[t*3+2], feature[:])
		copy(s.Token[t*128:(t+1)*128], feature[256:])
	}
	applyMLP(w, m.damage, s.Token, s.Damage, s.Work)
	apply(w, m.none, s.Token, s.None)
	for i := range s.Candidate {
		s.Candidate[i] = -1.0e4
	}
	for t := range s.None {
		s.Candidate[t*(b.Candidates+1)] = s.None[t]
	}
	arcs := len(b.ArcSpans) / 3
	if arcs == 0 {
		return
	}
	features := s.Features[:arcs*384]
	for a := range arcs {
		if b.ArcSpans[3*a] != 0 {
			panic("neural: arc of another batch")
		}
		seqenc.PrefixSpanPool(s.H, s.Prefix, 128, b.ArcSpans[3*a+1], b.ArcSpans[3*a+2], features[a*384:(a+1)*384])
	}
	applyMLP(w, m.arc, features, s.Arc, s.Work)
	var embedding [32]float32
	for a := range arcs {
		pf := s.PathFeatures[a*177 : (a+1)*177]
		copy(pf[:128], features[a*384+256:][:128])
		clear(pf[128:160])
		count := 0
		for k := range b.SpellWidth {
			id := b.Spell[a*b.SpellWidth+k]
			if id == 0 {
				continue
			}
			count++
			seqenc.EmbeddingLookup(w, m.spell, id, embedding[:])
			for j := range 32 {
				pf[128+j] += embedding[j]
			}
		}
		for j := range 32 {
			pf[128+j] /= float32(max(count, 1))
		}
		seqenc.EmbeddingLookup(w, m.kind, b.Kind[a], pf[160:168])
		seqenc.EmbeddingLookup(w, m.rule, b.Rule[a], pf[168:176])
		pf[176] = b.Assumed[a]
	}
	applyMLP(w, m.path, s.PathFeatures, s.PathScore, s.Work)
	for t := range s.None {
		for k := range b.Candidates {
			s.Candidate[t*(b.Candidates+1)+k+1] = 0.0
		}
	}
	for a := range arcs {
		slot := b.ArcCandidate[a]
		t := slot / b.Candidates
		k := slot % b.Candidates
		s.Candidate[t*(b.Candidates+1)+k+1] += float32(s.Arc[a] + s.PathScore[a])
	}
	for t := range s.None {
		for k := range b.Candidates {
			if !b.CandidateMask[t*b.Candidates+k] {
				s.Candidate[t*(b.Candidates+1)+k+1] = -1.0e4
			}
		}
	}
}

// Forward is the encoder and every head.
func Forward(m *Model, b *Input, s *States) {
	EncodeStates(m, b, s)
	ScoreHeads(m, b, s, true)
}

// CostTable scores every span of the one token of b as an arc, into s.Costs.
func CostTable(m *Model, b *Input, s *States) {
	start := b.TokenSpans[1]
	n := b.TokenSpans[2] - start
	if n > 256 {
		panic("neural: token too long")
	}
	features := s.Features[:len(s.CostScores)*384]
	at := 0
	for i := range n {
		for j := i + 1; j < n+1; j++ {
			seqenc.PrefixSpanPool(s.H, s.Prefix, 128, start+i, start+j, features[at*384:(at+1)*384])
			at++
		}
	}
	applyMLP(m.weights, m.arc, features, s.CostScores, s.Work)
	clear(s.Costs)
	at = 0
	for i := range n {
		for j := i + 1; j < n+1; j++ {
			s.Costs[i*(n+1)+j] = seqenc.RoundedCost(s.CostScores[at], 32, 4095)
			at++
		}
	}
}

// PrepareHeads sizes the buffers of the heads for the tokens and arcs of b.
func PrepareHeads(b *Input, s *States) {
	prepareHeads(b, s, true)
}

func prepareHeads(b *Input, s *States, auxiliary bool) {
	tokens := len(b.TokenSpans) / 3
	arcs := len(b.ArcSpans) / 3
	span := 0
	if len(b.TokenSpans) >= 3 {
		span = b.TokenSpans[2] - b.TokenSpans[1]
	}
	pairs := span * (span + 1) / 2
	maxFeatures := max(arcs, pairs)
	s.Token = reuse(s.Token, tokens*128)
	s.Features = reuse(s.Features, maxFeatures*384)
	s.PathFeatures = reuse(s.PathFeatures, arcs*177)
	s.Work = reuse(s.Work, max(maxFeatures, tokens)*128)
	s.PathScore = reuse(s.PathScore, arcs)
	s.None = reuse(s.None, tokens)
	if auxiliary {
		s.MLM = reuse(s.MLM, len(b.IDs)*57)
		s.Accent = reuse(s.Accent, len(b.IDs)*8)
		s.Boundary = reuse(s.Boundary, len(b.IDs)*4)
	}
	s.Damage = reuse(s.Damage, tokens)
	s.Arc = reuse(s.Arc, arcs)
	s.Candidate = reuse(s.Candidate, tokens*(b.Candidates+1))
	s.Costs = reuse(s.Costs, (span+1)*(span+1))
	s.CostScores = reuse(s.CostScores, pairs)
}

// damageProbability is the sigmoid of a damage logit, in FP32.
func damageProbability(logit float32) float32 {
	return 1.0 / (1.0 + libm.Expf(-logit))
}
