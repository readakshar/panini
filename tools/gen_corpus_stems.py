#!/usr/bin/env python3
"""Regenerates lexicon/corpus_stems.go: nominal stems for samāsa splitting and declension.

The only text read is the Sanskrit of the books listed under `included` in the ReadAkshar
cc0-scope.json (public-domain print editions released as CC0-1.0); books under `pending_audit` or
`excluded` are never opened. No dictionary or other external word list is consulted.

A stem is accepted on paradigm evidence inside that corpus alone: declined forms of it must occur
in at least two distinct case/number inflections and often enough for its length (FLOORS). Each
corpus word is evidence for one stem only, the one whose paradigm explains the most words, so
kumāraḥ/kumāram support kumāra and not a spurious *kumṛ. Finite verbs, pronouns and indeclinables,
recognised with this repository's own grammar tables, are not evidence. A stem seen in one inflection
only enters when it also stands between known members in two different compounds (residues).

Books about grammar and metre quote letters, suffixes and gaṇa strings: a word of theirs counts only when
another book has it too (TECHNICAL).

The table only grows. A stem of the previous table stays unless DROPPED names it with the reason; the run
fails if one is lost in any other way.

Words that pass this test without being a stem are left out by rule (is_fragment, lacks_own_form,
drop_fused) or, for the few no rule covers, by the audited list NOT_STEMS. Oblique bases (dhiy-a- of
dhī, śociṣ-a- of śocis) do decline as written but stand in no compound: they go to a table of their own.

    python3 -I tools/gen_corpus_stems.py EBOOKS_DIR lexicon/corpus_stems.go
    ... --without BOOK --base TABLE   leave-one-book-out table for tools/bench_w3.py

With --ocr-dir it writes lexicon/ocr_stems.go instead, from the CC0 OCR corpus (ocr_corpus.py, ocr_stems.py); the
table above is not touched by it:

    python3 -I tools/gen_corpus_stems.py EBOOKS_DIR lexicon/ocr_stems.go --ocr-dir .../track_b_verified_verses/train \\
        --exclude-list tools/never_mined_cc0.txt
"""

import argparse
import collections
import hashlib
import json
import re
import sys
import textwrap
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import gotables
from sandhi_undo import splits

LEXICON = Path(__file__).resolve().parent.parent / "lexicon"
MIN_INFLECTIONS = 2
FLOORS = {4: 24, 5: 9}  # stem length -> occurrences needed in some 380,000 tokens; shorter stems are mostly endings
FLOOR_LONG = 3
MIN_LEN = min(FLOORS)
ROUNDS = 2  # passes that add compound-final members to the evidence
MIN_COMPOUNDS = 2  # different compounds that must show a stem known in one inflection only
JOINED_SHARE = 0.7  # of the occurrences of a new stem's forms: so many that are two words in sandhi make it no stem
FULL_PARADIGM = 5  # inflections that no two words in sandhi have between them
TECHNICAL = {"ashtadhyayi", "chandomanjari", "vrittaratnakara"}
GANA_STRING = re.compile(r"[myrstjBnlgaAiIuUeEoOMH]{1,9}")  # म्रभ्नैर्यानां, नजौ, म्सौ

VOWELS = dict(zip("अआइईउऊऋॠऌॡएऐओऔ", "aAiIuUfFxXeEoO"))
MATRAS = dict(zip("ािीुूृॄॢॣेैोौ", "AiIuUfFxXeEoO"))
CONSONANTS = dict(zip("कखगघङचछजझञटठडढणतथदधनपफबभमयरलवशषसहळ", "kKgGNcCjJYwWqQRtTdDnpPbBmyrlvSzshL"))
MARKS = {"ं": "M", "ः": "H", "ँ": "M", "ऽ": "'"}
NASALS = {"kKgG": "N", "cCjJ": "Y", "wWqQ": "R", "tTdD": "n", "pPbB": "m"}
SLP_VOWELS = "aAiIuUfFxXeEoO"

