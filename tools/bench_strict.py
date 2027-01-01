#!/usr/bin/env python3
"""Boundary precision without allowances, where the missed cuts sit, and what panini knows of books it never saw.

    tools/bench_strict.py [gold|holdout|dcs ...] [--cand BIN] [--head BIN] [--corpus DIR] [--dcs DIR] [--out DIR]

  gold     the hand-written rows of anvaya_gold.py: both precisions, the missed cuts, and no wrong row
  holdout  the scored books of never_mined_cc0.txt, from which no table, prior or weight is made: tokens without a
           proven parse, cuts shown, tokens that lose their parse, one-letter corruptions accepted. Needs --corpus DIR, the
           track_b_verified_verses directory of the anvaya dataset
  dcs      the two precisions, recall and the missed cuts against the evaluation-only DCS segmentation. Needs --dcs DIR.
           It is counted against once a stage, at its end; nothing is ever chosen by it

Precision is given twice. The historical one takes as wrong the cuts between words that gold lacks (phantom) and those
that restore a vowel of another length (twin). The strict one takes as wrong also the cuts inside a compound that gold
reads as one word (over). Recall is the same for both: a gold cut is found where ours restores the same letters.
"""
import argparse, collections, concurrent.futures, json, os, random, subprocess, sys
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import anvaya_gold
import anvaya_judge as J
import anvaya_residual as R
import bench_anvaya_p0 as P
from bench_common import EBOOKS, FAILED, ROOT, batch, gate, records, words
from bench_lexicon import corrupt

HOLDOUT = ROOT / "tools/never_mined_cc0.txt"
UNKNOWN, NO_PATH, CHANCE = "Unverified (unknown word)", "Unverified (all words known alone, no path)", "Unverified (best path failed chance bar)"
WRONG, WHOLE, WITHHELD = "Confident wrong/incomplete", "Compound shown whole", "Withheld (confident=false)"
BUCKETS = (UNKNOWN, NO_PATH, CHANCE, WRONG, WHOLE, WITHHELD)
SAMPLE = 6000  # words of the holdout that are tried alone and with one letter wrong


# ---- cuts against a gold segmentation --------------------------------------------------------------
def score(rows):
    """Counts over (token, gold pieces, which of them are compound members), and the unverified tokens with cuts that
    were missed: what is known of their words decides the row they stand in (probe)."""
    n, unverified = collections.Counter(), []
    for tok, gold, cpd in rows:
        pieces, stems = R.shown_of(tok)
        c = J.compare(pieces, stems, gold, cpd, tok["read"])
        lost = c["missed"] + c["under"] + c["twin"]
        n["aligned"] += 1
        n["exact"] += J.is_exact(c)
        n["cuts"] += len(pieces) - 1
        n["bad"] += c["phantom"] + c["twin"]
        n["over"] += c["over"]
        n["gold"] += len(gold) - 1
        n["hit"] += len(gold) - 1 - lost
        if not lost:
            continue
        if not tok["verified"]:
            unverified.append((lost, gold, bool(tok["readings"])))
        elif not tok["confident"]:
            _miss(n, WITHHELD, lost)
        else:
            _miss(n, WHOLE, c["under"])
            _miss(n, WRONG, c["missed"] + c["twin"])
    return n, unverified


def _miss(n, bucket, cuts):
    n["missed", bucket] += cuts
    n["tokens", bucket] += cuts > 0


def probe(binary, flags, n, unverified):
    """Puts the cuts missed in unverified tokens into their rows. A word of gold that panini does not verify when it
    stands alone is unknown, a compound member too; only where all are known is the lattice to blame."""
    pieces = sorted({p for _, gold, _ in unverified for p in gold})
    known = {}
    for at in range(0, len(pieces), 1500):
        chunk = pieces[at:at + 1500]
        deva = P.run(binary, "convert", "--from=slp1", "--to=deva", " ".join(chunk)).decode().split()
        assert len(deva) == len(chunk), "convert returned another number of words"
        out = P.run(binary, "batch-analyze", "--no-meter", *flags, data="".join(f"{i}\t{d}\n" for i, d in enumerate(deva)).encode())
        for line in out.decode().splitlines():
            i, _, body = line.partition("\t")
            tokens = json.loads(body)["tokens"]
            known[chunk[int(i)]] = len(tokens) == 1 and tokens[0]["verified"]
    for lost, gold, has_path in unverified:
        _miss(n, UNKNOWN if not all(known.get(p) for p in gold) else CHANCE if has_path else NO_PATH, lost)


def rates(n):
    """Historical precision, strict precision, recall, and F1 by each precision, in per cent."""
    share = lambda a, b: 100 * a / b if b else 0.0
    old, strict, recall = share(n["cuts"] - n["bad"], n["cuts"]), share(n["cuts"] - n["bad"] - n["over"], n["cuts"]), share(n["hit"], n["gold"])
    f1 = lambda p: 2 * p * recall / (p + recall) if p + recall else 0.0
    return old, strict, recall, f1(old), f1(strict)


