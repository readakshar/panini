"""Nominal stems that the CC0 OCR corpus shows and no table has: lexicon/ocr_stems.go (gen_corpus_stems.py --ocr-dir).

The evidence is that of gen_corpus_stems.py, declined forms in at least two inflections, at the same absolute floors.
Scans repeat their mistakes, so that a stem has to pass more than one of the audited books does:

- the forms stand in MIN_WORKS different works, SHORT_WORKS for a stem of SHORT letters or fewer, and no work gives a
  form more than PER_WORK of its occurrences;
- two of its inflections are printed as words of their own in more than one work between them;
- no stem one misread letter away (LIKE, LESS_LIKE) has RIVAL times its occurrences: mahāvāhu is mahābāhu;
- a stem that is known ones joined is left out: the lattice puts it together, and shows its members, where a stem of
  its own would be shown undivided. So is one that begins or ends as a closed-class word in sandhi with a known one.

The table is written from nothing at every run: only the corpus, the ebooks and the other tables decide what it has.
"""

import collections
import re
import textwrap

import gen_corpus_stems as gen
import gotables
from ocr_corpus import Corpus
from sandhi_undo import splits

MIN_WORKS, SHORT_WORKS, SHORT = 2, 3, 5
PER_WORK = 6  # occurrences of one form that one work may bring
RIVAL = 10

# Letters that scans of Devanagari take for each other, in SLP1; each pair both ways. LIKE are those whose signs differ by a
# stroke. Of the others a mistake is rare enough that a stem of SURE_WORKS works is no mistake: rāga beside rāma.
LIKE = "b>v B>m K>rav G>D y>T p>z k>P c>v n>t d>Q M> H>"
LESS_LIKE = """w>Q q>N r>s j>Y l>t c>j g>m R>N d>h D>v s>m n>l p>y z>y S>s D>d B>b T>t q>d w>t R>n i>I u>U e>E o>O f>F A>o
    sv>K Gn>mn hn>hv v>W G>v f>u S>g f>i pl>pr"""
SURE_WORKS = 5


def both_ways(pairs: str) -> dict[str, set[str]]:
    swaps = collections.defaultdict(set)
    for a, b in (p.split(">") for p in pairs.split()):
        swaps[a].add(b)
        if b:
            swaps[b].add(a)
    return dict(swaps)


SWAPS, FEW_SWAPS = both_ways(LIKE), both_ways(LIKE + " " + LESS_LIKE)

# What passes every rule and is no stem, found by reading the table: fused words, verbs, abbreviations.
NOT_STEMS = set(
    """
    bahunokta tasyAnta nAhameta punareta tayoreka kimeta gfRAti kAraBUti matsTan brahmacAriRa sahasriRa vftrahaRa SokalAlas
    vipakzas hfzwamAnas SudDamAnas prItamAnas viGan rAjarza uktavanta dvanda rAkzas patya brava cakrama Adada
    kfzRAjin mahA vastf manoyuja vizRurya nakzamARa dfzwavya saptadin
    marva Sapta nAsa pravfti cetyAdi kuryAttA mamAna tadityarTa
    vAca kuta sadya kurya Sreya brUya cEta cEka nEta evameta cetyarTa mahAvAhu jAnIya kurva cAnta cCandas cCAyA
    cCinna nAnfta maharza patnya pitrAdi piturAjYA tadeta punarA punarya punarasmA rAjaMstvA cintayatasta
    asminna hantumudyata hantyapara hutvAgni ivAmBas devandeva devErdatta devAvaSvin jagada mandaDI viSvasI
    pratyA santya saMman pariha evEka SApAnta SApasyAnta somasyAMSa svAhAnta BarturAjYA Bavantya Bavetsuta
    Samyat Baginya dadyAdvipra dvAviMSa dinEka AdityAdI anujagmurmahAtman anuzWa vyanta cAhava cAsamBava
    cEvameka cASvasahasra hudaya vidyAtta praSca yaduBi agninAgni aBrAdi aSvEryukta dAkziRyenetara hAsyEtA
    rUpeRApratima puruzavyAvra SucayadBirarka SfRuzvAvahita DanuzpARi Saradftu Satrumna kevalameka
    kriyAvadvEDarmyAnnizkriya mahatta nodyAna nyarTa nOrUpa niranuman peSvarya praTamama putrakfTa pruvaNgama
    sanDeyatA sitatvis strIpuMsu stanayinnu sasarpa sacCabda tAcCabdya tadasra tadvocedamfta tamakratu tvarDa
    vijYAnamA kAmamA yadAji yajYAKya vyatIya jamAna asmABirdatta prAma hariva puroDa sumaha paScan nAvan mantva
    pata tatastA praha svan bruva samuda ruca muda niDa BArya jAna mahIya vAya vyaDa vyAKya prAda pravfta mahitf
    varIya vasIya daDanva daDma pranTa maDvan guSrUzA dizwI tUzRI WyApAra suhfdi jAhvavI jagadya jagatAmISa
    yaSaKin tapaKin manaKinI saraKatI taraKin yaSaKinI mahAMsta ityAsa hiMsya kaScinmA yadyasmA syAttA
    syAduttara kuryAtta
    """.split()
)


