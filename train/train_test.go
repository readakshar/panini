package train

import (
	"bytes"
	"os"
	"testing"

	"github.com/readakshar/panini/train/ranker"
)

func TestLearnsSeparableReadingsWhole(t *testing.T) {
	d := fakeDataset(t)
	p := NoPriors()
	c := DefaultChoice()
	for _, tier := range []int{TierA0, TierS} {
		m := BuildMatrix(d, tier, &p)
		w := ranker.Train(m, c.Cfg, TrainRows(d, c.Use))
		q := ranker.Quantize(w)
		float := m.Scores(w)
		int8s := m.ScoresQ(&q)
		test := RowsOf(d, Test, PartAll)
		tally := ranker.TallyOf(m, float, test, 0)
		if !(tally.Base < tally.N) { // the analyzer's order alone does not do it
			t.Fatal(tally.Line())
		}
		if tally.Right != tally.N {
			t.Fatal(tally.Line())
		}
		for g := range d.Exs {
			a, _ := ranker.BestOf(m.OfGroup(float, g))
			b, _ := ranker.BestOf(m.OfGroup(int8s, g))
			if a != b {
				t.Fatalf("group %d", g)
			}
		}
	}
}

// Track A golds have two pieces by how they were made, so nothing may be learned from that.
func TestTrackADoesNotTeachPieceCounts(t *testing.T) {
	d := &Dataset{}
	row := `{"id":"x__v0__s01","slug":"b","bucket":"train","verse":"राम इति","fused_surface":"रामेति","gold_parts":["राम","इति"],"gold_idx":1,"readings":[{"rank":1,"cost":9,"gap":0,"shown_deva":["रामेति"],"shown_kinds":"n"},{"rank":2,"cost":10,"gap":1,"shown_deva":["राम","इति"],"shown_kinds":"np"}]}`
	loadText(t, d, row, 'A', Train, "b")
	p := NoPriors()
	m := BuildMatrix(d, TierA0, &p)
	c := DefaultChoice()
	rows := TrainRows(d, c.Use)
	if len(rows) != 1 {
		t.Fatal(len(rows))
	}
	for _, x := range ranker.Train(m, c.Cfg, rows) {
		if x != 0 {
			t.Fatal(x)
		}
	}
}

// The whole program on the made-up dataset: a sweep, both tiers, every file.
func TestARunWritesBothTiersTheSameForAnyThreads(t *testing.T) {
	var out [2][]byte
	for i, threads := range []int{1, 6} {
		dir := t.TempDir()
		opt := Options{Dataset: "parity/fixture", OutDir: dir, Threads: threads, Sweep: true, Select: SelectVal, Priors: true, MaxRegress: 0.005}
		if err := Run(opt, true, true); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"tier_a0/tier_a0_weights.go", "tier_s/tier_s_weights.go", "sweep_a0.jsonl", "sweep_s.jsonl", "metrics_a0.jsonl", "metrics_s.jsonl", "parity_a0.jsonl", "parity_s.jsonl"} {
			data, err := os.ReadFile(dir + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) == 0 {
				t.Fatal(name, "is empty")
			}
			out[i] = append(out[i], data...)
		}
	}
	if !bytes.Equal(out[0], out[1]) {
		t.Fatal("the thread count changed a file")
	}
}
