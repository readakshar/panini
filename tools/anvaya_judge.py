"""Evaluation-only judge for tools/bench_anvaya_p0.py: where the gold segmentation of a printed token stands among
the readings that `panini candidates` lists.

The gold is the Digital Corpus of Sanskrit (Hellwig), which this project may count against and nothing more: this
module reads it, aligns it with a printed text, and returns counts and examples. It writes no table, feeds no
generator and tunes no threshold; the caller names the corpus directory on the command line, so that no path to it
stands in this repository.

DCS gives the words of a chapter unsandhied and in order. They are aligned with the printed tokens of the same
chapter by position (align), so that each printed token has the run of gold words it spells; a cut of ours and a gold
cut are the same when they fall within a letter of each other and restore the same letters (compare).
"""
import glob, re, unicodedata

_MULTI = [("ai", "E"), ("au", "O"), ("kh", "K"), ("gh", "G"), ("ch", "C"), ("jh", "J"), ("ṭh", "W"), ("ḍh", "Q"), ("th", "T"), ("dh", "D"), ("ph", "P"), ("bh", "B")]
_ONE = {"ā": "A", "ī": "I", "ū": "U", "ṛ": "f", "ṝ": "F", "ḷ": "x", "ḹ": "X", "ṃ": "M", "ṁ": "M", "ḥ": "H", "ṅ": "N", "ñ": "Y", "ṭ": "w", "ḍ": "q", "ṇ": "R", "ś": "S", "ṣ": "z", "’": "'", "ḻ": "L"}
_STOPS = {c: n for n, cs in (("N", "kKgG"), ("Y", "cCjJ"), ("R", "wWqQ"), ("n", "tTdD"), ("m", "pPbB")) for c in cs}
CHAPTERS = {  # book -> (DCS directory, file pattern with {} for the chapter, chapter of a record id or None for one file set)
    "bhagavad-gita": ("Mahābhārata", "*BhaGī {}-*.conllu", lambda rid: str(int(rid.split("-")[1]))),
    "kumarasambhava": ("Kumārasaṃbhava", "*KumSaṃ, {}-*.conllu", lambda rid: str(int(rid.split("-")[1]))),
    "rigveda": ("Ṛgveda", "*ṚV, {}-*.conllu", lambda rid: f"{int(rid.split('-')[1])}, {int(rid.split('-')[2])}"),
    "meghaduta": ("Meghadūta", "*{}*.conllu", lambda rid: ""),
}


def iast2slp(s):
    s = unicodedata.normalize("NFC", s.lower())
    out, i = [], 0
    while i < len(s):
        for a, b in _MULTI:
            if s.startswith(a, i):
                out.append(b)
                i += 2
                break
        else:
            out.append(_ONE.get(s[i], s[i]))
            i += 1
    return "".join(out)


def fold(slp):
    """A spelling for alignment, letter for letter: class nasal and anusvāra as one, ळ as ḍ, a final m as anusvāra."""
    s = list(slp.replace("L", "q").replace("~", "M"))
    for i in range(len(s) - 1):
        if s[i] in "NYRnmM" and s[i + 1] in _STOPS and (s[i] == "M" or _STOPS[s[i + 1]] == s[i]):
            s[i] = "M"
    if s and s[-1] == "m":
        s[-1] = "M"
    return "".join(s)


def read_dcs(root, book, chapter):
    """The gold words of one chapter in order: [(unsandhied SLP1, is a compound member, DCS features)]. The privative
    a- that DCS writes as a word of its own is joined to the word it negates, which is how every print has it."""
    directory, pattern, _ = CHAPTERS[book]
    words, privative = [], None
    for path in sorted(glob.glob(f"{root}/{directory}/{pattern.format(chapter)}")):
        for line in open(path, encoding="utf-8"):
            c = line.rstrip("\n").split("\t")
            if len(c) < 10 or not c[0].isdigit():
                continue
            m = re.search(r"Unsandhied=([^|]*)", c[9])
            form = iast2slp(m.group(1) if m and m.group(1) else c[1])
            if not form.strip("_-"):
                continue
            if c[3] == "PART" and form in ("a", "an"):
                privative = form
                continue
            if privative:
                form, privative = privative + form, None
            # su- and sa- (saha) before the word they begin are members of it, as a first member is.
            prefix = form in ("su", "sa") and c[2] in ("su", "sa") and c[3] in ("PART", "ADV")
            words.append((form, prefix or "Case=Cpd" in c[5], f"{c[3]} {c[5]}"))
    return words