# Stem final -> inflections, each a set of spellings of one case/number form (word = stem without
# the final + ending). An inflection marked * also belongs to another stem class or to finite verbs
# (vāc-am, bhava-si, tanay-aḥ, divy-ā): it counts, but only beside one that is this class's own. The pronominal
# endings of the feminine (para-syāḥ, 7.3.114) are what no masculine has: they tell parā from devā, janā.
PARADIGMS = {
    "a": "*aH,o,as,aS *am,aM ena,eRa Aya At,Ad asya *e *O AByAm,AByAM ayoH *AH An EH,Er eByaH,eByo AnAm,ARAm,AnAM,ARAM ezu *Ani,ARi",
    "A": "*A *Am,AM ayA AyE AyAH AyAm,AyAM ABiH AByaH *AnAm,ARAm,AnAM,ARAM Asu asyE asyAH asyAm,asyAM",
    "i": "iH,ir im,iM *inA,iRA *aye eH,er *O *ayaH,ayo In *iBiH *iByaH InAm,IRAm,InAM,IRAM *izu",
    "I": "*I IH Im,IM *yA *yE *yAH *yAm,yAM *yO *yaH IBiH IByaH InAm,IRAm,InAM,IRAM Izu",
    "u": "*uH,ur um,uM unA,uRA *ave oH,or *O *avaH,avo Un uBiH uByaH UnAm,URAm,UnAM,URAM uzu",
    "U": "UH Um,UM *vA *vE *vAH *vAm *vO *vaH UBiH UByaH Uzu",
    "f": "*A *Aram,AraM *AraH,Aro rA re *uH fBiH fByaH FRAm,FnAm fzu Fn FH",
    "an": "*A AnaH,Ano Anam,AnaM AnO *naH,no *nA *ne aBiH aByaH *asu *Ani,ARi",
    "in": "*I inaH,ino,iRaH inam,inaM,iRam inO *inA,iRA *ine,iRe *ini *iBiH *iByaH *inAm,inAM *izu",
    "as": "asA *ase *asaH,aso *asi *asAm,asAM oBiH AMsi *aH,o",
    "is": "*izA *ize *izaH,izo izi *izAm,izAM irBiH IMzi *iH,ir",
    "us": "*uzA *uze *uzaH,uzo uzi *uzAm,uzAM urBiH UMzi *uH,ur",
    "vas": "*vAn vAMsam,vAMsaM vAMsaH,vAMso *uzA *uze *uzaH,uzo *uzi *uzAm,uzAM *vaH",
    "yas": "*yAn yAMsam,yAMsaM yAMsaH,yAMso *yasA *yase *yasaH,yaso",
    "at": "*An antam,antaM antaH,anto antO atA *ate *ataH,ato *ati *atAm atsu adBiH",
}

# Accidents of the corpus that no rule below catches: fused words (jaTareSu is no kin; cid ya, eva id
# indra, tat te, kas te), finite verbs and suffixes, and krato, the vocative of kratu.
NOT_STEMS = set(
    """
    cidya sadyaScidya cidAruja evedindra nendra indavindra indrAyendu tatta kasta yAsta krat devf raRvan
    vArARyavyA romARyavyA yanna yadahi mapara citsanta kadrudra sahasras Datta kfRuta voca pAtu ranDaya vareya
    mimIta mima pramiya vanda vivAsa cikitva hfdA tada tama tamA tara tarA
    harin Srava manya dvayu sAna rodasyu Ayava karas yadva yanta kriya kAriRa kevalI krata sahasva tvama tvamin varca
    Bavetta tmana sidDimApnuya yastuBya sanniDa saparya izamUrja durgf maruta svardfSa jara puma puMsa
    mucyata Bruvu tavema ityeva tadaha budDirya yatAna cCeda buDan mAnas vidya
    karmaBi saKyu viha tvameka etattraya vayA pibantya gantu hantu kftArTatA
    tvamasma tvamasmA tadva putramA ityeka ityukta tadAda kintva viSvAnya BAgamA paSumA mAmfta tvamindra yantya
    yantvagni yatamA yatrAmfta yadeka tataScEnamanya hovAcAjAtaSatru yAsadugra saviturvareRya vasvindra nastrivarUTa
    prARastejas sajUrdeva devAnAmamfta agnirfzi dyAvApfTivyu sanniDAna Scakzu ntara ntarikza rdivya endra jigyu tAMsta
    pfTivya raGupatvan yacCa syAtta ijjana smaBya vapas svaSva akzitoti idama sata praBa aKyaddeva gaCat
    lokama vimftyu vizwamBa vipAmagra sayuja lalA stva prAptu cidatrin janIyat yaScAyamA cApara SrutA barhiraDvara drazwu BUya
    nAnta cetara cAmfta cAnnAdya cAniyama cAstra
    """.split()
)

# Bases of root nouns and of go-, nau-, sakhi- that decline like a-stems in the weak or strong cases only, and
# feminines that give way to the masculine inside a compound (6.3.34 striyāḥ puṃvat: parama-, but parā-śakti).
OBLIQUE = set("gira yuja dfSa riza samiDa nAva saKAya jyAya juhva maha dura mAvata paramA maDyamA".split())

# Stems of an earlier table that are none, each with the reason. Nothing else ever leaves the table.
DROPPED: dict[str, str] = {"kartu": "kartum and kartave are the infinitives of kf (lacks_own_form)"}

