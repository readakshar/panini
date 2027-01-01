package train

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/readakshar/panini/train/ranker"
)

// One run: load, train each tier, measure it, write it.

// Select is what the best configuration of a sweep is best at: net wins on val, or
// cross-validated net wins on the realistic rows of train, by book.
type Select uint8

const (
	SelectVal Select = iota
	SelectFused
)

type Options struct {
	Dataset    string
	Exclude    string // a list of books that are not to be read, or ""
	OutDir     string
	Threads    int
	Sweep      bool
	Select     Select
	Priors     bool
	MaxRegress float64
	Out        io.Writer // where the report goes; nil for none
}

func (o *Options) printf(format string, args ...any) {
	if o.Out != nil {
		fmt.Fprintf(o.Out, format, args...)
	}
}

// Choice is what a tier is trained with.
type Choice struct {
	Use Recipe
	Cfg ranker.Config
}

func ms(since time.Time) int64 { return time.Since(since).Milliseconds() }

func DefaultChoice() Choice {
	return Choice{
		Use: Recipe{A: UseAAll, C: 1.0},
		Cfg: ranker.Config{Lr: 0.05, L2: 1.0e-4, Epochs: 10, Batch: 32, Seed: 1},
	}
}

func ChoiceLine(c Choice) string {
	return fmt.Sprintf("A %s, C x%.1f, lr %.3f, l2 %.4f, epochs %d, batch %d",
		UseName(c.Use.A), c.Use.C, c.Cfg.Lr, c.Cfg.L2, c.Cfg.Epochs, c.Cfg.Batch)
}

// TrialsOf is the sweep's trials, 648 of them: set k trains on recipe k.
func TrialsOf(sets int) []ranker.Trial {
	return ranker.Grid(sets, []float32{0.005, 0.01, 0.02, 0.05, 0.1, 0.2}, []float32{1.0e-4, 1.0e-3, 1.0e-2}, []int{5, 20}, []int{16, 64}, 1)
}

// Run trains the tiers asked for and writes them under opt.OutDir.
func Run(opt Options, a0, s bool) error {
	t0 := time.Now()
	d, err := Load(opt.Dataset, opt.Exclude)
	if err != nil {
		return err
	}
	opt.printf("loaded %d rows, %d readings in %d ms\n", len(d.Exs), len(d.Cands), ms(t0))
	opt.printf("left out: %d with one reading, %d unlabeled, %d torn lines, %d train rows whose verse is held out; %d rows have no neighbors\n",
		d.Single, d.Unlabeled, d.Torn, d.Dropped, d.Unplaced)
	for i, split := range Splits {
		opt.printf("  %-5s A %5d (%d hiatus)   C %5d (%d twins)\n", split, len(RowsOf(d, i, PartTrackA)),
			len(RowsOf(d, i, PartHiatus)), len(RowsOf(d, i, PartTrackC)), len(RowsOf(d, i, PartTwin)))
	}
	_ = os.MkdirAll(opt.OutDir, 0o755) // a failure shows at the first write
	if a0 {
		none := NoPriors()
		if err := runTier(d, TierA0, &none, opt); err != nil {
			return err
		}
	}
	if s {
		t1 := time.Now()
		p := NoPriors()
		if opt.Priors {
			if p, err = BuildPriors(opt.Dataset, d, opt.Threads); err != nil {
				return err
			}
		}
		opt.printf("\npriors: %d sure tokens of track B train in %d ms\n", p.Tokens, ms(t1))
		if err := runTier(d, TierS, &p, opt); err != nil {
			return err
		}
	}
	opt.printf("\nbarred: %d books, %d files of theirs not opened\n", len(d.Barred), d.Skipped)
	opt.printf("done in %d ms: %s\n", ms(t0), opt.OutDir)
	return nil
}

func pick(d *Dataset, m *ranker.Matrix, folds ranker.Folds, tier int, opt Options) (Choice, error) {
	if !opt.Sweep {
		return DefaultChoice(), nil
	}
	t0 := time.Now()
	uses := Recipes()
	var sets [][]ranker.Row
	for _, u := range uses {
		sets = append(sets, TrainRows(d, u))
	}
	val := RowsOf(d, Val, PartAll)
	trials := TrialsOf(len(sets))
	var done []ranker.Outcome
	by := "net wins on val"
	if opt.Select == SelectVal {
		done = ranker.Sweep(m, sets, trials, val, opt.Threads)
	} else {
		done = ranker.SweepCV(m, sets, trials, val, folds, RowsOf(d, Train, PartReal), opt.Threads)
		by = "cross-validated net wins on realistic train rows"
	}
	opt.printf("sweep: %d configurations on %d threads in %d ms; the best by %s:\n", len(done), opt.Threads, ms(t0), by)
	var all bytes.Buffer
	for i, o := range done {
		c := o.Trial.Cfg
		u := uses[o.Trial.Set]
		if i < 6 {
			opt.printf("  val net %3d nll %.4f   cv net %3d nll %.4f   %s\n",
				o.Held.Net(), o.Held.Nll, o.Cv.Net(), o.Cv.Nll, ChoiceLine(Choice{Use: u, Cfg: c}))
		}
		fmt.Fprintf(&all, "{\"id\":%d,\"a\":\"%s\",\"c\":%.1f,\"lr\":%.4f,\"l2\":%.5f,\"epochs\":%d,\"batch\":%d,\"val_wins\":%d,\"val_regressions\":%d,\"val_nll\":%.6f,\"cv_net\":%d}\n",
			o.Trial.ID, UseName(u.A), u.C, c.Lr, c.L2, c.Epochs, c.Batch, o.Held.Wins, o.Held.Losses, o.Held.Nll, o.Cv.Net())
	}
	path := fmt.Sprintf("%s/sweep_%s.jsonl", opt.OutDir, TierName(tier))
	if err := os.WriteFile(path, all.Bytes(), 0o644); err != nil {
		return Choice{}, err
	}
	return Choice{Use: uses[done[0].Trial.Set], Cfg: done[0].Trial.Cfg}, nil
}