# Stems that let in more misprints than words. Of each it was counted how many tokens of the scans read here it alone
# verifies, and how many one-letter corruptions of their words (tools/bench_lexicon.py, PAIRS; eight of each word that two
# works have). These verify three tokens or fewer, and let in more corruptions than that: bhāmin is read out of a misread
# svāmī, kāmī and mahābhāga. Participles in -at and the common nouns that cost as much (sabhā) stay.
COSTLY = set(
    """
    Adizwa AraRyaka BAmin BAminI BUzita BavettA Bavizya DyAta Sita adita arya avaDAna avara bAlya brAhmaRAvasaTa
    cakzurAdi diti dizwa gOra harzaRa iyAna iyattA izwaka kaMsa kavaca kuSika mAtali medin nAndImuKa naMda nfsiMha
    nirAmA niyati pAtyamAna pariGa paryAyatva piNgalaka prArTa pradyumna pratIpa pratIya pravarta racitAYjali sOKya
    sagaRa sanDa sanDya sapiRqa sarvaka sarvavidya sfjyamAna svatejas tadAtmatA tattvajYa vAhya vartamAnatva
    vasantaka veDa vimata vipaTa yAcita yAtA
    """.split()
)


def misread(word: str, swaps: dict[str, set[str]]) -> set[str]:
    """The words that one misread letter tells from `word`: another letter, or an anusvāra or visarga more or less."""
    out = {word[:i] + other + word[i + size :] for i in range(len(word)) for size in (1, 2, 3) for other in swaps.get(word[i : i + size], ())}
    for i in range(1, len(word)):  # one lost before a consonant
        if word[i] not in gen.SLP_VOWELS and word[i - 1] in gen.SLP_VOWELS:
            out |= {word[:i] + "M" + word[i:], word[:i] + "H" + word[i:]}
    return {gen.class_nasals(w) for w in out if w} - {word}


def rows_of(path: str, name: str) -> set[str]:
    return {w for row in gen.go_table(path, name) for w in row.split()}


class Tables:
    """What the lexicon has without this table."""

    def __init__(self) -> None:
        self.corpus = [s for name in ("CORPUS_STEMS", "OBLIQUE_STEMS") for row in gen.go_table("corpus_stems.go", name) for s in row.split()]
        members = rows_of("extra_members.go", "EXTRA_MEMBERS") | rows_of("kavya_members.go", "KAVYA_MEMBERS") | rows_of("metre_stems.go", "METRE_STEMS")
        members |= rows_of("kosha_members.go", "KOSHA_MEMBERS") | rows_of("kosha_members.go", "KOSHA_SHORT")
        members |= rows_of("samjna.go", "SAMJNA_STEMS") | rows_of("classify_final.go", "N_STEMS")
        self.members = {gen.class_nasals(s) for s in [*self.corpus, *members]}
        self.listed = {gen.class_nasals(s) for s in rows_of("stems.go", "CORE_STEMS") | rows_of("epic_stems.go", "EPIC_STEMS")}