# The root stems by grade (lexicon/root_grades.go).
ROOT_TABLES = {
    "dhatu_stems.go": [f"{g}_STEMS" for g in ("DHATU", "THEMATIC", "VRDDHI", "PRESENT", "CAUSATIVE", "REDUPLICATED", "PARTICIPLE")],
    "dhatu_gana.go": [f"{g}_DHATUS" for g in ("SET", "CLASS6", "WEAK", "GUNA", "VRDDHI", "ATHEMATIC", "PRESENT", "DERIVED")] + ["NAMA_DHATUS"],
    "dhatu_veda.go": [f"VEDA_{g}" for g in ("SET", "WEAK", "GUNA", "PRESENT", "ATHEMATIC", "PERFECT", "NAMA")],
}

# Endings that only finite verbs take, tested after a known dhātu stem.
FINITE = "ati anti asi aTa Ami AmaH AvaH aTaH ate ante ase e atu antu ata a Ani at an et eta ema eyuH eyam es aH am".split()


def go_table(path: str | Path, name: str) -> list[str]:
    """The strings of one table of this repository, by its SCREAMING_CASE name; `path` is relative to lexicon/."""
    return gotables.table(LEXICON / path, name)


def to_slp1(text: str) -> str:
    out, pending = [], False  # pending: a consonant still carrying its inherent a
    for ch in text:
        if ch in CONSONANTS:
            out.append("a" if pending else "")
            out.append(CONSONANTS[ch])
            pending = True
            continue
        if ch in MATRAS:
            out.append(MATRAS[ch])
        elif ch == "्":
            pass
        elif "\u0951" <= ch <= "\u0954" or "\u1cd0" <= ch <= "\u1cff" or "\ua8e0" <= ch <= "\ua8f1":
            continue  # accents do not close the syllable
        else:
            out.append("a" if pending else "")
            out.append(VOWELS.get(ch) or MARKS.get(ch) or " ")
        pending = False
    out.append("a" if pending else "")
    return "".join(out)


def undouble(word: str) -> str:
    """19th-century print doubles a consonant after r (Darmma, arTTa/artTa): undo it."""
    word = re.sub(r"r([kgcjtdpbmyvlnRSzsw])\1", r"r\1", word)
    return re.sub(r"r(?:kK|gG|cC|jJ|tT|dD|pP|bB)", lambda m: "r" + m.group(0)[2], word)


def class_nasals(word: str) -> str:
    """Anusvāra before a stop as the homorganic nasal (iMdra -> indra, 8.4.58)."""
    return re.sub("|".join(f"M(?=[{stops}])" for stops in NASALS), lambda m: nasal_before(word[m.end()]), word)


def nasal_before(stop: str) -> str:
    return next(n for stops, n in NASALS.items() if stop in stops)


def anusvara_spelling(stem: str) -> str:
    """The same stem as prints with anusvāra for every pre-stop nasal spell it (indra -> iMdra)."""
    return re.sub("|".join(f"{n}(?=[{stops}])" for stops, n in NASALS.items()), "M", stem)


def words_by_book(ebooks: Path, without: str = "") -> tuple[dict[str, collections.Counter], str]:
    """Sanskrit words of each of the CC0-dedicated books, and a digest of their text. `without` names the included books
    to leave unread, separated by commas. A word of a TECHNICAL book that no other book has is not among its words."""
    scope = json.loads((ebooks / "cc0-scope.json").read_text("utf-8"))
    books: dict[str, collections.Counter] = {}
    digest = hashlib.sha256()
    for book in sorted(set(scope["included"]) - set(without.split(","))):
        path = ebooks / book / "sources" / "originals.json"
        if not path.exists():
            raise SystemExit(f"{path}: missing for a book listed as included")
        found = [w for r in json.loads(path.read_text("utf-8")) if r.get("language") == "sa" for w in to_slp1(r.get("original") or "").split()]
        if found:
            digest.update(" ".join([book, *found]).encode())
            books[book] = collections.Counter(class_nasals(undouble(w)) for w in found)
    plain = set().union(*(words for book, words in books.items() if book not in TECHNICAL))
    for book in TECHNICAL & books.keys():
        books[book] = collections.Counter({w: n for w, n in books[book].items() if w in plain and not GANA_STRING.fullmatch(w)})
    return books, digest.hexdigest()[:16]


def corpus_words(ebooks: Path, without: str = "") -> tuple[collections.Counter, list[str], str]:
    """The words of those books together, the books that supplied them, and the digest."""
    books, digest = words_by_book(ebooks, without)
    words: collections.Counter = collections.Counter()
    for found in (*(books[b] for b in books if b not in TECHNICAL), *(books[b] for b in books if b in TECHNICAL)):
        words.update(found)
    return words, list(books), digest


