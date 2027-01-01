#!/usr/bin/env python3
"""Regenerates lexicon/priors.go: the corpus log-priors the sandhi lattice scores its paths with.

The only text read is the Sanskrit of the books listed under `included` in the ReadAkshar cc0-scope.json, through the
same reader as tools/gen_corpus_stems.py (`corpus_words`); books under `pending_audit` or `excluded` are never opened,
and no dictionary, treebank or other word list is consulted.

The tables; a cost is in tenths of a nat, -10 ln(share), and stands in an array of numbers beside its words:

  PADA_WORDS         free-standing words seen MIN_FORM times or more in the books, cheapest first: a word's place is
                     its place in the two arrays of costs;
  PADA_COSTS         what each costs in a Vedic text: its share of the tokens of all the books;
  PADA_CLASSICAL_COSTS  and in classical Sanskrit: its share of the books that are no Veda, or NO_CLASSICAL where
                     only the Vedas have it, which costs a surcharge there;
  STEM_COSTS,        the stems of CORPUS_STEMS, in that table's order, by the share of their free-standing forms, in
  VEDIC_STEM_COSTS   the same two strata;
  STEM_IS_COMPOUND   1 for a corpus stem that is two stems, each more frequent than the whole (parama + ātman): one
                     word whose members are shown;
  TABLE_STEMS,       the stems of the attested hand-written tables (stems.go, epic_stems.go) that are no corpus
  TABLE_STEM_COSTS,  stems, by the share of the free-standing forms that are theirs alone, in the same two strata:
  ..._CLASSICAL_COSTS megha is in a table and the books print meghaḥ. A table stem they print in no form of its own
                     is absent;
  SUP_END_COSTS      the case endings of lexicon/sup_tables.go, in that table's order, by the share of each among
                     the free-standing forms of the corpus stems with its stem final, outside the Vedas: -am and
                     -aḥ are common, a dual or an accusative plural in -īḥ rare;
  PADA_JUNCTION_COSTS,  the sandhi junctions by their code (lexicon/prior_load.go), by how often each one joins two
  SAMASA_JUNCTION_COSTS words, or two members of a compound, inside one printed token, among all such junctions. Only
                     a token with a single reading as two frequent padas, or as a frequent stem and a form of one,
                     is counted;
  FUSED_WORDS        entries of those hand-written tables that the books print and that are two more frequent padas
                     in sandhi (caiva, kiṃtu, tadeva): no word of their own.

Every word of the output is one the books print, or a stem of which they print a form: legacy_stems.go, whose
sources are not audited, is never read (tools/bench_lexicon.py checks both).

With --legacy the output is lexicon/legacy_priors.go instead: what the same books say of the entries of
legacy_stems.go (which of them are two padas in sandhi, and what the stems cost whose forms the books print). It is
no part of the clean lexicon: it is loaded with legacy_stems.go, left out under --strict-provenance, and goes when
that file does.

A printed token is listed whatever it is: a prior is the cost of a reading that the grammar of this repository
establishes on its own, and a token that is two words in sandhi gets no reading as one from being frequent.

    python3 -I tools/gen_priors.py EBOOKS_DIR lexicon/priors.go [--without BOOK] [--lexicon DIR]
    python3 -I tools/gen_priors.py EBOOKS_DIR lexicon/legacy_priors.go --legacy

With --ocr-dir the output is lexicon/ocr_priors.go: what the CC0 OCR corpus adds (ocr_priors.py). It reads priors.go and
ocr_stems.go, so it comes after both:

    python3 -I tools/gen_priors.py EBOOKS_DIR lexicon/ocr_priors.go --ocr-dir .../track_b_verified_verses/train
"""

import argparse
import collections
import math
import re
import sys
import textwrap
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import gen_corpus_stems as gen
import gotables
from sandhi_undo import splits

MIN_FORM = 3  # occurrences of a free-standing word before it is a prior of its own
FRAGMENTS = {"ste", "maha"}  # printed apart, and no words: nama ste for namas te; mahas and mahe before a vowel
MIN_JOINED = 5  # occurrences of each half of a token counted as a junction
MIN_PLAIN_HALF = 4  # letters of each half where no letter shows the junction: shorter ones meet by chance (ṛte + na)
MAX_COST = 250
FORM_COST = 12  # a common case ending (COST_FORM of lexicon/reading.go)
V = gen.SLP_VOWELS
VEDAS = ("rigveda", "samaveda", "atharvaveda", "shukla-yajurveda", "krishna-yajurveda")
SMOOTH_SAMASA = 20  # junctions between padas added to those inside compounds, which are too few to stand alone
VEDIC_ONLY_COST = 40  # tenths of a nat by which a word that only the Vedas have is rarer in any other text


