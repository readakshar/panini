.DEFAULT_GOAL := help
SHELL := /bin/bash

export CGO_ENABLED := 0
GO := go
# Generated tables and the word lists may be long; everything else stays under MAXLINES.
TABLES := lexicon/stems.go lexicon/corpus_stems.go lexicon/legacy_stems.go lexicon/legacy_priors.go \
	lexicon/ocr_stems.go lexicon/ocr_priors.go lexicon/priors.go lexicon/veda_words.go \
	phonetics/nfc_tables.go rerank/tier_s_weights.go
EMBEDDED_MODELS := neural/panini-seqenc-v2-w8a32.safetensors
MAXLINES := 800

.PHONY: help fmt fmt-check sizes check audit deps test race harden build train-build train-parity regression bench clean

help: ## Show available targets
	@awk 'BEGIN{FS=":.*##"} /^[a-zA-Z0-9_-]+:.*##/{printf "  \033[36m%-14s\033[0m %s\n",$$1,$$2}' $(MAKEFILE_LIST)

fmt: ## Format every package
	@gofmt -w .

fmt-check: ## Verify formatting
	@bad=$$(gofmt -l .); if [ -n "$$bad" ]; then echo "gofmt needed:"; echo "$$bad"; exit 1; fi

sizes: ## Fail on a tracked file over 1 MiB (except EMBEDDED_MODELS) or a handwritten .go file over MAXLINES
	@bad=$$(git ls-files | grep -vxF $(foreach m,$(EMBEDDED_MODELS),-e $(m)) | xargs -r stat -c '%s %n' | awk '$$1 > 1048576 {print}'); \
	if [ -n "$$bad" ]; then echo "Tracked file(s) > 1 MiB:"; echo "$$bad"; exit 1; fi
	@bad=$$(git ls-files '*.go' | grep -vxF $(foreach t,$(TABLES),-e $(t)) | xargs wc -l | awk '$$2 != "total" && $$1 > $(MAXLINES)'); \
	if [ -n "$$bad" ]; then echo "Handwritten .go file(s) > $(MAXLINES) lines:"; echo "$$bad"; exit 1; fi

check: ## Vet every package
	@$(GO) vet ./...

audit: ## No C, no module outside the standard library
	@test "$$($(GO) list -m all)" = "github.com/readakshar/panini" || { echo "unexpected module dependency"; exit 1; }
	@bad=$$($(GO) list -f '{{if .CgoFiles}}{{.ImportPath}}{{end}}' ./...); test -z "$$bad" || { echo "cgo in: $$bad"; exit 1; }

deps: ## Show what the binaries import from outside this module
	@$(GO) list -deps ./cmd/panini ./cmd/panini-train | grep -v '^github.com/readakshar/panini'

test: ## Run all tests
	@$(GO) test -count=1 ./...

race: ## Run all tests under the race detector (needs a C compiler)
	@CGO_ENABLED=1 $(GO) test -count=1 -race ./...

harden: fmt-check sizes check audit race ## Formatting, sizes, vet, dependency audit, race tests
	@echo "ok   panini harden"

build: ## Build the panini CLI, replacing bin/panini atomically
	@mkdir -p bin
	$(GO) build -trimpath -o bin/panini.new ./cmd/panini
	@mv -f bin/panini.new bin/panini

train-build: ## Build the reranker's trainer, bin/panini-train
	@mkdir -p bin
	$(GO) build -trimpath -o bin/panini-train.new ./cmd/panini-train
	@mv -f bin/panini-train.new bin/panini-train

train-parity: ## Train on the made-up rows, compile the exported scorers, compare every score
	@$(GO) test -count=1 ./train/parity

regression: fmt-check check audit test build ## Format, vet, audit, tests, build and CLI smoke tests
	@./bin/panini meter "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः"
	@./bin/panini check --dialect=chandasa --shakha=rigveda "अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म्"
	@v="अग्निमीळे पुरोहितं यज्ञस्य देवमृत्विजम् । होतारं रत्नधातमम् ॥"; for d in chandasa laukika; do \
		cmp <(./bin/panini meter --json --verse --dialect=$$d "$$v") <(./bin/panini meter --json --dialect=$$d --verse "$$v") || exit 1; \
	done; ./bin/panini meter --json --verse --dialect=chandasa "$$v" | grep -q '"kind":"vedic-count"'
	@echo "ok   panini regression"

bench: build ## Gates for metre, diagnostics and speed over ../ebooks (one part: BENCH=chandas)
	python3 tools/bench_w3.py $(BENCH)

clean: ## Remove build outputs
	rm -rf bin tmp
