// The upasarga ā and the particle u of the Veda, one letter each, at the end of a token (yonim ā, tad u). They follow
// the word they go with (1.4.81 chandasi pare 'pi). A final vowel of one letter is as soon the ending of the word
// before it, so only those behind a consonant that ends a pada are junctions, and a reader has to ask for them.

package sandhi

// AddFinalVowelFlat adds to `out`, which holds the splits of `slp` with their rules, the one that leaves a final ā or
// u by itself.
func AddFinalVowelFlat(slp string, out *FlatSplits) {
	n := len(slp)
	if n < 3 || (slp[n-1] != 'A' && slp[n-1] != 'u') {
		return
	}
	c := slp[n-2]
	before := slp[n-3]
	if n >= 5 && c == 'n' && before == 'n' && isSLPShortVowel(slp[n-4]) {
		emitFinalVowel(out, slp[:n-2], 0, slp[n-1], "8.3.32", "namut")
	}
	// The locative plural before ā: nadīṣv ā, apsv ā.
	if c == 'v' && (before == 'z' || before == 's') && slp[n-1] == 'A' {
		emitFinalVowel(out, slp[:n-2], 'u', 'A', "6.1.77", "yan")
		return
	}
	if !isSLPVowel(before) {
		return
	}
	if c == 'm' {
		emitFinalVowel(out, slp[:n-1], 0, slp[n-1], "hal-ac", "hal-join-split")
	} else if c == 'd' {
		add := byte('t')
		if isPronounInD(slp[:n-1]) {
			add = 'd'
		}
		emitFinalVowel(out, slp[:n-2], add, slp[n-1], "8.2.39", "jastva")
	} else if c == 'r' && before != 'a' && before != 'A' {
		emitFinalVowel(out, slp[:n-2], 'H', slp[n-1], "8.2.66", "rutva")
	}
}

// The split into `left`, with the letter `add` when that is not 0, and the vowel `v`.
func emitFinalVowel(out *FlatSplits, left string, add, v byte, sutra, rule string) {
	l0 := len(out.Buf)
	out.Buf = append(out.Buf, left...)
	if add != 0 {
		out.Buf = append(out.Buf, add)
	}
	l1 := len(out.Buf)
	out.Buf = append(out.Buf, v)
	out.Spans = append(out.Spans, l0, l1, l1, l1+1)
	out.Sutras = append(out.Sutras, sutra)
	out.Rules = append(out.Rules, rule)
}
