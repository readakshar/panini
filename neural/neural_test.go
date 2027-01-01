package neural

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/seqenc"
)

const paritySHA = "ca08b88b749f14904290ea0628df5d72f38705387d19eca479019aee8bd70cfa"

func envPath(key string) string { return os.Getenv(key) }

var headNames = []string{"mlm", "accent", "boundary", "damage", "arc", "candidate"}

type parityVector struct {
	Input        fixtureInput      `json:"input"`
	OriginalText string            `json:"original_text"`
	SLP1         string            `json:"slp1"`
	W8A32        map[string]tensor `json:"w8a32"`
	FP32         map[string]tensor `json:"fp32"`
	Mixed        map[string]tensor `json:"mixed"`
	CostsW8A32   tensor            `json:"arc_costs_w8a32"`
	CostsFP32    tensor            `json:"arc_costs_fp32"`
	CostsMixed   tensor            `json:"arc_costs_mixed"`
}

// need skips a test whose optional external fixtures are not configured.
func need(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if p == "" {
			t.Skip("optional parity fixture path not set")
		}
		if _, err := os.Stat(p); err != nil {
			t.Skip(err)
		}
	}
}

func referencePath() string {
	dir := os.Getenv("SEQENC_REFERENCE")
	if dir == "" {
		return ""
	}
	return dir + "/parity.json"
}

