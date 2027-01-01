//go:build !amd64

package seqenc

const hasAVX2FMA = false

func dotF32AVX(w, x []float32, blocks int) float32                  { panic("seqenc: no AVX2") }
func dotI8AVX(w []int8, x []float32, blocks int) float32            { panic("seqenc: no AVX2") }
func linearFourF32AVX(row, x []float32, cols, n int, s *[4]float32) { panic("seqenc: no AVX2") }
func linearFourI8AVX(row []int8, x []float32, cols, n int, s *[4]float32) {
	panic("seqenc: no AVX2")
}
