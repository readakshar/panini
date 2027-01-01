"""Lexicon part of tools/bench_w3.py: verified words, refusal of one-letter corruptions, provenance of the tables,
and what the corpus stems are worth to a book they were not mined from (leave one book out)."""
import json, os, random, re, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import gen_corpus_stems as gen
import gotables
from bench_common import EBOOKS, ROOT, SIX, batch, gate, records, text_of, words
from bench_ocr import check_ocr

# Verified words in per cent: what a book must reach, and what we aim for.
FLOOR = {"chandomanjari": (52, 58), "vrittaratnakara": (46, 54), "ritusamhara": (51, 56),
         "panchadashi": (69, 75), "gheranda-samhita": (72, 78), "shiva-samhita": (76, 82)}
RIGVEDA_FLOOR = 72.3

PAIRS = [p.split(">") for p in ("ब>व व>ब घ>ध ध>घ भ>म म>भ प>ष ष>प य>थ थ>य ड>ङ ट>ढ स>म न>त त>न ि>ी ी>ि ु>ू ू>ु े>ै ो>ौ "
                                "ा>ो र>स ज>ञ क>फ ल>त च>ज द>ढ ग>म").split()]

# Hindi words with no Sanskrit homograph (kA, ke, ko, hotA, kara and para are Sanskrit too).
HINDI = """hEM hE meM mEM Ora yaha vaha nahIM kiyA karanA huA huI hue AKira jAnA kahA gayA gaI raha rahA rahI rahe apanA apanI apane
unakA unakI unake isakA isakI isake usakA usakI usake usane isane jisakA jisane kisI koI kuCa bahuta lekina yahAM vahAM kahAM
jahAM hUM TA TI hotI hote honA karatA karate karane diyA liyA lekara Upara nIce bAhara BItara cAhie""".split()
JUNK = """devat satas svat paramArTat kftArTat kAryat Bavetta mavasTA sAna puma puMsa svardfSa sanniDa jara kriya dvayu kevalI
Batana pracodaya""".split()
GOOD = """Sezas SrutI devatA dvezas saMbudDi saMjYA saYjYA sahasAna sahasvat samarTa samat sambudDi vasaMta vasanta""".split()
TABLES = "stems corpus_stems kosha_members aniw whole_words ocr_stems ocr_priors legacy_stems epic_stems extra_members metre_stems avyaya avyaya_gana sarvanama dhatu dhatu_gana dhatu_stems".split()


def corrupt(rng, word):
    options = [(i, b) for i, c in enumerate(word) for a, b in PAIRS if c == a]
    if not options:
        return None
    i, b = rng.choice(options)
    return word[:i] + b + word[i + 1:]


def samples():
    """Per book: its lines, its words, and one-letter corruptions of them that are no word of the six books."""
    rng = random.Random(20261222)
    attested = {w for b in SIX for r in records(b, True) for w in words(r["original"])}
    out = {}
    for book in SIX:
        lines = [text_of(r) for r in records(book, True)]
        types = sorted({w for line in lines for w in words(line) if len(w) > 3})
        types = rng.sample(types, min(3000, len(types)))
        out[book] = (lines, types, [c for w in types if (c := corrupt(rng, w)) and c not in attested])
    return out


def measure(binary, sample, *extra):
    """Verified words, words accepted alone, corruptions accepted: per cent."""
    accepted = lambda xs: 100 * sum(x["verified_words"] > 0 and x["errors"] == 0 for x in xs) / len(xs)
    lines, types, bad = (batch(binary, xs, "--no-meter", *extra) for xs in sample)
    return verified(lines), accepted(types), accepted(bad)


def verified(res):
    return 100 * sum(x["verified_words"] for x in res) / sum(x["words"] for x in res)


def show(book, row):
    return f"{book:17} verified {row[0]:.1f}%  clean {row[1]:.1f}%  corrupt {row[2]:.2f}%  clean/corrupt {row[1] / row[2]:.2f}"


# ---- the tables ----------------------------------------------------------------------------------
def tables():
    found = {}
    for name in TABLES:
        path = ROOT / f"lexicon/{name}.go"
        source = path.read_text("utf-8")
        for table in gotables.table_names(source):
            snake = re.sub(r"(?<=[a-z0-9])(?=[A-Z])", "_", table).upper()
            snake = "_" + snake if table[0].islower() else snake
            found[snake] = [w for row in gotables.table(path, snake) for w in row.split()]
    return found