def _last_row(t, g):
    """Edit distance of `t` to every prefix of `g`."""
    prev = list(range(len(g) + 1))
    for a, ca in enumerate(t, 1):
        cur = [a]
        for b, cb in enumerate(g, 1):
            x = prev[b - 1] + (ca != cb)
            y = prev[b] + 1
            z = cur[b - 1] + 1
            cur.append(x if x <= y and x <= z else (y if y <= z else z))
        prev = cur
    return prev


def align(tokens, words, beam=4):
    """For each printed token (SLP1) the run of gold words it spells: [(first word, count, edit distance) or None].

    A beam search over (tokens read, gold words read): a token takes the next one or more gold words at the edit
    distance of its letters to theirs, or is passed over, or up to three gold words are, where the texts differ."""
    ft, fw = [fold(t) for t in tokens], [fold(w) for w in words]
    begins = {}  # the first letters of a gold word -> where such words stand, to find the text again after a gap
    for j, w in enumerate(fw):
        begins.setdefault(w[:4], []).append(j)
    states = {0: (0.0, None)}  # gold words read -> (cost, back pointer)
    back = []
    for t in ft:
        nxt = {}

        def offer(j, cost, ptr):
            if j not in nxt or cost < nxt[j][0]:
                nxt[j] = (cost, ptr)

        def take(j0, j, base):
            """The token as the gold words from `j` on; the least distance found."""
            run, ends = "", []
            for k in range(j, len(fw)):
                run += fw[k]
                ends.append(len(run))
                if len(run) >= len(t) + 4:
                    break
            row = _last_row(t, run[:len(t) + 8])
            # A token begins as its first word does: a short gold word left over belongs to the token before.
            base += 0.5 * (t[0] != run[0] and t[0] != "'")
            best = len(t)
            for n, e in enumerate(ends, 1):
                if e < len(row):
                    best = min(best, row[e])
                    offer(j + n, base + row[e], (j0, j, n, row[e]))
            return best

        for j0, (cost0, _) in states.items():
            offer(j0, cost0 + len(t) + 1.0, (j0, j0, 0, None))
            best = len(t)
            for skip in range(4):
                if j0 + skip >= len(fw):
                    break
                best = take(j0, j0 + skip, cost0 + sum(len(w) for w in fw[j0:j0 + skip]) + 0.5 * skip)
                if best <= 2:
                    break  # the next gold words are this token: none of them is passed over
            if best > 2 and len(t) >= 6:
                # Gold has verses that the print lacks: go on where a word begins as this token does.
                for j in [j for j in begins.get(t[:4], ()) if j0 + 4 <= j <= j0 + 400][:2]:
                    take(j0, j, cost0 + 8.0)
        back.append(nxt)
        states = dict(sorted(nxt.items(), key=lambda kv: kv[1][0])[:beam])
    out = [None] * len(ft)
    j = min(states, key=lambda s: states[s][0]) if states else 0
    for i in range(len(ft) - 1, -1, -1):
        j0, first, n, dist = back[i][j][1]
        if n:
            out[i] = (first, n, dist)
        j = j0
    return out


def _trace(cat, surface):
    """The letters of `cat` aligned with those of `surface`: the edit table, and for each place in `cat` its place
    in `surface`."""
    n, m = len(cat), len(surface)
    dp = [[0] * (m + 1) for _ in range(n + 1)]
    for i in range(1, n + 1):
        dp[i][0] = i
    for j in range(1, m + 1):
        dp[0][j] = j
    for i in range(1, n + 1):
        ci = cat[i - 1]
        for j in range(1, m + 1):
            dp[i][j] = min(dp[i - 1][j - 1] + (ci != surface[j - 1]), dp[i - 1][j] + 1, dp[i][j - 1] + 1)
    i, j = n, m
    mp, edits = [0] * (n + 1), []  # edits: places in `cat` at which a letter differs, is missing, or is put in before
    mp[n] = m
    while i > 0 or j > 0:
        if i > 0 and j > 0 and dp[i][j] == dp[i - 1][j - 1] + (cat[i - 1] != surface[j - 1]):
            if cat[i - 1] != surface[j - 1]:
                edits.append((i - 1, False))
            i, j = i - 1, j - 1
        elif i > 0 and dp[i][j] == dp[i - 1][j] + 1:
            edits.append((i - 1, False))
            i -= 1
        else:
            edits.append((i, True))
            j -= 1
        mp[i] = j
    return mp, edits