def cost(count: float, total: float) -> int:
    return min(MAX_COST, round(10 * math.log(total / count)))


def fold_finals(words: collections.Counter) -> collections.Counter:
    """Counts by pausa spelling: -ṃ is -m, and a final that sandhi with the next word made (-o, -r, -ś, -d, -y) goes
    to the pausa form when the corpus has that form too. A spelling it has only so stays as it is."""
    plain: collections.Counter = collections.Counter()
    for word, n in words.items():
        plain[word[:-1] + "m" if word.endswith("M") and len(word) > 1 else word] += n
    folded: collections.Counter = collections.Counter()
    for word, n in plain.items():
        folded[pausa(word, plain)] += n
    return folded


def pausa(word: str, known) -> str:
    if len(word) < 2 or len(word) < 3 and word[-1] != "o":
        return word
    head, last, before = word[:-1], word[-1], word[-2]
    if last == "o":
        restored = head + "aH"
    elif last in "rsSz" and before in V:
        restored = head + "H"
    elif last == "d":
        restored = head + "t"
    elif last in "yv" and before not in V:
        restored = head + ("i" if last == "y" else "u")
    else:
        return word
    return restored if restored in known else word


def inner_forms(stem: str) -> list[str]:
    """A stem as it stands before the next member: bare, and an s-stem also as sandhi leaves it (mano-, manaḥ-)."""
    forms = [gen.inner_form(stem)]
    if stem.endswith("as"):
        forms += [stem[:-2] + "o", stem[:-1] + "H"]
    elif stem.endswith(("is", "us")):
        forms.append(stem[:-1] + "H")
    return forms


class Padas:
    """What the grammar of this repository reads as one word: the test a token must pass to be a prior."""

    def __init__(self) -> None:
        self.grammar = gen.Grammar()
        self.ranked = [s for row in gen.go_table("corpus_stems.go", "CORPUS_STEMS") for s in row.split()]
        self.stems = self.ranked + [s for row in gen.go_table("corpus_stems.go", "OBLIQUE_STEMS") for s in row.split()]
        self.forms = gen.declined_forms({gen.class_nasals(s) for s in self.stems})
        self.fixed = set(gen.go_table("extra_members.go", "FIXED_NOMINALS"))
        self.closed = {w[:-1] + "m" if w.endswith("M") else w for w in self.grammar.closed}
        avyayas = [("avyaya.go", "CORE_AVYAYAS"), ("epic_stems.go", "EXTRA_AVYAYAS"), ("avyaya_gana.go", "GANA_AVYAYAS")]
        self.avyayas = {w[:-1] + "m" if w.endswith("M") else w for path, name in avyayas for w in gen.go_table(path, name)}
        self.names = {gen.class_nasals(s) for row in gen.go_table("samjna.go", "SAMJNA_STEMS") for s in row.split()}
        self.inner: dict[str, str] = {"mahA": "mahat"}  # compound form -> its stem
        for stem in self.stems:
            if len(stem) >= gen.MIN_LEN:
                for form in inner_forms(gen.class_nasals(stem)):
                    self.inner.setdefault(form, gen.class_nasals(stem))
        self.prefixes = set(gen.go_table("avyaya.go", "CORE_UPASARGAS"))  # joined to a verb, they are part of it

    def is_pada(self, word: str) -> bool:
        return word in self.closed or word in self.forms or word in self.fixed or self.grammar.is_finite(word)


def stem_counts(folded: collections.Counter, padas: Padas) -> collections.Counter:
    """Free-standing forms of each stem."""
    seen: collections.Counter = collections.Counter()
    for form, owners in padas.forms.items():
        for stem in owners:
            seen[stem] += folded[form]
    return seen


MAX_END_COST = 60


