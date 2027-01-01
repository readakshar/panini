#!/usr/bin/env python3
"""Regenerates lexicon/veda_words.go: stems and words that only the Vedic editions show, read in a Vedic text alone.

The Saṃhitās print a word mostly run into its neighbours, and the floors of gen_corpus_stems.py, made for the whole of the
literature, leave out most of what is theirs. Two things let this table ask for less:

- the text is proofread, so that a word printed twice in different surroundings is no misprint;
- the accents tell one word from two: a word has one udātta or none (6.1.158 anudāttaṃ padam ekavarjam), and a token with
  two is no evidence for any word.

A stem is declined in two inflections or more by such tokens (gen_corpus_stems.py, PARADIGMS); a word that no stem or rule
gives is listed as it stands. Neither is a known word joined to another one by sandhi. The Kṛṣṇa Yajurveda is not among the
CC0-dedicated books and is not read, nor is any book of tools/never_mined_cc0.txt. The scanned books that ocr_books.tsv approves add the words
that several of them print (veda_scans.py).

    python3 -I tools/gen_veda.py EBOOKS_DIR SCANS_DIR lexicon/veda_words.go
"""

import argparse
import collections
import re
import sys
from pathlib import Path

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import gen_corpus_stems as gen
import gen_priors as priors
import gotables
import ocr_stems
import veda_scans
import veda_text
import veda_verbs
from veda_residue import Residues
from sandhi_undo import V, VOICELESS, splits

FLOORS = {3: (3, 8), 4: (2, 4)}  # stem length -> inflections and occurrences needed
FLOOR_LONG = (2, 2)
MIN_WORD = 3
MIN_MEMBER = 4  # letters of a member of a compound that is divided and not listed
MAX_WORD = 16  # a longer one that no stem gives is two
ROUNDS = 3  # each knows the words of the one before
MIN_SURROUNDINGS = 2  # different neighbours of a listed word
SHORT_COUNT = 4  # and of one of three letters
FINALS = {"d": "t", "g": "k", "b": "p", "q": "w", "S": "H", "z": "H", "s": "H", "M": "m"}
LONG = 6  # letters of a known word that shows what it is joined to for another, known or not

SUFFIXES = "tama tamaH tamam tamA tamAH tamO tara taraH taram tarA vat vAn mAn mat tvam tvA ina iva".split()
LEANED_ON = {"cit", "yat", "tat"}  # words that share the accent of what follows, or have the only one

# Found by reading the table: two words, and pieces of one.
NOT_WORDS = set("hotaragne Satakratavindra sajUrde cidDi evAn umiti sta tan yan dva jan nyatriRam mAnam idva hyeva cEte cAti etadDi nayaH annaH aasi mEnam yadyasmA".split())


def canonical(w: str) -> str:
    """The pausa form of a printed word, where its final tells it."""
    if len(w) < 3:
        return w
    if w.endswith("~"):
        return w[:-1] + "n" if w[-2] in "AIU" else w
    if w[-1] == "o":
        return w[:-1] + "aH"
    if w[-1] == "r" and w[-2] in V:
        return w[:-1] + "H"
    if w[-1] in "yv" and w[-2] not in V:
        return w[:-1] + ("i" if w[-1] == "y" else "u")
    return w[:-1] + FINALS.get(w[-1], w[-1])


