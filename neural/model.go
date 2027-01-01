// Versioned Model C runtime supporting per-tensor FP32 and W8A32 weights.
// Checkpoints stay outside git; every tensor shape, dtype, and scale is validated on load.

package neural

import (
	"fmt"

	"github.com/readakshar/panini/seqenc"
)

type linear struct {
	weight seqenc.Mat
	bias   int
}

type mlp struct {
	first linear
	last  linear
}

// PrecisionSummary counts the matrices and parameters of a model by precision.
type PrecisionSummary struct {
	FP32Matrices int
	W8Matrices   int
	FP32Params   int
	W8Params     int
}

// Model is a loaded checkpoint. It is read-only once loaded, so goroutines may share it.
type Model struct {
	weights    *seqenc.Safetensors
	phoneme    seqenc.Mat
	accent     seqenc.Mat
	gru        [2]seqenc.BiGRU
	attn       [2]seqenc.PreNormMHA
	word       linear
	fuse       linear
	mlm        linear
	accentHead linear
	boundary   linear
	none       linear
	damage     mlp
	arc        mlp
	path       mlp
	spell      seqenc.Mat
	kind       seqenc.Mat
	rule       seqenc.Mat
}

// loader keeps the first error of a run of tensor lookups.
type loader struct {
	s   *seqenc.Safetensors
	err error
}

func (l *loader) matrix(name string, rows, cols int) (m seqenc.Mat) {
	if l.err == nil {
		m, l.err = seqenc.MatrixAuto(l.s, name, rows, cols)
	}
	return m
}

func (l *loader) vector(name string, n int) (id int) {
	if l.err == nil {
		id, l.err = seqenc.VectorAuto(l.s, name, n)
	}
	return id
}

func (l *loader) linear(name string, input, output int) linear {
	weight := l.matrix(name+".weight", output, input)
	return linear{weight: weight, bias: l.vector(name+".bias", output)}
}

func (l *loader) mlp(name string, input, hidden int) mlp {
	first := l.linear(name+".0", input, hidden)
	return mlp{first: first, last: l.linear(name+".2", hidden, 1)}
}

func (l *loader) gru(layer int, reverse bool) seqenc.GRUDirection {
	suffix := fmt.Sprintf("l%d", layer)
	if reverse {
		suffix += "_reverse"
	}
	width := 512
	if layer == 0 {
		width = 112
	}
	var g seqenc.GRUDirection
	g.Input = l.matrix("encoder.gru.weight_ih_"+suffix, 768, width)
	g.Recurrent = l.matrix("encoder.gru.weight_hh_"+suffix, 768, 256)
	g.BiasInput = l.vector("encoder.gru.bias_ih_"+suffix, 768)
	g.BiasRecurrent = l.vector("encoder.gru.bias_hh_"+suffix, 768)
	return g
}

func (l *loader) attn(i int) seqenc.PreNormMHA {
	p := fmt.Sprintf("encoder.attn.%d", i)
	qkv := l.linear(p+".qkv", 256, 768)
	output := l.linear(p+".out", 256, 256)
	fc1 := l.linear(p+".fc1", 256, 512)
	fc2 := l.linear(p+".fc2", 512, 256)
	n1w := l.vector(p+".n1.weight", 256)
	n1b := l.vector(p+".n1.bias", 256)
	n2w := l.vector(p+".n2.weight", 256)
	n2b := l.vector(p+".n2.bias", 256)
	return seqenc.PreNormMHA{Heads: 4, Norm1Weight: n1w, Norm1Bias: n1b, Norm2Weight: n2w, Norm2Bias: n2b,
		Qkv: qkv.weight, QkvBias: qkv.bias, Output: output.weight, OutputBias: output.bias,
		Fc1: fc1.weight, Fc1Bias: fc1.bias, Fc2: fc2.weight, Fc2Bias: fc2.bias}
}

