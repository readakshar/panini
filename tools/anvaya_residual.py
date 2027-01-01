"""The residual of the lattice against an evaluation-only gold segmentation, for tools/bench_anvaya_p0.py.

Every token whose shown division is not the gold one is a residual token. It has a status (why it is not right) and
a place (where the gold reading stands among the readings the lattice kept); the four places are the rows of the
go/no-go table. Counting only: nothing here is written back to a table or a threshold.
"""
import collections

import anvaya_judge as J
import anvaya_types as T

MARGIN, TWIN_MARGIN = 25, 12  # lattice/parse.go, to say why a token was withheld; read, never fitted
STATUSES = ("withheld", "wrong", "missed", "unverified", "under", "over")
PLACES = ("rank 1", "rank 2-4", "rank 5-16", "absent")
RANKING = ("withheld", "wrong", "missed")  # the statuses a choice between kept readings could change
WORD_LEVEL = RANKING + ("unverified",)
STATUS_TEXT = {
    "withheld": "verified, shown whole: no reading was sure",
    "wrong": "shown with a cut or a restored letter that gold lacks",
    "missed": "shown with confidence, a word boundary of gold not cut",
    "unverified": "unverified, shown whole",
    "under": "the same words; a compound that gold divides is shown whole",
    "over": "the same words; a word of gold is shown as the members of a compound",
}


def shown_of(tok):
    """What `analyze` shows of the token: (pieces in SLP1, which of them are compound stems)."""
    if tok["confident"] and tok["readings"]:
        r = tok["readings"][0]
        if tok.get("reranked"):  # verify/rerank.go chose it: the reading that `parts` has, not the first
            if len(tok["parts"]) == 1:
                return [tok["read"]], [False]
            r = next(r for r in tok["readings"] if r["shown_deva"] == tok["parts"])
        return r["shown"], [k == "s" for k in r["shown_kinds"]]
    return [tok["read"]], [False]


def why_withheld(tok):
    """margin: another reading within the margin; unproven: the best division does not beat chance; crowded: the
    paths the decode of parse() keeps are all one reading and may hide a rival."""
    rs = tok["readings"]
    if rs and not rs[0]["proven"]:
        return "unproven"
    if any(r["gap"] < (TWIN_MARGIN if r["twin"] else MARGIN) for r in rs[1:]):
        return "margin"
    return "crowded"


def _stems(reading):
    return [k == "s" for k in reading["shown_kinds"]]


def judge(tok, gold, cpd):
    """One token against its gold pieces: None when it is shown as gold has it, else a record of the residual."""
    surface = tok["read"]
    pieces, stems = shown_of(tok)
    shown = J.compare(pieces, stems, gold, cpd, surface)
    if J.is_exact(shown):
        return None
    counts = [J.compare(r["shown"], _stems(r), gold, cpd, surface) for r in tok["readings"]]
    rank = next((i + 1 for i, n in enumerate(counts) if J.is_same_words(n)), 0)
    strict = next((i + 1 for i, n in enumerate(counts) if J.is_same_words(n, True)), 0)
    exact = next((i + 1 for i, n in enumerate(counts) if J.is_exact(n)), 0)
    if not tok["verified"]:
        status = "unverified"
    elif not tok["confident"]:
        status = "withheld"
    elif J.is_same_words(shown):
        status = "over" if shown["over"] else "under"
    else:
        status = "wrong" if shown["phantom"] or shown["twin"] else "missed"
    place = "absent" if not rank else "rank 1" if rank == 1 else "rank 2-4" if rank <= 4 else "rank 5-16"
    # The reading that stood against the gold one: the best where gold is not the best, else the next.
    differs = ""
    if rank:
        rs = tok["readings"]
        rival = rs[0] if rank > 1 else rs[1] if len(rs) > 1 else None
        differs = T.kind_of_difference(rs[rank - 1]["shown"], _stems(rs[rank - 1]), rival and rival["shown"], rival and _stems(rival), surface)
    rec = {
        "status": status, "place": place, "rank": rank, "strict_rank": strict, "exact_rank": exact, "readings": len(counts),
        "gap": tok["readings"][rank - 1]["gap"] if rank else None,
        "proven": tok["readings"][rank - 1]["proven"] if rank else None,
        "why": why_withheld(tok) if status == "withheld" else "",
        "differs": differs,
        "surface": tok["surface"], "read": surface, "gold": gold, "cpd": cpd, "shown": pieces,
        "top": [(r["rank"], r["gap"], " ".join(r["shown"])) for r in tok["readings"][:6]],
    }
    return rec