def check_tables():
    found = tables()
    entries = {(t, w) for t, ws in found.items() for w in ws}
    hindi = sorted(e for e in entries if e[1] in set(HINDI) or re.search("(oM|eM|IM)$", e[1]))
    gate(not hindi, f"Hindi words and -oM/-eM/-IM in {len(found)} tables: {len(hindi)} = 0 {hindi[:10]}")
    corpus = set(found["CORPUS_STEMS"])
    gate(not corpus & set(JUNK), f"known junk stems {sorted(corpus & set(JUNK))} = []")
    gate(corpus >= set(GOOD), f"known good stems missing {sorted(set(GOOD) - corpus)} = []")

    scope = json.loads((EBOOKS / "cc0-scope.json").read_text("utf-8"))
    sanskrit = sorted(b for b in scope["included"] if records(b, True))
    corpus_words, books, _ = gen.corpus_words(EBOOKS)
    gate(books == sanskrit, f"books read = the Sanskrit ones of `included` in cc0-scope.json: {len(books)} ({', '.join(books)})")
    sources = [p.read_text("utf-8") for name in ("gen_*.py", "ocr_*.py", "veda_*.py") for p in (ROOT / "tools").glob(name)]
    gate(not any("NOT-FOR" in s or "eval-only" in s for s in sources), "no generator names the evaluation-only corpora")
    printed = {w for b in books for r in records(b, True) for w in gen.to_slp1(r["original"]).split()}
    loose = [w for t in ("CORE_STEMS", "CORE_WORDS") for w in found[t] if w not in printed and gen.class_nasals(w) not in corpus_words]
    gate(not loose, f"stems.go entries that no included book has {len(loose)} = 0 {loose[:10]}")
    with tempfile.NamedTemporaryFile(suffix=".go") as again:
        shipped = ROOT / "lexicon/corpus_stems.go"
        subprocess.run([sys.executable, "-I", ROOT / "tools/gen_corpus_stems.py", EBOOKS, again.name, "--base", shipped], check=True, capture_output=True)
        gate(Path(again.name).read_bytes() == shipped.read_bytes(), "corpus_stems.go is what the generator gives for the current scope")
    check_priors(scope, books, corpus_words)
    metre = subprocess.run([sys.executable, "-I", ROOT / "tools/gen_metre_stems.py", "--check"], capture_output=True, text=True)
    gate(metre.returncode == 0, "metre_stems.go is up to date with the metre catalog" + metre.stderr)


# Runs a generator with every file it opens for reading written to stderr, one "OPENED path" a line.
TRACED = """
import runpy, sys
def hook(event, args):
    if event == "open" and isinstance(args[0], str) and (args[1] is None or "r" in str(args[1])):
        print("OPENED", args[0], file=sys.stderr)
sys.addaudithook(hook)
sys.argv = sys.argv[1:]
runpy.run_path(sys.argv[0], run_name="__main__")
"""


def check_priors(scope, books, corpus_words):
    """priors.go is what its generator gives; the generator opens no book outside `included` and no legacy table; and
    every word it lists is one the included books print, or a stem of an attested table of which they print a form."""
    shipped = ROOT / "lexicon/priors.go"
    with tempfile.NamedTemporaryFile(suffix=".go") as again:
        run = subprocess.run([sys.executable, "-I", "-c", TRACED, ROOT / "tools/gen_priors.py", EBOOKS, again.name], check=True, capture_output=True, text=True)
        gate(Path(again.name).read_bytes() == shipped.read_bytes(), "priors.go is what the generator gives for the current scope")
        subprocess.run([sys.executable, "-I", ROOT / "tools/gen_priors.py", EBOOKS, again.name, "--legacy"], check=True, capture_output=True)
        gate(Path(again.name).read_bytes() == (ROOT / "lexicon/legacy_priors.go").read_bytes(), "legacy_priors.go is what the generator gives with --legacy")
    text = shipped.read_text("utf-8")
    gate(text.startswith("// Code generated by tools/gen_priors.py; DO NOT EDIT."), "priors.go is marked as generated")
    opened = [Path(line[7:]).resolve() for line in run.stderr.splitlines() if line.startswith("OPENED ")]
    legacy = sorted({p.name for p in opened if p.name.startswith("legacy_")})
    gate(any(p.name == "stems.go" for p in opened) and not legacy, f"gen_priors.py opens no legacy table for priors.go {legacy}")
    table = lambda path, name: [w for row in gen.go_table(path, name) for w in row.split()]
    names = gotables.table_names(text)
    gate(names == ["PadaWords", "TableStems", "FusedWords"], f"the word tables of priors.go are {names}")
    printed = {w[:-1] + "m" if w.endswith("M") and len(w) > 1 else w for w in corpus_words}
    words = table("priors.go", "PADA_WORDS") + table("priors.go", "FUSED_WORDS")
    unprinted = sorted(w for w in words if w not in printed)
    gate(len(words) > 9000 and not unprinted, f"words of priors.go that no included book prints: {len(unprinted)} of {len(words)} = 0 {unprinted[:10]}")
    stems = table("priors.go", "TABLE_STEMS")
    attested = set(table("stems.go", "CORE_STEMS")) | set(table("epic_stems.go", "EPIC_STEMS"))
    inflected = {owner for form, owners in gen.declined_forms({gen.class_nasals(s) for s in stems}).items() if form in printed for owner in owners}
    loose = sorted(s for s in stems if s not in attested or gen.class_nasals(s) not in inflected)
    gate(len(stems) > 1000 and not loose, f"table stems of priors.go outside the attested tables or with no printed form: {len(loose)} of {len(stems)} = 0 {loose[:10]}")
    quarantined = set(table("legacy_priors.go", "LEGACY_FUSED_WORDS")) | set(table("legacy_priors.go", "LEGACY_TABLE_STEMS"))
    leaked = sorted(quarantined & (set(words) - printed | set(stems)))
    gate("juhomyasO" in quarantined and not leaked, f"entries of legacy_priors.go in priors.go: {len(leaked)} = 0 {leaked[:10]}")
    inside = [p.relative_to(EBOOKS.resolve()).parts for p in opened if p.is_relative_to(EBOOKS.resolve())]
    barred = set(scope["excluded"]) | set(scope["pending_audit"].get("books", []))
    stray = sorted({"/".join(parts) for parts in inside if parts != ("cc0-scope.json",) and (parts[0] not in scope["included"] or parts[0] in barred)})
    gate(len(inside) > len(books) and not stray, f"gen_priors.py opens the scope file and `included` books only: {len(inside)} files, stray {stray[:5]}")
    outside = sorted({str(p) for p in opened if "NOT-FOR" in str(p) or "eval-only" in str(p) or "/nas/" in str(p)})
    gate(not outside, f"gen_priors.py opens no evaluation-only corpus {outside[:5]}")


