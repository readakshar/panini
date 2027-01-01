package main

import (
	"strings"
	"sync"

	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/neural"
	"github.com/readakshar/panini/verify"
)

// A worker's output is held in blocks of this size: one growing slice would be copied again at every doubling.
const heldBlock = 1 << 20

// One lexicon/cache and scratch per worker. The checkpoint is shared read-only. With stream, output is written as it
// comes; without, it is returned, for the caller to write in the order of the workers.
func analyzeChunk(lines []string, o *options, yan bool, model *neural.Model, stream bool) (held [][]byte) {
	lx := lexicon.LoadLexicon(o.lex)
	var sc verify.TextScratch
	var out, block []byte
	for _, line := range lines {
		tab := strings.IndexByte(line, '\t')
		out = out[:0]
		analyzeOptional(lx, line[tab+1:], o, yan, &sc, &out, model)
		if tab >= 0 {
			block = append(block, line[:tab+1]...)
		}
		block = append(block, out...)
		if stream {
			endLine(&block)
		} else if block = append(block, '\n'); len(block) >= heldBlock {
			held = append(held, block)
			block = make([]byte, 0, heldBlock+heldBlock/8)
		}
	}
	return append(held, block)
}

func batchAnalyzeOrdered(raw string, o *options, yan bool, model *neural.Model) int {
	var lines []string
	eachLine(raw, func(line string) { lines = append(lines, line) })
	if len(lines) == 0 {
		return 0
	}
	jobs := min(o.jobs, len(lines))
	if jobs == 1 {
		for _, b := range analyzeChunk(lines, o, yan, model, true) {
			write(b)
		}
		return 0
	}
	// Exactly jobs workers, each with one block of the lines; output is ordered.
	blocks := make([][][]byte, jobs)
	var wg sync.WaitGroup
	for j := range jobs {
		wg.Go(func() {
			blocks[j] = analyzeChunk(lines[len(lines)*j/jobs:len(lines)*(j+1)/jobs], o, yan, model, false)
		})
	}
	wg.Wait()
	for _, held := range blocks {
		for _, b := range held {
			write(b)
		}
	}
	return 0
}
