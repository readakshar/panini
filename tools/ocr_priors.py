"""What the CC0 OCR corpus says a word costs: lexicon/ocr_priors.go (gen_priors.py --ocr-dir), beside priors.go, which is
made from the ebooks alone and which this leaves as it is.

A cost is -10 ln(share), as in priors.go, of the classical text of the ebooks and the scans together:

- no work brings more than WORK_TOKENS tokens: a longer one counts in proportion, so that no epic and no second edition
  sets the shares;
- the corpus is some five times the ebooks, and a word seen three times in it would cost sixteen tenths of a nat more than
  one seen three times in them, against a chance bar (lattice/parse.go) that has not moved. So a word that passes the
  rules below costs OCR_COST above what a word seen once in the ebooks does (PRIOR_HAPAX_COST) at most, and what priors.go has a cost
  for keeps it: neither the margins between known words nor the inputs of the reranker change;
- the Vedas are not among it, neither the ebooks nor the scans (VEDIC_WORKS): what a word costs in a Vedic text stays what
  priors.go says, and a word that only this table has is a classical one there (prior_load.go).

A word needs MIN_LETTERS letters, MIN_FORM occurrences in MIN_WORKS works, no more than PER_WORK of them from one, and no
misread letter that makes it another word RIVAL times as frequent (ocr_stems.py). A stem in a short vowel as it stands is
none: where a print divides a compound, its members stand alone. Nor is one that known words make in sandhi or as a
compound (śakrādyāḥ): the lattice puts it together, and shows its members.

A shorter word, down to SHORTEST letters, is listed by itself (OCR_SHORT_WORDS) where SHORT_WORKS works print it: it shows
that such a token is no misprint of another, and says nothing of a piece of a longer one.
"""

import collections
import textwrap

import gen_corpus_stems as gen
import gotables
import gen_priors as priors
import ocr_stems
from ocr_corpus import Corpus
from ocr_stems import MIN_WORKS, PER_WORK, RIVAL, SHORT, SURE_WORKS, SWAPS, FEW_SWAPS

WORK_TOKENS = 15000
MIN_LETTERS = 6  # a shorter word is part of a longer one by chance, and lifts the floors of lexicon/reading.go there
SHORTEST, SHORT_WORKS = 3, 6
HINDI = {"nIce"}  # a word of the commentaries far more often than the locative of nīca
OCR_COST = 8  # what a word or stem of the scans costs above its share: they are not proofread
# A stem under five letters opens a compound only on this much: works that have it, and occurrences by PER_WORK.
OPENER_WORKS, OPENER_COUNT = 6, 24
PARTICLES = {"ca", "na", "vA", "tu", "hi", "sa", "mA", "eva"}
VEDIC_WORKS = {"rigveda", "samaveda", "atharvaveda", "shukla-yajurveda", "taittiriyasamhita", "taittiriyabrahmana", "aitareyabrahmana", "tandya-maha-brahmana-vol-i"}


class Pool:
    """Shares of the classical works, each up to WORK_TOKENS, by pausa spelling."""

    def __init__(self, works: dict[str, collections.Counter]) -> None:
        plain: collections.Counter = collections.Counter()
        for words in works.values():
            plain.update(words)
        known = priors.fold_finals(plain)
        self.mass: collections.Counter = collections.Counter()
        self.capped: collections.Counter = collections.Counter()
        self.raw = known
        self.works: collections.Counter = collections.Counter()
        self.total = 0.0
        for words in works.values():
            size = sum(words.values())
            weight = min(1.0, WORK_TOKENS / size) if size else 0
            self.total += weight * size
            folded: collections.Counter = collections.Counter()
            for w, n in words.items():
                w = w[:-1] + "m" if w.endswith("M") and len(w) > 1 else w
                folded[priors.pausa(w, known)] += n
            for w, n in folded.items():
                self.mass[w] += weight * n
                self.capped[w] += min(n, PER_WORK)
                self.works[w] += 1

    def is_sure(self, word: str) -> bool:
        works, few = self.works[word], len(word) < MIN_LETTERS
        if len(word) < SHORTEST or not word.isalpha() or self.capped[word] < priors.MIN_FORM or works < (SHORT_WORKS if few else MIN_WORKS):
            return False
        return not any(self.raw[o] >= RIVAL * self.raw[word] for o in ocr_stems.misread(word, SWAPS if works >= SURE_WORKS else FEW_SWAPS))

    def of_length(self, short: bool) -> list[str]:
        return [w for w in self.mass if (len(w) < MIN_LETTERS) == short and self.is_sure(w)]

    def cost(self, mass: float, most: int) -> int:
        return min(most, priors.cost(mass, self.total)) if mass > 0 else most