class Grammar:
    """Closed classes and verb stems of this repository's own tables."""

    def __init__(self) -> None:
        self.roots = {w for path, names in ROOT_TABLES.items() for name in names for w in go_table(path, name)}
        self.derived = set(go_table("dhatu_gana.go", "NAMA_DHATUS")) | set(go_table("dhatu_gana.go", "DERIVED_DHATUS"))
        self.verb_forms = set(go_table("dhatu_stems.go", "VERB_FORMS")) | set(go_table("dhatu_stems.go", "NON_FINITE_FORMS"))
        self.verb_forms |= set(go_table("dhatu_gana.go", "GANA_VERB_FORMS")) | set(go_table("dhatu_gana.go", "VEDIC_VERB_FORMS"))
        for name in ("VEDA_AORISTS", "VEDA_PASSIVES", "VEDA_FINITE"):
            self.verb_forms |= set(go_table("veda_forms.go", name))
        self.closed = set(go_table("avyaya.go", "CORE_AVYAYAS")) | set(go_table("sarvanama.go", "CORE_SARVANAMAS"))
        self.closed |= set(go_table("epic_stems.go", "EXTRA_AVYAYAS")) | set(go_table("epic_stems.go", "EXTRA_SARVANAMAS"))
        self.closed |= set(go_table("avyaya_gana.go", "GANA_AVYAYAS")) | set(go_table("avyaya_gana.go", "SANKHYA_FORMS"))
        self.closed |= set(go_table("veda_forms.go", "VEDA_PARTICLES")) | set(go_table("veda_forms.go", "VEDA_PRONOUNS"))
        self.closed |= {w[:-1] + "o" for w in self.closed if w.endswith("aH")}
        self.prefixes = sorted({u for u in go_table("tin_tables.go", "UPA_SURFACES") if u}, key=len, reverse=True)
        self.endings = set(go_table("sup_tables.go", "SUP_ENDS")) | set(go_table("tin_tables.go", "TIN_ENDS"))
        self.endings |= set(go_table("tin_tables.go", "KRT_ENDS"))
        self.sandhi_heads = {"sam"}  # closed-class words as they stand before another word
        for w in self.closed:
            if len(w) >= 3:
                self.sandhi_heads |= {w, w[:-1] + "M"} if w[-1] == "m" else {w}
                if w[-1] in "tdH":
                    self.sandhi_heads |= {w[:-1] + c for c in ("tdnjcl" if w[-1] in "td" else "srSzo")}

    def verb_base(self, base: str, depth: int = 2) -> bool:
        if len(base) >= 2 and base in self.roots:
            return True
        return depth > 0 and any(base.startswith(u) and self.verb_base(base[len(u) :], depth - 1) for u in self.prefixes)

    def is_finite(self, word: str) -> bool:
        """A finite verb of a known dhātu, augmented (abhavaḥ) or not (bhavasi)."""
        if word in self.verb_forms or word.endswith("aya") and self.verb_base(word[:-1]):
            return True  # the imperative pracodaya
        for ending in FINITE:
            if not word.endswith(ending):
                continue
            base = word[: -len(ending)]
            if base[:1] == "a" and self.verb_base(base[1:]):
                return True
            if ending not in ("a", "e", "aH", "am", "at", "an") and self.verb_base(base):
                return True
        return False


def is_adverb(word: str, known: set[str]) -> bool:
    """-taḥ on a known stem (paramārthataḥ, 5.3.7), which is no form of an at-stem."""
    return word[-3:] in ("taH", "tas") and word[:-3] in known or word[-2:] == "to" and word[:-2] in known


def is_abstract_only(stem: str, words: collections.Counter) -> bool:
    """paramārthat-, kṛtārthat-: the at-stem an abstract in -tā or an adverb in -taḥ seems to have. A stem in -at
    shows a weak form no a- or ā-stem has beside a strong one, and gives way to X-anta."""
    head = stem[:-2]
    weak = any(head + e in words for e in ("atA", "ate", "atsu", "adBiH", "adByaH"))
    strong = any(head + e in words for e in ("antam", "antaM", "antaH", "anto", "antO"))
    thematic = any(head + e in words for e in ("antena", "antAya", "antasya", "antAt", "antAd"))
    return thematic or not (weak and strong)