func readVectors(t *testing.T, path, sha string) []parityVector {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if sha != "" {
		if err := seqenc.VerifySha256(data, sha); err != nil {
			t.Fatal(err)
		}
	}
	var doc struct {
		Vectors []parityVector `json:"vectors"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Vectors
}

func mustModel(t *testing.T, load func() (*Model, error)) *Model {
	t.Helper()
	m, err := load()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func compare(t *testing.T, actual []float32, expected tensor, head string, index int) (float64, int) {
	t.Helper()
	eq(t, len(actual), len(expected.Values))
	peak, bad := 0.0, 0
	for i := range actual {
		ref := expected.Values[i]
		diff := math.Abs(float64(actual[i]) - ref)
		peak = max(peak, diff)
		finite := !math.IsInf(float64(actual[i]), 0) && !math.IsNaN(float64(actual[i]))
		if !finite || diff >= 1.0e-5 {
			if bad == 0 {
				t.Logf("FAIL vector=%d head=%s element=%d actual=%.9f expected=%.9f abs=%.12f", index, head, i, actual[i], ref, diff)
			}
			bad++
		}
	}
	return peak, bad
}

func output(s *States, head int) []float32 {
	return [][]float32{s.MLM, s.Accent, s.Boundary, s.Damage, s.Arc, s.Candidate}[head]
}

func TestModelCAllTwentyVectors(t *testing.T) {
	need(t, referencePath())
	vectors := readVectors(t, referencePath(), paritySHA)
	eq(t, len(vectors), 20)
	m := mustModel(t, Embedded)
	ps := m.PrecisionSummary()
	eq(t, ps.FP32Matrices, 0)
	eq(t, ps.W8Matrices, 33)
	var maxima [6]float64
	bad := 0
	for i := range 20 {
		v := &vectors[i]
		b := v.Input.input()
		encoded := EncodeVerse(v.OriginalText, "auto")
		eq(t, string(encoded.SLP), v.SLP1)
		actual := Window(&encoded, 0)
		if !slices.Equal(actual.IDs, b.IDs) || !slices.Equal(actual.Acc, b.Acc) || !slices.Equal(actual.WordIDs, b.WordIDs) {
			t.Fatalf("vector %d: window differs", i)
		}
		s := Setup(&b)
		Forward(m, &b, s)
		for h := range 6 {
			peak, n := compare(t, output(s, h), v.W8A32[headNames[h]], headNames[h], i)
			maxima[h] = max(maxima[h], peak)
			bad += n
		}
		CostTable(m, &b, s)
		expected := ints(v.CostsW8A32.Values)
		if !slices.Equal(s.Costs, expected) {
			t.Fatalf("vector %d: arc costs differ", i)
		}
		n := b.TokenSpans[2] - b.TokenSpans[1]
		table := lattice.ArcScores{Size: n, Costs: s.Costs}
		for a := range n {
			for e := a + 1; e < n+1; e++ {
				eq(t, table.At(a, e), expected[a*(n+1)+e])
			}
		}
	}
	var report strings.Builder
	for h := range 6 {
		fmt.Fprintf(&report, "PARITY %s max_abs=%.12f\n", headNames[h], maxima[h])
	}
	report.WriteString("ArcScores: 20/20 exact; original text encoding: 20/20 exact\n")
	if path := os.Getenv("NEURAL_PARITY_REPORT"); path != "" {
		if err := os.WriteFile(path, []byte(report.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	eq(t, bad, 0)
}

func argmax(xs []float32) int {
	best := 0
	for i := 1; i < len(xs); i++ {
		if xs[i] > xs[best] {
			best = i
		}
	}
	return best
}

func hasCandidate(b *Input, t int) bool {
	for k := range b.Candidates {
		if b.CandidateMask[t*b.Candidates+k] {
			return true
		}
	}
	return false
}

func TestModelCFP32AndMixedParityGate(t *testing.T) {
	fp32Path := envPath("PANINI_FP32_MODEL")
	need(t, referencePath(), fp32Path)
	vectors := readVectors(t, referencePath(), "")
	eq(t, len(vectors), 20)

	// Pure FP32 checkpoint loads cleanly via matrix_auto/vector_auto and matches PyTorch FP32.
	fp32 := mustModel(t, func() (*Model, error) { return Load(fp32Path, "") })
	ps := fp32.PrecisionSummary()
	eq(t, ps.FP32Matrices, 33)
	eq(t, ps.W8Matrices, 0)
	if ps.FP32Params <= 3000000 {
		t.Fatal("too few FP32 parameters")
	}

	w8 := mustModel(t, Embedded)
	bad, top1Total, top1AgreeW8 := 0, 0, 0
	maxCandDiffW8 := 0.0
	for i := range 20 {
		v := &vectors[i]
		b := v.Input.input()
		sf := Setup(&b)
		Forward(fp32, &b, sf)
		for h := range 6 {
			_, n := compare(t, output(sf, h), v.FP32[headNames[h]], headNames[h], i)
			bad += n
		}
		CostTable(fp32, &b, sf)
		if !slices.Equal(sf.Costs, ints(v.CostsFP32.Values)) {
			t.Fatalf("vector %d: FP32 arc costs differ", i)
		}

		sq := Setup(&b)
		Forward(w8, &b, sq)
		stride := b.Candidates + 1
		for tok := range len(sf.None) {
			if hasCandidate(&b, tok) {
				top1Total++
				if argmax(sf.Candidate[tok*stride:(tok+1)*stride]) == argmax(sq.Candidate[tok*stride:(tok+1)*stride]) {
					top1AgreeW8++
				}
			}
			for k := range stride {
				fval := sf.Candidate[tok*stride+k]
				if fval > -9000.0 {
					maxCandDiffW8 = max(maxCandDiffW8, math.Abs(float64(fval-sq.Candidate[tok*stride+k])))
				}
			}
		}
	}
	eq(t, bad, 0)
	// Legacy all-W8A32 disagrees with FP32 on 1 of the 20 parity vectors (path-head quantization error).
	if top1Total <= 0 || top1AgreeW8 < top1Total-1 || maxCandDiffW8 >= 0.5 {
		t.Fatal(top1Total, top1AgreeW8, maxCandDiffW8)
	}

	// Optional external mixed-precision checkpoint parity gate (used by tools/export_mixed_weights.py).
	mixedPath := os.Getenv("NEURAL_MIXED_MODEL")
	if mixedPath == "" {
		return
	}
	mixed := mustModel(t, func() (*Model, error) { return Load(mixedPath, "") })
	mps := mixed.PrecisionSummary()
	if mps.FP32Matrices <= 0 || mps.W8Matrices <= 0 {
		t.Fatal("not a mixed checkpoint")
	}
	parity := os.Getenv("NEURAL_MIXED_PARITY")
	mvecs := vectors
	if parity != "" {
		mvecs = readVectors(t, parity, "")
	}
	mbad, agreeMix := 0, 0
	maxCandDiff, maxDamageDiff := 0.0, 0.0
	for i := range 20 {
		v := &mvecs[i]
		b := v.Input.input()
		sm := Setup(&b)
		Forward(mixed, &b, sm)
		if parity != "" {
			for h := range 6 {
				_, n := compare(t, output(sm, h), v.Mixed[headNames[h]], headNames[h], i)
				mbad += n
			}
			CostTable(mixed, &b, sm)
			if !slices.Equal(sm.Costs, ints(v.CostsMixed.Values)) {
				t.Fatalf("vector %d: mixed arc costs differ", i)
			}
		}
		sf := Setup(&b)
		Forward(fp32, &b, sf)
		stride := b.Candidates + 1
		for tok := range len(sf.None) {
			if hasCandidate(&b, tok) && argmax(sf.Candidate[tok*stride:(tok+1)*stride]) == argmax(sm.Candidate[tok*stride:(tok+1)*stride]) {
				agreeMix++
			}
			for k := range stride {
				fval := sf.Candidate[tok*stride+k]
				if fval > -9000.0 {
					maxCandDiff = max(maxCandDiff, math.Abs(float64(fval-sm.Candidate[tok*stride+k])))
				}
			}
			maxDamageDiff = max(maxDamageDiff, math.Abs(float64(sf.Damage[tok]-sm.Damage[tok])))
		}
	}
	eq(t, mbad, 0)
	if agreeMix < top1Total-1 || maxCandDiff >= 0.25 || maxDamageDiff >= 0.25 {
		t.Fatal(agreeMix, top1Total, maxCandDiff, maxDamageDiff)
	}
}

func TestModelCRejectsBadVersionAndSHA256(t *testing.T) {
	hdr := `{"__metadata__":{"format":"panini-seqenc","format_version":"99"}}`
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(hdr)))
	out = append(out, hdr...)
	if _, err := Decode(out, ""); err == nil {
		t.Fatal("version 99 accepted")
	}
	if _, err := Decode(embeddedBytes, strings.Repeat("0", 64)); err == nil {
		t.Fatal("wrong SHA-256 accepted")
	}
}

func TestEmbeddedModelLoadsWithoutExternalFile(t *testing.T) {
	m, err := Embedded()
	if err != nil {
		t.Fatalf("Embedded() failed: %v", err)
	}
	ps := m.PrecisionSummary()
	eq(t, ps.FP32Matrices, 0)
	eq(t, ps.W8Matrices, 33)
	if ps.W8Params <= 3000000 {
		t.Fatalf("unexpected W8 param count: %d", ps.W8Params)
	}
	// Second call must return the exact same cached read-only instance.
	m2, err := Embedded()
	if err != nil || m2 != m {
		t.Fatalf("Embedded() not cached: m2=%p m=%p err=%v", m2, m, err)
	}
}
