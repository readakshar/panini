package train

// Where the trainer puts the features that features.go finds: in a list, which matrix.go
// takes for a row. An exported scorer has a sink of its own (export.go).

// MaxFeatures is more than a reading of MaxPieces pieces has.
const MaxFeatures = 512

// Features is a caller-owned list of features.
type Features struct {
	N     int
	Slots int
	Idx   [MaxFeatures]int32
	Val   [MaxFeatures]int32
}

func put(f *Features, h uint64, val int) {
	if f.N < MaxFeatures && val != 0 {
		f.Idx[f.N] = int32(slot(h, uint64(f.Slots)))
		f.Val[f.N] = int32(val)
		f.N++
	}
}

// ListFeatures puts the features of reading r into f, whose Slots say the size of the weight
// table.
func ListFeatures(tier int, prior []int8, x *Context, r *Reading, f *Features) {
	f.N = 0
	c := PrepareContext(x)
	Extract(tier, prior, x, &c, r, f)
}