def ending_costs(folded: collections.Counter, padas: Padas) -> list[int]:
    """Cost of each (ending, stem final) of sup_tables.go among the forms of the corpus stems with that final. A
    form goes to the most frequent stem it may be of, as at run time; an ending in anusvāra costs what its twin
    in -m does, and one of the pronominal declension what a common ending does."""
    ends, finals = gen.go_table("sup_tables.go", "SUP_ENDS"), gen.go_table("sup_tables.go", "SUP_FINALS")
    rank = {gen.class_nasals(stem): i for i, stem in enumerate(padas.ranked)}
    by_last = collections.defaultdict(list)
    for i, ending in enumerate(ends):
        by_last[ending[-1]].append(i)
    count = [0] * len(ends)
    for word, n in folded.items():
        if not word.isalpha() or word in padas.closed:
            continue
        best = None
        for i in by_last.get(word[-1], ()):
            if finals[i].startswith("*") or len(word) < len(ends[i]) + 2 or not word.endswith(ends[i]):
                continue
            r = rank.get(word[: len(word) - len(ends[i])] + finals[i])
            if r is not None and (best is None or r < best[0]):
                best = (r, i)
        if best is not None:
            count[best[1]] += n
    total: collections.Counter = collections.Counter()
    for i, final in enumerate(finals):
        total[final] += count[i]
    sizes = collections.Counter(finals)
    costs = [min(MAX_END_COST, max(0, round(10 * math.log((total[f] + 0.5 * sizes[f]) / (count[i] + 0.5))))) for i, f in enumerate(finals)]
    twin = {(ending, final): i for i, (ending, final) in enumerate(zip(ends, finals))}
    for i, (ending, final) in enumerate(zip(ends, finals)):
        if final.startswith("*"):
            costs[i] = FORM_COST
        elif ending.endswith("M") and (ending[:-1] + "m", final) in twin:
            costs[i] = costs[twin[ending[:-1] + "m", final]]
    return costs


# The hand-written tables whose every entry the included books attest. legacy_stems.go is not among them: its
# sources are not audited, and nothing of it may reach the output.
STEM_TABLES = (("stems.go", "CORE_STEMS"), ("epic_stems.go", "EPIC_STEMS"))
HAND_TABLES = (("stems.go", "CORE_STEMS"), ("stems.go", "CORE_WORDS"))
# Read with --legacy only, for legacy_priors.go.
LEGACY_STEM_TABLES = (("legacy_stems.go", "LEGACY_STEMS"), ("legacy_stems.go", "LEGACY_LEMMAS"))
LEGACY_HAND_TABLES = (("legacy_stems.go", "LEGACY_STEMS"), ("legacy_stems.go", "LEGACY_WORDS"))


def glide_twins(stem: str) -> set[str]:
    """Forms that a stem in -ī or -ū shares with the stem in -ya or -va which the same letters spell: before a vowel
    ending its vowel is y or v (6.1.77), and ālasyaḥ is the nominative of ālasya before it is a plural of ālasī."""
    if stem[-1] not in "IU":
        return set()
    base = stem[:-1] + ("y" if stem[-1] == "I" else "v")
    return set(gen.declined_forms({base + "a", base + "A"}))


def table_stem_counts(strata: list[collections.Counter], padas: Padas, fused: set[str], tables, audited: bool = True) -> list[collections.Counter]:
    """Free-standing forms, per stratum, of each stem of `tables` that is no corpus stem, under the table's spelling.
    A form that is also a closed-class word, a finite verb or a form of a corpus stem is theirs (kutaḥ is no kuta).
    An entry of a table that is not `audited` is a stem only by what the books show: a form that it shares with the
    stem in -ya or -va counts beside one that is its own, and not alone (śaraṇyaḥ shows no śaraṇī, asatyā no asatī)."""
    own = {gen.class_nasals(stem) for stem in padas.stems}
    spelled: dict[str, list[str]] = collections.defaultdict(list)
    for path, name in tables:
        for row in gen.go_table(path, name):
            for entry in row.split():
                if gen.class_nasals(entry) not in own and entry not in fused and len(entry) >= gen.MIN_LEN:
                    spelled[gen.class_nasals(entry)].append(entry)
    forms = {
        form: owners
        for form, owners in gen.declined_forms(set(spelled)).items()
        if any(stratum[form] for stratum in strata) and not (form in padas.forms or form in padas.closed or padas.grammar.is_finite(form))
    }
    twins = {stem: set() if audited else glide_twins(stem) for stem in spelled}
    shown = {stem for form, owners in forms.items() for stem in owners if form not in twins[stem]}
    seen = [collections.Counter() for _ in strata]
    for form, owners in forms.items():
        for counts, stratum in zip(seen, strata):
            if stratum[form]:
                for stem in owners & shown:
                    for entry in spelled[stem]:
                        counts[entry] += stratum[form]
    return seen


