#!/usr/bin/env python3
"""Corpus benchmarks and gates for the metre, lexicon and diagnostics work (`make bench`).

Compares a candidate binary with a baseline built from git, over the books of the sibling `ebooks`
repository. Everything is read-only: no book text enters this repository.

    tools/bench_w3.py [all|chandas|collide|sens|lexicon|gerund|speed ...] [--cand BIN] [--head BIN|--base REF]

Exit status 1 when a gate fails. `lexicon` (bench_lexicon.py) also prints the numbers under --strict-provenance and
those of a leave-one-book-out table: the shipped corpus stems were mined from the very books it measures.
"""
import argparse, collections, os, random, re, statistics, subprocess, sys, time
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import bench_truth
from bench_common import EBOOKS, FAILED, ROOT, SIX, batch, gate, records, text_of, words
from bench_lexicon import cmd_lexicon

SUTRAS = ["ashtadhyayi", "brahma-sutras", "mimamsa-sutras", "nyaya-sutras", "yoga-sutras", "vaisheshika-sutras", "shiva-sutras"]
VEDAS = ["rigveda", "samaveda", "atharvaveda", "shukla-yajurveda", "krishna-yajurveda"]
PROSE = ["cm-01-016", "cm-07-004", "cm-07-006", "cm-07-008"]
COUNT_LABELS = ("Gāyatrī", "Triṣṭubh", "Jagatī", "Anuṣṭubh / Gāyatrī")


def meters(binary, book, *extra, dialect="laukika"):
    recs = records(book)
    return {r["id"]: x["meter"] for r, x in zip(recs, batch(binary, map(text_of, recs), *extra, dialect=dialect))}


def is_count_label(m):
    return m["name"].startswith(COUNT_LABELS)


def named_as(m, want):
    """The metre, or its alternative reading, is `want` (a `/`-separated list of synonyms)."""
    got = {m["name"], *(m.get("alt") or "").split(" / ")}
    return bool(got & set(want.split(" / ")))


# ---- metres of the treatises and the six books -------------------------------------------------
def cmd_chandas(cand, _head):
    truth = bench_truth.udaharanas()
    cm = meters(cand, "chandomanjari")
    good = [i for i, want in truth.items() if named_as(cm[i], want)]
    wrong = [i for i, want in truth.items() if cm[i]["exact"] and not named_as(cm[i], want)]
    print(f"chandas: CM udāharaṇas {len(good)}/{len(truth)}; misses:", *[f"{i}={cm[i]['name']}" for i in truth if i not in good])
    gate(len(good) >= 130, f"CM labelled udāharaṇas {len(good)} >= 130")
    gate(not wrong, f"CM exact:true with a wrong name {len(wrong)} = 0")
    for book in ("chandomanjari", "vrittaratnakara"):
        for extra, limit in (((), 49), (("--verse",), 24)):
            m = meters(cand, book, *extra)
            unknown = [i for i in m if m[i]["name"] == "Unknown"]
            gate(len(unknown) <= limit, f"{book} {' '.join(extra) or 'default'} Unknown {len(unknown)} <= {limit}")
            if book == "chandomanjari":
                gate(all(i in unknown for i in PROSE), f"  its prose records stay Unknown: {' '.join(PROSE)}")
    rs = meters(cand, "ritusamhara")
    good = [i for i in rs if rs[i]["exact"] and rs[i]["family"] == "classical"]
    m = rs["rs-01-009"]
    gate(len(good) == 144, f"Ṛtusaṃhāra classical and exact {len(good)} = 144")
    gate(m["name"] == "Vaṃśastha" and m.get("licenses") == ["prahre"], f"rs-01-009 {m['name']} {m.get('licenses')}")
    pd = meters(cand, "panchadashi")
    arya = {i: pd[i]["name"] for i in ("pd-01-064", "pd-07-291", "pd-07-292")}
    gate(all(n in ("Āryā", "Gīti", "Upagīti", "Udgīti") for n in arya.values()), f"Pañcadaśī Āryā family {arya}")
    for book, m in (("panchadashi", pd), ("shiva-samhita", meters(cand, "shiva-samhita"))):
        unknown = [i for i in m if m[i]["name"] == "Unknown"]
        gate(not unknown, f"{book} Unknown {len(unknown)} = 0")
    counted = [i for b in ("gheranda-samhita", "shiva-samhita") for i, m in meters(cand, b).items() if m["exact"] and is_count_label(m)]
    gate(not counted, f"Gheraṇḍa + Śiva count-only exact:true {len(counted)} = 0")
    unknown = sum(m["name"] == "Unknown" for m in meters(cand, "paramarthasara").values())
    gate(unknown <= 1, f"Paramārthasāra Unknown {unknown} <= 1")


