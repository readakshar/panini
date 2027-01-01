"""Verb stems of the Veda for gen_veda.py: those that a rule makes of a known root and that the editions print.

A class is a rule for the stem and the endings that follow it. A stem is taken when the editions print it with two of its
endings, or with one twice, and one of them no noun has.
"""

import collections
import re

import gotables
from gen_corpus_stems import LEXICON

VOWELS = "aAiIuUfFxeEoO"
REPEATS = {**{c: "c" for c in "kKcC"}, **{c: "j" for c in "gGhjJ"}, **{c: "t" for c in "tT"}, **{c: "d" for c in "dD"}, **{c: "p" for c in "pP"}, **{c: "b" for c in "bB"}, **{c: c for c in "nmyrlvSs"}}

TABLES = {
    "a": ("THEMATIC_PAST", "THEMATIC_ENDS"),
    "s": ("S_PAST", "S_ENDS"),
    "i": ("IS_PAST", "IS_ENDS"),
    "p": ("PERFECT_ENDS", "PERFECT_PARTICIPLES", "ANA_PARTICIPLES"),
    "d": ("THEMATIC_PAST", "THEMATIC_ENDS", "DESIDERATIVE_PARTICIPLES"),
    "n": ("INTENSIVE_ENDS", "INTENSIVE_PARTICIPLES", "ANA_PARTICIPLES"),
}


def endings(table: str) -> list[str]:
    return gotables.table(LEXICON / "veda_verb.go", f"VEDA_{table}")


ENDINGS = {c: [e for t in tables for e in endings(t)] for c, tables in TABLES.items()}
MIN_THEMATIC = 3  # occurrences of a stem that is no more than a root
OF_NOUNS = set("a aH am an at e i AH An At Ani eH ase ate Ava atAm AtAm ataH atI atA".split())  # endings that show no verb


class Roots:
    def __init__(self, roots: set[str]) -> None:
        self.known = {r for r in roots if len(r) >= 2}

    def grades(self, s: str):
        """What `s` may be the strengthened or weakened stem of: gām of gam, cakr of kṛ, bhūv of bhū."""
        yield s
        for a, b in (("Ay", "iIA"), ("Av", "uU"), ("ay", "iI"), ("av", "uU"), ("Ar", "f"), ("ar", "f"), ("r", "f"), ("y", "iI"), ("v", "uU"), ("uv", "uU"), ("iy", "iI"), ("ur", "f"), ("ir", "f")):
            if s.endswith(a):
                yield from (s[: -len(a)] + v for v in b)
        yield s + "A"  # tasth of sthā
        for i, c in enumerate(s):
            for weak, strong in (("i", "eE"), ("u", "oO"), ("a", "A"), ("I", "e"), ("U", "o")):
                if c in strong:
                    yield s[:i] + weak + s[i + 1 :]
            if s[i : i + 2] in ("ar", "Ar", "ra"):
                yield s[:i] + "f" + s[i + 2 :]
        if len(s) >= 2 and s[-2] not in VOWELS and s[-1] not in VOWELS:
            yield s[:-1] + "a" + s[-1]  # jagm of gam
        if s[-1] in "kgG" and len(s) > 2:
            yield s[:-1] + {"k": "c", "g": "j", "G": "h"}[s[-1]]

    def has(self, s: str) -> bool:
        return any(len(g) >= 2 and g in self.known for g in self.grades(s))

    def repeated(self, s: str, vowels: str) -> str:
        """The root part of a stem that repeats its first consonant with one of `vowels`, or nothing."""
        if len(s) < 4 or s[1] not in vowels:
            return ""
        rest = s[2:]
        first = rest[1] if rest[0] in "sSz" and rest[1] in "kKcCtTpPwW" else rest[0]
        if REPEATS.get({"z": "s", "w": "t", "W": "T", "R": "n"}.get(first, first)) != s[0]:
            return ""
        return rest.replace("zw", "st").replace("zW", "sT") if rest[:1] == "z" and rest[1:2] in "wW" else "s" + rest[1:] if rest[0] == "z" else rest


def sigma_root(stem: str) -> list[str]:
    """What an s-stem is of: mṛkṣ of mṛj, neṣ of nī, yāṃs of yam, chānts of chand."""
    if stem.endswith("kz"):
        return [stem[:-2] + c for c in "cjhSzgk"]
    if stem.endswith("ts"):
        return [stem[:-2] + c for c in "tdDT"]
    if stem.endswith("ps"):
        return [stem[:-2] + c for c in "pbB"]
    if stem.endswith("Ms"):
        return [stem[:-2] + c for c in "mns"]
    if stem[-1] == "z" and stem[-2:-1] in tuple("eEoOrfiIuU") or stem[-1] == "s" and stem[-2:-1] == "A":
        return [stem[:-1]]
    return []


def classes_of(stem: str, roots: Roots) -> str:
    """The classes whose rule may have made `stem`."""
    out = ""
    if len(stem) >= 3 and roots.has(stem) or roots.has(roots.repeated(stem, "iIuUa") or "?") or stem.endswith("kz") and any(r in roots.known for r in sigma_root(stem)):
        out += "a"
    if any(roots.has(r) for r in sigma_root(stem)):
        out += "s"
    if len(stem) >= 3 and roots.has(stem):
        out += "i"
    if roots.has(roots.repeated(stem, "aAiIuU") or "?"):
        out += "p"
    base = roots.repeated(stem, "iIu")
    if base and base[-1] in "sz" and any(roots.has(r) for r in sigma_root(base)):
        out += "d"
    heavy = roots.repeated(stem, "eoA")
    if not heavy and len(stem) >= 5 and stem[1] in "aA" and stem[2] in "rlnNmM":
        for skip in (3, 4) if stem[3] in "iI" else (3,):
            heavy = heavy or roots.repeated(stem[:2] + stem[skip:], "aA")
    if roots.has(heavy or "?"):
        out += "n"
    return out


def mine(words: collections.Counter, roots: Roots) -> dict[tuple[str, str], tuple[int, list[str]]]:
    """(class, stem) -> occurrences, and the words that show it."""
    found: dict = collections.defaultdict(set)
    for word in words:
        for bare in (word, word[1:]) if word[0] == "a" else (word,):
            for name, endings in ENDINGS.items():
                for e in endings:
                    if bare.endswith(e) and len(bare) >= len(e) + 3:
                        found[name, bare[: -len(e)]].add((e, word))
    out = {}
    for (name, stem), shown in found.items():
        endings, count = {e for e, _ in shown}, sum(words[w] for _, w in shown)
        if endings <= OF_NOUNS or len(endings) < 2 and count < 2 or name == "a" and (len(endings - OF_NOUNS) < 2 or count < MIN_THEMATIC) or name not in classes_of(stem, roots):
            continue
        out[name, stem] = count, sorted(w for _, w in shown)
    return out
