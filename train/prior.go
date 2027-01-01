package train

import (
	"errors"
	"fmt"
	"math/bits"
	"os"
	"sync"
	"sync/atomic"
)

// Tier S's piece and piece-pair frequencies, counted in track B's train split alone.
// A training row must not see counts from its own book, which a new text would not have
// either: books are in Folds folds, and there is a table without each fold. The last table
// counts every train book; val, test and the exported scorer use it.

const (
	Folds    = 8
	MinCount = 3
)

type Count struct {
	Hash uint64
	N    int
}

type FileCounts struct {
	Fold   int
	Tokens int
	Counts []Count
	Error  string
}

type Priors struct {
	Tables []int8 // Folds + 1 tables of PriorBytes
	Tokens int
}

func FoldOf(slug string) int { return int(TextHash(slug) % Folds) }

// NoPriors is tables that say nothing was seen: for tier A0, and for a run without track B.
func NoPriors() Priors {
	return Priors{Tables: make([]int8, (Folds+1)*PriorBytes)}
}

func (p *Priors) Table(fold int) []int8 {
	return p.Tables[fold*PriorBytes : (fold+1)*PriorBytes]
}

// Counts the pieces of the tokens track B is sure of: verified, and with no second reading,
// so that the analyzer's own choices among readings are not learned back as truth.
func countFile(dir, name string, held map[uint64]bool) FileCounts {
	slug := slugOf(name, "")
	path := dir + "/" + name
	out := FileCounts{Fold: FoldOf(slug)}
	buf, err := os.ReadFile(path)
	if err != nil {
		out.Error = "cannot read " + path
		return out
	}
	seen := map[uint64]int{}
	var ws []Word
	var ends []bool
	for _, line := range lines(string(buf)) {
		v, err := parseJSON(line)
		if err != nil {
			continue // the line a writer is still at
		}
		if v.get("bucket").str() != "train" || v.get("slug").str() != slug {
			out.Error = fmt.Sprintf("%s: a row of another split or book", path)
			return out
		}
		Words(v.get("verse").str(), &ws, &ends)
		if !held[VerseHash(ws)] {
			out.Tokens += countTokens(v.get("tokens"), seen)
		}
	}
	for h, n := range seen {
		out.Counts = append(out.Counts, Count{Hash: h, N: n})
	}
	return out
}

func countTokens(tokens value, seen map[uint64]int) int {
	used := 0
	for _, item := range tokens.items() {
		t := value{item}
		if !t.get("verified").bool() || !t.get("confident").bool() || t.get("readings").length() > 1 {
			continue
		}
		used++
		var last uint64
		parts := t.get("parts")
		for i := range parts.length() {
			h := TextHash(parts.at(i).str())
			seen[h]++
			if i > 0 {
				seen[PairHash(last, h)]++
			}
			last = h
		}
	}
	return used
}

// BuildPriors counts track B's train files of dir on so many goroutines. The tables do not
// depend on the order the counts are added in.
func BuildPriors(dir string, d *Dataset, threads int) (Priors, error) {
	base := dir + "/track_b_verified_verses/train"
	files, err := d.Files(base, "")
	if err != nil {
		return Priors{}, err
	}
	if _, err := d.VerifyFiles(files); err != nil {
		return Priors{}, err
	}
	held := d.HeldVerses()
	done := make([]FileCounts, len(files))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(threads, len(files)) {
		wg.Go(func() {
			for k := int(next.Add(1)) - 1; k < len(files); k = int(next.Add(1)) - 1 {
				done[k] = countFile(base, files[k], held)
			}
		})
	}
	wg.Wait()
	total := map[uint64]int{}
	var byFold [Folds]map[uint64]int
	for i := range byFold {
		byFold[i] = map[uint64]int{}
	}
	p := NoPriors()
	for _, f := range done {
		if len(f.Error) > 0 {
			return Priors{}, errors.New(f.Error)
		}
		p.Tokens += f.Tokens
		for _, c := range f.Counts {
			total[c.Hash] += c.N
			byFold[f.Fold][c.Hash] += c.N
		}
	}
	// A slot keeps the most of what falls in it, so the order of the map is of no account.
	for h, n := range total {
		for fold := range Folds + 1 {
			own := 0
			if fold < Folds {
				own = byFold[fold][h]
			}
			store(p.Table(fold), h, n-own)
		}
	}
	return p, nil
}

// Puts n's log2 in h's slot, if it is more than what the slot has.
func store(table []int8, h uint64, n int) {
	if n < MinCount {
		return
	}
	level := min(bits.Len64(uint64(n))-1, 15)
	if PriorAt(table, h) >= level {
		return
	}
	k := PriorSlot(h)
	shift := k % 2 * 4
	old := int(byte(table[k/2]))
	table[k/2] = int8(byte(old&^(15<<shift) | level<<shift))
}