class Witness:
    """The counts of the corpus and the ebooks as evidence for stems: capped, by work."""

    def __init__(self, corpus: Corpus, ebooks: dict[str, collections.Counter]) -> None:
        self.words: collections.Counter = collections.Counter()  # capped occurrences
        self.raw: collections.Counter = collections.Counter()
        self.works: dict[str, set[str]] = collections.defaultdict(set)
        for work, words in [*corpus.works.items(), *ebooks.items()]:
            for w, n in words.items():
                self.words[w] += min(n, PER_WORK)
                self.raw[w] += n
                self.works[w].add(work)


def ebook_works(per_book: dict[str, collections.Counter]) -> dict[str, collections.Counter]:
    """The ebooks by the name that ocr_books.tsv has for their work."""
    same = {"bhagavad-gita": "mahabharata", "shiva-sutras": "shivasutra", "spanda-karika": "spandakarika", "brahma-sutras": "brahmasutrabhashya",
            "yoga-sutras": "yogasutra", "nyaya-sutras": "nyayasutra", "devi-mahatmya": "markandeyapurana", "principal-upanishads": "upanishads"}
    out: dict[str, collections.Counter] = collections.defaultdict(collections.Counter)
    for book, words in per_book.items():
        out[same.get(book, book)].update(words)
    return out


def select(seen: Witness, tables: Tables, grammar: gen.Grammar) -> tuple[dict[str, int], dict[str, int], collections.Counter]:
    """The new stems with their capped support and with their works, and how many candidates each rule refused."""
    words, known, refused = seen.words, set(tables.members), collections.Counter()
    spread: dict[str, int] = {}
    accepted = dict(stem_weights(known, words))  # with the known stems, which the rules compare the new ones with
    heads = {s: 1 for s in tables.corpus if len(s) >= gen.MIN_LEN}
    more = words + gen.final_members(words, heads)
    evidence, weak = gen.propose(more, grammar, known)
    forms = {key: [(i, w) for i, w in found if w in words] for key, found in evidence.items()}
    # A word that a known stem declines to is no evidence for another.
    used = {w for (stem, _), found in evidence.items() if stem in known for _, w in found}

    def support(key):
        free = [(i, w) for i, w in forms[key] if w not in used]
        inflections = {i for i, _ in free}
        return len(inflections), sum(not weak[key[1], i] for i in inflections), sum(words[w] for w in {w for _, w in free})

    ready = {key: s for key in forms if key[0] not in known and (s := support(key))[0] >= gen.MIN_INFLECTIONS}
    for key in sorted(ready, key=lambda k: (*(-n for n in ready[k]), k)):
        stem, final = key
        inflections, strong, count = support(key)
        plain = final == "a" and inflections > gen.MIN_INFLECTIONS and stem[:-1] + "i" not in words
        if inflections < gen.MIN_INFLECTIONS or not (strong or plain) or len(stem) < gen.MIN_LEN or count < gen.FLOORS.get(len(stem), gen.FLOOR_LONG):
            continue
        free = {w for _, w in forms[key] if w not in used}
        works = set().union(*(seen.works[w] for w in free))
        if len(works) < (SHORT_WORKS if len(stem) <= SHORT else MIN_WORKS):
            refused["works"] += 1
            continue
        if gen.is_fragment(stem, final, grammar) or stem in NOT_STEMS:
            refused["fragment"] += 1
            continue
        own = {i for i, w in forms[key] if w not in used}
        if stem.endswith(("antI", "AdI")) or is_strong_base(stem, final, accepted) or final == "u" and re.search("[twD]u$", stem) and own <= INFINITIVE or stem.startswith(("ity", "tasm")):
            refused["fragment"] += 1
            continue
        if gen.lacks_own_form(stem, final, own, accepted, words) or final == "f" and is_participle(stem, own, words):
            refused["no form of its own"] += 1
            continue
        used.update(w for _, w in evidence[key])
        accepted[stem] = max(count, accepted.get(stem, 0))
        spread[stem] = max(len(works), spread.get(stem, 0))
    return {s: accepted[s] for s in spread}, spread, refused


