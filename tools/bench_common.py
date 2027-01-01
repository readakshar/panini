"""What the benchmarks of tools/bench_w3.py share: the books, the batch call, the gate."""
import json, os, re, subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
EBOOKS = Path(os.environ.get("PANINI_EBOOKS", ROOT.parent / "ebooks"))
SIX = ["chandomanjari", "vrittaratnakara", "ritusamhara", "panchadashi", "gheranda-samhita", "shiva-samhita"]
FAILED = []


def gate(ok, text):
    print(f"  {'ok  ' if ok else 'FAIL'} {text}", flush=True)
    if not ok:
        FAILED.append(text)


def records(book, sanskrit_only=False):
    recs = json.loads((EBOOKS / book / "sources/originals.json").read_text())
    return [r for r in recs if r.get("original") and (not sanskrit_only or r.get("language") == "sa")]


def text_of(rec):
    return rec["original"].replace("\n", " ")


def batch(binary, lines, *extra, dialect="laukika"):
    lines = list(lines)
    data = "\n".join(lines) + "\n"
    out = subprocess.run([binary, "batch", f"--dialect={dialect}", *extra], input=data, capture_output=True, text=True, check=True).stdout
    res = [json.loads(line) for line in out.splitlines()]
    assert len(res) == len(lines), (binary, len(res), len(lines))
    return res


def words(text):
    return re.sub(r"[।॥\d०-९॰,;.()\-–—\"'!?:|\[\]*]", " ", text).split()