def propose(words: collections.Counter, grammar: Grammar, known: set[str]) -> tuple[dict, dict]:
    """(stem, final) -> {(inflection, word)}, and which inflections are weak evidence."""
    by_ending = collections.defaultdict(list)
    weak = {}
    for final, row in PARADIGMS.items():
        for spec in row.split():
            spellings = spec.lstrip("*").split(",")
            weak[final, spellings[0]] = spec.startswith("*")
            for ending in spellings:
                by_ending[ending].append((final, spellings[0]))
    evidence: dict = collections.defaultdict(set)
    for word in words:
        if word in grammar.closed or not re.fullmatch(r"[a-zA-Z]+", word) or grammar.is_finite(word) or is_adverb(word, known):
            continue
        for size in range(1, min(6, len(word) - 1)):
            for final, inflection in by_ending.get(word[-size:], ()):
                head = word[:-size]
                if head[-1] in SLP_VOWELS:
                    continue  # no stem has a vowel in hiatus before its final
                evidence[head + final, final].add((inflection, word))
    return evidence, weak


def is_fragment(stem: str, final: str, grammar: Grammar) -> bool:
    """An ending, closed-class word or finite verb that happens to look like a stem."""
    if stem in grammar.endings or stem in grammar.closed or grammar.is_finite(stem):
        return True
    if final == "I" and stem[:-1] in grammar.closed or stem[:-1] + "i" in grammar.closed:
        return True  # yad + Im
    if stem in NOT_STEMS:
        return True
    if final == "at" and stem[:-2] in grammar.derived:
        return True  # namasyat: the analysis has the participle of a derived root, and as surely as its verb
    return "H" in stem or re.match(r"[MNRY]|[^aAiIuUfFeEoO]{4}", stem) is not None


def lacks_own_form(stem: str, final: str, inflections: set[str], stems: dict[str, int], words: collections.Counter) -> bool:
    """Known only in forms that are those of another, likelier class."""
    if final == "an":  # yujAnaH, vandamAnaH: a participle in -āna, unless a -man/-van stem
        return inflections <= {"A", "AnaH", "Anam", "AnO"} and not re.search(r"(?<!a)[mv]an$", stem)
    if final == "f":  # viprA, yatrA: an agent or kinship noun has a form in -ā, -āram or -f-
        own = {"Aram", "AraH"} & inflections or words[stem[:-1] + "A"] > words[stem[:-1] + "rA"]
        return not (own and re.search(r"(t|svas|n)f$", stem)) and not any(i[0] in "fF" for i in inflections)
    if final == "at":
        return is_abstract_only(stem, words)
    if final == "u" and stem.endswith("tu"):  # kartum, kartave: the infinitives of a verb (3.4.9), no noun in -tu
        return inflections <= {"um", "ave"}
    if final in "IU":  # śaktīḥ, śaktyā, śaktīnām, and buddhī before r- (6.3.111): forms of the stem in -i
        return stems.get(stem[:-1] + final.lower(), 0) > sum(words[w] for w in (stem, stem + "m", stem + "M"))
    if final == "A":  # rathā: the plural or Vedic dual of a masculine
        return stem[:-1] + "a" in stems and len(inflections - {"A", "Am", "AnAm"}) < 2
    return False


def is_vowelled_base(stem: str, stems: dict[str, int]) -> bool:
    """yogina-, ātmāna-, mātara-, jantava-, vṛttaya-: the strong or oblique base of a stem already known."""
    if not stem.endswith("a"):
        return False
    base = {"Ana": "an", "ara": "f", "Ara": "f", "ava": "u", "aya": "i"}.get(stem[-3:])
    return stem[:-1] in stems and stem[-2] in "snt" or base is not None and stem[:-3] + base in stems


def is_oblique(stem: str, words: collections.Counter) -> bool:
    """dhiya- beside dhīḥ, śociṣa- beside śociḥ, vapuṣa- beside vapuḥ."""
    if stem in OBLIQUE:
        return True
    long = {"iya": "IH", "uva": "UH"}.get(stem[-3:])
    return long is not None and stem[:-3] + long in words or stem[-3:] in ("iza", "uza") and stem[:-2] + "H" in words


def select(evidence: dict, weak: dict, words: collections.Counter, grammar: Grammar) -> dict[str, int]:
    """Accepts stems best-attested paradigm first; an accepted stem uses up its words."""

    def support(key) -> tuple[int, int, int]:
        forms = [(i, w) for i, w in evidence[key] if w not in used]
        inflections = {i for i, _ in forms}
        strong = sum(not weak[key[1], i] for i in inflections)
        return len(inflections), strong, sum(words[w] for w in {w for _, w in forms})

    used: set[str] = set()
    order = sorted(evidence, key=lambda k: (*(-n for n in support(k)), k))
    accepted: dict[str, int] = {}
    for key in order:
        stem, final = key
        inflections, strong, count = support(key)
        # A masculine a-stem known only in shared endings needs three, and no consonant-stem locative.
        plain = final == "a" and inflections > MIN_INFLECTIONS and stem[:-1] + "i" not in words
        if inflections < MIN_INFLECTIONS or not (strong or plain):
            continue
        if len(stem) < MIN_LEN or count < FLOORS.get(len(stem), FLOOR_LONG) or is_fragment(stem, final, grammar):
            continue
        if lacks_own_form(stem, final, {i for i, w in evidence[key] if w not in used}, accepted, words):
            continue
        used.update(w for _, w in evidence[key])
        accepted[stem] = max(count, accepted.get(stem, 0))
    return accepted


