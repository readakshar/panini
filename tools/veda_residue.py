"""Words of the Veda that the editions print only run into others (gen_veda.py): what is left of a token when the words
known from elsewhere are taken off it by the inverse of sandhi, one unknown word a token."""

import collections
import math
from functools import lru_cache

JOIN = 25  # tenths of a nat: a junction,
UNKNOWN, PER_LETTER = 60, 27  # and an unknown word, as much as the lattice lets letters cost by chance
SHORT = 40  # an unknown word of three letters, which any junction leaves
MAX_TOKEN = 26  # letters: a longer one has too many readings


class Residues:
    """`count`: occurrences of each known word; `joins`: yields (left, right, junction) of a token; `pausa`: of a word."""

    def __init__(self, count, total: int, closed: set[str], joins, pausa) -> None:
        self.count, self.closed, self.joins, self.pausa = count, closed, joins, pausa
        self.costs = {w: 10 * math.log(total / n) for w, n in count.items() if n}
        self.read = lru_cache(maxsize=400_000)(self._read)
        self.left = lru_cache(maxsize=400_000)(self._left)

    def known(self, w: str) -> float | None:
        if w in self.closed:
            return min(self.costs.get(w, 80), 80) + (15 if len(w) < 3 else 0)
        c = self.costs.get(w)
        return c if c is not None and len(w) >= 3 else None

    def _left(self, t: str):
        """The joins of `t` whose left part is a known word, and all others."""
        sure, rest = [], []
        for left, right, _ in self.joins(t):
            c = self.known(left)
            (sure if c is not None else rest).append((c, left, right))
        return sure, rest

    def _read(self, t: str, unknown: bool):
        """The cheapest (cost, words, the unknown one) of `t`, with one unknown word if `unknown`."""
        best = (math.inf, (), None)
        whole = self.pausa(t)
        c = self.known(whole)
        if c is not None:
            best = (c, (whole,), None)
        elif unknown and len(whole) >= 3 and any(x in "aAiIuUfeEoO" for x in whole):
            best = (UNKNOWN + PER_LETTER * len(whole) + (SHORT if len(whole) < 4 else 0), (whole,), whole)
        if len(t) < 4:
            return best
        sure, rest = self.left(t)
        for c, left, right in sure:
            cost, words, x = self.read(right, unknown)
            if c + JOIN + cost < best[0]:
                best = (c + JOIN + cost, (left, *words), x)
        if unknown:
            for _, left, right in rest:
                if len(left) < 4:
                    continue
                own = UNKNOWN + PER_LETTER * len(left) + JOIN
                if own < best[0]:
                    cost, words, _ = self.read(right, False)
                    if own + cost < best[0]:
                        best = (own + cost, (left, *words), left)
        return best

    def divided(self, t: str):
        """read() of a token that is more than one word."""
        sure, rest = self.left(t)
        best = (math.inf, (), None)
        for c, left, right in sure:
            cost, words, x = self.read(right, True)
            best = min(best, (c + JOIN + cost, (left, *words), x), key=lambda b: b[0])
        for _, left, right in rest:
            if len(left) >= 4:
                cost, words, _ = self.read(right, False)
                best = min(best, (UNKNOWN + PER_LETTER * len(left) + JOIN + cost, (left, *words), left), key=lambda b: b[0])
        return best

    def mine(self, tokens) -> dict[str, set[str]]:
        """Unknown word -> the tokens it is left of. `tokens`: (SLP1, udāttas or None)."""
        out: dict[str, set[str]] = collections.defaultdict(set)
        for token, udattas in tokens:
            if len(token) > MAX_TOKEN:
                continue
            cost, words, x = self.read(token, True) if udattas is None or udattas < 2 else self.divided(token)
            if x is None or len(words) < 2 or udattas is not None and udattas > len(words):
                continue
            out[x].add(token)
        return out
