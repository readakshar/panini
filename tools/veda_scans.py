"""The words of the scanned Brāhmaṇas, Sūtras and Saṃhitās among the approved books of the CC0 OCR corpus (gen_veda.py).

A scan misreads, so that a word counts only when several scans print it and no word that one misread letter tells from it is
much commoner.
"""

import collections
import hashlib
import json
from pathlib import Path

import gen_corpus_stems as gen
import ocr_corpus
import ocr_stems

WORKS = frozenset(
    """aitareyabrahmana atharvaveda bodhayana-grihyasutra jaiminiya-or-talavakara-upanishad-brahma katyayan-srauta-sutra-part-i
    rigveda samaveda satyasadhaviracita-srauta-sutra-part-8 shukla-yajurveda srauta-sutra-of-latyayana taittiriyabrahmana
    taittiriyasamhita tandya-maha-brahmana-vol-i the-apastamba-grihya-sutra""".split()
)
MIN_SCANS = 2
MIN_COUNT = 3
MIN_LEN = 5  # of a word that no edition prints


def words_of(directory: Path, exclude: Path) -> dict[str, collections.Counter]:
    """word -> the scans that print it, with how often."""
    out: dict[str, collections.Counter] = collections.defaultdict(collections.Counter)
    for book in ocr_corpus.approved(ocr_corpus.excluded(exclude)):
        if book.work not in WORKS:
            continue
        raw = (directory / f"{book.slug}.jsonl").read_bytes()
        if hashlib.sha256(raw).hexdigest()[:16] != book.digest:
            raise SystemExit(f"{book.slug}: not the file that {ocr_corpus.BOOKS.name} lists")
        for line in raw.decode("utf-8").splitlines():
            verse = json.loads(line)["verse"]
            found = ocr_corpus.tokens(verse)
            if len(found) < ocr_corpus.MIN_TOKENS or not ocr_corpus.is_devanagari(verse) or ocr_corpus.is_vernacular(found):
                continue
            for token in found:
                word = gen.class_nasals(gen.undouble(gen.to_slp1(token)))
                if word.isalpha():
                    out[word][book.slug] += 1
    return out


def reliable(scans: dict[str, collections.Counter], printed: collections.Counter) -> dict[str, collections.Counter]:
    """Those of the words that are no misprint, as far as the scans and the editions (`printed`) tell."""
    total = collections.Counter({w: sum(n.values()) for w, n in scans.items()}) + printed
    out = {}
    for word, where in scans.items():
        if word not in printed and (len(where) < MIN_SCANS or total[word] < MIN_COUNT or len(word) < MIN_LEN):
            continue
        rivals = ocr_stems.misread(word, ocr_stems.FEW_SWAPS)
        if word in printed or max((total[r] for r in rivals), default=0) < ocr_stems.RIVAL * total[word]:
            out[word] = where
    return out