def final_members(words: collections.Counter, stems: dict[str, int]) -> collections.Counter:
    """Inflected last members of compounds whose first member is an accepted stem (parama-guruḥ)."""
    tails: collections.Counter = collections.Counter()
    for word, n in words.items():
        for k in range(MIN_LEN, len(word) - MIN_LEN):
            if word[:k] in stems and word[k - 1] in SLP_VOWELS and word[k] not in SLP_VOWELS + "MH":
                tails[word[k:]] += n
    return tails


def drop_fused(stems: dict[str, int], words: collections.Counter, grammar: Grammar) -> dict[str, int]:
    """Removes a stem that is a closed-class word run into a better attested one (na + agni, yat + vajra)."""
    heads = grammar.sandhi_heads

    def is_inflected(head: str, follows: str) -> bool:
        """agnir devaḥ, nirṛter upasthe, devānām avaḥ, mahān mahī (not havir-dhāna, on a stem in -is)."""
        if head[-1] == "r":
            return head[:-1] in stems and head[-2] in "iIuU" or head[:-2] + {"e": "i", "o": "u"}.get(head[-2], "-") in stems
        return head in words and len(head) >= 4 and (head[-1] == "m" and follows in SLP_VOWELS or head[-2:] == "An")

    def fused(stem: str) -> bool:
        def rival(tail: str) -> bool:
            return len(tail) >= 3 and stems.get(tail, 0) > stems[stem]

        if stem[0] in "cnvhm" and stem[1] == "A" and any(rival(v + stem[2:]) for v in "aA"):
            return True
        if stem[0] == "m" and rival(stem[1:]) and stem[1] in SLP_VOWELS:
            return True  # -m indra
        if stem.endswith("sta") and (rival(stem[:-2]) or words[stem[:-3] + "H"] > stems[stem]):
            return True  # indras t(e), devās t(e)
        for k in range(2, len(stem) - 2):
            if stem[:k] in heads and rival(stem[k:]):
                return True
            # somam indra-, stomair indra-: an inflected word before a vowel.
            if stem[k - 1] in "mr" and stem[k] in SLP_VOWELS and rival(stem[k:]) and {stem[: k - 1], stem[: k - 2] + "a"} & stems.keys():
                return True
            if stem[k:] in stems and is_inflected(stem[:k], stem[k]):
                return True
            joins = {"A": "aA", "e": "iI", "o": "uU"}.get(stem[k], "")
            if joins and stem[:k] + "a" in heads and any(rival(v + stem[k + 1 :]) for v in joins):
                return True
        return False

    return {s: n for s, n in stems.items() if not fused(s)}


def drop_joined(stems: dict[str, int], evidence: dict, words: collections.Counter, grammar: Grammar, known: set[str]) -> dict[str, int]:
    """Removes a new stem whose forms are mostly two words in sandhi, one of them of a closed class: yat te, na enam,
    ca anye, hi AtmA, rUpam asya. Its other half is of a closed class too or a form of a stem already known; where no
    letter shows the junction, both are of a closed class."""
    pausa = lambda w: w[:-1] + "m" if w.endswith("M") else w
    closed = {pausa(w) for w in grammar.closed if len(w) >= 2}
    forms = {pausa(f) for f in declined_forms({s for s in known if len(s) >= MIN_LEN}) if len(f) >= MIN_LEN}

    def joined(word: str) -> bool:
        for left, right, junction in splits(pausa(word)):
            left = pausa(left)
            if left in closed and (right in closed or junction != "V|C" and right in forms):
                return True
            if junction != "V|C" and len(right) >= 3 and right in closed and left in forms:
                return True
        return False

    seen: dict[str, set[str]] = collections.defaultdict(set)
    cases: dict[str, int] = collections.defaultdict(int)
    for (stem, _), found in evidence.items():
        seen[stem] |= {w for _, w in found if w in words}
        cases[stem] = max(cases[stem], len({i for i, w in found if w in words}))

    def is_joined(stem: str) -> bool:
        if cases[stem] >= FULL_PARADIGM:
            return False  # utsaH is ut saH, and utsaM ut sam, but no two words are utsasya and utsAn too
        total = sum(words[w] for w in seen[stem])
        return sum(words[w] for w in seen[stem] if joined(w)) >= JOINED_SHARE * total > 0

    return {s: n for s, n in stems.items() if s in known or not is_joined(s)}