class Joined:
    """Whether a word is two known ones in sandhi, or a compound of known stems."""

    def __init__(self, stems: set[str], words: collections.Counter, grammar: gen.Grammar) -> None:
        self.joins, self.grammar = ocr_stems.Joins(stems, words, grammar), grammar

    def is_word(self, w: str) -> bool:
        return w in self.joins.closed or w in self.joins.forms or self.grammar.is_finite(w)

    def __call__(self, word: str) -> bool:
        return any(min(len(a), len(b)) >= 3 and (a in self.joins.inner or self.is_word(a)) and self.is_word(b) for a, b, _ in ocr_stems.undone(word))


def render(corpus: Corpus, ebooks: dict[str, collections.Counter]) -> str:
    same = ocr_stems.ebook_works({b: w for b, w in ebooks.items() if b not in priors.VEDAS})
    works = {k: v for k, v in corpus.works.items() if k not in VEDIC_WORKS}
    pool = Pool({k: works.get(k, collections.Counter()) + same.get(k, collections.Counter()) for k in sorted(works.keys() | same.keys())})
    listed = [w for row in gen.go_table("priors.go", "PADA_WORDS") for w in row.split()]
    hapax = number("PRIOR_HAPAX_COST")
    fused = {w for row in gen.go_table("priors.go", "FUSED_WORDS") for w in row.split()} | priors.FRAGMENTS
    stems = [gen.class_nasals(s) for row in gen.go_table("ocr_stems.go", "OCR_STEMS") for s in row.split()]
    tables = ocr_stems.Tables()
    members = tables.members | tables.listed | set(stems)
    barred = set(listed) | fused | {w for w in pool.mass if w.endswith(("a", "i", "u")) and gen.class_nasals(w) in members}
    is_joined = Joined(members, pool.raw, gen.Grammar())
    new = {w: pool.cost(pool.mass[w], hapax) + OCR_COST for w in pool.of_length(False) if w not in barred and not is_joined(w)}
    short = sorted(w for w in pool.of_length(True) if w not in set(listed) | fused | HINDI)
    words = priors.cheapest_first(new)
    mass, capped, spread = (collections.Counter() for _ in range(3))
    for form, owners in gen.declined_forms(set(stems)).items():
        for stem in owners if form in pool.mass else ():
            mass[stem] += pool.mass[form]
            capped[stem] += pool.capped[form]
            spread[stem] = max(spread[stem], pool.works[form])
    costs = [pool.cost(mass[s], hapax) + OCR_COST for s in stems]
    opens = [int(len(s) > SHORT - 1 or spread[s] >= OPENER_WORKS and capped[s] >= OPENER_COUNT and not leans(s)) for s in stems]
    scope = f"Scope: {len(corpus.books)} scans of {len(corpus.works)} works, text {corpus.digest}, with the ebooks of priors.go."
    return (
        "// Code generated by tools/gen_priors.py --ocr-dir; DO NOT EDIT.\n"
        "// What the CC0 OCR corpus of pre-1931 Sanskrit prints adds to priors.go: costs in classical text, -10 ln(share),\n"
        "// from the classical works of both (tools/ocr_priors.py). No book of tools/never_mined_cc0.txt was read.\n"
        + "".join(f"// {line}\n" for line in textwrap.wrap(scope, 112))
        + "\n// Words that priors.go has not, in pausa spelling, cheapest first, and what each costs.\n"
        + priors.words_table("OCR_PADA_WORDS", words)
        + priors.numbers("OCR_PADA_COSTS", [new[w] for w in words])
        + "\n// Shorter ones: words as printed tokens, no pieces of longer ones.\n"
        + priors.words_table("OCR_SHORT_WORDS", short)
        + "\n// Cost of each stem of OCR_STEMS (ocr_stems.go), in its order; and 1 for one that may open a compound.\n"
        + priors.numbers("OCR_STEM_COSTS", costs)
        + priors.numbers("OCR_STEM_OPENS", opens)
    )


def leans(stem: str) -> bool:
    """cāpa, nāpa: the letters of a particle and an upasarga in sandhi, which a compound that opens so far oftener is."""
    prefixes = set(gen.go_table("avyaya.go", "CORE_UPASARGAS"))
    return any(a in PARTICLES and b in prefixes for a, b, _ in ocr_stems.undone(stem))


def number(name: str) -> int:
    return gotables.int_const(gen.LEXICON / "priors.go", name)


def write(args) -> None:
    corpus = Corpus(args.ocr_dir, args.exclude_list, args.panini)
    text = render(corpus, gen.words_by_book(args.ebooks)[0])
    args.out.write_text(gotables.to_go(text), encoding="utf-8")
    print(f"{len(corpus.books)} scans, {len(corpus.works)} works: {len(text)} bytes")