def report(title, sides):
    print(f"\n### {title}\n")
    print("| | aligned | cuts shown | phantom+twin | over | P | strict P | recall | F1 | strict F1 | exact |\n|---|" + "---:|" * 10)
    for name, n in sides.items():
        old, strict, recall, f1, f1s = rates(n)
        print(f"| {name} | {n['aligned']} | {n['cuts']} | {n['bad']} | {n['over']} | {old:.2f} | {strict:.2f} | {recall:.2f} | {f1:.2f} | {f1s:.2f} | {R.pct(n['exact'], n['aligned'])} |")
    print("\n| Where the missed cut sits | " + " | ".join(f"{s} tokens | {s} cuts | {s} recall points" for s in sides) + " |\n|---|" + "---:|" * (3 * len(sides)))
    for b in BUCKETS:
        print(f"| {b} | " + " | ".join(f"{n['tokens', b]} | {n['missed', b]} | {100 * n['missed', b] / max(n['gold'], 1):.2f}" for n in sides.values()) + " |")
    for n in sides.values():
        assert sum(n["missed", b] for b in BUCKETS) == n["gold"] - n["hit"]


def cmd_gold(sides, out, _args):
    rows = anvaya_gold.GOLD + anvaya_gold.DUET
    data = "".join(f"{i}\t{row[1]}\n" for i, row in enumerate(rows)).encode()
    found = {}
    for name, binary in sides.items():
        want = P.run(binary, "convert", "--to=slp1", " | ".join(row[2] for row in rows)).decode().strip().split(" | ")
        toks = [t[0] for _, t in P.dump(binary, "strict-gold", out[name], data=data)]
        members = [[row[3].startswith("samasa")] * (len(w.split()) - 1) + [False] for row, w in zip(rows, want)]
        n, unverified = score((t, w.split(), m) for t, w, m in zip(toks, want, members))
        probe(binary, [], n, unverified)
        found[name] = n
    report(f"Hand-written gold, {len(rows)} tokens", found)


# ---- the evaluation-only corpus ----------------------------------------------------------------------
def _chapter(job):
    dcs, book, chapter, rows = job
    gold = J.read_dcs(dcs, book, chapter)
    toks = [t for _, ts in rows for t in ts]
    n, unverified = collections.Counter(), []
    if gold:
        judged = []
        for t, run in zip(toks, J.align([t["read"] for t in toks], [w[0] for w in gold])):
            words_of = gold[run[0]:run[0] + run[1]] if run else []
            if J.is_aligned(t["read"], run, [w[0] for w in words_of]):
                judged.append((t, [w[0] for w in words_of], [w[1] for w in words_of]))
        n, unverified = score(judged)
    n["all"] = len(toks)
    return n, unverified


def cmd_dcs(sides, out, args):
    if not args.dcs or not (Path(args.dcs) / "Meghadūta").is_dir():
        gate(False, f"--dcs names no DCS CoNLL-U directory: {args.dcs}")
        return
    total = {name: collections.Counter() for name in sides}
    with concurrent.futures.ProcessPoolExecutor(12) as pool:
        for book in [b for b in P.BOOKS if b in J.CHAPTERS]:
            found = {}
            for name, binary in sides.items():
                chapters = collections.defaultdict(list)
                for rid, toks in P.dump(binary, book, out[name]):
                    chapters[J.CHAPTERS[book][2](rid)].append((rid, toks))
                n, unverified = collections.Counter(), []
                for a, b in pool.map(_chapter, [(args.dcs, book, c, rows) for c, rows in chapters.items()], chunksize=4):
                    n.update(a)
                    unverified += b
                probe(binary, P.flags(book), n, unverified)
                found[name] = n
                total[name].update(n)
            report(f"{book} against DCS", found)
    report("All four texts against DCS", total)


# ---- books that nothing was mined from ----------------------------------------------------------------
def holdout_books():
    """(slug, genre) of the scored books: a twin is barred from the generators, and not scored."""
    rows = [line.split("\t") for line in HOLDOUT.read_text("utf-8").splitlines() if line and not line.startswith("#")]
    return [(slug, genre) for slug, genre in rows if not genre.startswith("twin of ")]


def _verses(corpus, slug):
    path = next(p for split in ("val", "test", "train") if (p := corpus / split / f"{slug}.jsonl").is_file())
    return [(r["id"], " ".join(r["verse"].split())) for r in map(json.loads, path.open(encoding="utf-8"))]


def _count_book(dumps):
    """One book as each binary reads it. `lost`, `gained`: tokens with a parse on the first side alone and on the last
    side alone; `moved`: tokens that both divide with confidence, and not alike."""
    first, last = (dumps[k] for k in (list(dumps)[0], list(dumps)[-1]))
    found = {name: collections.Counter() for name in dumps}
    for name, toks in dumps.items():
        n = found[name]
        for t in toks:
            n["tokens"] += 1
            n["unverified"] += not t["verified"]
            n["withheld"] += t["verified"] and not t["confident"]
            n["cuts"] += len(R.shown_of(t)[0]) - 1
    n = found[list(dumps)[-1]]
    for a, b in zip(first, last):
        assert a["surface"] == b["surface"]
        n["lost"] += a["verified"] and not b["verified"]
        n["gained"] += b["verified"] and not a["verified"]
        n["moved"] += a["confident"] and b["confident"] and R.shown_of(a)[0] != R.shown_of(b)[0]
    return found


