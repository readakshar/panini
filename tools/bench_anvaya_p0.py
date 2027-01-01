#!/usr/bin/env python3
"""Phase 0 of the embedded-model plan (anvaya): when the lattice is wrong or abstains, how often is the right division
of the token among the readings it kept? Measures; changes nothing.

    tools/bench_anvaya_p0.py [identity|books|gold|floors|dcs ...] [--cand BIN] [--head BIN|--base REF] [--dcs DIR] [--out DIR] [--open-floors] [--changes]

  identity  what the other commands print is byte for byte what the baseline prints, and `candidates` carries the
            verdict and the parts of `analyze`
  books     per book: tokens with two or more readings within 60 and 100 tenths of a nat, and what the withheld and
            the unverified tokens have to choose from
  gold      the hand-written rows of anvaya_gold.py: where the gold division stands among the readings
  floors    the same with and without --open-floors: which of the tokens whose gold reading was absent although
            panini knows every word of it now have it, at what rank, and at what cost in precision and time
  dcs       the same against the evaluation-only DCS segmentation, with the four-row go/no-go table. Needs
            --dcs DIR (.../dcs/data/conllu/files). The corpus is counted against, never used to tune anything.

Dumps, examples and summary.json go under --out (default $TMPDIR or ~/temp, never this repository).
"""
import argparse, collections, concurrent.futures, json, os, subprocess, sys, time
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import anvaya_gold
import anvaya_judge as J
import anvaya_residual as R
import anvaya_types as T
from bench_common import EBOOKS, FAILED, ROOT, gate, records, text_of

BOOKS = ["bhagavad-gita", "kumarasambhava", "rigveda", "panchadashi", "meghaduta"]
VEDIC = {"rigveda": ["--dialect=chandasa", "--shakha=rigveda"]}
BANDS = (60, 100)
SUMMARY = {}
OPEN = ["--open-floors"]
EXTRA = []  # further flags of batch-candidates, for every part that reads it
CHANGES = []  # not empty with --changes


def flags(book):
    return VEDIC.get(book, ["--dialect=laukika"])


def run(binary, *args, data=None):
    return subprocess.run([binary, *args], input=data, capture_output=True, check=True).stdout


def payload(book):
    return "".join(f"{r.get('id', i)}\t{text_of(r)}\n" for i, r in enumerate(records(book, sanskrit_only=True))).encode()


def dump(binary, book, out, kept="16", data=None, extra=None):
    """Every reading of every token of `book`: [(record id, tokens)], kept under `out` for inspection."""
    extra = EXTRA if extra is None else extra
    limit = "16" if kept == "parse" else kept
    raw = run(binary, "batch-candidates", *flags(book), "--band=9999", f"--max={limit}", f"--kept={kept}", *extra, data=data or payload(book))
    (out / f"{book}.k{kept}{'.open' if extra else ''}.jsonl").write_bytes(raw)
    rows = [line.split("\t", 1) for line in raw.decode().splitlines()]
    return [(rid, json.loads(js)["tokens"]) for rid, js in rows]


# ---- nothing else changed ------------------------------------------------------------------------
UNDIVIDED = ("meter", "split", "romanize")  # commands that no change of the lattice may touch