def is_sandhi_only(pieces, surface):
    """Whether the printed letters differ from those of the gold words only where sandhi changes a word: in its
    first letter and its last two. Elsewhere a difference is another reading of the text, and no judge of ours."""
    folded = [fold(p) for p in pieces]
    free, at = set(), 0
    for p in folded:
        free.update((at, at + len(p) - 1, at + len(p) - 2))
        at += len(p)
    _, edits = _trace("".join(folded), fold(surface))
    return all(i in free or (inserted and (i - 1 in free or i >= at)) for i, inserted in edits)


def is_aligned(token, run, pieces):
    """Whether a run of gold words is this token and no other text: few letters differ, and only at the junctions."""
    return run is not None and run[2] <= 2 + 3 * (run[1] - 1) and (run[2] <= 2 or run[2] * 2 <= len(token)) and is_sandhi_only(pieces, token)


def cut_offsets(pieces, surface):
    """Where the boundaries of `pieces` fall in `surface`: their letters aligned with its letters."""
    mp, _ = _trace("".join(pieces), surface)
    out, k = [], 0
    for p in pieces[:-1]:
        k += len(p)
        out.append(mp[k])
    return out


_FINAL = {"d": "t", "g": "k", "b": "p", "q": "w", "M": "m", "s": "H", "r": "H", "S": "H", "z": "H", "~": "m"}
_LENGTH = {"A": "a", "I": "i", "U": "u", "F": "f"}


def _edge(left, right, loose):
    """The letters two pieces meet with, as a junction restores them: a final in pausa, -o as -aḥ; with `loose` the
    length of a vowel is left out, which is all that tells a twin from its twin."""
    a = "H" if left.endswith("o") else _FINAL.get(left[-1], left[-1])
    b = right[0]
    return (_LENGTH.get(a, a), _LENGTH.get(b, b)) if loose else (a, b)


def compare(ours, stems, gold, cpd, surface):
    """How a division of ours stands to the gold division of the same token, as five counts.

    ours, gold: pieces in SLP1; stems[i]: our piece i is a compound stem; cpd[i]: gold piece i is a compound member.
    Returns {phantom, over, missed, under, twin, moved}: cuts of ours that gold lacks, after a word (`phantom`) or
    inside a compound that gold reads as one word (`over`); gold cuts that we lack, between words (`missed`) or
    inside a compound (`under`); cuts that agree only when the length of a restored vowel is left out (`twin`); and
    how many of the phantom cuts stand where a gold cut stands, restoring other letters (`moved`).
    """
    co = cut_offsets(ours, surface) if len(ours) > 1 else []
    cg = cut_offsets(gold, surface) if len(gold) > 1 else []
    used = set()
    n = dict(phantom=0, over=0, missed=0, under=0, twin=0, moved=0)
    for a, off in enumerate(co):
        hit = None
        for b, g in enumerate(cg):
            if b not in used and abs(off - g) <= 1 and _edge(ours[a], ours[a + 1], True) == _edge(gold[b], gold[b + 1], True):
                hit = b
                break
        if hit is None:
            n["over" if stems[a] else "phantom"] += 1
            n["moved"] += (not stems[a]) and any(abs(off - g) <= 1 for g in cg)
            continue
        used.add(hit)
        n["twin"] += _edge(ours[a], ours[a + 1], False) != _edge(gold[hit], gold[hit + 1], False)
    for b in range(len(cg)):
        if b not in used:
            n["under" if cpd[b] else "missed"] += 1
    return n


def is_exact(n):
    return not any(n[k] for k in ("phantom", "over", "missed", "under", "twin"))


def is_same_words(n, strict=False):
    """The same division into words: at most the members of a compound are shown by one and not by the other. With
    `strict` a compound of ours that gold reads as one word is not accepted: such a division may be no compound."""
    return not (n["phantom"] or n["missed"] or n["twin"] or (strict and n["over"]))