def is_participle(stem: str, inflections: set[str], words: collections.Counter) -> bool:
    """kupitaH, kupitA: the participle kupita, no agent noun kupitṛ, which would show a form in -āram or -āraḥ."""
    return not {"Aram", "AraH"} & inflections and words[stem[:-1] + "am"] + words[stem[:-1] + "aM"] > 0


def is_strong_base(stem: str, final: str, known: dict[str, int]) -> bool:
    """mahānta-, vidvāṃsa-, garīyāṃsa-: the strong base of a stem in -at, -vas or -yas read as an a-stem."""
    ends = {"Anta": "at", "avanta": "avat", "vAMsa": "vas", "yAMsa": "yas"}
    return final == "a" and any(stem.endswith(e) and stem[: -len(e)] + base in known for e, base in ends.items())


# An infinitive, and the genitive of the agent noun beside it (jñātum, jñātuḥ), look like a stem in -tu.
INFINITIVE = {"um", "uH", "ave", "avaH", "oH", "O"}


def stem_weights(stems: set[str], words: collections.Counter) -> collections.Counter:
    """Occurrences of the forms of each stem."""
    out: collections.Counter = collections.Counter()
    for form, owners in gen.declined_forms(stems).items():
        if n := words.get(form):
            for stem in owners:
                out[stem] += n
    return out


def undone(text: str):
    """splits(), and ś after a final t (yacchabda is yat + śabda, 8.4.63)."""
    yield from splits(text)
    for i in range(1, len(text) - 2):
        if text[i : i + 2] == "cC":
            yield text[:i] + "t", "S" + text[i + 2 :], "t+S"


class Joins:
    """Whether a stem is known words joined."""

    def __init__(self, stems: set[str], words: collections.Counter, grammar: gen.Grammar) -> None:
        self.stems = {s for s in stems if len(s) >= gen.MIN_LEN} | {"Adi", "ISa"}
        self.inner = {gen.inner_form(s) for s in self.stems} | {"mahA"}
        self.closed = {w[:-1] + "m" if w.endswith("M") else w for w in grammar.closed if len(w) >= 2} | {"tat", "yat", "etat", "iti", "eva", "syAt"}
        self.forms = gen.declined_forms(self.stems).keys()
        self.words = words

    def is_member(self, part: str) -> bool:
        """The last member of a compound: a stem, or the feminine of one."""
        return part in self.stems or part.endswith("A") and part[:-1] + "a" in self.stems or part.endswith("inI") and part[:-1] in self.stems

    def is_compound(self, stem: str, depth: int = 3) -> bool:
        return any(
            left in self.inner and right != stem and (self.is_member(right) or depth > 1 and self.is_compound(right, depth - 1))
            for left, right, _ in undone(stem)
        )

    def is_phrase(self, stem: str, count: int) -> bool:
        """A closed-class word in sandhi with another word; where no letter shows the junction, both must be frequent."""
        for left, right, junction in undone(stem):
            plain = junction in ("V|C", "H|k")
            if left in self.closed and not (plain and len(left) < 3) and len(right) >= 3 and (right in self.stems or right in self.forms or right in self.closed or self.is_member(right)):
                return True
            if right in self.closed and len(right) >= (4 if plain else 3) and len(left) >= 3 and (left in self.forms or left in self.closed) and self.words[left] > count:
                return True
        return False