# ---- renames against the baseline over every book ----------------------------------------------
def cmd_collide(cand, head):
    pattern_names = ("Upajāti", "Vaṃśastha", "Vasantatilakā", "Mālinī", "Śārdūlavikrīḍita")
    moves, renamed_strict, flips, lost, sloka = collections.Counter(), [], [], [], []
    for path in sorted(EBOOKS.glob("*/sources/originals.json")):
        book = path.parent.parent.name
        recs = records(book, sanskrit_only=True)
        if not recs:
            continue
        dialect = "chandasa" if book in VEDAS else "laukika"
        lines = [text_of(r) for r in recs]
        old, new = (batch(b, lines, dialect=dialect) for b in (head, cand))
        unknown, changed = [0, 0], 0
        for r, o, n in zip(recs, old, new):
            o, n = o["meter"], n["meter"]
            unknown[0] += o["name"] == "Unknown"
            unknown[1] += n["name"] == "Unknown"
            if book in VEDAS and o["exact"] != n["exact"]:
                flips.append(r["id"])
            if o["name"] == n["name"]:
                continue
            changed += 1
            moves[o["name"] + ("" if o["exact"] else " ~"), n["name"] + ("" if n["exact"] else " ~")] += 1
            if book in SUTRAS or book in VEDAS:
                renamed_strict.append(f"{r['id']}:{o['name']}->{n['name']}")
            if o["name"].startswith(pattern_names):
                lost.append(f"{r['id']}:{o['name']}->{n['name']}")
            if o["exact"] and "Śloka" in o["name"] or o["exact"] and "hemistich)" in o["name"] and "Anu" in o["name"]:
                sloka.append((r["id"], n))
        print(f"  {book:26} n={len(recs):6} Unknown {unknown[0]:5} -> {unknown[1]:5} renamed {changed:5}", flush=True)
    for (old, new), k in moves.most_common(45):
        print(f"  {k:6}  {old:36} -> {new}")
    gate(not renamed_strict, f"renames on 7 sūtra books and 5 Vedas {len(renamed_strict)} = 0 {renamed_strict[:5]}")
    gate(not flips, f"exact flags changed on the Vedas {len(flips)} = 0 {flips[:5]}")
    gate(not lost, f"HEAD pattern names lost, whole corpus {len(lost)} = 0 {lost[:5]}")
    odd = [i for i, n in sloka if n["name"] not in ("Pramāṇikā", "Pañcacāmara") or not n.get("alt")]
    gate(not odd, f"exact ślokas renamed {len(sloka)}, outside the Pramāṇikā case {len(odd)} = 0 {odd[:5]}")


# ---- does a one-vowel corruption lose exact:true, and is it localised? -------------------------
VOWEL_SWAP = {"ि": "ी", "ी": "ि", "ु": "ू", "ू": "ु"}


def corruptions(head, books):
    """(book, verse metre, corrupted text), sampled as in the Wave 3 audit; the baseline chooses the verses."""
    rng = random.Random(7)
    for book in books:
        texts = [text_of(r) for r in records(book)]
        base = batch(head, texts)
        for text, x in zip(texts, base):
            m = x["meter"]
            if not m["exact"] or m["family"] != "classical" or "Anuṣṭubh" in m["name"]:
                continue
            places = [i for i, c in enumerate(text) if c in VOWEL_SWAP]
            for i in rng.sample(places, min(3, len(places))):
                yield book, m, text[:i] + VOWEL_SWAP[text[i]] + text[i + 1:]