def devrddhi(base: str) -> str:
    """`base` with the vṛddhi of its first vowel undone (sāmān- -> samān-), or "" when it has none."""
    plain = {"A": "a", "E": "i", "O": "u"}
    for i, c in enumerate(base):
        if c in V:
            return base[:i] + plain[c] + base[i + 1 :] if c in plain else ""
    return ""


def is_derivative(stem: str, stems: set[str], padas: Padas, depth: int = 2) -> bool:
    """A stem that is one word by derivation, however its letters divide: a known stem under one or two upasargas
    (sam-ā-gata), or the abstract in -ya of one, with vṛddhi (sāmānya of samāna, 5.1.124)."""
    for u in padas.prefixes:
        rest = stem[len(u) :]
        if stem.startswith(u) and (rest in stems or depth > 1 and is_derivative(rest, stems, padas, depth - 1)):
            return True
    return stem.endswith("ya") and devrddhi(stem[:-2]) + "a" in stems


def compound_stems(seen: collections.Counter, padas: Padas) -> set[str]:
    """Corpus stems that are two stems, each seen more often than the whole, joined as compound members are. A proper
    name is one word whatever its letters spell, and so is a derivative."""
    stems = {gen.class_nasals(s) for s in padas.ranked}
    found = set()
    for stem in sorted(stems - padas.names):
        if is_derivative(stem, stems, padas):
            continue
        for left, right, _ in splits(stem):
            owner = padas.inner.get(left)
            if owner and right in stems and min(len(left), len(right)) >= gen.MIN_LEN and min(seen[owner], seen[right]) > seen[stem]:
                found.add(stem)
                break
    return found


def fused_words(folded: collections.Counter, padas: Padas, tables, avyayas: bool) -> set[str]:
    """Entries of `tables`, and with `avyayas` of the indeclinables, that are two padas in sandhi, each of them more
    frequent than the whole (caiva, kiṃtu, tadeva, ubhayorapi). Only a junction that changes a letter counts: a long ā inside a word is no
    sign of two (sāyam), and an indefinite in -cit or -cana is one word (kiṃcit, kathaṃcana). An indeclinable is
    tested whatever else it is; a stem or listed word only when the grammar does not read it as one pada by its own
    means (vastu, tattvam, māṃsa stay)."""
    def frequent(word: str, than: int) -> bool:
        return len(word) >= 2 and folded[word] >= MIN_JOINED and folded[word] > than and padas.is_pada(word) and word not in padas.prefixes

    def is_gerund(word: str) -> bool:
        # A gerund in -tvā takes no prefix, so that whatever pada stands before it is another word (ity uktvā,
        # yaj jñātvā): it need not be more frequent than the two together.
        return len(word) >= 5 and word.endswith(("tvA", "wvA", "DvA")) and folded[word] > 0

    def is_compound(word: str) -> bool:
        return any(len(left) >= gen.MIN_LEN and left in padas.inner and right in padas.forms for left, right, _ in splits(word))

    def is_two(word: str, plain: tuple[str, ...] = ()) -> bool:
        for left, right, junction in splits(word):
            lengthened = junction[0] in "aiu" and junction[-1].lower() == junction[0].lower() or junction[0] in "AIU" and junction[-1].lower() == junction[0].lower()
            if junction in ("V|C", "H|k") or lengthened or right in ("cit", "cana"):
                continue
            # A stem has an m or anusvāra of its own (māṃsa is no mām + sa, pūrṇamāsa no pūrṇam + āsa): there only a
            # final m before the vowel of a word of four letters or more is a junction (kāraṇam ucyate), and none
            # where a stem ends before that vowel (paramātmā is parama + ātmā).
            if junction in plain and (junction != "m+V" or len(left) < 3 or len(right) < 4 or is_compound(word)):
                continue
            if frequent(left, folded[word]) and (frequent(right, folded[word]) or is_gerund(right)):
                return True
        return False

    found = {word for word in padas.avyayas if is_two(word)} if avyayas else set()
    own = {gen.class_nasals(stem) for stem in padas.stems} | padas.names
    for path, name in tables:
        for row in gen.go_table(path, name):
            for entry in row.split():
                word = entry[:-1] + "m" if entry.endswith("M") else entry
                # An anusvāra or m inside a stem is no junction (māṃsa is no mām + sa).
                if gen.class_nasals(word) not in own and not padas.is_pada(word) and is_two(word, ("m+C", "m+V")):
                    found.add(word)
    return found