def build(corpus: Corpus, ebooks: dict[str, collections.Counter]) -> tuple[list[str], collections.Counter]:
    seen, tables, grammar = Witness(corpus, ebook_works(ebooks)), Tables(), gen.Grammar()
    stems, spread, refused = select(seen, tables, grammar)
    weights = stem_weights(tables.members | tables.listed | set(stems), seen.words)
    corpus_stems = {s: weights[s] for s in tables.members}

    # Here every occurrence counts, and for a rival whether or not it is a stem of a table (mahAbAhu is a compound).
    rivals = {s: misread(s, SWAPS if spread[s] >= SURE_WORKS else FEW_SWAPS) for s in stems}
    raw = stem_weights(set(stems).union(*rivals.values()), seen.raw)

    def misreads(stem: str) -> bool:
        return any(raw[o] >= RIVAL * raw[stem] for o in rivals[stem])

    def keep(name: str, chosen: dict[str, int]) -> dict[str, int]:
        refused[name] += len(stems) - len(chosen)
        return chosen

    stems = keep("misread", {s: n for s, n in stems.items() if not misreads(s)})
    both = {**corpus_stems, **stems}
    stems = keep("fused", {s: n for s, n in gen.drop_fused(both, seen.words, grammar).items() if s in stems})
    evidence, _ = gen.propose(seen.words, grammar, tables.members)
    evidence = {key: found for key, found in evidence.items() if key[0] in stems}
    stems = keep("two words", gen.drop_joined(stems, evidence, seen.words, grammar, tables.members))
    stems = keep("oblique base", {s: n for s, n in stems.items() if not gen.is_vowelled_base(s, {**corpus_stems, **stems}) and not gen.is_oblique(s, seen.words)})
    joins = Joins(tables.members | set(stems), seen.words, grammar)
    stems = keep("phrase", {s: n for s, n in stems.items() if not joins.is_phrase(s, weights[s])})
    joins = Joins(tables.members | set(stems), seen.words, grammar)
    stems = keep("compound", {s: n for s, n in stems.items() if not joins.is_compound(s)})
    stems = keep("costly", {s: n for s, n in stems.items() if s not in COSTLY})
    ranked = sorted(stems, key=lambda s: (-weights[s], s))
    return ranked, refused


def render(stems: list[str], corpus: Corpus) -> str:
    placed = list(dict.fromkeys(t for s in stems for t in (s, gen.anusvara_spelling(s))))
    works = textwrap.wrap(f"Scope: {len(corpus.books)} scans of {len(corpus.works)} works, text {corpus.digest} (tools/ocr_books.tsv).", 112)
    return (
        "// GENERATED by tools/gen_corpus_stems.py --ocr-dir: nominal stems (prātipadikas, SLP1) that no other table has, from\n"
        "// the CC0 OCR corpus of pre-1931 Sanskrit prints and the ebooks together. Each is declined in at least two inflections\n"
        "// and stands in two different works or more (tools/ocr_stems.py). No dictionary or other word list was consulted, and\n"
        "// no book of tools/never_mined_cc0.txt was read. Most frequent first.\n"
        + "".join(f"// {line}\n" for line in works) + "\n" + gen.fox_rows("OCR_STEMS", placed)
    )


def write(args) -> None:
    corpus = Corpus(args.ocr_dir, args.exclude_list, args.panini)
    ebooks, _ = gen.words_by_book(args.ebooks)
    stems, refused = build(corpus, ebooks)
    args.out.write_text(gotables.to_go(render(stems, corpus)), encoding="utf-8")
    tokens = sum(sum(w.values()) for w in corpus.works.values())
    print(f"{len(corpus.books)} scans, {len(corpus.works)} works, {tokens} tokens: {len(stems)} stems; refused: {dict(refused)}")
