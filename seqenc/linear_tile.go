package seqenc

// Four time rows share each weight load and INT8 -> FP32 conversion. Weights stay
// packed; only eight converted lanes live in registers. Handles arbitrary widths.
func linearFour(s *Safetensors, m Mat, x, bias, out []float32) {
	n := m.Cols / 16 * 16
	if m.scale >= 0 {
		qw := s.int8s(m.tensor)
		scale := s.Floats(m.scale)
		if hasAVX2FMA && m.Cols%16 == 0 && m.Rows > 0 {
			var biasPtr *float32
			if len(bias) > 0 {
				biasPtr = &bias[0]
			}
			linearFourMatI8AVX(&qw[0], &scale[0], biasPtr, &x[0], &out[0], m.Rows, m.Cols)
			return
		}
		for r := range m.Rows {
			row := qw[r*m.Cols : (r+1)*m.Cols]
			var sums [4]float32
			if hasAVX2FMA {
				linearFourI8AVX(row, x, m.Cols, n, &sums)
			} else {
				linearFourI8Go(row, x, m.Cols, n, &sums)
			}
			for k := n; k < m.Cols; k++ {
				v := float32(row[k])
				for t := range 4 {
					sums[t] += float32(v * x[t*m.Cols+k])
				}
			}
			var b float32
			if len(bias) > 0 {
				b = bias[r]
			}
			for t := range 4 {
				out[t*m.Rows+r] = float32(sums[t]*scale[r]) + b
			}
		}
		return
	}
	fw := s.Floats(m.tensor)
	for r := range m.Rows {
		row := fw[r*m.Cols : (r+1)*m.Cols]
		var sums [4]float32
		if hasAVX2FMA {
			linearFourF32AVX(row, x, m.Cols, n, &sums)
		} else {
			linearFourF32Go(row, x, m.Cols, n, &sums)
		}
		for k := n; k < m.Cols; k++ {
			v := row[k]
			for t := range 4 {
				sums[t] += float32(v * x[t*m.Cols+k])
			}
		}
		var b float32
		if len(bias) > 0 {
			b = bias[r]
		}
		for t := range 4 {
			out[t*m.Rows+r] = sums[t] + b
		}
	}
}

// linearFourF32Go sets sums[t] to the dot product of row and time row t of x
// over the first n columns, n a multiple of 16.
func linearFourF32Go(row, x []float32, cols, n int, sums *[4]float32) {
	var acc, acc1 [4]lanes
	for j := 0; j < n; j += 16 {
		v, v1 := load8(row, j), load8(row, j+8)
		for t := range 4 {
			acc[t].fma(v, load8(x, t*cols+j))
			acc1[t].fma(v1, load8(x, t*cols+j+8))
		}
	}
	sumPairs(&acc, &acc1, sums)
}

func linearFourI8Go(row []int8, x []float32, cols, n int, sums *[4]float32) {
	var acc, acc1 [4]lanes
	for j := 0; j < n; j += 16 {
		v, v1 := loadq8(row, j), loadq8(row, j+8)
		for t := range 4 {
			acc[t].fma(&v, load8(x, t*cols+j))
			acc1[t].fma(&v1, load8(x, t*cols+j+8))
		}
	}
	sumPairs(&acc, &acc1, sums)
}

func sumPairs(a, a1 *[4]lanes, sums *[4]float32) {
	for t := range 4 {
		var l lanes
		for i := range l {
			l[i] = a[t][i] + a1[t][i]
		}
		sums[t] = l.sum()
	}
}
