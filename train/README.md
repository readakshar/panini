# panini-train

Trains a reranker of the lattice's readings of a token, and writes it as a Go file of
package `rerank` with int8 tables that imports nothing.

```bash
go build -o bin/panini-train ./cmd/panini-train
./bin/panini-train --dataset DIR --exclude-list tools/never_mined_cc0.txt --tier both --sweep --threads 32 --out-dir OUT
go test ./train/parity              # trains on made-up rows, compiles the exported scorers,
                                    # and checks that they give the trainer's exact scores
PANINI_TRAIN_DATA=DIR go test -count=1 ./train/parity   # the same on real data (DIR absolute)
```

| Tier | Tables | What it sees |
| --- | --- | --- |
| A0 | 10 KB | the analyzer's costs, piece kinds and lengths, junctions, the words around |
| S | 128 KB | the same, the pieces themselves, and how often track B has them |

The sizes are of the tables. The source text is longer, as its numbers are in decimal.

## Input

`DIR` has JSONL files, one for each book:

- `track_a_forward_sandhi/{train,val,test}/BOOK.jsonl`: two words of a verse fused by rule.
- `track_c_labels/{train,val,test}__BOOK.jsonl`: ambiguous tokens a teacher model labeled.
- `track_b_verified_verses/train/BOOK.jsonl`: verses the analyzer is sure of, for tier S's
  frequencies.

Train only on CC0 text. The evaluation-only corpora named in [AGENTS.md](../AGENTS.md) must
never be in `DIR`. Datasets are not committed. Collect them with `--no-rerank`: a scorer must not
learn from what an earlier one chose.

## No leakage between splits

- A book in two splits, or a row in another split's file, stops the load. So does a held-out
  book in track B's train.
- No file of a book of `--exclude-list`, in any split or track, is opened. Always give
  `tools/never_mined_cc0.txt`: its books are for evaluation alone.
- A training verse that val or test also has, in any book, is left out.
- `verify_splits` checks all of this again just before training.
- Cross-validation leaves out whole books, and a training row's track B frequencies leave out
  its own book's fold.

## What to know of the data

- **Hiatus pairs.** Track A fuses a word in -a or -ā with a following vowel. In a text such
  words mostly stand apart because a visarga was lost there (`मुक्त एव` is `मुक्तः एव`), so
  the fused form means something else. Judge a scorer on the `realistic` rows, not on `all`.
- **-ḥ/-o twins.** Where two readings differ only in that, track C's labels go either way.
  They are left out of training.
- **The margin.** `choose` in an exported file overrides the analyzer only at a lead of
  `MARGIN`, set by cross-validation to cost at most `--max-regress` of its right readings.
  Do not use the scores without it.

## Shipping a scorer

`panini` uses tier S: `rerank/tier_s_weights.go` is the exported file as it was written, and
`rerank/parity.jsonl` is every 40th track C row of the same run's `parity_s.jsonl`:

```bash
cp OUT/tier_s/tier_s_weights.go rerank/
grep '"verse"' OUT/parity_s.jsonl | awk 'NR % 40 == 1' > rerank/parity.jsonl
```

`verify/rerank_test.go` then checks that the shipped file gives those rows the trainer's exact
scores, and that `panini`, from the verse alone, finds the same neighbors and scores. It decodes
as the dataset was collected (`--band=60 --kept=4`). Where a change of the lexicon moves the costs of most
rows, that test fails: collect the readings again and train again.

## Layout

- `ranker/`: the linear ranking solver, which knows nothing of Sanskrit.
- `load.go`, `words.go`, `data.go`: the rows. `split.go`: the checks above.
- `features.go`, `letters.go`: a reading to hashed integer features. `export.go` embeds them,
  `words.go` and `choice/decision.go` in the scorers it writes, so both compute the same. The
  embedded files must import nothing. `sink.go`: the list the trainer has them in, where a
  scorer adds their weights up.
- `prior.go`: track B's frequencies. `rows.go`: what trains and what measures.
- `run.go`: one run. `../cmd/panini-train`: the program.
- `parity/`: the test of exported scorers, and its made-up rows, which are of no book.
