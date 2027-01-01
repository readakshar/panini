"""The CC0 OCR corpus as the lexicon generators read it (gen_corpus_stems.py and gen_priors.py with --ocr-dir).

The corpus is one JSONL file a book, `track_b_verified_verses/train` of the anvaya dataset: verses that two OCR models
read alike, each with what the analyzer of the day said of its tokens. It is scanned text, so it is read with care:

- books: only those that ocr_books.tsv lists as `read` or `technical`, whose file still has the checksum listed there;
  never one of --exclude-list (never_mined_cc0.txt), which may not be so listed at all;
- verses: only those that scan as a classical metre or that the analyzer verified for MIN_VERIFIED of their tokens, and
  that have no Hindi or Marathi word. The tokens such a verse has unverified are read like the others: the words the
  lexicon lacks are among them;
- tokens: only those wholly in Devanagari letters. One with any other character in it is left out, never split there,
  and so are the two halves of a word that a line end divides with a hyphen.

Counts are kept by work, not by scan: two editions of one text are one witness (ocr_books.tsv names the work).
"""

import collections
import hashlib
import json
import re
import subprocess
import unicodedata
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import gen_corpus_stems as gen

HERE = Path(__file__).resolve().parent
BOOKS = HERE / "ocr_books.tsv"
MIN_VERIFIED = 0.8
MIN_TOKENS = 3
MIN_DEVANAGARI = 0.95
READ, TECHNICAL = "read", "technical"

# Hindi and Marathi words that no Sanskrit verse has: one of them, and the verse is none.
VERNACULAR = set(
    """है हैं में और वह नहीं था थी थे होता होती होते करना करने करके किया गया गयी गई हुआ हुई हुए लिये लिए इस उस अपने अपना अपनी भी
    जो जिस उनके उनको उनका उसके उसको उसका इसके इसको इसका तुम कोई कुछ आहे आहेत होते त्याचे त्यांनी आणि करून झाला झाली झाले असे अशी
    नाही आपल्या कहते कहा कही रहे रहा रही दिया देना लेना वाला वाले वाली यहां वहां बहुत हुये इसी उसी ऐसा ऐसे जैसे कैसे""".split()
)
# Words both have, though a verse of Sanskrit has no two of them.
SHARED = set("का के की से ने पर तो ही मी कर".split())
VERNACULAR_ENDING = re.compile("(?:ों|ें|ैं|ीं|ाँ|ांचा|ांची|ांचे|ांना|ाचा|ाची|ाचे)$")
SPACE = re.compile(r"[\s।॥|,;:.!?'\"“”‘’()\[\]{}०-९0-9॰*]+")
INVISIBLE = dict.fromkeys(map(ord, "\u200b\u200c\u200d\ufeff\u00ad"))
WORD = re.compile("[\u0901-\u0903\u0905-\u0914\u0915-\u0939\u093c-\u0944\u0947-\u094d\u0950-\u0954\u0960-\u0963\u1cd0-\u1cff\ua8e0-\ua8f1]+")


class Book:
    def __init__(self, slug: str, role: str, work: str, digest: str) -> None:
        self.slug, self.role, self.work, self.digest = slug, role, work, digest


def excluded(path: Path) -> set[str]:
    """The slugs of an exclude list: the first column of its lines."""
    return {line.split("\t")[0].strip() for line in path.read_text("utf-8").splitlines() if line.strip() and not line.startswith("#")}


def approved(barred: set[str]) -> list[Book]:
    rows = [Book(*line.split("\t")) for line in BOOKS.read_text("utf-8").splitlines() if line and not line.startswith("#")]
    books = [b for b in rows if b.role in (READ, TECHNICAL)]
    if stray := sorted(b.slug for b in rows if b.slug in barred):
        raise SystemExit(f"{BOOKS.name} lists books of the exclude list: {' '.join(stray)}")
    return books


def tokens(verse: str) -> list[str]:
    """The words of a verse, in Devanagari: whole ones only."""
    text = unicodedata.normalize("NFC", verse).translate(INVISIBLE)
    out = []
    for chunk in SPACE.split(re.sub(r"\s*[-–—]\s*", "\u2010", text)):  # both halves of a divided word go together
        if chunk and WORD.fullmatch(chunk):
            out.append(chunk)
    return out


def is_vernacular(words: list[str]) -> bool:
    return any(w in VERNACULAR or VERNACULAR_ENDING.search(w) for w in words) or sum(w in SHARED for w in words) >= 2


def is_devanagari(verse: str) -> bool:
    letters = [c for c in verse if not SPACE.fullmatch(c) and c not in "-–—"]
    return sum("\u0900" <= c <= "\u097f" or "\u1cd0" <= c <= "\u1cff" for c in letters) >= MIN_DEVANAGARI * len(letters) > 0


def metrical(verses: list[str], panini: Path) -> list[bool]:
    """Which verses scan as a classical metre, all of it. The metre code reads no lexicon."""
    data = "".join(f"{i}\t{v}\n" for i, v in enumerate(verses))
    lines = subprocess.run([panini, "batch", "--dialect=laukika"], input=data, capture_output=True, text=True, check=True).stdout.splitlines()
    if len(lines) != len(verses):
        raise SystemExit(f"{panini}: {len(lines)} answers for {len(verses)} verses")
    return [m["exact"] and m["family"] == "classical" for m in (json.loads(line)["meter"] for line in lines)]


def read_book(directory: Path, book: Book, panini: Path) -> collections.Counter:
    """The words of one book in SLP1, spelled as gen_corpus_stems.corpus_words spells those of the ebooks."""
    raw = (directory / f"{book.slug}.jsonl").read_bytes()
    if hashlib.sha256(raw).hexdigest()[:16] != book.digest:
        raise SystemExit(f"{book.slug}: not the file that {BOOKS.name} lists")
    rows = [json.loads(line) for line in raw.decode("utf-8").splitlines()]
    rows = [r for r in rows if len(r["tokens"]) >= MIN_TOKENS and is_devanagari(r["verse"])]
    words: collections.Counter = collections.Counter()
    for row, scans in zip(rows, metrical([" ".join(r["verse"].split()) for r in rows], panini) if rows else ()):
        found = tokens(row["verse"])
        sure = sum(t["verified"] for t in row["tokens"]) >= MIN_VERIFIED * len(row["tokens"])
        if (scans or sure) and not is_vernacular(found):
            words.update(gen.class_nasals(gen.undouble(w)) for t in found if (w := gen.to_slp1(t)).strip() == w and " " not in w)
    return words


class Corpus:
    """works: work -> its words; books: those that were read; digest: of the text and of what may be read."""

    def __init__(self, directory: Path, exclude: Path, panini: Path) -> None:
        books = approved(excluded(exclude))
        with ThreadPoolExecutor(8) as pool:
            read = list(pool.map(lambda b: read_book(directory, b, panini), books))
        self.works: dict[str, collections.Counter] = collections.defaultdict(collections.Counter)
        technical: dict[str, collections.Counter] = collections.defaultdict(collections.Counter)
        digest = hashlib.sha256()
        for book, words in zip(books, read):
            (technical if book.role == TECHNICAL else self.works)[book.work].update(words)
            digest.update(" ".join([book.slug, *(f"{w}:{n}" for w, n in sorted(words.items()))]).encode())
        plain = set().union(*self.works.values())
        for work, words in technical.items():
            self.works[work].update({w: n for w, n in words.items() if w in plain and not gen.GANA_STRING.fullmatch(w)})
        self.books = [b.slug for b, words in zip(books, read) if words]
        self.digest = digest.hexdigest()[:16]
