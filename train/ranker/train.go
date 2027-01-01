package ranker

import (
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/readakshar/panini/internal/libm"
	"github.com/readakshar/panini/internal/splitmix"
)

// Listwise softmax: the cross-entropy of the right candidate among its group's, by AdaGrad
// on mini-batches, with L2 on the weights a batch touches.

// ParBatch: a batch this large is worth splitting over threads; the smaller ones run
// faster on one.
const ParBatch = 512

type Config struct {
	Lr     float32
	L2     float32
	Epochs int
	Batch  int    // groups per step
	Seed   uint64 // of the order the groups are visited in
}

// Row is a group to train on, and how much it counts.
type Row struct {
	Group  int32
	Weight float32
}

// widest is the candidates of the largest group in rows. Stops at a group that cannot be
// learned from.
func widest(m *Matrix, rows []Row) int {
	most := 0
	for _, r := range rows {
		g := m.Groups[r.Group]
		if g.Gold >= g.N || m.Cands[g.First+g.Gold].Masked {
			panic(fmt.Sprintf("ranker.train: group %d has %d candidates, and its gold, %d, is masked or not among them", r.Group, g.N, g.Gold))
		}
		most = max(most, int(g.N))
	}
	return most
}

// slopes puts the loss's slope at each candidate of a group, p - y, into out.
func slopes(m *Matrix, w []float32, r Row, out []float32) {
	g := m.Groups[r.Group]
	top := float32(-1.0e30)
	for k := range int(g.N) {
		c := int(g.First) + k
		if !m.Cands[c].Masked {
			out[k] = m.Score(w, c)
			top = max(top, out[k])
		}
	}
	var sum float32
	for k := range int(g.N) {
		if m.Cands[int(g.First)+k].Masked {
			out[k] = 0
		} else {
			out[k] = libm.Expf(out[k] - top)
		}
		sum += out[k]
	}
	for k := range int(g.N) {
		var y float32
		if k == int(g.Gold) {
			y = 1
		}
		out[k] = float32(r.Weight * (out[k]/sum - y))
	}
}

// Train gives the weights cfg learns from rows, one per slot.
func Train(m *Matrix, cfg Config, rows []Row) []float32 {
	if cfg.Batch < 1 {
		panic(fmt.Sprintf("ranker.train: a batch of %d", cfg.Batch))
	}
	width := widest(m, rows)
	w := make([]float32, m.Slots)
	seen := make([]float32, m.Slots) // AdaGrad's sum of squared slopes
	grad := make([]float32, m.Slots)
	var touched []int32
	order := slices.Clone(rows)
	slope := make([]float32, min(cfg.Batch, len(rows))*width)
	rng := splitmix.New(cfg.Seed)
	for range cfg.Epochs {
		splitmix.Shuffle(&rng, order)
		at := 0
		for at < len(order) {
			batch := order[at:min(at+cfg.Batch, len(order))]
			at += len(batch)
			if len(batch) >= ParBatch {
				parallelSlopes(m, w, batch, slope, width)
			} else {
				for i, r := range batch {
					slopes(m, w, r, slope[i*width:(i+1)*width])
				}
			}
			touched = gather(m, batch, slope, width, grad, touched)
			step(cfg, len(batch), w, seen, grad, touched)
			touched = touched[:0]
		}
	}
	return w
}

func parallelSlopes(m *Matrix, w []float32, batch []Row, slope []float32, width int) {
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	for t := range workers {
		wg.Go(func() {
			for i := t * len(batch) / workers; i < (t+1)*len(batch)/workers; i++ {
				slopes(m, w, batch[i], slope[i*width:(i+1)*width])
			}
		})
	}
	wg.Wait()
}

// gather adds the batch's slopes up by weight, in the batch's order.
func gather(m *Matrix, batch []Row, slope []float32, width int, grad []float32, touched []int32) []int32 {
	for i, r := range batch {
		group := m.Groups[r.Group]
		for k := range int(group.N) {
			g := slope[i*width+k]
			if g == 0 {
				continue
			}
			c := m.Cands[int(group.First)+k]
			idx := m.Idx[c.At : c.At+c.N]
			val := m.Val[c.At:][:len(idx)]
			for j, x := range idx {
				if grad[x] == 0 {
					touched = append(touched, x)
				}
				grad[x] += float32(g * float32(val[j]))
			}
		}
	}
	return touched
}

// step takes the weights along. An index that a sum passing zero put in touched twice has
// no slope left the second time.
func step(cfg Config, n int, w, seen, grad []float32, touched []int32) {
	for _, x := range touched {
		if grad[x] == 0 {
			continue
		}
		g := float32(grad[x]/float32(n)) + float32(cfg.L2*w[x])
		grad[x] = 0
		seen[x] += float32(g * g)
		w[x] -= float32(cfg.Lr*g) / (libm.Sqrtf(seen[x]) + 1.0e-6)
	}
}
