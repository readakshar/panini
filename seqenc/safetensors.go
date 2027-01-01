package seqenc

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"slices"
	"strings"
)

// DType is the element type of a tensor.
type DType uint8

const (
	DTypeF32 DType = iota
	DTypeI8
)

type TensorInfo struct {
	Name  string
	Dtype DType
	Shape []int
	Begin int
	End   int
}

type MetaEntry struct {
	Key   string
	Value string
}

// Safetensors is an immutable checkpoint owner. Tensor offsets are absolute byte
// offsets into its bytes; concurrent readers need no lock.
type Safetensors struct {
	bytes   []byte
	tensors []TensorInfo
	meta    []MetaEntry
	floats  [][]float32 // per tensor, decoded once; nil for INT8
	quants  [][]int8    // per tensor; nil for FP32
}

func integer(v any) (int, error) {
	if n, ok := v.(float64); ok && n >= 0 && n <= 9007199254740991 && math.Floor(n) == n {
		return int(n), nil
	}
	return 0, errors.New("seqenc: expected nonnegative exact JSON integer")
}

// DecodeSafetensors reads the strict F32/I8 subset: no duplicate names, holes,
// overlaps, trailing payload, nonfinite F32, or fractional/overflowing
// dimensions. F32 views require alignment. Empty tensors and scalar shape [] are
// valid. The header budget is 16 MiB. It takes ownership of data, and checks its
// SHA-256 unless expected is "".
func DecodeSafetensors(data []byte, expected string) (*Safetensors, error) {
	if len(expected) > 0 {
		if err := VerifySha256(data, expected); err != nil {
			return nil, err
		}
	}
	if len(data) < 10 {
		return nil, errors.New("seqenc: truncated safetensors header")
	}
	n := binary.LittleEndian.Uint64(data)
	if n < 2 || n > 16777216 || n > uint64(len(data)-8) {
		return nil, errors.New("seqenc: invalid safetensors header length")
	}
	base := 8 + int(n)
	if data[8] != '{' {
		return nil, errors.New("seqenc: header must start with object")
	}
	doc, err := parseOrdered(data[8:base])
	if err != nil {
		return nil, err
	}
	root, ok := doc.(object)
	if !ok {
		return nil, errors.New("seqenc: header is not an object")
	}
	s := &Safetensors{bytes: data}
	names := map[string]bool{}
	var intervals [][2]int
	for _, m := range root {
		name := m.key
		if names[name] {
			return nil, errors.New("seqenc: duplicate tensor name")
		}
		names[name] = true
		entry, ok := m.val.(object)
		if !ok {
			return nil, errors.New("seqenc: invalid tensor metadata")
		}
		if name == "__metadata__" {
			for _, e := range entry {
				v, ok := e.val.(string)
				if !ok {
					return nil, errors.New("seqenc: metadata must be strings")
				}
				s.meta = append(s.meta, MetaEntry{e.key, v})
			}
			continue
		}
		t, err := s.tensorInfo(name, entry, base)
		if err != nil {
			return nil, err
		}
		intervals = append(intervals, [2]int{t.Begin - base, t.End - base})
		s.tensors = append(s.tensors, t)
	}
	slices.SortFunc(intervals, func(a, b [2]int) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	used := 0
	for _, in := range intervals {
		if in[0] != used {
			return nil, errors.New("seqenc: overlapping or noncontiguous tensors")
		}
		used = in[1]
	}
	if used != len(data)-base {
		return nil, errors.New("seqenc: trailing tensor payload")
	}
	return s, nil
}

// tensorInfo checks one header entry and decodes its elements.
func (s *Safetensors) tensorInfo(name string, entry object, base int) (TensorInfo, error) {
	var none TensorInfo
	dtypeV, hasD := entry.get("dtype")
	sh, hasS := entry.get("shape")
	off, hasO := entry.get("data_offsets")
	if len(entry) != 3 || !hasD || !hasS || !hasO {
		return none, errors.New("seqenc: invalid tensor fields")
	}
	var dtype DType
	var size int
	switch dtypeV {
	case "F32":
		dtype, size = DTypeF32, 4
	case "I8":
		dtype, size = DTypeI8, 1
	default:
		return none, errors.New("seqenc: unsupported tensor dtype")
	}
	dims, ok1 := sh.([]any)
	offs, ok2 := off.([]any)
	if !ok1 || len(dims) > 32 || !ok2 || len(offs) != 2 {
		return none, errors.New("seqenc: invalid shape or offsets")
	}
	start, err := integer(offs[0])
	if err != nil {
		return none, err
	}
	end, err := integer(offs[1])
	if err != nil {
		return none, err
	}
	room := len(s.bytes) - base
	if start > end || end > room {
		return none, errors.New("seqenc: tensor out of bounds")
	}
	shape := make([]int, len(dims))
	elements := 1
	for j, d := range dims {
		if shape[j], err = integer(d); err != nil {
			return none, err
		}
	}
	if slices.Contains(shape, 0) {
		elements = 0
	}
	for _, d := range shape {
		if elements != 0 {
			if d > room/size/elements {
				return none, errors.New("seqenc: shape exceeds payload")
			}
			elements *= d
		}
	}
	if elements*size != end-start {
		return none, errors.New("seqenc: tensor shape/bytes mismatch")
	}
	raw := s.bytes[base+start : base+end]
	var floats []float32
	var quants []int8
	if dtype == DTypeF32 {
		// The Fox build views the bytes in place, which asks for alignment.
		if (base+start)%4 != 0 {
			return none, fmt.Errorf("std.try_bytes_as: the bytes start at no multiple of %d, the values' alignment", 4)
		}
		floats = make([]float32, len(raw)/4)
		for i := range floats {
			floats[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
			if !isFinite(floats[i]) {
				return none, errors.New("seqenc: nonfinite tensor")
			}
		}
	} else {
		quants = make([]int8, len(raw))
		for i, b := range raw {
			quants[i] = int8(b)
		}
	}
	s.floats = append(s.floats, floats)
	s.quants = append(s.quants, quants)
	return TensorInfo{Name: name, Dtype: dtype, Shape: shape, Begin: base + start, End: base + end}, nil
}

// LoadSafetensors reads and decodes a checkpoint file.
func LoadSafetensors(path string, expected string) (*Safetensors, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fileError(err)
	}
	return DecodeSafetensors(data, expected)
}

func (s *Safetensors) Has(name string) bool {
	_, err := s.Tensor(name)
	return err == nil
}

func (s *Safetensors) HasMeta(key string) bool {
	return slices.ContainsFunc(s.meta, func(e MetaEntry) bool { return e.Key == key })
}

// Meta is the metadata value of key, or "".
func (s *Safetensors) Meta(key string) string {
	for _, e := range s.meta {
		if e.Key == key {
			return e.Value
		}
	}
	return ""
}

func (s *Safetensors) TensorCount() int { return len(s.tensors) }

// Tensor is the index of the tensor called name.
func (s *Safetensors) Tensor(name string) (int, error) {
	for i := range s.tensors {
		if s.tensors[i].Name == name {
			return i, nil
		}
	}
	return 0, fmt.Errorf("seqenc: missing tensor %s", name)
}

func (s *Safetensors) Info(index int) *TensorInfo { return &s.tensors[index] }

// Raw is the tensor's bytes; do not change them.
func (s *Safetensors) Raw(index int) []byte {
	t := &s.tensors[index]
	return s.bytes[t.Begin:t.End]
}

// Floats is an FP32 tensor's elements; do not change them.
func (s *Safetensors) Floats(index int) []float32 {
	assert(s.tensors[index].Dtype == DTypeF32)
	return s.floats[index]
}

func (s *Safetensors) int8s(index int) []int8 {
	assert(s.tensors[index].Dtype == DTypeI8)
	return s.quants[index]
}

// fileError words a failure to read a file as the Fox build does: "open <path>: No such file or directory".
func fileError(err error) error {
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		return err
	}
	what := pe.Err.Error()
	if len(what) > 0 {
		what = strings.ToUpper(what[:1]) + what[1:]
	}
	op := "open " + pe.Path
	if pe.Op == "read" {
		op = "read file"
	}
	return fmt.Errorf("%s: %s", op, what)
}