def junction_counts(words: collections.Counter, folded: collections.Counter, padas: Padas) -> tuple[collections.Counter, collections.Counter]:
    """How often each junction is the only reading of a token as pada + pada, and as stem + form of a stem."""
    def frequent(word: str) -> bool:
        return len(word) >= 2 and folded[word] >= MIN_JOINED and padas.is_pada(word)

    seen = stem_counts(folded, padas)
    between_padas: collections.Counter = collections.Counter()
    in_compounds: collections.Counter = collections.Counter()
    for token, n in sorted(words.items()):
        if not token.replace("'", "").isalpha() or padas.is_pada(pausa(token[:-1] + "m" if token.endswith("M") else token, folded)):
            continue
        found = set()
        for left, right, junction in splits(token):
            right = pausa(right[:-1] + "m" if right.endswith("M") else right, folded)
            if junction in ("V|C", "H|k") and min(len(left), len(right)) < MIN_PLAIN_HALF:
                continue
            if frequent(left) and frequent(right) and left not in padas.prefixes:
                found.add((left, right, junction, False))
            elif len(left) >= gen.MIN_LEN and seen[padas.inner.get(left, "")] >= MIN_JOINED and right in padas.forms and len(right) >= gen.MIN_LEN:
                found.add((left, right, junction, True))
        if len(found) == 1:
            _, _, junction, compound = found.pop()
            (in_compounds if compound else between_padas)[junction] += n
    return between_padas, in_compounds


NO_CLASSICAL = 255  # in a classical cost: only the Vedas have the word (lexicon/prior_load.go)


def words_table(name: str, words: list[str]) -> str:
    rows = textwrap.wrap(" ".join(words), 110, break_long_words=False, break_on_hyphens=False)
    return f"const {name}: [{len(rows)}]str = [\n" + "".join(f'    "{row}",\n' for row in rows) + "]\n"


def numbers(name: str, values: list[int]) -> str:
    assert all(0 <= v <= 255 for v in values), name
    rows = textwrap.wrap(", ".join(map(str, values)) + ",", 112)
    return f"const {name}: [{len(values)}]u8 = [\n" + "".join(f"    {row}\n" for row in rows) + "]\n"


def cheapest_first(costs: dict[str, int]) -> list[str]:
    return sorted(costs, key=lambda word: (costs[word], word))


def junction_codes() -> tuple[dict[str, int], int]:
    """The code of each junction and how many there are, as lexicon/prior_load.go numbers them."""
    source = gen.LEXICON / "prior_load.go"
    keys = gotables.table(source, "_JUNCTION_KEYS")
    left, right = (gotables.string_const(source, name) for name in ("_LEFT_VOWELS", "_RIGHT_VOWELS"))
    codes = {key: i for i, key in enumerate(keys)}
    codes.update({f"{x}+{y}": len(keys) + a * len(right) + b for a, x in enumerate(left) for b, y in enumerate(right)})
    return codes, len(keys) + len(left) * len(right)


def junction_table(name: str, costs: dict[str, int]) -> str:
    """By code; a junction the books never show costs what the rarest of its kind does."""
    codes, count = junction_codes()
    values = [max(costs.values())] * count
    for key, c in costs.items():
        values[codes[key]] = c
    return numbers(name, values)


def clean_fused(words: collections.Counter, folded: collections.Counter, padas: Padas) -> set[str]:
    """The fused entries of the attested tables: those that the books themselves print as one token."""
    printed = {w[:-1] + "m" if w.endswith("M") and len(w) > 1 else w for w in words}
    return fused_words(folded, padas, HAND_TABLES, True) & printed