def cmd_identity(cand, head, out, _dcs):
    same, size, changed = True, 0, collections.Counter()

    def compare(command, a, b):
        nonlocal same, size
        size += len(a)
        if a != b and CHANGES and command not in UNDIVIDED and a.count(b"\n") == b.count(b"\n"):
            changed[command] += sum(x != y for x, y in zip(a.splitlines(), b.splitlines()))
        else:
            same = same and a == b

    for path in sorted(EBOOKS.glob("*/sources/originals.json")):
        book = path.parent.parent.name
        if not records(book, sanskrit_only=True):
            continue
        data = payload(book)
        for command in ("batch-analyze", "batch", "batch-tokenize"):
            a, b = (run(x, command, *([] if command == "batch-tokenize" else flags(book)), data=data) for x in (head, cand))
            compare(command, a, b)
    words = [row[1] for row in anvaya_gold.GOLD + anvaya_gold.DUET] + ["देवार्थेन्द्र", "तपस्यसि", "नमस्यन्तश्च"]
    for command in ("parse", "analyze", "check", "tokenize", "meter", "split", "romanize"):
        for extra in ([], ["--dialect=chandasa"]):
            for text in (words if command != "split" else words[:20]) + [" ".join(words[:12])]:
                a, b = (subprocess.run([x, command, *(extra if command not in ("split", "romanize") else []), text], capture_output=True) for x in (head, cand))
                compare(command, a.stdout, b.stdout)
                same = same and (a.returncode == b.returncode or bool(CHANGES and command not in UNDIVIDED))
    if CHANGES:
        gate(same, f"{', '.join(UNDIVIDED)} print what the baseline prints, the others as many lines: {size:,} bytes; lines changed: {dict(changed)}")
    else:
        gate(same, f"analyze, check, parse, tokenize, meter and the batch commands print what the baseline prints: {size:,} bytes compared")
    SUMMARY["identity_bytes"] = size
    for book in BOOKS:
        analyzed = [json.loads(line.split("\t", 1)[1])["tokens"] for line in run(cand, "batch-analyze", *flags(book), data=payload(book)).decode().splitlines()]
        wide, narrow = dump(cand, book, out, extra=[]), dump(cand, book, out, "parse", extra=[])
        verdict = shown = width = n = 0
        for a, (_, w), (_, p) in zip(analyzed, wide, narrow):
            for x, y, z in zip(a, w, p):
                n += 1
                verdict += (x["surface"], x["verified"], x["confident"], x["parts"]) != (y["surface"], y["verified"], y["confident"], y["parts"])
                first = y["readings"][0] if y["readings"] else None
                shown += bool(y["confident"] and not y.get("reranked") and first and len(first["shown"]) > 1 and first["shown_deva"] != y["parts"])
                # A wider decode keeps the readings of the narrower one, at the same costs and in the same order.
                head_of = [(r["cost"], r["shown"]) for r in y["readings"][:len(z["readings"])]]
                width += bool(z["found"] < z["kept"] and head_of != [(r["cost"], r["shown"]) for r in z["readings"]])
                width += bool(y["readings"][:1] and z["readings"][:1] and y["readings"][0]["cost"] != z["readings"][0]["cost"])
        gate(verdict == 0, f"{book}: `candidates` gives the verdict and the parts of `analyze` for {n} tokens: {verdict} differ")
        gate(shown == 0, f"{book}: the first reading of a divided token is what is shown: {shown} differ")
        gate(width == 0, f"{book}: the readings at the width of parse() head those of the 16-path decode: {width} differ")


# ---- what the lattice has to choose from -----------------------------------------------------------
def cmd_books(cand, _head, out, _dcs):
    print("| Book | Tokens | Verified | Confident | Withheld | Unverified | >=2 readings, B=60 | B=100 | Withheld with >=2, B=60 | B=100 | Withheld, one reading | Unverified with a path | no path |")
    print("|---|" + "---:|" * 12)
    stats = SUMMARY.setdefault("books", {})
    for book in BOOKS:
        c = collections.Counter()
        for _, toks in dump(cand, book, out):
            for t in toks:
                gaps = [r["gap"] for r in t["readings"]]
                state = "unverified" if not t["verified"] else "confident" if t["confident"] else "withheld"
                c["tokens"] += 1
                c[state] += 1
                for band in BANDS:
                    many = sum(g <= band for g in gaps) >= 2
                    c["many", band] += many
                    c[state, "many", band] += many
                c[state, "one"] += len(gaps) == 1
                c[state, "path"] += bool(gaps)
                c[state, "proven", 60] += sum(r["gap"] <= 60 and r["proven"] for r in t["readings"]) >= 2
        n, w, u = c["tokens"], c["withheld"], c["unverified"]
        cell = lambda k, of: f"{k} ({R.pct(k, of)})"
        print(f"| {book} | {n} | {cell(n - u, n)} | {cell(c['confident'], n)} | {cell(w, n)} | {cell(u, n)} | {cell(c['many', 60], n)} | {cell(c['many', 100], n)} | "
              f"{cell(c['withheld', 'many', 60], w)} | {cell(c['withheld', 'many', 100], w)} | {cell(c['withheld', 'one'], w)} | {cell(c['unverified', 'path'], u)} | {cell(u - c['unverified', 'path'], u)} |")
        stats[book] = {"/".join(map(str, k)) if isinstance(k, tuple) else k: v for k, v in c.items()}


