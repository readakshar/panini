"""The Saṃhitās and Upaniṣads of the CC0-dedicated ebooks as tokens in SLP1, each with the number of its udāttas where the
edition marks them (gen_veda.py)."""

import dataclasses
import json
import re
from pathlib import Path

import gen_corpus_stems as gen

BOOKS = ("rigveda", "samaveda", "shukla-yajurveda", "atharvaveda", "principal-upanishads")
LONGEST_RUN = 3  # udāttas in a row: a line that seems to have more has lost some of its marks
MARKS = str.maketrans({"\u1cf5": "ः", "\u1cf6": "ः", "\u1cf2": "ः", "\u1cf3": "ः", "\ua8f3": "ँ", "\ua8f2": "ँ"} | {chr(c): "ं" for c in range(0x1CE9, 0x1CF0)})
ANUDATTA, SVARITA, INDEPENDENT = "\u0952", "\u0951", "\u1cd5\u1cd6"
VOWEL_LETTERS, SIGNS = set(gen.VOWELS), set(gen.MATRAS)


@dataclasses.dataclass
class Token:
    word: str  # SLP1, `~` for a nasal vowel, spelled as lexicon/veda_spelling.go spells it
    udattas: int | None  # None where the line has no marks, or lacks some


def syllables(text: str) -> list[str]:
    """Each syllable of a Devanagari text as the accent marks behind its vowel."""
    out: list[str] = []
    for i, c in enumerate(text):
        if c in VOWEL_LETTERS or c in gen.CONSONANTS and text[i + 1 : i + 2] != "्":
            out.append("")
        elif out and c in ANUDATTA + SVARITA + INDEPENDENT:
            out[-1] += c
    return out


def udattas(marks: list[str]) -> list[bool]:
    """The unmarked syllables that no svarita before them makes monotone (the notation of the Ṛgveda)."""
    out, monotone = [], False
    for m in marks:
        out.append(not m and not monotone)
        monotone = SVARITA in m and ANUDATTA not in m or INDEPENDENT[1] in m or not m and monotone
    return out


def longest_run(flags: list[bool]) -> int:
    return max((len(r) for r in "".join("x" if f else " " for f in flags).split()), default=0)


def respell(w: str) -> str:
    """lexicon/veda_spelling.go."""
    if re.match("'[^aAiIuUfFxXeEoO]", w):
        w = "a" + w[1:]
    w = re.sub("(?<=[aiuf])C", "cC", w)
    w = re.sub("(?<=[aAiIuUfeEoO])([vyl])\\1([aAiIuUfeEoO])~", r"M\1\2", w)
    return re.sub("~(?=[kKgGcCjJwWqQtTdDpPbBnmyvSzsh])|(?<=a)~(?=r)", "M", w)


def lines_of(ebooks: Path, book: str):
    """The lines of the book, each a list of tokens."""
    scope = json.loads((ebooks / "cc0-scope.json").read_text("utf-8"))
    if book not in scope["included"]:
        raise SystemExit(f"{book}: not among the CC0-dedicated books")
    nasal, gen.MARKS["ँ"] = gen.MARKS["ँ"], "~"
    for record in json.loads((ebooks / book / "sources" / "originals.json").read_text("utf-8")):
        if record.get("language") != "sa":
            continue
        for line in re.split(r"[।॥|]", (record.get("original") or "").translate(MARKS)):
            words = [w for w in line.split() if any(c in VOWEL_LETTERS or c in gen.CONSONANTS for c in w)]
            counts = [len(syllables(w)) for w in words]
            marks = syllables(" ".join(words))
            marked = any(ANUDATTA in m or SVARITA in m for m in marks) and sum(counts) == len(marks)
            flags = udattas(marks) if marked else []
            marked = marked and longest_run(flags) <= LONGEST_RUN
            out, at = [], 0
            for w, n in zip(words, counts):
                slp = respell(gen.class_nasals(gen.undouble("".join(gen.to_slp1(w).split()))))
                out.append(Token(slp, sum(flags[at : at + n]) if marked else None))
                at += n
            if out:
                yield out
    gen.MARKS["ँ"] = nasal
