package seqenc

import (
	"encoding/binary"
	"math"
	"testing"
)

func pushF32(buf []byte, values ...float32) []byte {
	for _, v := range values {
		buf = binary.LittleEndian.AppendUint32(buf, math.Float32bits(v))
	}
	return buf
}

func buildSafetensors(header string, payload []byte) []byte {
	hdr := []byte(header)
	for len(hdr)%8 != 0 {
		hdr = append(hdr, ' ')
	}
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(hdr)))
	out = append(out, hdr...)
	return append(out, payload...)
}

func decode(t *testing.T, header string, payload []byte) *Safetensors {
	t.Helper()
	s, err := DecodeSafetensors(buildSafetensors(header, payload), "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func near(a, b, eps float64) bool { return math.Abs(a-b) < eps }

func TestMixedPrecisionMatrixAutoAndMetadata(t *testing.T) {
	// Layout (F32 first for 4-byte alignment, I8 last):
	// a.weight     F32 [2, 3] = 24 bytes [0..24]
	// b.weight.fp32 F32 [2, 2] = 16 bytes [24..40]
	// c.weight.scale F32 [2]   = 8 bytes  [40..48]
	// v.fp32       F32 [2]     = 8 bytes  [48..56]
	// u            F32 [2]     = 8 bytes  [56..64]
	// c.weight.q   I8  [2, 3]  = 6 bytes  [64..70]
	var payload []byte
	payload = pushF32(payload, 1.0, -2.0, 0.5, 0.25, 3.0, -1.0)
	payload = pushF32(payload, 2.0, 0.0, 0.0, -3.0)
	payload = pushF32(payload, 0.5, 0.25)
	payload = pushF32(payload, 0.1, -0.2)
	payload = pushF32(payload, 1.5, 2.5)
	for _, q := range []int8{2, -4, 1, 4, 12, -4} {
		payload = append(payload, byte(q))
	}

	hdr := `{"__metadata__":{"format":"panini-seqenc","format_version":"2","precision":"mixed"},"a.weight":{"dtype":"F32","shape":[2,3],"data_offsets":[0,24]},"b.weight.fp32":{"dtype":"F32","shape":[2,2],"data_offsets":[24,40]},"c.weight.scale":{"dtype":"F32","shape":[2],"data_offsets":[40,48]},"v.fp32":{"dtype":"F32","shape":[2],"data_offsets":[48,56]},"u":{"dtype":"F32","shape":[2],"data_offsets":[56,64]},"c.weight.q":{"dtype":"I8","shape":[2,3],"data_offsets":[64,70]}}`
	s := decode(t, hdr, payload)

	if !s.HasMeta("format_version") || s.Meta("format_version") != "2" || s.Meta("precision") != "mixed" {
		t.Fatal("metadata")
	}
	if s.HasMeta("missing") || s.Meta("missing") != "" {
		t.Fatal("missing metadata")
	}

	ma, err1 := MatrixAuto(s, "a.weight", 2, 3)
	mb, err2 := MatrixAuto(s, "b.weight", 2, 2)
	mc, err3 := MatrixAuto(s, "c.weight", 2, 3)
	if err1 != nil || err2 != nil || err3 != nil {
		t.Fatal(err1, err2, err3)
	}
	if ma.IsW8() || mb.IsW8() || !mc.IsW8() || ma.Params() != 6 {
		t.Fatal("precision")
	}

	iv, err1 := VectorAuto(s, "v", 2)
	iu, err2 := VectorAuto(s, "u", 2)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	bv, bu := s.Floats(iv), s.Floats(iu)
	if !near(float64(bv[0]), 0.1, 1e-6) || !near(float64(bu[1]), 2.5, 1e-6) {
		t.Fatal("vectors")
	}

	// Note c.weight dequantizes to [[1.0, -2.0, 0.5], [1.0, 3.0, -1.0]].
	// Test LinearSeq with n=5 to exercise both tiled linearFour and scalar tail.
	xs := []float32{
		1.0, 2.0, 3.0,
		-1.0, 0.5, 4.0,
		0.0, 1.0, -2.0,
		2.0, -1.0, 0.5,
		3.0, 1.0, -1.0}
	outA, outC := make([]float32, 10), make([]float32, 10)
	LinearSeq(s, ma, xs, bv, outA)
	LinearSeq(s, mc, xs, bv, outC)
	// Row 0 of a and c are identical ([1.0, -2.0, 0.5]); row 1 differs only at col 0 (0.25 vs 1.0).
	for i := range 5 {
		if !near(float64(outA[i*2]), float64(outC[i*2]), 1e-6) {
			t.Fatalf("row %d", i)
		}
		diff := (1.0 - 0.25) * float64(xs[i*3])
		if !near(float64(outC[i*2+1]-outA[i*2+1]), diff, 1e-5) {
			t.Fatalf("row %d diff", i)
		}
	}

	// Embedding lookup for both FP32 and INT8.
	ea, ec := make([]float32, 3), make([]float32, 3)
	EmbeddingLookup(s, ma, 0, ea)
	EmbeddingLookup(s, mc, 0, ec)
	for j := range 3 {
		if !near(float64(ea[j]), float64(ec[j]), 1e-6) {
			t.Fatalf("embedding %d", j)
		}
	}
}

func TestMatrixAutoRejectsAmbiguousAndOrphanScale(t *testing.T) {
	// Ambiguous matrix: both m (F32) and m.q (I8) present.
	payload := pushF32(nil, 1.0, 2.0, 1.0)
	payload = append(payload, 1, 2)
	s := decode(t, `{"m":{"dtype":"F32","shape":[1,2],"data_offsets":[0,8]},"m.scale":{"dtype":"F32","shape":[1],"data_offsets":[8,12]},"m.q":{"dtype":"I8","shape":[1,2],"data_offsets":[12,14]}}`, payload)
	if _, err := MatrixAuto(s, "m", 1, 2); err == nil {
		t.Fatal("ambiguous matrix accepted")
	}

	// Orphan scale: m (F32) plus m.scale (F32) with no m.q.
	payload = pushF32(nil, 1.0, 2.0, 1.0)
	s = decode(t, `{"m":{"dtype":"F32","shape":[1,2],"data_offsets":[0,8]},"m.scale":{"dtype":"F32","shape":[1],"data_offsets":[8,12]}}`, payload)
	if _, err := MatrixAuto(s, "m", 1, 2); err == nil {
		t.Fatal("orphan scale accepted")
	}

	// Ambiguous vector: both v and v.fp32.
	payload = pushF32(nil, 1.0, 2.0)
	s = decode(t, `{"v":{"dtype":"F32","shape":[1],"data_offsets":[0,4]},"v.fp32":{"dtype":"F32","shape":[1],"data_offsets":[4,8]}}`, payload)
	if _, err := VectorAuto(s, "v", 1); err == nil {
		t.Fatal("ambiguous vector accepted")
	}
}