# ---- the hand-written rows ---------------------------------------------------------------------------
def _norm(piece):
    """A pada as the rows write it or as a junction restored it: yad as yat, -ṃ as -m."""
    piece = piece[:-1] + "t" if piece.endswith("d") else piece
    return piece[:-1] + "m" if piece.endswith("M") else piece


def cmd_gold(cand, _head, out, _dcs):
    for name, rows in (("gold", anvaya_gold.GOLD), ("duet", anvaya_gold.DUET)):
        data = "".join(f"{i}\t{row[1]}\n" for i, row in enumerate(rows)).encode()
        toks = [t[0] for _, t in dump(cand, name, out, data=data)]
        slp = run(cand, "convert", "--to=slp1", " | ".join(row[2] for row in rows)).decode().strip().split(" | ")
        cells, lines = collections.Counter(), []
        for row, t, want in zip(rows, toks, slp):
            want = [_norm(p) for p in want.split()]
            shown, _ = R.shown_of(t)
            if [_norm(p) for p in shown] == want or (len(want) == 1 and len(shown) == 1):
                cells["right", ""] += 1
                continue
            status = "wrong" if len(shown) > 1 else "unverified" if not t["verified"] else "withheld" if not t["confident"] else "whole, sure"
            # The gold division as some reading would be shown, else as some path the lattice kept spells it.
            rank = next((r["rank"] for r in t["readings"] if [_norm(p) for p in r["shown"]] == want), 0)
            kept = next((r["rank"] for r in t["readings"] for path in [[p["slp1"] for p in r["pieces"]]] + [a["slp1"] for a in r["also"]] if [_norm(p) for p in path] == want), 0)
            place = "absent" if not (rank or kept) else "rank 1" if (rank or kept) == 1 else "rank 2-4" if (rank or kept) <= 4 else "rank 5-16"
            cells[status, place] += 1
            best = t["readings"][0] if t["readings"] else None
            lines.append(f"| {row[0]} | {row[1]} | {row[2]} | {status} | {place}{'' if rank or not kept else ' (as a kept path; not as shown)'} | "
                         f"{R.why_withheld(t) if status == 'withheld' else ''} | {t['margin'] if t['verified'] else ''} | "
                         + (f"{best['cost']}{'' if best['proven'] else ' unproven'}: {' '.join(best['shown_deva'])}" if best else "no path") + " |")
        total = sum(v for (s, _), v in cells.items() if s != "right")
        inside = sum(v for (s, p), v in cells.items() if s != "right" and p != "absent")
        print(f"\n### {name}: {len(rows)} rows, {cells['right', '']} right, {total} not shown as gold, {cells['wrong', 'absent'] + sum(v for (s, _), v in cells.items() if s == 'wrong')} wrong\n")
        print("| Gold reading | withheld | unverified | whole, sure | wrong | all |\n|---|---:|---:|---:|---:|---:|")
        for place in R.PLACES:
            row = [cells[s, place] for s in ("withheld", "unverified", "whole, sure", "wrong")]
            print(f"| {place} | " + " | ".join(map(str, row)) + f" | {sum(row)} |")
        print(f"\nIn the lattice: {inside} of {total} = {R.pct(inside, total)}\n")
        print("| Ref | Token | Gold | Status | Gold reading | Why | Margin | Best path |\n|---|---|---|---|---|---|---:|---|")
        print("\n".join(lines))
        SUMMARY[name] = {"rows": len(rows), "right": cells["right", ""], "cells": {f"{s}/{p}": v for (s, p), v in cells.items()}}
        gate(not any(s == "wrong" for s, _ in cells), f"{name}: no row is divided otherwise than the gold row")