def cmd_sens(cand, head):
    cases = list(corruptions(head, ["ritusamhara", "meghaduta"]))
    tally = {b: collections.Counter() for b in ("ritusamhara", "meghaduta")}
    placed = located = 0
    for (book, before, _), x in zip(cases, batch(cand, [c for _, _, c in cases])):
        after, t = x["meter"], tally[book]
        if after["pattern"] == before["pattern"]:
            continue
        t["changed"] += 1
        if after["exact"]:
            t["missed"] += 1
            t["missed by count label"] += is_count_label(after)
            continue
        t["caught"] += 1
        if len(after["pattern"]) != len(before["pattern"]) or len(before["pattern"]) % 4:
            continue
        at = next(i for i, (a, b) in enumerate(zip(before["pattern"], after["pattern"])) if a != b)
        placed += 1
        located += any(d["pada"] == at * 4 // len(before["pattern"]) + 1 for d in after.get("defects", []))
    print("sens:", {b: dict(t) for b, t in tally.items()}, f"localised {located}/{placed}")
    rs, md = tally["ritusamhara"], tally["meghaduta"]
    gate(rs["missed"] <= 32, f"Ṛtusaṃhāra corruptions still exact {rs['missed']} <= 32 of {rs['changed']}")
    gate(rs["missed by count label"] == 0, f"  of them by a count-only label {rs['missed by count label']} = 0")
    gate(md["caught"] >= 234, f"Meghadūta corruptions caught {md['caught']} >= 234 of {md['changed']}")
    gate(located >= 0.95 * placed, f"defect in the corrupted pāda {located}/{placed} >= 95%")


# ---- diagnostics --------------------------------------------------------------------------------
GERUND_CLEAN = "सुप्त्वा सम्यग्धृत्वा सम्यक्कृत्वा निस्तत्त्वा अनुक्त्वा विधिवत्कृत्वा".split()
GERUND_ARSHA = "संभूत्वा विसर्जयित्वा निवर्तयित्वा प्रदत्त्वा निहत्वा उपासित्वा".split()
# Every type of the five false-positive classes that HEAD flags, by the reading in the audit.
GERUND_FALSE = GERUND_CLEAN + """सु॒प्त्वा वि॒त्त्वा सु॒त्वा सुनुत्वा आगस्कृत्वा विरजैर्हुत्वा विष्णुर्गत्वा आदिकृत्वा उदग्गृहीत्वा न्यासान्कृत्वा प्राञ्जलिर्भूत्वा
प्राञ्जलीभूत्वा प्राणांस्त्यक्त्वा प्राहुर्भूत्वा विधिन्नत्वा विधिवत्स्नात्वा विधिवद्ध्यात्वा विनयेत्युक्त्वा विप्रान्ज्ञात्वा विबुधान्हित्वा विविधान्कृत्वा
विविधान्भुक्त्वा विष्णुर्दत्त्वा विष्णुस्तप्त्वा विष्णोर्ज्ञात्वा व्यासन्नत्वा व्यासस्त्यक्त्वा समेतान्हत्वा सम्यङ्नत्वा सुराञ्छ्रुत्वा सुवरित्युक्त्वा
सुव॑र्ग॒त्वा निःसत्त्वा आर्यसत्त्वा अतिवीर्यसत्त्वा उत्त्वा वि॒त्वा उदुत्वा वि॒द्युत्त्वा अ॒भिस॑त्वा अ꣣भि꣡स꣢त्वा आ॒शुप॑त्वा""".split()


def codes(binary, lines, *extra, dialect="laukika"):
    return [{(d["code"], d["severity"]) for d in x["diagnostics"]} for x in batch(binary, lines, "--no-meter", *extra, dialect=dialect)]


def cmd_gerund(cand, head):
    freq = collections.Counter(w for p in EBOOKS.glob("*/sources/originals.json") for r in records(p.parent.parent.name, True)
                               for w in words(r["original"]) if w.endswith("त्वा"))
    types = sorted(freq)
    error = ("non-laukika-gerund", "error")
    flagged = {b: [w for w, c in zip(types, codes(b, types)) if error in c] for b in (head, cand)}
    print(f"gerund: {len(types)} types in -tvā; Errors {len(flagged[head])} -> {len(flagged[cand])}")
    print("  no longer Error:", *[w for w in flagged[head] if w not in flagged[cand]])
    print("  newly Error:", *[w for w in flagged[cand] if w not in flagged[head]])
    false = [w for w in flagged[cand] if w in GERUND_FALSE]
    gate(len(flagged[cand]) <= 96, f"gerund Error types {len(flagged[cand])} <= 96")
    gate(not false, f"  from the false-positive classes {len(false)} = 0 {false}")
    quiet = [w for w, c in zip(GERUND_CLEAN, codes(cand, GERUND_CLEAN)) if not any("gerund" in k for k, _ in c)]
    gate(quiet == GERUND_CLEAN, f"no gerund diagnostic on {len(quiet)}/{len(GERUND_CLEAN)} sound words")
    gate(all(error in c for c in codes(cand, GERUND_ARSHA)), "ārṣa gerunds are Errors in Laukika")
    gate(all(("arsa-gerund", "warning") in c for c in codes(cand, GERUND_ARSHA, dialect="arsa")), "ārṣa gerunds are Warnings in ārṣa")
    ata, strict = codes(cand, ["अतएव"])[0], codes(cand, ["अतएव"], "--strict-19c")[0]
    gate(ata == {("print-joined-hiatus", "info")} and ("internal-hiatus", "error") in strict, f"अतएव {ata}, --strict-19c {strict}")
    for w, c in zip(["पृथक्भूते", "सच्चित्घने"], codes(cand, ["पृथक्भूते", "सच्चित्घने"])):
        gate(c == {("unsandhied-junction", "warning")}, f"{w} {c}")
    errors = []
    for book in SIX:
        recs = records(book)
        for r, x in zip(recs, batch(cand, map(text_of, recs))):
            errors += [f"{r['id']}:{d['word']}:{d['code']}" for d in x["diagnostics"] if d["severity"] == "error"]
    foreign = [e for e in errors if e.startswith("cm-06-031")]
    rest = [e for e in errors if e not in foreign]
    gate(len(rest) == 1 and rest[0].startswith("gs-07-013"), f"Errors on the six books {len(errors)}: {rest} + {len(foreign)} Apabhraṃśa in cm-06-031")
    rv = [text_of(r) for r in records("rigveda")]
    count = sum(x["errors"] for x in batch(cand, rv, "--shakha=rigveda", dialect="chandasa"))
    gate(count == 0, f"Errors on the Rigveda {count} = 0")


# ---- speed ---------------------------------------------------------------------------------------
def quiet_core():
    """The least busy performance core, or None on a CPU whose cores are all alike. A process the scheduler
    moves between performance and efficiency cores has no comparable times."""
    try:
        spans = Path("/sys/devices/cpu_core/cpus").read_text().strip().split(",")
    except OSError:
        return None
    cores = {c for span in spans for c in range(int(span.split("-")[0]), int(span.split("-")[-1]) + 1)} & os.sched_getaffinity(0)

    def busy():
        fields = (line.split() for line in open("/proc/stat") if re.match(r"cpu\d", line))
        return {int(f[0][3:]): sum(map(int, f[1:9])) - int(f[4]) - int(f[5]) for f in fields}

    before = busy()
    time.sleep(1)
    after = busy()
    return min(cores, key=lambda c: after[c] - before[c], default=None)


# Against the baseline before Wave 3. Main stood at 1.03 and 1.05 before the word classes of accuracy Stage 2A (compound
# finals of kvip, gatis, lyap, short openers), which give the lattice more pieces to read and cost 1.06 and 1.08 of that:
# measured 1.08-1.09 and 1.14-1.18. The Vedic words, verbs and junctions of Stage 2B cost the Rigveda 7.3% more
# instructions and 8% more cycles (2578M to 2765M, 1.59G to 1.72G; measured 1.17-1.18), and the six books none. A limit here
# is raised for accuracy alone, and by what was measured.
SPEED_RIGVEDA, SPEED_SIX, SECONDS_RIGVEDA = 1.22, 1.20, 0.33


def cmd_speed(cand, head, runs=31):
    core = quiet_core()
    pin = [] if core is None else ["taskset", "-c", str(core)]
    def race(data, *args):
        best = {b: [] for b in (head, cand)}
        for i in range(runs):
            for b, times in list(best.items())[:: 1 if i % 2 else -1]:
                start = time.perf_counter()
                subprocess.run([*pin, b, "batch", *args], input=data, stdout=subprocess.PIPE, check=True)
                times.append(time.perf_counter() - start)
        print("  " + "; ".join(f"{n} best {min(t):.3f}s median {statistics.median(t):.3f}s" for n, t in zip(("base", "cand"), best.values())))
        return min(best[head]), min(best[cand])

    payload = lambda books: "".join(f"{r['id']}\t{text_of(r)}\n" for b in books for r in records(b)).encode()
    h, c = race(payload(["rigveda"]), "--dialect=chandasa", "--shakha=rigveda")
    gate(c <= SECONDS_RIGVEDA and c <= SPEED_RIGVEDA * h, f"Rigveda batch {c:.3f}s <= {SECONDS_RIGVEDA}s, {c / h:.3f}x <= {SPEED_RIGVEDA}x")
    h, c = race(payload(SIX), "--dialect=laukika")
    gate(c <= SPEED_SIX * h, f"six books, Laukika {c / h:.3f}x <= {SPEED_SIX}x")


def baseline(ref):
    """Builds the panini of git `ref` into the temp directory once."""
    sha = subprocess.run(["git", "-C", ROOT, "rev-parse", "--short", ref], capture_output=True, text=True, check=True).stdout.strip()
    home = Path(os.environ.get("TMPDIR", Path.home() / "temp")) / "panini-bench" / sha
    binary = home / "panini"
    if not binary.exists():
        tree = home / "src"
        tree.mkdir(parents=True, exist_ok=True)
        tar = subprocess.run(["git", "-C", ROOT, "archive", sha], capture_output=True, check=True).stdout
        subprocess.run(["tar", "-x", "-C", tree], input=tar, check=True)
        if (tree / "go.mod").exists():
            subprocess.run(["go", "build", "-o", binary, "./cmd/panini"], cwd=tree, check=True)
        else:
            sys.exit(f"{ref} is from before the Go port and cannot be built; pass --head BIN")
    return str(binary)


COMMANDS = {"chandas": cmd_chandas, "collide": cmd_collide, "sens": cmd_sens, "lexicon": cmd_lexicon, "gerund": cmd_gerund, "speed": cmd_speed}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", nargs="*", default=["all"], metavar="benchmark", help="all, " + ", ".join(COMMANDS))
    ap.add_argument("--cand", default=str(ROOT / "bin/panini"), help="candidate binary (default bin/panini)")
    ap.add_argument("--head", help="baseline binary (default: built from --base)")
    ap.add_argument("--base", default="974cc2c", help="git ref of the baseline (default 974cc2c, before Wave 3)")
    args = ap.parse_args()
    names = list(COMMANDS) if "all" in args.what else args.what
    for name in names:
        if name not in COMMANDS:
            ap.error(f"unknown benchmark {name!r}")
    head = args.head or baseline(args.base)
    for name in names:
        print(f"== {name}", flush=True)
        COMMANDS[name](args.cand, head)
    print(f"{len(FAILED)} gate(s) failed" if FAILED else "all gates ok")
    return 1 if FAILED else 0


if __name__ == "__main__":
    sys.exit(main())
