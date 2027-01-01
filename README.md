# Panini

A fast, zero-dependency, dialect-layered Sanskrit grammar, *sandhi*, *chandas*, and Vedic Prātiśākhya compiler and OCR verifier written in pure **Go** (standard library only, no cgo), with an embedded 3.1 MB int8 neural fallback model for rare and unattested compounds.

Built by [ReadAkshar](https://readakshar.com) and powering [Sanskrit X-Ray](https://readakshar.com/learn/xray), [ReadAkshar Word & Dhātu Pages](https://readakshar.com/learn/word), and the [ReadAkshar Hugging Face Space](https://huggingface.co/spaces/readakshar/sanskrit-xray).

## Install

Requires **Go 1.26+**. Zero external Go dependencies.

```bash
# Install the panini CLI
go install github.com/readakshar/panini/cmd/panini@latest

# Or add as a Go library
go get github.com/readakshar/panini@latest
```

## What Panini Does

1. **Standalone Sanskrit linguistic compiler & library (`github.com/readakshar/panini/...`):**
   - 48-phoneme `Varna` inventory, 14 Śivasūtras, and single-instruction `uint64` *pratyāhāra* bitsets (`ac`, `hal`, `ik`, `yaṇ`, `jaś`, `khar`).
   - Forward Aṣṭādhyāyī *ac* / *hal* / *visarga* sandhi (`6.1.77` to `8.4.60`) and k-best Viterbi *padaccheda* (compound and sandhi splitting) backed by CC0-attested lexicons, an int8 calibrated reranker, and an embedded 3.1 MB int8 neural proposer (`neural.Embedded()`, opt-out via `--no-neural` or `PANINI_NO_NEURAL=1`).
   - *Chandas* (metre) scanner after the *Chandomañjarī* and *Vṛttaratnākara*: 144 *samavṛtta*s by *gaṇa* formula with *yati*, *ardhasama*, *viṣama*, *upajāti*, *daṇḍaka*, *āryā* / *vaitālīya* *mātrā* families, *śloka*, and Vedic syllable counts.
   - Lossless NFC Devanagari, IAST, and SLP1 conversion preserving Vedic accents (*udātta*, *anudātta*, *svarita*).
2. **Neuro-symbolic OCR verifier & tie-breaker:**
   - Pairs with neural OCR ensembles (such as [Akshar OCR](https://huggingface.co/readakshar)) to catch illegal Devanagari orthography, stacked Vedic accent loops, *padānta* violations, *sandhi* clashes, and broken metre, resolving disagreements deterministically on CPU.

## Layered Dialect Architecture

Core Classical Pāṇini stays strictly pure while Vedic, Epic/Purāṇic, and 19th-century print conventions are modeled as explicit opt-in layers:

| Layer | Flag | Scope | Diagnostic Behavior |
| --- | --- | --- | --- |
| **Layer 0** | `--dialect=laukika` | Strict Classical Pāṇini (Aṣṭādhyāyī + Vārttikas) | Vedic/Epic deviations emit `ERROR` |
| **Layer 1** | `--dialect=chandasa --shakha=rigveda\|yajurveda\|samaveda` | Vedic *chandasi* rules + Śākhā Prātiśākhyas | Vedic `-āsaḥ`/`-ebhiḥ` & śākhā *svara* pass; illegal accent stacks emit `ERROR` |
| **Layer 2** | `--dialect=arsa` | Epic & Purāṇic Sanskrit (Gītā, Mahābhārata, Bhāgavatam) | Known *ārṣa* licenses emit `WARNING`; OCR corruptions emit `ERROR` |
| **Layer 3** | default (`--strict-19c` disables) | 19th-century print orthography (e.g. *repha* doubling `धर्म्म`) | Tolerated as `INFO` unless `--strict-19c` is passed |

## Quick CLI Usage

```bash
# Analyze a verse with padaccheda (word splitting), transliteration, and embedded neural fallback
panini analyze "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः"

# Scan Classical or Vedic metre (--verse names a single pada; --json returns ganas, yati, and licences)
panini meter --verse --json "कश्चित्कान्ताविरहगुरुणा स्वाधिकारात्प्रमत्तः"

# Verify a Vedic verse with Rigveda Pratisakhya + Gayatri metre check
panini check --dialect=chandasa --shakha=rigveda --json \
  "अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् । होता॑रं रत्न॒धात॑मम् ॥"

# Apply forward sandhi or propose inverse padaccheda splits
panini sandhi "इति" "आदि"
panini split "इत्यादि"

# Lossless Devanagari <-> IAST <-> SLP1 conversion (preserves Vedic accents)
panini convert --to=iast "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः"
panini convert --to=slp1 "धर्मक्षेत्रे कुरुक्षेत्रे"

# Stream thousands of verses in one process (id\ttext on stdin -> JSONL on stdout)
panini batch --dialect=arsa --no-meter < corpus.tsv
panini batch-analyze < corpus.tsv

# Disable the embedded neural proposer or reranker for strictly symbolic lattice output
panini analyze --no-neural --no-rerank "वागर्थाविव संपृक्तौ"

# Break ties across multiple OCR model candidates
panini tiebreak --dialect=chandasa --shakha=rigveda --json \
  "<candidate_A>" "<candidate_B>" "<candidate_C>"
```

## Package Layout

- `phonetics/`: 48-phoneme `Varna` inventory, 14 Śivasūtras + `uint64` *pratyāhāra* bitsets, *sthāna*/*savarṇa*/*guṇa*/*vṛddhi*, and NFC Devanagari/IAST/SLP1 codecs.
- `sandhi/`: Forward Aṣṭādhyāyī *ac*/*hal*/*visarga* sandhi, inverse *padaccheda* splitter, and Vedic Prātiśākhya legality checks.
- `chandas/`: Syllable-weight (*laghu*/*guru*) scanner and classical/Vedic metre analyzer.
- `lexicon/`: Compact SLP1 Dhātupāṭha, Avyaya, Upasarga, Sarvanāma, Subanta/Tiṅanta/Kṛt/Vedic tables, corpus priors, and typed morphological readings.
- `lattice/`: K-best Viterbi decoder over typed states, lexical blocking, and margin verdicts.
- `grammar/`: Layered dialect compiler (`laukika`, `chandasa`, `arsa`, 19th-century print).
- `verify/`: Plausibility scorer, JSON diagnostics serializer, *padaccheda* analyzer, and multi-model OCR tie-breaker.
- `seqenc/`, `neural/`: Pure-Go inference kernel and embedded 3.1 MB int8 neural proposer (`neural.Embedded()`, SHA-256 verified on load).
- `rerank/`, `choice/`, `train/`: Int8 calibrated reranker between close lattice readings and standalone trainer (`cmd/panini-train`).
- `cmd/panini/`: Native CLI (`check`, `batch`, `meter`, `sandhi`, `split`, `parse`, `analyze`, `batch-analyze`, `tokenize`, `convert`, `tiebreak`).

## Using as a Go Library

A `*lexicon.Lexicon` (and its scratch buffers) is not safe for concurrent use: load one per goroutine. Obtain option structs from their constructors (`grammar.DefaultConfig()`, `neural.DefaultOptions()`); zero values are not the defaults. `neural.Embedded()` returns a process-wide cached, read-only `*neural.Model` safe for concurrent inference.

## Build & Test

```bash
make regression   # fmt-check, vet, dependency audit, unit tests, build, CLI smoke checks
make harden       # fmt-check, sizes, vet, dependency audit, race detector tests
make test         # run all package unit tests
make build        # build native binary to bin/panini
```

## Related Projects

- [bhasha](https://github.com/readakshar/bhasha): Pure-Go companion compiler for Awadhi, Braj Bhāṣā, Hindi, and Hinglish.
- [readakshar/mcp](https://github.com/readakshar/mcp): Connect Claude, Cursor, Windsurf, and OpenAI agents to the ReadAkshar classical library via MCP (`https://readakshar.com/mcp`).
- [ReadAkshar on Hugging Face](https://huggingface.co/readakshar): Open OCR models and interactive Sanskrit X-Ray demo.

## License

Licensed under the **Apache License, Version 2.0**. See [LICENSE](LICENSE).