def table_stem_costs(tabled: list[collections.Counter], totals: list[int]) -> tuple[dict[str, int], dict[str, int]]:
    """What each stem costs in all the books and outside the Vedas, where one that only the Vedas inflect costs what
    a Vedic word does."""
    vedic = {stem: cost(n, totals[1]) for stem, n in tabled[1].items()}
    return vedic, {stem: cost(tabled[0][stem], totals[0]) if tabled[0][stem] else min(MAX_COST, v + VEDIC_ONLY_COST) for stem, v in vedic.items()}


def render_legacy(words: collections.Counter, classical: collections.Counter, books: list[str], digest: str) -> str:
    padas = Padas()
    strata = [fold_finals(classical), fold_finals(words)]
    totals = [sum(classical.values()), sum(words.values())]
    clean = clean_fused(words, strata[1], padas)
    fused = fused_words(strata[1], padas, LEGACY_HAND_TABLES, False) - clean
    priced = table_stem_counts(strata, padas, clean, STEM_TABLES)[1]  # priors.go has these
    tabled = [collections.Counter({s: n for s, n in counts.items() if s not in priced}) for counts in table_stem_counts(strata, padas, clean | fused, LEGACY_STEM_TABLES, audited=False)]
    vedic, outside = table_stem_costs(tabled, totals)
    stems = cheapest_first(vedic)
    return (
        "// Code generated by tools/gen_priors.py --legacy; DO NOT EDIT.\n"
        "// What the CC0 books of priors.go say of the entries of legacy_stems.go, whose sources are not audited: no part\n"
        "// of the clean lexicon. Loaded with legacy_stems.go, left out under --strict-provenance, and gone when it goes.\n"
        + f"// Scope: {len(books)} books, text sha256 {digest}.\n"
        + "\n// Legacy stems whose own forms the books print, cheapest first, by the share of those forms: in all the books,\n"
        + "// and outside the Vedas.\n"
        + words_table("LEGACY_TABLE_STEMS", stems)
        + numbers("LEGACY_TABLE_STEM_COSTS", [vedic[s] for s in stems])
        + numbers("LEGACY_TABLE_STEM_CLASSICAL_COSTS", [outside[s] for s in stems])
        + "\n// Legacy entries that are two more frequent padas of the books in sandhi: no single word.\n"
        + words_table("LEGACY_FUSED_WORDS", sorted(fused))
    )


