// The junctions that the editions of the Vedas print and those of later Sanskrit do not, or hardly: they join words that
// the splitter of split.go, which speaks of every text, would take for one. A reader has to ask for them, for in a
// later text most of them would sooner divide a word than two (-nt- is there no -m t-).

package sandhi

// Where n or r is no letter of the word itself, an ṛ, r or ṣ before it made it ṇ (8.4.27 naś ca dhātusthoruṣubhyaḥ).
func hasNatvaCause(pre string) bool {
	for i := 0; i < len(pre); i++ {
		c := pre[i]
		if c == 'r' || c == 'z' || c == 'f' || c == 'F' {
			return true
		}
	}
	return false
}

// Whether a final m before `c` may be printed as the nasal `v` of its class (8.4.58, 8.4.59 vā padāntasya).
func isClassNasalOf(v, c byte) bool {
	switch c {
	case 'k', 'K', 'g', 'G':
		return v == 'N'
	case 'C', 'J':
		return v == 'Y'
	case 't', 'T', 'd', 'D', 'n':
		return v == 'n'
	case 'p', 'P', 'b', 'B', 'm':
		return v == 'm'
	}
	return false
}

// Whether s and t become ṣ and ṭ behind `c` (8.3.57 iṇkoḥ).
func isInOrKu(c byte) bool {
	switch c {
	case 'i', 'I', 'u', 'U', 'f', 'F', 'e', 'E', 'o', 'O', 'k', 'r':
		return true
	}
	return false
}

// AddVedaJunctionsFlat adds to the junctions of `slp`, which `out` holds, those of the Veda.
func AddVedaJunctionsFlat(slp string, out *FlatSplits) {
	n := len(slp)
	for i := 1; i < n-1; i++ {
		v := slp[i]
		c := slp[i+1]
		p := slp[i-1]
		if isSLPVowel(p) && (isSLPVowel(v) || (v == '\'' && isSLPVowel(c))) {
			at := i
			if v == '\'' {
				at = i + 1
			}
			addHiatus(slp, i, at, out)
			continue
		}
		addCerebral(slp, i, out)
		if !isSLPVowel(p) {
			continue
		}
		addNasal(slp, i, out)
		addSibilant(slp, i, out)
		pre := slp[:i]
		suf := slp[i+1 : n]
		// 8.4.60 tor li: tal lokam.
		if v == 'l' && c == 'l' {
			emitFlat(out, pre, "t", "", suf, "8.4.60", "torli", true)
		}
		// 8.4.62 jhayo ho 'nyatarasyām: vāg ghi.
		if v == 'g' && c == 'G' {
			emitFlat(out, pre, "k", "h", slp[i+2:n], "8.4.62", "purvasavarna", true)
		}
		// 8.3.14 ro ri, 6.3.111 ḍhralope pūrvasya dīrgho 'ṇaḥ: agnī rakṣāṃsi.
		if v == 'r' && (p == 'I' || p == 'U') {
			add := "uH"
			if p == 'I' {
				add = "iH"
			}
			emitFlat(out, slp[:i-1], add, "", slp[i:n], "8.3.14", "r-lopa", true)
		}
	}
}

// Two vowels that stand beside each other, the second at `at`: the first ends a pada as it stands (6.1.115 prakṛtyāntaḥpādam
// avyapare), or lost a final -y or visarga (8.3.17-19). Editions put an avagraha between them.
func addHiatus(slp string, i, at int, out *FlatSplits) {
	right := slp[at:]
	stem := slp[:i-1]
	if slp[i-1] == 'a' {
		emitFlat(out, stem, "aH", "", right, "8.3.19", "hiatus", true)
		emitFlat(out, stem, "e", "", right, "8.3.19", "hiatus", true)
	} else if slp[i-1] == 'A' {
		emitFlat(out, stem, "AH", "", right, "8.3.19", "hiatus", true)
		emitFlat(out, stem, "E", "", right, "8.3.19", "hiatus", true)
		emitFlat(out, stem, "O", "", right, "8.3.19", "hiatus", true)
	}
	emitFlat(out, slp[:i], "", "", right, "6.1.115", "hiatus", true)
}

// Whether the ṣ at `i` is rather the word's own: of a locative in -ṣu before a vowel (ratheṣv ā: no svā becomes ṣvā there),
// or of an ending in -ṣaḥ, -ṣā behind a longer word, where the pronoun stays as it is (8.3.106-107 name short particles: hi ṣaḥ).
func isOwnCerebral(slp string, i int) bool {
	suf := slp[i+1:]
	if len(suf) >= 2 && suf[0] == 'v' {
		return true
	}
	return i > 3 && (suf == "a" || suf == "A" || suf == "o" || suf == "aH")
}

