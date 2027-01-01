"""The gates of ocr_stems.go, ocr_priors.go and veda_words.go, for the lexicon part of tools/bench_w3.py.

The scans are in no repository: PANINI_OCR names the directory they were read from (track_b_verified_verses/train of the
anvaya dataset). Without it the tables are checked against themselves and the lists alone, and not generated again.
"""
import os, re, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import gen_corpus_stems as gen
import ocr_corpus
from bench_common import EBOOKS, ROOT, gate

OCR_DIR = os.environ.get("PANINI_OCR")
MAX_BYTES = 900_000
HOLDOUT = ROOT / "tools/never_mined_cc0.txt"
JOBS = [("gen_corpus_stems.py", "ocr_stems", 200), ("gen_priors.py", "ocr_priors", 200), ("gen_veda.py", "veda_words", 20)]  # and the scans it reads at least


def check_ocr(cand, traced):
    """`traced`: a program that runs a generator and writes the name of every file it opens to stderr."""
    tables = {name: ROOT / f"lexicon/{name}.go" for name in ("ocr_stems", "ocr_priors")}
    stems = [w for row in gen.go_table(tables["ocr_stems"], "OCR_STEMS") for w in row.split()]
    listed = {w for t, n in (("corpus_stems", "CORPUS_STEMS"), ("corpus_stems", "OBLIQUE_STEMS"), ("extra_members", "EXTRA_MEMBERS")) for row in gen.go_table(f"{t}.go", n) for w in row.split()}
    again = sorted(set(stems) & listed)
    gate(len(stems) > 2500 and len(set(stems)) == len(stems) and not again, f"{len(stems)} stems of ocr_stems.go, of them in another stem table {len(again)} = 0 {again[:10]}")
    words = [w for n in ("OCR_PADA_WORDS", "OCR_SHORT_WORDS") for row in gen.go_table(tables["ocr_priors"], n) for w in row.split()]
    double = sorted(set(words) & {w for row in gen.go_table("priors.go", "PADA_WORDS") for w in row.split()})
    gate(len(words) > 10000 and not double, f"{len(words)} words of ocr_priors.go, of them in priors.go {len(double)} = 0 {double[:10]}")
    barred = ocr_corpus.excluded(HOLDOUT)
    rows = {line.split("\t")[0] for line in ocr_corpus.BOOKS.read_text("utf-8").splitlines() if line and not line.startswith("#")}
    gate(len(barred) == 23 and not barred & rows, f"books of {HOLDOUT.name} in {ocr_corpus.BOOKS.name}: {len(barred & rows)} = 0")
    big = {name: path.stat().st_size for name, path in tables.items() if path.stat().st_size > MAX_BYTES}
    gate(not big, f"tables over {MAX_BYTES} bytes: {big}")
    if not OCR_DIR:
        print("  skipped: PANINI_OCR names no OCR corpus, and its tables are not generated again")
        return
    with ThreadPoolExecutor(len(JOBS)) as pool:
        for found in pool.map(lambda job: _again(cand, traced, *job), JOBS):
            tool, path, same, opened, least = found
            gate(same, f"{path.name} is what {tool} gives")
            held = sorted(p.name for p in opened if p.stem in barred)
            scans = sum(p.suffix == ".jsonl" for p in opened)
            stray = sorted(str(p) for p in opened if "NOT-FOR" in str(p) or "eval-only" in str(p))
            gate(scans > least and not held and not stray, f"{tool} opens {scans} scans of the OCR corpus, held-out books {held} and evaluation-only files {stray}")


def _again(cand, traced, tool, table, least):
    shipped = ROOT / f"lexicon/{table}.go"
    with tempfile.NamedTemporaryFile(suffix=".go") as out:
        args = [OCR_DIR, out.name] if tool == "gen_veda.py" else [out.name, "--ocr-dir", OCR_DIR, "--panini", cand]
        run = subprocess.run([sys.executable, "-I", "-c", traced, ROOT / "tools" / tool, EBOOKS, *args],
                             check=True, capture_output=True, text=True)
        opened = [Path(name) for name in re.findall(r"^OPENED (.*)$", run.stderr, re.M)]
        return tool, shipped, Path(out.name).read_bytes() == shipped.read_bytes(), opened, least