class Tally:
    """Counts of one book: tokens, aligned tokens, and the residual by status and place."""

    def __init__(self):
        self.tokens = self.aligned = self.right = self.cuts = self.bad_cuts = 0
        self.cells = collections.Counter()  # (status, place)
        self.strict = collections.Counter()  # status -> tokens whose gold reading is kept, a compound of ours not accepted
        self.why = collections.Counter()
        self.differs = collections.Counter()  # (status, how the gold reading differs from its rival)
        self.probe = collections.Counter()  # absent readings: whether the gold pieces are known alone (anvaya_types.probe)
        self.band = collections.Counter()  # (place, widest band that still leaves the gold reading out)
        self.records = []

    def add(self, rec, tok, gold, cpd):
        self.aligned += 1
        pieces, stems = shown_of(tok)
        n = J.compare(pieces, stems, gold, cpd, tok["read"])
        self.cuts += len(pieces) - 1
        self.bad_cuts += n["phantom"] + n["twin"]
        if rec is None:
            self.right += 1
            return
        self.cells[rec["status"], rec["place"]] += 1
        self.strict[rec["status"]] += bool(rec["strict_rank"])
        if rec["why"]:
            self.why[rec["why"], rec["place"]] += 1
        if rec["differs"]:
            self.differs[rec["status"], rec["differs"]] += 1
        if rec["rank"]:
            self.band[rec["place"], "<=60" if rec["gap"] <= 60 else "<=100" if rec["gap"] <= 100 else ">100"] += 1
        self.records.append(rec)

    def merge(self, other):
        for name in ("tokens", "aligned", "right", "cuts", "bad_cuts"):
            setattr(self, name, getattr(self, name) + getattr(other, name))
        for name in ("cells", "strict", "why", "differs", "band", "probe"):
            getattr(self, name).update(getattr(other, name))
        self.records += other.records

    def residual(self):
        return sum(self.cells.values())

    def in_lattice(self, statuses=STATUSES):
        return sum(v for (s, p), v in self.cells.items() if p != "absent" and s in statuses)


def pct(a, b):
    return f"{100 * a / b:.1f}%" if b else "n/a"


def table(t, title):
    """The four-row go/no-go table of one tally, as Markdown lines."""
    total = t.residual()
    out = [f"### {title}", "", f"Tokens {t.tokens}, aligned with gold {t.aligned} ({pct(t.aligned, t.tokens)}), shown as gold {t.right} "
           f"({pct(t.right, t.aligned)}), residual {total} ({pct(total, t.aligned)}). Cuts shown {t.cuts}, of them not gold's {t.bad_cuts} "
           f"(precision {pct(t.cuts - t.bad_cuts, t.cuts)}).", "",
           "| Gold reading | " + " | ".join(STATUSES) + " | all | share of residual |", "|---|" + "---:|" * (len(STATUSES) + 2)]
    for place in PLACES:
        row = [t.cells[s, place] for s in STATUSES]
        out.append(f"| {place} | " + " | ".join(map(str, row)) + f" | {sum(row)} | {pct(sum(row), total)} |")
    cols = [sum(t.cells[s, p] for p in PLACES) for s in STATUSES]
    out.append("| **all** | " + " | ".join(map(str, cols)) + f" | {total} | 100% |")
    ranking = t.in_lattice(RANKING)
    words = sum(v for (s, _), v in t.cells.items() if s in WORD_LEVEL)
    strict = sum(t.strict[s] for s in RANKING)
    out += ["", f"- In the lattice (rank 1 to 16), every status: **{t.in_lattice()} of {total} = {pct(t.in_lattice(), total)}**.",
            f"- Ranking residual (withheld, wrong or missed, with the gold reading at rank 1 to 16): **{ranking} of {total} = {pct(ranking, total)}** "
            f"of the residual, {pct(ranking, words)} of the {words} tokens that differ in their words (without under and over).",
            f"- The same with a compound of ours not accepted for a word of gold: {strict} = {pct(strict, total)} of the residual, {pct(strict, words)} of the word-level residual.",
            f"- Withheld with gold at rank 1: {t.cells['withheld', 'rank 1']}; why withheld (margin / crowded / unproven): "
            + " / ".join(str(sum(v for (w, _), v in t.why.items() if w == k)) for k in ("margin", "crowded", "unproven")) + ".",
            "- Gap of the gold reading behind the best, where it is not the best: " + "; ".join(f"{p}: " + ", ".join(f"{b} {t.band[p, b]}" for b in ("<=60", "<=100", ">100")) for p in PLACES[1:3]) + ".", ""]
    return out