def declined_forms(stems: set[str]) -> dict[str, set[str]]:
    """Every regular form of the stems, and all the stems it may be of (samantam: samanta and samat)."""
    forms: dict[str, set[str]] = collections.defaultdict(set)
    for stem in stems:
        for final, row in PARADIGMS.items():
            if stem.endswith(final):
                for spec in row.split():
                    for ending in spec.lstrip("*").split(","):
                        forms[stem[: -len(final)] + ending].add(stem)
    return dict(forms)


def count_partners(compounds: set[tuple[str, frozenset[str]]]) -> int:
    """How many compounds are surely different: (left member, possible stems of the right one) pairs with the same
    left member and a stem in common may be one compound in two inflections, and count once."""
    groups: dict[str, list[set[str]]] = collections.defaultdict(list)
    for left, owners in compounds:
        apart = [g for g in groups[left] if not g & owners]
        joined = set(owners).union(*(g for g in groups[left] if g & owners))
        groups[left] = [*apart, joined]
    return sum(map(len, groups.values()))


def junctions(word: str, start: int):
    """(left, right) readings of `word` at each place where compound members may meet: a plain join after a
    vowel, or -a/-ā run into the vowel of the next member (6.1.87, 6.1.101)."""
    for k in range(start, len(word) - MIN_LEN + 1):
        if word[k - 1] in SLP_VOWELS and word[k] not in SLP_VOWELS + "MH":
            yield word[:k], word[k:]
        for v in {"A": "aA", "e": "iI", "o": "uU"}.get(word[k - 1], ""):
            yield word[: k - 1] + "a", v + word[k:]


def inner_form(stem: str) -> str:
    """A stem as it stands before another member (yogin- as yogi-, 8.2.7)."""
    return stem[:-1] if stem.endswith(("an", "in")) else stem


def residues(words: collections.Counter, stems: set[str], evidence: dict, weak: dict) -> dict[str, int]:
    """Stems with too few inflections of their own that stand beside known members in MIN_COMPOUNDS different
    compounds: the piece left over between two members, before one, or, declined, after one."""
    inner = {inner_form(s) for s in stems if len(s) >= MIN_LEN} | {"mahA"}
    forms = declined_forms({s for s in stems if len(s) >= MIN_LEN})
    wanted = collections.defaultdict(set)  # inner form -> stems with an inflected form in the corpus
    declined = collections.defaultdict(set)
    for (stem, final), found in evidence.items():
        # -aḥ and -am are an a-stem's until something else shows; every other class needs a form of its own.
        own = {w for i, w in found if w in words and (final == "a" or not weak[final, i])}
        if len(stem) > MIN_LEN and stem not in stems and own:
            wanted[inner_form(stem)].add(stem)
            for _, w in found:
                declined[w].add(stem)
    beside = collections.defaultdict(set)  # stem -> the compounds it was seen in, as count_partners reads them
    for word in words:
        if len(word) < 2 * MIN_LEN + 1 or word in forms:
            continue
        for left, right in junctions(word, MIN_LEN):
            if left in inner:
                for stem in declined.get(right, ()):
                    beside[stem].add(("", frozenset((left,))))
                for middle, last in junctions(right, MIN_LEN):
                    if middle in wanted and last in forms:
                        for stem in wanted[middle]:
                            beside[stem].add((left, frozenset(forms[last])))
            elif left in wanted and right in forms and len(right) > MIN_LEN:
                for stem in wanted[left]:
                    beside[stem].add(("", frozenset(map(inner_form, forms[right]))))
    counts = {s: count_partners(m) for s, m in beside.items()}
    return {s: n for s, n in counts.items() if n >= MIN_COMPOUNDS}