def render(words: collections.Counter, classical: collections.Counter, books: list[str], digest: str) -> str:
    padas = Padas()
    strata = [fold_finals(classical), fold_finals(words)]  # the books that are no Veda; all of them
    totals = [sum(classical.values()), sum(words.values())]
    folded = strata[1]
    fused = clean_fused(words, folded, padas)
    seen = [stem_counts(stratum, padas) for stratum in strata]
    compounds = compound_stems(seen[1], padas)
    vedic_tabled, classical_tabled = table_stem_costs(table_stem_counts(strata, padas, fused, STEM_TABLES), totals)

    def is_prior(word: str, n: int) -> bool:
        return n >= MIN_FORM and word.isalpha() and word not in fused and word not in FRAGMENTS

    forms = [{w: cost(n, total) for w, n in stratum.items() if is_prior(w, n)} for stratum, total in zip(strata, totals)]
    listed = cheapest_first(forms[1])
    ranked = [gen.class_nasals(stem) for stem in padas.ranked]
    vedic_stems = [cost(max(seen[1][stem], 0.5), totals[1]) for stem in ranked]
    # A stem that only the Vedas inflect costs elsewhere what a Vedic word does there (prior_load.go).
    stems = [cost(seen[0][stem], totals[0]) if seen[0][stem] else min(MAX_COST, v + VEDIC_ONLY_COST) for stem, v in zip(ranked, vedic_stems)]
    table_stems = cheapest_first(vedic_tabled)
    between, inside = junction_counts(words, folded, padas)
    keys = sorted(set(between) | set(inside))
    # A junction costs what its kind does (between padas, inside a compound) and then what it does among its kind.
    joined = sum(between.values()) + sum(inside.values())
    share = {j: (between[j] + 0.5) / (sum(between.values()) + 0.5 * len(keys)) for j in keys}
    pada_costs = {j: cost(share[j] * sum(between.values()), joined) for j in keys}
    samasa_costs = {j: cost((inside[j] + SMOOTH_SAMASA * share[j]) * sum(inside.values()), (sum(inside.values()) + SMOOTH_SAMASA) * joined) for j in keys}
    scope = textwrap.wrap(f"Scope: {len(books)} books, text sha256 {digest}: {', '.join(books)}.", 112, break_on_hyphens=False)
    return (
        "// Code generated by tools/gen_priors.py; DO NOT EDIT.\n"
        "// Corpus log-priors of the sandhi lattice, mined from the CC0-dedicated public-domain Sanskrit editions of\n"
        "// ReadAkshar (the `included` books of its cc0-scope.json) and from nothing else. A cost is -10 ln(share).\n"
        + "".join(f"// {line}\n" for line in scope)
        + f"\nconst PRIOR_TOKENS: i64 = {totals[1]}\n"
        + f"const PRIOR_HAPAX_COST: i64 = {cost(1, totals[0])}\n"
        + f"const VEDIC_ONLY_COST: i64 = {VEDIC_ONLY_COST} // what a word or stem that only the Vedas have costs more in any other text\n"
        + f"\n// Free-standing words seen {MIN_FORM} times or more in the books, in pausa spelling, cheapest first.\n"
        + words_table("PADA_WORDS", listed)
        + "\n// What each costs in a Vedic text, by its share of all the books; and outside the Vedas, by its share of the\n"
        + f"// books that are none: {NO_CLASSICAL} for a word seen under {MIN_FORM} times there.\n"
        + numbers("PADA_COSTS", [forms[1][w] for w in listed])
        + numbers("PADA_CLASSICAL_COSTS", [forms[0].get(w, NO_CLASSICAL) for w in listed])
        + "\n// Cost of each corpus stem, in the order of CORPUS_STEMS (corpus_stems.go), outside the Vedas and in them; and\n"
        + "// 1 for a stem that is two stems, each more frequent than the whole.\n"
        + numbers("STEM_COSTS", stems)
        + numbers("VEDIC_STEM_COSTS", vedic_stems)
        + numbers("STEM_IS_COMPOUND", [int(stem in compounds) for stem in ranked])
        + "\n// Stems of the hand-written tables whose own forms the books print, cheapest first, by the share of those forms:\n"
        + "// in all the books, and outside the Vedas.\n"
        + words_table("TABLE_STEMS", table_stems)
        + numbers("TABLE_STEM_COSTS", [vedic_tabled[s] for s in table_stems])
        + numbers("TABLE_STEM_CLASSICAL_COSTS", [classical_tabled[s] for s in table_stems])
        + "\n// Cost of each case ending, in the order of SUP_ENDS (sup_tables.go), among the forms of its stem final.\n"
        + numbers("SUP_END_COSTS", ending_costs(strata[0], padas))
        + "\n// Junctions inside a printed token, by their code (prior_load.go): between two padas, and inside a compound.\n"
        + junction_table("PADA_JUNCTION_COSTS", pada_costs)
        + junction_table("SAMASA_JUNCTION_COSTS", samasa_costs)
        + "\n// Entries of the hand-written tables that the books print as two more frequent padas in sandhi: no single word.\n"
        + words_table("FUSED_WORDS", sorted(fused))
    )


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("ebooks", type=Path)
    parser.add_argument("out", type=Path)
    parser.add_argument("--without", default="", metavar="BOOK", help="leave one included book unread")
    parser.add_argument("--lexicon", type=Path, metavar="DIR", help="read the tables of this tree, not of the tool's own")
    parser.add_argument("--legacy", action="store_true", help="write legacy_priors.go: what the books say of legacy_stems.go")
    gen.add_ocr_options(parser)
    args = parser.parse_args()
    if args.lexicon:
        gen.LEXICON = args.lexicon.resolve()
    if args.ocr_dir:
        import ocr_priors

        return ocr_priors.write(args)
    words, books, digest = gen.corpus_words(args.ebooks, args.without)
    classical, _, _ = gen.corpus_words(args.ebooks, ",".join([args.without, *VEDAS]))
    text = (render_legacy if args.legacy else render)(words, classical, books, digest)
    args.out.write_text(gotables.to_go(text), encoding="utf-8")
    print(f"{len(books)} books ({', '.join(books)}): {sum(words.values())} tokens; {len(text.splitlines())} lines")


if __name__ == "__main__":
    main()