class Seen:
    """The words of the editions: occurrences, and different surroundings, of the tokens that may be one word."""

    def __init__(self, ebooks: Path, scans: Path) -> None:
        self.words: collections.Counter = collections.Counter()
        self.places: dict[str, set] = collections.defaultdict(set)
        self.books: dict[str, set] = collections.defaultdict(set)
        self.tokens: dict[tuple, int] = collections.Counter()  # as printed, with their udāttas
        accents: dict[str, list[int]] = collections.defaultdict(lambda: [0, 0])
        for book in veda_text.BOOKS:
            for line in veda_text.lines_of(ebooks, book):
                for i, token in enumerate(line):
                    word = canonical(token.word)
                    self.tokens[token.word, token.udattas] += 1
                    if token.udattas is not None:
                        accents[word][token.udattas > 1] += 1
                    self.words[word] += 1
                    self.places[word].add((line[i - 1].word if i else "", line[i + 1].word if i + 1 < len(line) else ""))
                    self.books[word].add(book)
        for word, where in veda_scans.reliable(veda_scans.words_of(scans, HERE / "never_mined_cc0.txt"), self.words).items():
            word = canonical(word)
            self.words[word] += sum(where.values())
            self.places[word] |= {(scan, "") for scan in where}
        self.total = sum(self.words.values())
        self.accented = {w for w, (one, more) in accents.items() if one}
        for word, (one, more) in accents.items():
            if more > one:
                del self.words[word]


def joins(w: str):
    """(left, right, junction): splits(), and the junctions of sandhi/veda.go, but none that no letter shows."""
    for left, right, j in splits(w):
        if j != "V|C":
            yield canonical(left), right, j
    for i in range(1, len(w) - 1):
        pre, c, suf = w[:i], w[i], w[i + 1 :]
        if w[i - 1] not in V:
            continue
        if c in V:
            yield pre, w[i:], "V V"
            if w[i - 1] == "a":
                yield pre + "H", w[i:], "V V"
        if c in "sSz" and suf[0] == c or c in "sz" and suf[0] in "kKpP":
            yield pre + "H", suf, "H+s"
        if c == "z" and suf[0] in "wW":
            yield pre + "H", {"w": "t", "W": "T"}[suf[0]] + suf[1:], "H+t"
        if c == "z" and w[i - 1] not in "aA":
            yield pre, "s" + suf.translate(str.maketrans("wWR", "tTn"))[:1] + suf[1:], "V+z"
        if c == "g" and suf[0] == "G":
            yield pre + "k", "h" + suf[1:], "k+h"
        if c in "gqb" and (suf[0] in V or suf[0] not in VOICELESS):
            yield pre + {"g": "k", "q": "w", "b": "p"}[c], suf, "k+g"
        if c == "l" and suf[0] == "l":
            yield pre + "t", suf, "t+l"
        if c == "r" and w[i - 1] in "aA":
            yield pre + "r", suf, "r+V"
        if c == "n" and suf[0] == "n" and suf[1:2] and suf[1] in V:
            yield pre + "n", suf[1:], "n+V"
        if c == "n" and suf[0] not in V + "tTdD":
            yield pre + "n", suf, "n+C"
        if c == "n" and suf[0] in "tTdD":
            yield pre + "n", suf, "n+C"
            if suf[:2] == "ts":
                yield pre + "n", suf[1:], "n+s"  # 8.3.30 naś ca


class Fused:
    """Whether a token is two known words run together."""

    def __init__(self, seen: Seen, grammar: gen.Grammar, forms: set[str], members: set[str]) -> None:
        self.seen, self.forms, self.members = seen, forms, {m for m in members if len(m) >= MIN_MEMBER}
        self.suffixes = grammar.endings | {e + d for e in ("", "a") for d in SUFFIXES}  # what a wrong cut leaves
        self.closed = {canonical(w) for w in grammar.closed if len(w) >= 2} | {"tvA", "mA", "naH", "vaH", "me", "te", "vAm", "it", "Im", "u", "A", "ca", "vA", "hi", "nu", "sam", "vi", "pra", "ni", "ta", "ma", "id", "iva", "eva", "api", "ati", "asti", "asi", "sma", "ha"}

    def is_word(self, w: str) -> bool:
        return len(w) >= 3 and (w in self.forms or self.seen.words[w] >= 2)

    def is_compound(self, w: str) -> bool:
        """Whether a known stem and a form of a known stem make `w`, with a junction that shows in no letter."""
        return any(w[:i] in self.members and (w[i:] in self.forms or w[i:] in self.members) for i in range(MIN_MEMBER, len(w) - MIN_MEMBER))

    def __call__(self, w: str) -> bool:
        if w in self.suffixes or len(w) > MAX_WORD or w.endswith(("Yca", "Sca", "cca", "tca")) or self.is_compound(w):  # paścā is known
            return True
        for left, right, _ in joins(w):
            right = canonical(right)
            if left in self.closed and (right in self.closed or self.is_word(right)) or self.is_word(left) and (right in self.closed or self.is_word(right)):
                return True
            if left in LEANED_ON and len(right) >= 3:
                return True
            if w not in self.seen.accented and min(len(left), len(right)) >= 3 and (left in self.closed or right in self.closed):
                return True
            if min(len(left), len(right)) >= 3 and any(len(x) >= LONG and self.is_word(x) for x in (left, right)):
                return True
        return False