def build(words: collections.Counter, grammar: Grammar, previous: list[str]) -> tuple[list[str], list[str], list[str]]:
    """Stems, most frequent first, and oblique bases, from free-standing words and then also from
    compound-final members; and the stems of `previous` that this corpus no longer shows by itself."""
    known = set(previous)
    stems = select(*propose(words, grammar, known), words, grammar)
    for _ in range(ROUNDS):
        more = words + final_members(words, stems)
        evidence, weak = propose(more, grammar, known | stems.keys())
        # A stem never seen as a word of its own is a compound fragment.
        free = {key: forms for key, forms in evidence.items() if any(w in words for _, w in forms)}
        stems = select(free, weak, more, grammar)
    stems = drop_fused(stems, words, grammar)
    kept = [s for s in previous if s not in stems and s not in DROPPED]
    support = collections.Counter()
    for (stem, _), found in evidence.items():
        support[stem] = max(support[stem], sum(words[w] for w in {w for _, w in found}))
    stems.update((s, support[s]) for s in kept)
    for stem in residues(words, set(stems), free, weak):
        final = max((f for f in PARADIGMS if stem.endswith(f)), key=len)
        if support[stem] >= FLOOR_LONG and not is_fragment(stem, final, grammar) and final not in ("at", "an", "f"):
            if not lacks_own_form(stem, final, {i for i, _ in free.get((stem, final), ())}, stems, words):
                stems[stem] = support[stem]
    stems = drop_joined(stems, evidence, words, grammar, known)
    stems = {s: n for s, n in stems.items() if s not in DROPPED and (s in known or not is_vowelled_base(s, stems))}
    rows: tuple[list[str], list[str]] = ([], [])
    placed: set[str] = set()
    for stem in sorted(stems, key=lambda s: (-stems[s], s)):
        row = rows[is_oblique(stem, words)]
        row.extend(s for s in dict.fromkeys((stem, anusvara_spelling(stem))) if s not in placed)
        placed.update((stem, anusvara_spelling(stem)))
    lost = set(previous) - set(rows[0]) - set(rows[1]) - DROPPED.keys()
    if lost:
        raise SystemExit(f"stems lost without a reason in DROPPED: {' '.join(sorted(lost))}")
    return rows[0], rows[1], kept


def fox_rows(name: str, stems: list[str]) -> str:
    # Space-packed rows: one str per stem would cost a pointer, length and relocation each.
    lines = [" ".join(stems[i : i + 12]) for i in range(0, len(stems), 12)]
    return f"const {name}: [{len(lines)}]str = [\n" + "".join(f'    "{line}",\n' for line in lines) + "]\n"


def render(stems: list[str], oblique: list[str], books: list[str], digest: str) -> str:
    scope = textwrap.wrap(f"Scope: {len(books)} books, text sha256 {digest}: {', '.join(books)}.", 112, break_on_hyphens=False)
    return (
        "// GENERATED by tools/gen_corpus_stems.py: nominal stems (prātipadikas, SLP1) of which at least two\n"
        "// distinct inflections occur in the CC0-dedicated public-domain Sanskrit editions of ReadAkshar (the\n"
        "// `included` books of its cc0-scope.json). No dictionary or other word list was consulted. Most\n"
        "// frequent first: a stem's place in the table is its frequency rank.\n"
        + "".join(f"// {line}\n" for line in scope)
        + "\n"
        + fox_rows("CORPUS_STEMS", stems)
        + "\n// Bases that decline but stand in no compound: dhiya- of dhī, śociṣa- of śocis, gira- of gir.\n"
        + fox_rows("OBLIQUE_STEMS", oblique)
    )


def add_ocr_options(parser: argparse.ArgumentParser) -> None:
    parser.add_argument("--ocr-dir", type=Path, metavar="DIR", help="read the CC0 OCR corpus too, and write the table that it gives")
    parser.add_argument("--exclude-list", type=Path, default=Path(__file__).with_name("never_mined_cc0.txt"), help="books that may never be read (default: %(default)s)")
    parser.add_argument("--panini", type=Path, default=LEXICON.parent / "bin" / "panini", help="the binary that scans the OCR verses, for their metre only")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("ebooks", type=Path)
    parser.add_argument("out", type=Path)
    parser.add_argument("--base", type=Path, help="table to extend (default: OUT as it stands)")
    parser.add_argument("--without", default="", metavar="BOOK", help="leave one included book unread")
    add_ocr_options(parser)
    args = parser.parse_args()
    if args.ocr_dir:
        import ocr_stems

        return ocr_stems.write(args)

    previous = [s for name in ("CORPUS_STEMS", "OBLIQUE_STEMS") for row in go_table((args.base or args.out).resolve(), name) for s in row.split()]
    words, books, digest = corpus_words(args.ebooks, args.without)
    grammar = Grammar()
    stems, oblique, kept = build(words, grammar, previous)
    while (again := build(words, grammar, stems + oblique))[:2] != (stems, oblique):  # a new stem is evidence in turn
        stems, oblique = again[:2]
    args.out.write_text(gotables.to_go(render(stems, oblique, books, digest)), encoding="utf-8")
    print(f"{len(books)} books ({', '.join(books)}): {sum(words.values())} tokens, {len(words)} words, {len(stems)} stems, {len(oblique)} oblique bases")
    print(f"{len(set(stems + oblique) - set(previous))} new; {len(kept)} kept from the previous table; {len(DROPPED)} dropped by name")


if __name__ == "__main__":
    main()
