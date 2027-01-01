// panini-train trains the reranker of the analyzer's readings and writes it as Go source.
// train/README.md says what it reads and what it does not.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/readakshar/panini/train"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	fs := flag.NewFlagSet("panini-train", flag.ContinueOnError)
	dataset := fs.String("dataset", "", "the dataset's directory, with track_a_forward_sandhi and the others")
	exclude := fs.String("exclude-list", "", "books that are not to be read, one slug a line (tools/never_mined_cc0.txt)")
	tier := fs.String("tier", "both", "a0, s or both")
	outDir := fs.String("out-dir", "", "where the scorers and the metrics go")
	threads := fs.Int("threads", 32, "configurations trained at once")
	sweep := fs.Bool("sweep", false, "train the whole grid and keep the best on val")
	selectBy := fs.String("select", "val", "what the best is best at: val, or fused (cross-validated on realistic train rows)")
	noPriors := fs.Bool("no-priors", false, "leave out track B's frequencies")
	maxRegress := fs.Float64("max-regress", 0.005, "the share of right first readings the margin may cost")
	usage := func() {
		fmt.Fprintln(os.Stderr, "usage: panini-train --dataset DIR [--exclude-list FILE] --tier a0|s|both --out-dir DIR [--threads N] [--sweep]")
		fs.PrintDefaults()
	}
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		usage()
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *dataset == "" || *outDir == "" || !(*tier == "a0" || *tier == "s" || *tier == "both") || !(*selectBy == "val" || *selectBy == "fused") {
		usage()
		return 2
	}
	opt := train.Options{
		Dataset:    *dataset,
		Exclude:    *exclude,
		OutDir:     *outDir,
		Threads:    max(*threads, 1),
		Sweep:      *sweep,
		Select:     train.SelectVal,
		Priors:     !*noPriors,
		MaxRegress: *maxRegress,
		Out:        os.Stdout,
	}
	if *selectBy == "fused" {
		opt.Select = train.SelectFused
	}
	if err := train.Run(opt, *tier != "s", *tier != "a0"); err != nil {
		fmt.Fprintf(os.Stderr, "panini-train: %v\n", err)
		return 1
	}
	return 0
}