// The cerebral with which the next word begins in place of its dental: mo ṣu, vi ṣṭhāḥ (8.3.105-107), pra ṇaḥ (8.4.27); and
// t behind a visarga that became ṣ: nakiṣ ṭvā (8.3.103 yuṣmattattatakṣuṣv antaḥpādam).
func addCerebral(slp string, i int, out *FlatSplits) {
	n := len(slp)
	p := slp[i-1]
	suf := slp[i+1 : n]
	if slp[i] == 'z' {
		if isInOrKu(p) && !isOwnCerebral(slp, i) {
			emitFlat(out, slp[:i], "", "s", suf, "8.3.106", "satva-veda", true)
		}
		if p == 'H' || p == 'z' {
			emitFlat(out, slp[:i-1], "H", "s", suf, "8.3.106", "satva-veda", true)
		}
		if (slp[i+1] == 'w' || slp[i+1] == 'W') && isInOrKu(p) && i+2 < n {
			add := "T"
			if slp[i+1] == 'w' {
				add = "t"
			}
			emitFlat(out, slp[:i], "H", add, slp[i+2:n], "8.3.103", "satva-veda", true)
		}
	} else if slp[i] == 'R' && (isSLPVowel(p) || p == 'r') && isSLPVowel(slp[i+1]) && hasNatvaCause(slp[:i]) {
		emitFlat(out, slp[:i], "", "n", suf, "8.4.27", "satva-veda", true)
	}
}

// A final nasal behind a vowel.
func addNasal(slp string, i int, out *FlatSplits) {
	n := len(slp)
	v := slp[i]
	c := slp[i+1]
	pre := slp[:i]
	suf := slp[i+1 : n]
	if v == '~' {
		// 8.3.9 dīrghād aṭi samānapāde, 8.3.3 āto 'ṭi nityam: mahām̐ asi, raśmīm̐r iva.
		if isSLPVowel(c) {
			emitFlat(out, pre, "n", "", suf, "8.3.3", "hal-join-split", true)
		}
		if c == 'r' {
			emitFlat(out, pre, "n", "", slp[i+2:n], "8.3.9", "hal-join-split", true)
		}
		if c == 'l' {
			emitFlat(out, pre, "n", "", suf, "8.4.60", "torli", true)
		}
		return
	}
	if isClassNasalOf(v, c) {
		emitFlat(out, pre, "m", "", suf, "8.4.58", "parasavarna", true)
	}
	if v == 'n' && (c == 't' || c == 'T') {
		emitFlat(out, slp[:i+1], "", "", suf, "8.3.7", "hal-join-split", true)
	}
	if v == 'Y' {
		if c == 'S' || c == 'j' {
			emitFlat(out, pre, "n", "", suf, "8.4.40", "scutva", true)
		}
		if c == 'C' {
			emitFlat(out, pre, "n", "S", slp[i+2:n], "8.4.63", "chatva", true)
		}
	}
	if v == 'N' {
		if c == 'm' || c == 'n' {
			emitFlat(out, pre, "k", "", suf, "8.4.45", "anunasika", true)
		}
		if c == 'N' && i+2 < n && isSLPVowel(slp[i+2]) {
			emitFlat(out, slp[:i+1], "", "", slp[i+2:n], "8.3.32", "namut", true)
		}
	}
}

// A final visarga that became a sibilant: before a sibilant (8.3.36 vā śari), and before k and p in the Veda (8.3.49-54
// chandasi vāprāmreḍitayoḥ, kaḥkaratkaratikṛdhikṛteṣv anaditeḥ, ṣaṣṭhyāḥ patiputra...): divas pari, jyotiṣ kṛṇoti.
func addSibilant(slp string, i int, out *FlatSplits) {
	v := slp[i]
	c := slp[i+1]
	if v != 's' && v != 'S' && v != 'z' {
		return
	}
	if c == v {
		emitFlat(out, slp[:i], "H", "", slp[i+1:], "8.3.36", "visarga", true)
	} else if v != 'S' && (c == 'k' || c == 'K' || c == 'p' || c == 'P') {
		emitFlat(out, slp[:i], "H", "", slp[i+1:], "8.3.49", "visarga", true)
	}
}