func bindModel(weights *seqenc.Safetensors) (*Model, error) {
	m := &Model{weights: weights}
	ver := weights.Meta("format_version")
	if len(ver) > 0 && ver != "1" && ver != "2" {
		return nil, fmt.Errorf("neural: unsupported checkpoint format_version %s", ver)
	}
	l := &loader{s: weights}
	m.phoneme = l.matrix("input.phoneme.weight", 57, 96)
	m.accent = l.matrix("input.accent.weight", 8, 16)
	for i := range 2 {
		forward := l.gru(i, false)
		m.gru[i] = seqenc.BiGRU{Forward: forward, Backward: l.gru(i, true)}
		m.attn[i] = l.attn(i)
	}
	m.word = l.linear("encoder.word", 512, 256)
	m.fuse = l.linear("encoder.fuse", 768, 128)
	m.mlm = l.linear("heads.mlm", 128, 57)
	m.accentHead = l.linear("heads.accent", 128, 8)
	m.boundary = l.linear("heads.boundary", 128, 4)
	m.none = l.linear("heads.none", 128, 1)
	m.damage = l.mlp("heads.damage", 128, 64)
	m.arc = l.mlp("heads.arc", 384, 128)
	m.path = l.mlp("heads.path", 177, 64)
	m.spell = l.matrix("heads.spell.weight", 57, 32)
	m.kind = l.matrix("heads.kind.weight", 6, 8)
	m.rule = l.matrix("heads.rule.weight", 64, 8)
	if l.err != nil {
		return nil, l.err
	}
	return m, nil
}

// Decode reads a model from the bytes of a checkpoint, of which it takes ownership. expectedSHA256 "" skips the check.
func Decode(bytes []byte, expectedSHA256 string) (*Model, error) {
	weights, err := seqenc.DecodeSafetensors(bytes, expectedSHA256)
	if err != nil {
		return nil, err
	}
	return bindModel(weights)
}

// Load reads the checkpoint at path. expectedSHA256 "" skips the check.
func Load(path, expectedSHA256 string) (*Model, error) {
	weights, err := seqenc.LoadSafetensors(path, expectedSHA256)
	if err != nil {
		return nil, err
	}
	return bindModel(weights)
}

// LoadPinned is Load of the shipped checkpoint, ModelSHA256.
func LoadPinned(path string) (*Model, error) {
	return Load(path, ModelSHA256)
}

func tally(p *PrecisionSummary, mat seqenc.Mat) {
	if mat.IsW8() {
		p.W8Matrices++
		p.W8Params += mat.Params()
	} else {
		p.FP32Matrices++
		p.FP32Params += mat.Params()
	}
}

// PrecisionSummary counts the model's matrices by precision.
func (m *Model) PrecisionSummary() PrecisionSummary {
	var p PrecisionSummary
	tally(&p, m.phoneme)
	tally(&p, m.accent)
	for i := range 2 {
		tally(&p, m.gru[i].Forward.Input)
		tally(&p, m.gru[i].Forward.Recurrent)
		tally(&p, m.gru[i].Backward.Input)
		tally(&p, m.gru[i].Backward.Recurrent)
		tally(&p, m.attn[i].Qkv)
		tally(&p, m.attn[i].Output)
		tally(&p, m.attn[i].Fc1)
		tally(&p, m.attn[i].Fc2)
	}
	for _, mat := range []seqenc.Mat{m.word.weight, m.fuse.weight, m.mlm.weight, m.accentHead.weight, m.boundary.weight,
		m.none.weight, m.damage.first.weight, m.damage.last.weight, m.arc.first.weight, m.arc.last.weight,
		m.path.first.weight, m.path.last.weight, m.spell, m.kind, m.rule} {
		tally(&p, mat)
	}
	return p
}

func apply(w *seqenc.Safetensors, l linear, x, out []float32) {
	seqenc.LinearSeq(w, l.weight, x, w.Floats(l.bias), out)
}

func applyMLP(w *seqenc.Safetensors, m mlp, x, out, scratch []float32) {
	work := scratch[:len(out)*m.first.weight.Rows]
	apply(w, m.first, x, work)
	for i := range work {
		work[i] = seqenc.GeluExact(work[i])
	}
	apply(w, m.last, work, out)
}

// ModelSHA256 is the pin of the shipped checkpoint.
const ModelSHA256 = "81e689bce7da8d9113765843e50201f36bc333da9c0ff404976113dc9e113642"
