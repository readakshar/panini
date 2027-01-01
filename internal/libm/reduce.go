package libm

import "math/big"

// pi/2 to 300 bits.
var halfPiBig, _ = new(big.Float).SetPrec(300).SetString(
	"1.57079632679489661923132169163975144209858469968755291048747229615390820314310449931401741267105853")

// reduceLarge gives k, the nearest multiple of pi/2 to a >= 120 (its low bits),
// and a-k*pi/2, exact to float64. Only sinf and cosf of large arguments come
// here, which inference does not reach in practice.
func reduceLarge(a float64) (k, r float64) {
	x := new(big.Float).SetPrec(300).SetFloat64(a)
	q := new(big.Float).SetPrec(300).Quo(x, halfPiBig)
	q.Add(q, big.NewFloat(0.5))
	n, _ := q.Int(nil)
	m := new(big.Float).SetPrec(300).SetInt(n)
	m.Mul(m, halfPiBig)
	rf, _ := x.Sub(x, m).Float64()
	low := new(big.Int).And(n, big.NewInt(3)).Int64()
	return float64(low), rf
}