def mine_stems(words: collections.Counter, grammar: gen.Grammar, known: set[str], is_compound) -> dict[str, int]:
    evidence, weak = gen.propose(words, grammar, known)
    used = {w for (stem, _), found in evidence.items() if stem in known for _, w in found}

    def support(key):
        free = [(i, w) for i, w in evidence[key] if w not in used]
        inflections = {i for i, _ in free}
        return len(inflections), sum(not weak[key[1], i] for i in inflections), sum(words[w] for w in {w for _, w in free})

    accepted: dict[str, int] = {s: 0 for s in known}
    ready = {key: s for key in evidence if key[0] not in known and (s := support(key))[0] >= 2}
    out: dict[str, int] = {}
    for key in sorted(ready, key=lambda k: (*(-n for n in ready[k]), k)):
        stem, final = key
        inflections, strong, count = support(key)
        cases, floor = FLOORS.get(len(stem), FLOOR_LONG)
        if len(stem) < 3 or inflections < cases or count < floor or not (strong or final == "a" and inflections > 2):
            continue
        own = {i for i, w in evidence[key] if w not in used}
        if gen.is_fragment(stem, final, grammar) or gen.lacks_own_form(stem, final, own, accepted, words):
            continue
        if ocr_stems.is_strong_base(stem, final, accepted) or final == "f" and ocr_stems.is_participle(stem, own, words):
            continue
        if final == "u" and re.search("[twD]u$", stem) and own <= ocr_stems.INFINITIVE:
            continue
        used.update(w for _, w in evidence[key])
        accepted[stem] = out[stem] = count
    return {s: n for s, n in out.items() if not gen.is_vowelled_base(s, accepted) and not is_compound(s)}


def is_shape(w: str) -> bool:
    return len(w) >= MIN_WORD and re.fullmatch("[a-zA-Z]+", w) is not None and w[-1] in V + "mHntkpwN" and w[-2] != w[-1] and not re.search("[aAiIuUfFeEoO]{2}", w) and any(c in V for c in w)


def add_residues(seen: Seen, single: collections.Counter, known: set[str], fused: "Fused") -> int:
    """Adds to `single` the words that the editions print run into others: of two tokens, or of one and by themselves."""
    count = collections.Counter({w: max(seen.words[w], 1) for w in known if seen.words[w] or w in single})
    tokens = [t for t in seen.tokens if canonical(t[0]) not in count]
    added = 0
    for word, where in Residues(count, seen.total, fused.closed, joins, canonical).mine(tokens).items():
        if word in known or not is_shape(word) or word in NOT_WORDS or len(where) + (seen.words[word] > 0) < 2:
            continue
        if fused(word) or len(word) == 3 and len(where) < SHORT_COUNT or len(word) == 4 and len(where) < 3 or word.startswith("cC"):
            continue
        added += word not in single
        single[word] = max(single[word], seen.words[word] + len(where))
    return added