def floor_moves(shut, opened):
    """(what panini knows of the gold words, where the gold reading is with the floors open) -> tokens, over the tokens
    whose gold reading was absent with the floors shut. A token without a record is shown as gold has it."""
    after = {(r["id"], r["at"]): r for r in opened.records}
    moves = collections.Counter()
    for r in shut.records:
        if r["place"] == "absent":
            now = after.get((r["id"], r["at"]))
            moves[r["probe"], "shown as gold" if now is None else f"{now['status']}, {now['place']}"] += 1
    return moves


def floors(shut, opened, moves, title):
    """What open floors do to one tally: Markdown lines."""
    known = {k[1]: v for k, v in moves.items() if k[0] == T.PROBES[2]}
    total = sum(known.values())
    first = sum(v for k, v in known.items() if k == "shown as gold" or k.endswith("rank 1"))
    four = first + sum(v for k, v in known.items() if k.endswith("rank 2-4"))
    out = [f"### {title}: the {total} absent readings of known words, with the floors open", "",
           f"- at rank 1: {first} ({pct(first, total)}); in the top 4: {four} ({pct(four, total)}); still absent: {sum(v for k, v in known.items() if k.endswith('absent'))}",
           "- " + "; ".join(f"{k} {v}" for k, v in sorted(known.items(), key=lambda kv: -kv[1])), "",
           "| Floors | shown as gold | cuts | precision | withheld | wrong | missed | unverified | absent | residual | ranking share |", "|---|" + "---:|" * 10]
    for name, t in (("shut", shut), ("open", opened)):
        by = [sum(t.cells[s, p] for p in PLACES) for s in WORD_LEVEL]
        out.append(f"| {name} | {t.right} ({pct(t.right, t.aligned)}) | {t.cuts} | {pct(t.cuts - t.bad_cuts, t.cuts)} | " + " | ".join(map(str, by))
                   + f" | {sum(t.cells[s, 'absent'] for s in STATUSES)} | {t.residual()} | {t.in_lattice(RANKING)} = {pct(t.in_lattice(RANKING), t.residual())} |")
    return out + [""]


def types(t):
    """The ranking residual of a tally by what would choose the gold reading, and its absent readings by whether
    the gold pieces are known alone: Markdown lines."""
    ranking = t.in_lattice(RANKING)
    out = ["| What chooses the gold reading | " + " | ".join(RANKING) + " | all | share |", "|---|" + "---:|" * (len(RANKING) + 2)]
    for name, kinds in T.CLASSES.items():
        for kind in kinds:
            row = [t.differs[s, kind] for s in RANKING]
            out.append(f"| {name}: {kind} | " + " | ".join(map(str, row)) + f" | {sum(row)} | {pct(sum(row), ranking)} |")
    out.append("")
    absent = sum(t.probe[p] for p in T.PROBES)
    if absent:
        out += [f"Absent readings {absent}: " + "; ".join(f"{p} {t.probe[p]} ({pct(t.probe[p], absent)})" for p in T.PROBES)
                + f". Of them with no path at all: {t.probe['no path at all']} ({pct(t.probe['no path at all'], absent)}).", ""]
    return out