# ---- the evaluation-only judge ---------------------------------------------------------------------------
def _judge_chapter(job):
    dcs, book, chapter, rows, wide = job
    words = J.read_dcs(dcs, book, chapter)
    toks = [(rid, i, t) for rid, ts in rows for i, t in enumerate(ts)]
    tally = R.Tally()
    tally.tokens = len(toks)
    if not words:
        return tally
    runs = J.align([t["read"] for _, _, t in toks], [w[0] for w in words])
    for (rid, i, t), found in zip(toks, runs):
        gold = words[found[0]:found[0] + found[1]] if found else []
        pieces, cpd = [w[0] for w in gold], [w[1] for w in gold]
        if not J.is_aligned(t["read"], found, pieces):
            continue
        rec = R.judge(t, pieces, cpd)
        if rec:
            rec.update(id=rid, at=i, book=book, feats=[w[2] for w in gold])
            if rec["place"] == "absent" and wide:
                # With 64 paths a state: is the gold reading in the lattice at all, behind those the decode keeps?
                again = R.judge(wide[rid][i], pieces, cpd)
                rec["rank64"] = again["rank"] if again else 1
        tally.add(rec, t, pieces, cpd)
    return tally


def _judge_book(dcs, book, dumped, wide=()):
    chapters, wide = collections.defaultdict(list), dict(wide)
    for rid, toks in dumped:
        chapters[J.CHAPTERS[book][2](rid)].append((rid, toks))
    jobs = [(dcs, book, chapter, rows, {rid: wide[rid] for rid, _ in rows if rid in wide}) for chapter, rows in chapters.items()]
    tally = R.Tally()
    with concurrent.futures.ProcessPoolExecutor() as pool:
        for part in pool.map(_judge_chapter, jobs, chunksize=4):
            tally.merge(part)
    return tally


def cmd_floors(cand, head, out, dcs):
    if not dcs:
        print("  skipped: no --dcs DIR")
        return
    totals = [R.Tally(), R.Tally()]
    stats = SUMMARY.setdefault("floors", {})
    everything = collections.Counter()
    for book in [b for b in BOOKS if b in J.CHAPTERS]:
        shut, opened = (_judge_book(dcs, book, dump(cand, book, out, extra=extra)) for extra in ([], OPEN))
        shut.probe = T.probe(cand, flags(book), shut.records)
        moves = R.floor_moves(shut, opened)
        print("\n".join(R.floors(shut, opened, moves, book)))
        stats[book] = {"/".join(k): v for k, v in moves.items()}
        everything.update(moves)
        for total, one in zip(totals, (shut, opened)):
            total.merge(one)
    print("\n".join(R.floors(*totals, everything, "all books")))
    for name, tally in zip(("floors shut", "floors open"), totals):
        print("\n".join(R.table(tally, f"All books, {name}")))
        stats[name] = {"cells": {f"{s}/{p}": v for (s, p), v in tally.cells.items()}, "cuts": tally.cuts, "bad_cuts": tally.bad_cuts, "right": tally.right, "aligned": tally.aligned}
    for book in ("bhagavad-gita", "rigveda"):
        data, times = payload(book), {}
        for name, extra in (("shut", []), ("open", OPEN)):
            spent = []
            for _ in range(5):
                start = time.perf_counter()
                run(cand, "batch-candidates", *flags(book), "--kept=parse", *extra, data=data)
                spent.append(time.perf_counter() - start)
            times[name] = min(spent)
        print(f"  {book}: batch-candidates at the width of parse(), best of 5: {times['shut']:.3f}s shut, {times['open']:.3f}s open, {times['open'] / times['shut']:.2f}x")
        stats[f"seconds {book}"] = times