def build(ebooks: Path, scans: Path):
    seen, grammar, tables = Seen(ebooks, scans), gen.Grammar(), ocr_stems.Tables()
    known = tables.members
    forms = {canonical(f) for f in gen.declined_forms({s for s in known if len(s) >= gen.MIN_LEN})}
    fused = Fused(seen, grammar, forms, known)
    single = collections.Counter({w: n for w, n in seen.words.items() if len(w) >= MIN_WORD and re.fullmatch("[a-zA-Z]+", w) and (w in forms or not fused(w))})
    closed = {canonical(w) for w in grammar.closed}
    base = forms | closed | {canonical(w) for w in grammar.verb_forms}
    residual: set[str] = set()
    for _ in range(ROUNDS):
        stems = mine_stems(single, grammar, known, fused.is_compound)
        declined = {canonical(f) for f in gen.declined_forms(set(stems))}
        ours = base | declined
        words = {w: n for w, n in single.items() if w not in ours and is_shape(w) and w not in NOT_WORDS and (w in residual or len(seen.places[w]) >= (SHORT_COUNT if len(w) == 3 else MIN_SURROUNDINGS))}
        before = set(single)
        add_residues(seen, single, ours | set(words), fused)
        residual |= set(single) - before | {w for w in single if w not in words and w not in ours and single[w] > seen.words[w]}
    printed = collections.Counter({w: n for w, n in seen.words.items() if len(w) >= 4 and re.fullmatch("[a-zA-Z]+", w) and w not in forms and w not in declined and not fused(w)})
    verbs = {c + s: n for (c, s), (n, shown) in veda_verbs.mine(printed, veda_verbs.Roots(grammar.roots)).items() if any(not grammar.is_finite(w) for w in shown)}
    return seen, stems, words, verbs, grammar


def render(seen: Seen, stems: dict[str, int], words: dict[str, int], stems_of_verbs: dict[str, int], grammar: gen.Grammar) -> str:
    ranked = sorted(stems, key=lambda s: (-stems[s], s))
    verbs = sorted((w for w in words if grammar.is_finite(w)), key=lambda s: (-words[s], s))
    others = sorted((w for w in words if not grammar.is_finite(w)), key=lambda s: (-words[s], s))
    formed = sorted(stems_of_verbs, key=lambda s: (-stems_of_verbs[s], s))
    cost = lambda n: priors.cost(n, seen.total)
    out = [
        "// GENERATED by tools/gen_veda.py: stems and words that the CC0-dedicated editions of the Saṃhitās and the Upaniṣads show\n"
        f"// ({', '.join(veda_text.BOOKS)}), or several of\n"
        "// the approved scans of the Brāhmaṇas and Sūtras (tools/ocr_books.tsv), and no other table has. They are read in a Vedic text\n"
        "// only. No dictionary, word list or annotated corpus was consulted. Costs in tenths of a nat.\n\n"
    ]
    for name, listed, counts in (("VEDA_STEMS", ranked, stems), ("VEDA_VERB_STEMS", formed, stems_of_verbs), ("VEDA_VERBS", verbs, words), ("VEDA_WORDS", others, words)):
        out.append(gen.fox_rows(name, listed))
        out.append("\n" + priors.numbers(name[:-1] + "_COSTS", [cost(counts[w]) for w in listed]) + "\n")
    return "".join(out).rstrip("\n") + "\n"


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("ebooks", type=Path)
    parser.add_argument("scans", type=Path, help="the directory with the verses of the CC0 OCR corpus, track_b_verified_verses/train")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    seen, stems, words, verbs, grammar = build(args.ebooks, args.scans)
    args.out.write_text(gotables.to_go(render(seen, stems, words, verbs, grammar)), encoding="utf-8")
    print(f"{seen.total} tokens, {len(seen.words)} words that may be one: {len(stems)} stems, {len(words)} words, {len(verbs)} verb stems")


if __name__ == "__main__":
    main()
