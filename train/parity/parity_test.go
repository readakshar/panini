// Package parity holds the test of exported scorers, and its made-up rows.
package parity

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/readakshar/panini/train"
)

// The program that uses the exported scorers: it gives every row of val and test to one
// and compares its scores with the trainer's.
const checker = `package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	a0 "check/tier_a0"
	s "check/tier_s"
)

type row struct {
	Surface, Prev, Next string
	AtStart             bool ` + "`json:\"at_start\"`" + `
	AtEnd               bool ` + "`json:\"at_end\"`" + `
	Readings            []struct {
		Cost, Gap, Score int
		Kinds            string
		Pieces           []string
	}
}

func fail(args ...any) {
	fmt.Fprintln(os.Stderr, args...)
	os.Exit(1)
}

func each(path string, score func(r *row, k int) int) {
	f, err := os.Open(path)
	if err != nil {
		fail(err)
	}
	seen := 0
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		var r row
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			fail(err)
		}
		for k := range r.Readings {
			if got, want := score(&r, k), r.Readings[k].Score; got != want {
				fail(path, r.Surface, k, "scores", got, "and the trainer's is", want)
			}
			seen++
		}
	}
	if seen <= 50 {
		fail(path, "has only", seen, "readings")
	}
	fmt.Println(path, seen, "readings")
}

func main() {
	switch os.Args[1] {
	case "a0":
		each(os.Args[2], func(r *row, k int) int {
		x := a0.Context{Surface: r.Surface, Prev: r.Prev, Next: r.Next, AtStart: r.AtStart, AtEnd: r.AtEnd,
			Readings: len(r.Readings), Gap2: r.Readings[1].Gap, Pieces1: len(r.Readings[0].Pieces)}
		c := r.Readings[k]
		return a0.ScoreCandidate(&x, &a0.Reading{Rank: k + 1, Cost: c.Cost, Gap: c.Gap, Kinds: c.Kinds, Pieces: c.Pieces})
	})
	case "s":
		each(os.Args[2], func(r *row, k int) int {
		x := s.Context{Surface: r.Surface, Prev: r.Prev, Next: r.Next, AtStart: r.AtStart, AtEnd: r.AtEnd,
			Readings: len(r.Readings), Gap2: r.Readings[1].Gap, Pieces1: len(r.Readings[0].Pieces)}
		c := r.Readings[k]
		return s.ScoreCandidate(&x, &s.Reading{Rank: k + 1, Cost: c.Cost, Gap: c.Gap, Kinds: c.Kinds, Pieces: c.Pieces})
	})
	case "margin":
		d := a0.Choose([]int{0, a0.Margin, a0.Margin - 1})
		if d.Best != 1 || d.Second != 2 || d.Lead != 1 || s.Choose([]int{3, 3}).Lead != 0 || s.Choose([]int{10, 3}).Best != 0 {
			fail("choose", d)
		}
	default:
		fail("no check", os.Args[1])
	}
}
`

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// built is the checker, compiled once for the tests, and the trainer's rows.
type built struct{ program, out string }

var workDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "panini-parity-")
	if err != nil {
		panic(err)
	}
	workDir = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// Trains on the rows and compiles the exported scorers into the checker, as a program
// that uses them would. PANINI_TRAIN_DATA names a dataset to train on instead of the
// made-up rows.
var build = sync.OnceValues(func() (built, error) {
	data := os.Getenv("PANINI_TRAIN_DATA")
	if data == "" {
		data = "fixture"
	}
	b := built{program: workDir + "/check/checker", out: workDir + "/out"}
	opt := train.Options{Dataset: data, OutDir: b.out, Threads: 8, Priors: true, MaxRegress: 0.005}
	if err := train.Run(opt, true, true); err != nil {
		return b, err
	}
	module := workDir + "/check"
	if err := write(module+"/go.mod", []byte("module check\n\ngo 1.26\n")); err != nil {
		return b, err
	}
	if err := write(module+"/main.go", []byte(checker)); err != nil {
		return b, err
	}
	for _, tier := range []string{"a0", "s"} {
		source, err := os.ReadFile(b.out + "/tier_" + tier + "/tier_" + tier + "_weights.go")
		if err != nil {
			return b, err
		}
		if err := write(module+"/tier_"+tier+"/weights.go", source); err != nil {
			return b, err
		}
	}
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", b.program, ".")
	cmd.Dir = module
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOPROXY=off")
	if report, err := cmd.CombinedOutput(); err != nil {
		return b, fmt.Errorf("%w\n%s", err, report)
	}
	return b, nil
})

func check(t *testing.T, what string) {
	t.Helper()
	b, err := build()
	if err != nil {
		t.Fatal(err)
	}
	report, err := exec.Command(b.program, what, b.out+"/parity_"+what+".jsonl").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, report)
	}
	t.Logf("%s", report)
}

// The exported scorers give every row of val and test the int8 scores the trainer gave it.
func TestTierA0ScoresAsTheTrainerDid(t *testing.T) { check(t, "a0") }

func TestTierSScoresAsTheTrainerDid(t *testing.T) { check(t, "s") }

func TestTheMarginGuardsTheFirstReading(t *testing.T) { check(t, "margin") }
