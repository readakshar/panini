"""What would have to be known to choose the gold reading of a residual token, for tools/bench_anvaya_p0.py.

Two questions, both answered by counting. Where the gold reading is among the readings the lattice kept: how does it
differ from the reading that stood against it (`kind_of_difference`)? Where it is not: does panini know each word of
gold on its own (`probe`), so that the gap is the lattice's and not the lexicon's? Nothing here is written back to a
table or a threshold, and no word of the evaluation-only gold is kept: only the counts.
"""
import collections, json, subprocess

import anvaya_judge as J

# The types, and what kind of knowledge each asks for.
TYPES = {
    "word form: final vowel": "concord: the other words of the verse decide the form (ātmanā or ātmana, sā or sa)",
    "word form: final consonant": "concord: lokāt or lokān before a nasal",
    "member form": "compound: the final vowel of a compound member (bhoga- or bhogā-)",
    "boundary elsewhere": "compound or clause, mostly: viśvam āyuḥ or viśva-māyuḥ",
    "word begins long or short": "lexical: which word follows (antara or āntara)",
    "divided further": "lexical: a word of gold is read as two (punaḥ janma, havam te for havante)",
    "held whole": "listed: a spelling the tables have as it stands is shown whole (cainam, namaste)",
    "spelling of a final": "none: the same words, a final as printed or restored",
    "no rival kept": "none: withheld with one reading kept",
}
CLASSES = {
    "concord": ("word form: final vowel", "word form: final consonant"),
    "compound or clause": ("member form", "boundary elsewhere"),
    "lexical": ("word begins long or short", "divided further"),
    "listed whole": ("held whole",),
    "none": ("spelling of a final", "no rival kept"),
}
PROBES = ("a word of gold is not known alone", "only a compound member is not known as a bare stem", "every gold piece is known alone")
_SHORT = str.maketrans("AIUFEO", "aiufeo")
_VISARGA = set("oHrsSz")


def kind_of_difference(gold, stems, rival, rival_stems, surface):
    """How `rival` differs from `gold`, two readings of `surface` as shown pieces (SLP1); `stems`, `rival_stems`:
    which of their pieces are compound members."""
    if rival is None:
        return "no rival kept"
    text = J.fold(surface)
    cuts = set(J.cut_offsets([J.fold(p) for p in gold], text))
    other = set(J.cut_offsets([J.fold(p) for p in rival], text))
    if len(rival) < len(gold) and other <= cuts:
        return "held whole"
    if len(rival) > len(gold) and cuts <= other:
        return "divided further"
    if len(rival) != len(gold):
        return "boundary elsewhere"
    pairs = [(g, r, stems[i] or rival_stems[i]) for i, (g, r) in enumerate(zip(gold, rival)) if g != r]
    if all(g.translate(_SHORT) == r.translate(_SHORT) for g, r, _ in pairs):
        if any(g[:-1] != r[:-1] for g, r, _ in pairs):
            return "word begins long or short"
        return "member form" if any(member for _, _, member in pairs) else "word form: final vowel"
    if all(g[:-1] == r[:-1] for g, r, _ in pairs):
        return "spelling of a final" if all({g[-1], r[-1]} <= _VISARGA for g, r, _ in pairs) else "word form: final consonant"
    return "boundary elsewhere"


def probe(binary, flags, records):
    """Marks every record whose gold reading is absent with whether panini knows the gold pieces as words on their
    own (`probe`), and returns the counts. A compound member of gold is a bare stem, which is no word: a member that
    fails is counted apart from a word that fails."""
    absent = [r for r in records if r["place"] == "absent"]
    pieces = sorted({p for r in absent for p in r["gold"]})
    known = {}
    for at in range(0, len(pieces), 1500):
        chunk = pieces[at:at + 1500]
        deva = subprocess.run([binary, "convert", "--from=slp1", "--to=deva", " ".join(chunk)], capture_output=True, text=True, check=True).stdout.split()
        if len(deva) != len(chunk):
            raise SystemExit("probe: convert returned another number of words")
        lines = "".join(f"{i}\t{d}\n" for i, d in enumerate(deva))
        out = subprocess.run([binary, "batch-analyze", "--no-meter", *flags], input=lines, capture_output=True, text=True, check=True).stdout
        for line in out.splitlines():
            i, _, body = line.partition("\t")
            tokens = json.loads(body)["tokens"]
            known[chunk[int(i)]] = len(tokens) == 1 and tokens[0]["verified"]
    counts = collections.Counter()
    for r in absent:
        unknown = [c for p, c in zip(r["gold"], r["cpd"]) if not known.get(p)]
        r["probe"] = PROBES[2] if not unknown else PROBES[1] if all(unknown) else PROBES[0]
        counts[r["probe"]] += 1
        counts["no path at all"] += r["readings"] == 0
    return counts