# ---- leave one book out ----------------------------------------------------------------------------
def held_out(book, sample, home):
    """The numbers of `book` with corpus stems, from an empty table, and priors mined from the other books only."""
    tree = home / book
    shutil.copytree(ROOT, tree, ignore=shutil.ignore_patterns(".git", "bin", "tmp", "tools", "*.md"))
    empty = home / f"{book}.go"
    empty.write_text('package lexicon\n\nvar CorpusStems = [1]string{\n\t"",\n}\n\nvar ObliqueStems = [1]string{\n\t"",\n}\n')
    run = lambda *cmd: subprocess.run(cmd, cwd=tree, check=True, capture_output=True, text=True)
    run(sys.executable, "-I", ROOT / "tools/gen_corpus_stems.py", EBOOKS, tree / "lexicon/corpus_stems.go", "--without", book, "--base", empty)
    for out, legacy in (("priors.go", ()), ("legacy_priors.go", ("--legacy",))):
        run(sys.executable, "-I", ROOT / "tools/gen_priors.py", EBOOKS, tree / "lexicon" / out, "--without", book, "--lexicon", tree / "lexicon", *legacy)
    run("go", "build", "-o", home / f"{book}.bin", "./cmd/panini")
    return measure(home / f"{book}.bin", sample)


def cmd_lexicon(cand, head):
    check_tables()
    check_ocr(cand, TRACED)
    sample = samples()
    rigveda = [text_of(r) for r in records("rigveda")]
    vedic = lambda b: verified(batch(b, rigveda, "--no-meter", "--shakha=rigveda", dialect="chandasa"))
    with ThreadPoolExecutor(6) as pool, tempfile.TemporaryDirectory(dir=os.environ.get("TMPDIR", Path.home() / "temp")) as tmp:
        old, new, strict = ({b: pool.submit(measure, binary, sample[b], *extra) for b in SIX}
                            for binary, extra in ((head, ()), (cand, ()), (cand, ("--strict-provenance",))))
        rv = [pool.submit(vedic, b) for b in (head, cand)]
        loo = {b: pool.submit(held_out, b, sample[b], Path(tmp)) for b in SIX}
        for book in SIX:
            h, c = old[book].result(), new[book].result()
            floor, stretch = FLOOR[book]
            ok = c[0] >= floor and c[2] <= h[2] + 0.5 and c[1] / c[2] >= h[1] / h[2]
            gate(ok, f"{show(book, c)}  | baseline {h[0]:.1f} {h[1]:.1f} {h[2]:.2f} {h[1] / h[2]:.2f}  floor {floor}, "
                     f"stretch {stretch}{' reached' if c[0] >= stretch else ''}")
        h, c = (r.result() for r in rv)
        gate(c >= RIGVEDA_FLOOR, f"rigveda verified {h:.2f} -> {c:.2f}% >= {RIGVEDA_FLOOR}%")
        print("  --strict-provenance (no legacy_stems.go):")
        for book in SIX:
            print("      ", show(book, strict[book].result()))
        print("  leave one book out (its words not used for corpus_stems.go or priors.go; the hand-written\n  tables are the same, and so are those of the OCR corpus, which has editions of some of these books):")
        for book in SIX:
            print("      ", show(book, loo[book].result()))
