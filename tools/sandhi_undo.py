"""The inverse of external sandhi on SLP1 text, for the table generators (gen_corpus_stems.py, gen_priors.py)."""

V = "aAiIuUfFxXeEoO"
VOICELESS = "kKcCwWtTpPSzs"


def splits(t: str):
    """(left, right, junction) for every way sandhi may have joined two words into `t`: the inverse rules of
    sandhi/split.go and the unchanged joins of sandhi/unchanged.go, each named by the letters it restores."""
    for i in range(1, len(t) - 1):
        pre, c, suf, nxt = t[:i], t[i], t[i + 1 :], t[i + 1]
        merged = {"A": ("aA", "aA"), "I": ("iI", "iI"), "U": ("uU", "uU"), "e": ("aA", "iI"), "o": ("aA", "uU"), "E": ("aA", "eE"), "O": ("aA", "oO")}
        if c in merged:
            for x in merged[c][0]:
                for y in merged[c][1]:
                    yield pre + x, y + suf, f"{x}+{y}"
        if c == "a" and nxt == "r":
            for x in "aA":
                yield pre + x, "f" + t[i + 2 :], f"{x}+f"
        if c in "eo" and nxt == "'":
            yield t[: i + 1], "a" + t[i + 2 :], "e+a"
            if c == "o":
                yield pre + "aH", "a" + t[i + 2 :], "aH+a"
        if c in "yv" and nxt in V:
            if c == "v" and t[i - 1] == "A":
                yield t[: i - 1] + "O", suf, "O+V"
            if (c, nxt.lower()) not in (("y", "i"), ("v", "u")):
                for x in "iI" if c == "y" else "uU":
                    yield pre + x, suf, "i+V"
        if c in "mn" and nxt in V:
            yield t[: i + 1], suf, f"{c}+V"
        if c == "n" and nxt in "mn":
            yield pre + "t", suf, "t+N"
        if c in "cj" and nxt in "cCjJ":
            yield pre + "t", suf, "t+c"
            if nxt == "C" and t[i - 1] in V:
                yield pre, suf, "V|C"  # 6.1.73-76: the c is an augment, and the two parts stand as they are
        if c == "d" and nxt not in VOICELESS:
            yield pre + "t", suf, "t+V" if nxt in V else "t+g"
        if c == "t" and nxt in "kKpPtTsz":
            yield t[: i + 1], suf, "t+k"
        if c == "M" and nxt not in V:
            yield pre + "m", suf, "m+C"
        if c == "r" and t[i - 1] in V and t[i - 1] not in "aA" and nxt not in VOICELESS:
            yield pre + "H", suf, "H+g"
        if (c, nxt) in (("S", "c"), ("S", "C"), ("z", "w"), ("z", "W"), ("s", "t"), ("s", "T")) and t[i - 1] in V:
            yield pre + "H", suf, "H+c"
        if t[i - 1] in V and c not in V + "MH'" and not (c == "C" and t[i - 1] in "aiufx"):
            yield pre, t[i:], "V|C"
        if t[i - 1] == "H" and c in "kKpPSzs":
            yield pre, t[i:], "H|k"