def cmd_dcs(cand, _head, out, dcs):
    if not dcs:
        print("  skipped: no --dcs DIR")
        return
    everything = R.Tally()
    for book in [b for b in BOOKS if b in J.CHAPTERS]:
        tally = _judge_book(dcs, book, dump(cand, book, out), dump(cand, book, out, "64"))
        tally.probe = T.probe(cand, flags(book), tally.records)
        print("\n".join(R.table(tally, f"{book} against DCS") + R.types(tally)))
        beyond = collections.Counter("rank 17-64" if r.get("rank64") else "not in the lattice" for r in tally.records if r["place"] == "absent")
        print(f"- Absent at 16 paths a state, decoded again with 64: {dict(beyond)}.\n")
        with open(out / f"residual.{book}.jsonl", "w", encoding="utf-8") as f:
            for rec in tally.records:
                f.write(json.dumps(rec, ensure_ascii=False) + "\n")
        SUMMARY.setdefault("dcs", {})[book] = {"tokens": tally.tokens, "aligned": tally.aligned, "right": tally.right, "cuts": tally.cuts, "bad_cuts": tally.bad_cuts,
                                              "cells": {f"{s}/{p}": v for (s, p), v in tally.cells.items()}, "beyond": dict(beyond),
                                              "differs": {f"{s}/{d}": v for (s, d), v in tally.differs.items()}, "probe": dict(tally.probe)}
        everything.merge(tally)
    print("\n".join(R.table(everything, "All books against DCS") + R.types(everything)))
    total = everything.residual()
    ranking = everything.in_lattice(R.RANKING)
    SUMMARY["dcs"]["all"] = {"residual": total, "in_lattice": everything.in_lattice(), "ranking": ranking}
    print(f"Go/no-go: in-lattice ranking share of the residual {R.pct(ranking, total)} against the 30% gate: {'GO' if total and ranking / total >= 0.30 else 'NO-GO'}")


COMMANDS = {"identity": cmd_identity, "books": cmd_books, "gold": cmd_gold, "floors": cmd_floors, "dcs": cmd_dcs}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", nargs="*", default=["all"], metavar="part", help="all, " + ", ".join(COMMANDS))
    ap.add_argument("--cand", default=str(ROOT / "bin/panini"), help="candidate binary (default bin/panini)")
    ap.add_argument("--head", help="baseline binary (default: built from --base)")
    ap.add_argument("--base", default="dfa26a6", help="git ref of the baseline (default dfa26a6, Wave 4)")
    ap.add_argument("--dcs", help="the evaluation-only DCS CoNLL-U directory; without it `dcs` is skipped")
    ap.add_argument("--open-floors", action="store_true", help="give batch-candidates --open-floors in books, gold and dcs")
    ap.add_argument("--changes", action="store_true", help="the divisions change on purpose: identity counts the changed lines of the commands that divide")
    ap.add_argument("--out", default=str(Path(os.environ.get("TMPDIR", Path.home() / "temp")) / "panini-anvaya-p0" / "data"))
    args = ap.parse_args()
    EXTRA.extend(OPEN if args.open_floors else [])
    CHANGES.extend(["--changes"] if args.changes else [])
    names = list(COMMANDS) if "all" in args.what else args.what
    for name in names:
        if name not in COMMANDS:
            ap.error(f"unknown part {name!r}")
    out = Path(args.out).resolve()
    if out.is_relative_to(ROOT):
        ap.error("--out must be outside the repository")
    out.mkdir(parents=True, exist_ok=True)
    head = args.head
    if "identity" in names and not head:
        from bench_w3 import baseline
        head = baseline(args.base)
    for name in names:
        print(f"== {name}", flush=True)
        COMMANDS[name](args.cand, head, out, args.dcs)
    (out / "summary.json").write_text(json.dumps(SUMMARY, ensure_ascii=False, indent=1))
    print(f"{len(FAILED)} gate(s) failed" if FAILED else "all gates ok")
    return 1 if FAILED else 0


if __name__ == "__main__":
    sys.exit(main())