func runTier(d *Dataset, tier int, p *Priors, opt Options) error {
	name := TierName(tier)
	opt.printf("\n== tier %s\n", name)
	m := BuildMatrix(d, tier, p)
	folds := ranker.Folds{Of: FoldsOf(d), N: Folds}
	best, err := pick(d, m, folds, tier, opt)
	if err != nil {
		return err
	}
	opt.printf("trained with %s\n", ChoiceLine(best))
	rows := TrainRows(d, best.Use)
	w := ranker.Train(m, best.Cfg, rows)
	scorer := Scorer{Tier: tier, Q: ranker.Quantize(w)}

	// The margin is set where no model saw the row's book: val stays a check of it.
	cv := ranker.CrossValidate(m, best.Cfg, rows, folds, opt.Threads)
	real := RowsOf(d, Train, PartReal)
	tau := ranker.Calibrate(m, cv, real, opt.MaxRegress)
	scorer.Margin = scorer.Q.Units(tau)
	scorer.Note = fmt.Sprintf("Trained on %d rows: %s.", len(rows), ChoiceLine(best))
	least := tau
	if scorer.Margin != ranker.Never {
		least = float64(scorer.Margin) * scorer.Q.Scale
	}
	opt.printf("margin %.3f = %d int8 units, from cross-validation at %.2f%% regressions\n",
		least, scorer.Margin, float64(100.0*opt.MaxRegress))

	float := m.Scores(w)
	int8s := m.ScoresQ(&scorer.Q)
	log := &Log{Tier: name, Report: opt.Out}
	for _, split := range []int{Val, Test} {
		for _, part := range []Part{PartAll, PartTrackA, PartHiatus, PartTrackC, PartReal} {
			r := RowsOf(d, split, part)
			log.Say(Splits[split], "float32", part, ranker.TallyOf(m, float, r, 0))
			log.Say(Splits[split], "int8", part, ranker.TallyOf(m, int8s, r, 0))
			log.Say(Splits[split], "int8+margin", part, ranker.TallyOf(m, int8s, r, scorer.Q.Tau(scorer.Margin)))
		}
	}
	for _, part := range []Part{PartHiatus, PartNatural, PartClean, PartTwin, PartReal} {
		r := RowsOf(d, Train, part)
		log.Say("cv", "float32", part, ranker.TallyOf(m, cv, r, 0))
		log.Say("cv", "float+margin", part, ranker.TallyOf(m, cv, r, tau))
	}
	log.Say("cv", "margin, 2-way", PartReal, ranker.CalibrateCheck(m, cv, real, folds, opt.MaxRegress))
	ablate(d, m, folds, best.Cfg, opt)

	dir := opt.OutDir + "/tier_" + name
	_ = os.MkdirAll(dir, 0o755) // a failure shows at the write
	source, err := SourceOf(&scorer, p.Table(Folds))
	if err != nil {
		return err
	}
	path := fmt.Sprintf("%s/tier_%s_weights.go", dir, name)
	if err := os.WriteFile(path, source, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(fmt.Sprintf("%s/metrics_%s.jsonl", opt.OutDir, name), log.Out.Bytes(), 0o644); err != nil {
		return err
	}
	parity := ParityRows(d, m, &scorer)
	if err := os.WriteFile(fmt.Sprintf("%s/parity_%s.jsonl", opt.OutDir, name), parity, 0o644); err != nil {
		return err
	}
	opt.printf("wrote %s: %d bytes of tables, %d of source\n", path, TableBytes(tier), len(source))
	return nil
}

// Log is a tier's measurements, printed and kept as JSONL.
type Log struct {
	Tier   string
	Out    bytes.Buffer
	Report io.Writer
}

func (g *Log) Say(split, how string, part Part, t ranker.Tally) {
	if g.Report != nil {
		fmt.Fprintf(g.Report, "%-4s %-15s %-12s %s\n", split, PartName(part), how, t.Line())
	}
	fmt.Fprintf(&g.Out, "{\"tier\":\"%s\",\"split\":\"%s\",\"rows\":\"%s\",\"weights\":\"%s\",\"n\":%d,\"base\":%d,\"right\":%d,\"wins\":%d,\"regressions\":%d}\n",
		g.Tier, split, PartName(part), how, t.N, t.Base, t.Right, t.Wins, t.Losses)
}

// What each source of training rows teaches about the others, by cross-validation.
func ablate(d *Dataset, m *ranker.Matrix, folds ranker.Folds, cfg ranker.Config, opt Options) {
	opt.printf("trained on -> net wins, cross-validated by book\n")
	for _, a := range []UseA{UseANone, UseANatural, UseAAll} {
		for _, c := range []float32{0.0, 1.0} {
			if a == UseANone && c == 0 {
				continue
			}
			cv := ranker.CrossValidate(m, cfg, TrainRows(d, Recipe{A: a, C: c}), folds, opt.Threads)
			opt.printf("  A %-8s C %.0f:", UseName(a), c)
			for _, part := range []Part{PartHiatus, PartNatural, PartClean} {
				t := ranker.TallyOf(m, cv, RowsOf(d, Train, part), 0)
				base, right := t.Accuracy()
				opt.printf("   %s %4d (%.1f -> %.1f%%)", PartName(part), t.Net(), base, right)
			}
			opt.printf("\n")
		}
	}
}