def cmd_holdout(sides, out, args):
    corpus = Path(args.corpus) if args.corpus else None
    if not corpus or not corpus.is_dir():
        print("  skipped: no --corpus DIR")
        return
    total, genres, texts, rows = {n: collections.Counter() for n in sides}, collections.defaultdict(dict), [], []
    for slug, genre in holdout_books():
        verses = _verses(corpus, slug)
        texts += [text for _, text in verses]
        if genre.startswith("veda"):
            P.VEDIC[slug] = ["--dialect=chandasa"]
        data = "".join(f"{i}\t{text}\n" for i, text in verses).encode()
        dumps = {name: [t for _, ts in P.dump(binary, slug, out[name], data=data) for t in ts] for name, binary in sides.items()}
        found = _count_book(dumps)
        rows.append((slug, genre, found))
        for name, n in found.items():
            total[name].update(n)
            genres[genre.split(",")[0]].setdefault(name, collections.Counter()).update(n)
    rate = lambda n: f"{100 * n['unverified'] / n['tokens']:.2f}"
    print("\n| Book | tokens | " + " | ".join(f"{s} unverified % | {s} cuts" for s in sides) + " | parse lost | gained | moved |\n|---|" + "---:|" * (2 * len(sides) + 4))
    rows += [("**" + g + "**", "", found) for g, found in genres.items()] + [("**all**", "", total)]
    for slug, _, found in rows:
        last = found[list(found)[-1]]
        print(f"| {slug} | {last['tokens']} | " + " | ".join(f"{rate(n)} | {n['cuts']}" for n in found.values()) + f" | {last['lost']} | {last['gained']} | {last['moved']} |")
    # Its own words with one letter changed, where no text at hand has the outcome as a word.
    rng = random.Random(20261224)
    own = {w for text in texts for w in words(text)}
    attested = own | {w for p in EBOOKS.glob("*/sources/originals.json") for r in records(p.parent.parent.name, True) for w in words(r["original"])}
    types = rng.sample(pool := sorted(w for w in own if len(w) > 3), min(SAMPLE, len(pool)))
    bad = [c for w in types if (c := corrupt(rng, w)) and c not in attested]
    accepted = lambda binary, xs: 100 * sum(x["verified_words"] > 0 and x["errors"] == 0 for x in batch(binary, xs, "--no-meter")) / len(xs)
    ratios = []
    print(f"\n| {len(types)} words alone, {len(bad)} corruptions | accepted % | corruptions accepted % | ratio |\n|---|---:|---:|---:|")
    for name, binary in sides.items():
        a, b = accepted(binary, types), accepted(binary, bad)
        ratios.append((a / b, b))
        print(f"| {name} | {a:.2f} | {b:.2f} | {a / b:.2f} |")
    before, after = total[list(sides)[0]], total[list(sides)[-1]]
    gate(after["unverified"] <= before["unverified"], f"unverified tokens {before['unverified']} -> {after['unverified']}")
    gate(ratios[-1][0] >= ratios[0][0] and ratios[-1][1] <= ratios[0][1] + 0.5, f"corruptions accepted {ratios[0][1]:.2f}% -> {ratios[-1][1]:.2f}%, words per corruption {ratios[0][0]:.2f} -> {ratios[-1][0]:.2f}")


COMMANDS = {"gold": cmd_gold, "holdout": cmd_holdout, "dcs": cmd_dcs}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", nargs="+", choices=COMMANDS, metavar="part", help=", ".join(COMMANDS))
    ap.add_argument("--cand", default=str(ROOT / "bin/panini"), help="candidate binary (default bin/panini)")
    ap.add_argument("--head", help="baseline binary: without it the candidate stands alone")
    ap.add_argument("--corpus", help="track_b_verified_verses of the anvaya dataset")
    ap.add_argument("--dcs", help="the evaluation-only DCS CoNLL-U directory (.../dcs/data/conllu/files)")
    ap.add_argument("--out", default=str(Path(os.environ.get("TMPDIR", Path.home() / "temp")) / "panini-strict"))
    args = ap.parse_args()
    if Path(args.out).resolve().is_relative_to(ROOT):
        ap.error("--out must be outside the repository")
    sides = ({"before": args.head} if args.head else {}) | {"after": args.cand}
    out = {name: Path(args.out) / name for name in sides}
    for d in out.values():
        d.mkdir(parents=True, exist_ok=True)
    for name in args.what:
        print(f"== {name}", flush=True)
        COMMANDS[name](sides, out, args)
    print(f"{len(FAILED)} gate(s) failed" if FAILED else "all gates ok")
    return 1 if FAILED else 0


if __name__ == "__main__":
    sys.exit(main())
