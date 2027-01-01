// Package splitmix is the seeded generator of Fox's std.rng (splitmix64), which
// the trainer's visiting order, and so its weights, depend on.
package splitmix

// Rng gives the same numbers for a seed on every machine; not for secrets. The
// zero value is the generator of seed 0.
type Rng struct{ state uint64 }

// New is std.rng(seed).
func New(seed uint64) Rng { return Rng{seed} }

func (r *Rng) Next() uint64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Below is in 0..n, for n > 0.
func (r *Rng) Below(n uint64) uint64 { return r.Next() % n }

// Shuffle puts xs in a random order, each the same chance.
func Shuffle[T any](r *Rng, xs []T) {
	for i := len(xs) - 1; i > 0; i-- {
		j := int(r.Below(uint64(i + 1)))
		xs[i], xs[j] = xs[j], xs[i]
	}
}
