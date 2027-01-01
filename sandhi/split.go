// Inverse sandhi splitter (padaccheda candidate generator).
// Works directly on 1-byte-per-phoneme SLP1 strings with zero intermediate phoneme allocations.

package sandhi

import "github.com/readakshar/panini/phonetics"

// SplitCandidate is one 2-way split of a word.
type SplitCandidate struct {
	Left  []byte // SLP1 left half
	Right []byte // SLP1 right half
	Sutra string
	Rule  string
}

// FlatSplits is a reusable flat-buffer container for zero-allocation padaccheda verification in tight loops.
type FlatSplits struct {
	Buf    []byte // the word that is split, then the parts that a junction changes
	Word   int    // letters of that word
	Spans  []int  // 4 entries per split: (l_start, l_end, r_start, r_end)
	Sutras []string
	Rules  []string
}

// Clear empties f, keeping its storage.
func (f *FlatSplits) Clear() {
	f.Buf = f.Buf[:0]
	f.Spans = f.Spans[:0]
	f.Sutras = f.Sutras[:0]
	f.Rules = f.Rules[:0]
}

// Count is the number of splits.
func (f *FlatSplits) Count() int {
	return len(f.Spans) / 4
}

// LeftAt is the left half of split idx.
func (f *FlatSplits) LeftAt(idx int) string {
	base := idx * 4
	return string(f.Buf[f.Spans[base]:f.Spans[base+1]])
}

// RightAt is the right half of split idx.
func (f *FlatSplits) RightAt(idx int) string {
	base := idx * 4
	return string(f.Buf[f.Spans[base+2]:f.Spans[base+3]])
}

func isSLPVowel(c byte) bool {
	switch c {
	case 'a', 'A', 'i', 'I', 'u', 'U', 'f', 'F', 'x', 'X', 'e', 'E', 'o', 'O':
		return true
	}
	return false
}

func isSLPShortVowel(c byte) bool {
	return c == 'a' || c == 'i' || c == 'u' || c == 'f' || c == 'x'
}

func isSLPCons(c byte) bool {
	switch c {
	case 'k', 'K', 'g', 'G', 'N', 'c', 'C', 'j', 'J', 'Y',
		'w', 'W', 'q', 'Q', 'R', 't', 'T', 'd', 'D', 'n',
		'p', 'P', 'b', 'B', 'm', 'y', 'r', 'l', 'L', 'v',
		'S', 'z', 's', 'h':
		return true
	}
	return false
}

func isSLPVoiced(c byte) bool {
	switch c {
	case 'g', 'G', 'N', 'j', 'J', 'Y', 'q', 'Q', 'R', 'd', 'D', 'n',
		'b', 'B', 'm', 'y', 'r', 'l', 'L', 'v', 'h':
		return true
	}
	return false
}

func isSLPVoiceless(c byte) bool {
	switch c {
	case 'k', 'K', 'c', 'C', 'w', 'W', 't', 'T', 'p', 'P', 'S', 'z', 's':
		return true
	}
	return false
}

// Whether padānta n changes before this consonant in the join (8.3.7 ṃs/ṃś/ṃṣ, 8.4.40 ñ,
// 8.4.41 ṇ, 8.4.60 l̐l), so an unchanged n + C junction is not a sandhi split.
func nAssimilates(c byte) bool {
	switch c {
	case 'c', 'C', 'j', 'J', 'w', 'W', 'q', 'Q', 't', 'T', 'l', 'S':
		return true
	}
	return false
}

func isRFinalPausa(pre string) bool {
	return IsRFinalIndeclinableSLP(pre + "H")
}

func isPronounInD(w string) bool {
	if len(w) > 6 || w[len(w)-2] != 'a' {
		return false
	}
	switch w {
	case "tad", "yad", "etad", "mad", "tvad", "anyad", "asmad", "yuzmad":
		return true
	}
	return false
}

// A split of the word that `out` holds: `lPre` begins that word and `rSuf` ends it. A part that the junction
// leaves as it stands is a view of the word; one that it changes is written out behind it.
func emitFlat(out *FlatSplits, lPre, lAdd, rAdd, rSuf, sutra, rule string, withMeta bool) {
	if len(lPre)+len(lAdd) < 2 || len(rAdd)+len(rSuf) < 2 {
		return
	}
	l0 := 0
	l1 := len(lPre)
	if len(lAdd) > 0 {
		l0 = len(out.Buf)
		out.Buf = append(out.Buf, lPre...)
		out.Buf = append(out.Buf, lAdd...)
		l1 = len(out.Buf)
	}
	r0 := out.Word - len(rSuf)
	r1 := out.Word
	if len(rAdd) > 0 {
		r0 = len(out.Buf)
		out.Buf = append(out.Buf, rAdd...)
		out.Buf = append(out.Buf, rSuf...)
		r1 = len(out.Buf)
	}
	out.Spans = append(out.Spans, l0, l1, r0, r1)
	if withMeta {
		out.Sutras = append(out.Sutras, sutra)
		out.Rules = append(out.Rules, rule)
	}
}

// The voiceless final behind a k, ṭ or p that was voiced (8.2.39).
func jasFinal(v byte) string {
	switch v {
	case 'g':
		return "k"
	case 'q':
		return "w"
	}
	return "p"
}

// The sūtra of the augment c before ch, by the vowel before it.
func tukSutra(before byte) string {
	if isSLPShortVowel(before) {
		return "6.1.73"
	}
	return "6.1.76"
}

// The final behind a d before a vowel: the pronouns keep the -d of their stem.
func dFinal(w string) string {
	if isPronounInD(w) {
		return "d"
	}
	return "t"
}

func generateSplitsCore(slp string, out *FlatSplits, withMeta bool) {
	out.Clear()
	out.Buf = append(out.Buf, slp...)
	out.Word = len(slp)
	n := len(slp)
	if n < 4 {
		return
	}
	for i := 1; i < n-1; i++ {
		v := slp[i]
		pre := slp[:i]
		suf1 := slp[i+1 : n]
		// 6.1.101 savarṇa-dīrgha
		if v == 'A' {
			emitFlat(out, pre, "a", "a", suf1, "6.1.101", "savarna-dirgha", withMeta)
			emitFlat(out, pre, "a", "A", suf1, "6.1.101", "savarna-dirgha", withMeta)
			emitFlat(out, pre, "A", "a", suf1, "6.1.101", "savarna-dirgha", withMeta)
			emitFlat(out, pre, "A", "A", suf1, "6.1.101", "savarna-dirgha", withMeta)
			// Printers show the lost a behind the long vowel too (tathā 'pi).
			if i+1 < n && slp[i+1] == '\'' {
				emitFlat(out, pre, "a", "a", slp[i+2:n], "6.1.101", "savarna-dirgha", withMeta)
				emitFlat(out, pre, "A", "a", slp[i+2:n], "6.1.101", "savarna-dirgha", withMeta)
			}
		} else if v == 'I' {
			emitFlat(out, pre, "i", "i", suf1, "6.1.101", "savarna-dirgha", withMeta)
			emitFlat(out, pre, "i", "I", suf1, "6.1.101", "savarna-dirgha", withMeta)
			emitFlat(out, pre, "I", "i", suf1, "6.1.101", "savarna-dirgha", withMeta)
		} else if v == 'U' {
			emitFlat(out, pre, "u", "u", suf1, "6.1.101", "savarna-dirgha", withMeta)
			emitFlat(out, pre, "u", "U", suf1, "6.1.101", "savarna-dirgha", withMeta)
		}
		// 6.1.87 guṇa & 6.1.109/113 pūrvarūpa
		if v == 'a' && i+1 < n && slp[i+1] == 'r' {
			suf2 := slp[i+2 : n]
			emitFlat(out, pre, "a", "f", suf2, "6.1.87", "guna-ar", withMeta)
			emitFlat(out, pre, "A", "f", suf2, "6.1.87", "guna-ar", withMeta)
		}
		if v == 'e' {
			emitFlat(out, pre, "a", "i", suf1, "6.1.87", "guna", withMeta)
			emitFlat(out, pre, "A", "i", suf1, "6.1.87", "guna", withMeta)
			emitFlat(out, pre, "a", "I", suf1, "6.1.87", "guna", withMeta)
			emitFlat(out, pre, "A", "I", suf1, "6.1.87", "guna", withMeta)
			if i+1 < n && slp[i+1] == '\'' {
				emitFlat(out, slp[:i+1], "", "a", slp[i+2:n], "6.1.109", "purvarupa", withMeta)
			}
		} else if v == 'o' {
			emitFlat(out, pre, "a", "u", suf1, "6.1.87", "guna", withMeta)
			emitFlat(out, pre, "A", "u", suf1, "6.1.87", "guna", withMeta)
			emitFlat(out, pre, "a", "U", suf1, "6.1.87", "guna", withMeta)
			if i+1 < n && slp[i+1] == '\'' {
				suf2 := slp[i+2 : n]
				emitFlat(out, pre, "aH", "a", suf2, "6.1.113", "utva-purvarupa", withMeta)
				emitFlat(out, slp[:i+1], "", "a", suf2, "6.1.109", "purvarupa", withMeta)
			}
		}
		// 6.1.88 vṛddhi
		if v == 'E' {
			emitFlat(out, pre, "a", "e", suf1, "6.1.88", "vrddhi", withMeta)
			emitFlat(out, pre, "A", "e", suf1, "6.1.88", "vrddhi", withMeta)
			emitFlat(out, pre, "a", "E", suf1, "6.1.88", "vrddhi", withMeta)
			emitFlat(out, pre, "A", "E", suf1, "6.1.88", "vrddhi", withMeta)
		} else if v == 'O' {
			emitFlat(out, pre, "a", "o", suf1, "6.1.88", "vrddhi", withMeta)
			emitFlat(out, pre, "A", "o", suf1, "6.1.88", "vrddhi", withMeta)
			emitFlat(out, pre, "a", "O", suf1, "6.1.88", "vrddhi", withMeta)
		}
		// 6.1.78 ayādi & 6.1.77 yaṇ
		if (v == 'y' || v == 'v') && i+1 < n && isSLPVowel(slp[i+1]) {
			// 6.1.109: padānta o before a is pūrvarūpa (o'), never av + a.
			if v == 'v' && i >= 1 && (slp[i-1] == 'A' || (slp[i-1] == 'a' && slp[i+1] != 'a')) {
				rep := "o"
				if slp[i-1] == 'A' {
					rep = "O"
				}
				emitFlat(out, slp[:i-1], rep, "", suf1, "6.1.78", "ayadi", withMeta)
			}
			// yaṇ only before a non-savarṇa vowel (i + i is ī by 6.1.101, never yi).
			nv := slp[i+1]
			if v == 'y' && nv != 'i' && nv != 'I' {
				emitFlat(out, pre, "i", "", suf1, "6.1.77", "yan", withMeta)
				emitFlat(out, pre, "I", "", suf1, "6.1.77", "yan", withMeta)
			} else if v == 'v' && nv != 'u' && nv != 'U' {
				emitFlat(out, pre, "u", "", suf1, "6.1.77", "yan", withMeta)
				emitFlat(out, pre, "U", "", suf1, "6.1.77", "yan", withMeta)
			}
		}
		// hal-ac fusion & 8.4.45 anunāsika
		if (v == 'm' || v == 'n') && i+1 < n {
			nxt := slp[i+1]
			// Not where the join would change the junction: 8.3.32 ṅamuṭ (short vowel + n + vowel
			// doubles the n) or n before a palatal/retroflex/dental stop, l or ś (8.3.7, 8.4.40,
			// 8.4.41, 8.4.60).
			namut := v == 'n' && isSLPVowel(nxt) && i >= 1 && isSLPShortVowel(slp[i-1])
			if (isSLPVowel(nxt) && !namut) || (v == 'n' && isSLPCons(nxt) && !nAssimilates(nxt)) {
				emitFlat(out, slp[:i+1], "", "", suf1, "hal-ac", "hal-join-split", withMeta)
			}
			if v == 'n' && (nxt == 'm' || nxt == 'n') {
				emitFlat(out, pre, "t", "", suf1, "8.4.45", "anunasika", withMeta)
			}
			// 8.3.32 ṅamo hrasvād aci: a final n after a short vowel is doubled before a vowel (kurvann api).
			if v == 'n' && nxt == 'n' && i+2 < n && i >= 1 && isSLPShortVowel(slp[i-1]) && isSLPVowel(slp[i+2]) {
				emitFlat(out, slp[:i+1], "", "", slp[i+2:n], "8.3.32", "namut", withMeta)
			}
		}
		// 8.4.58 anusvārasya yayi parasavarṇaḥ: a final m as ñ before a palatal (evañ ca).
		if v == 'Y' && i+1 < n && i >= 1 && isSLPVowel(slp[i-1]) && (slp[i+1] == 'c' || slp[i+1] == 'j') {
			emitFlat(out, pre, "m", "", suf1, "8.4.58", "parasavarna", withMeta)
		}
		// 8.2.39 jhalāṃ jaśo 'nte: a final k, ṭ or p voiced before a vowel or voiced sound (vāg arthau).
		if (v == 'g' || v == 'q' || v == 'b') && i+1 < n && i >= 1 && isSLPVowel(slp[i-1]) && (isSLPVowel(slp[i+1]) || isSLPVoiced(slp[i+1])) {
			emitFlat(out, pre, jasFinal(v), "", suf1, "8.2.39", "jastva", withMeta)
		}
		// 8.4.40 ścutva, 6.1.73 tuk-āgama, 8.4.63 chatva
		if v == 'c' && i+1 < n && (slp[i+1] == 'c' || slp[i+1] == 'C') {
			emitFlat(out, pre, "t", "", suf1, "8.4.40", "scutva", withMeta)
			if slp[i+1] == 'C' {
				// The augment c before ch: after a short vowel (6.1.73 che ca), and after a long one (6.1.75
				// dīrghāt, 6.1.76 padāntād vā).
				if i >= 1 && isSLPVowel(slp[i-1]) {
					emitFlat(out, pre, "", "", suf1, tukSutra(slp[i-1]), "tuk-agama", withMeta)
				}
				emitFlat(out, pre, "t", "S", slp[i+2:n], "8.4.63", "chatva", withMeta)
			}
		} else if v == 'j' && i+1 < n && slp[i+1] == 'j' {
			emitFlat(out, pre, "t", "", suf1, "8.4.40", "scutva", withMeta)
		}
		// 8.4.62 pūrvasavarṇa & 8.2.39 jaśtva
		if v == 'd' && i+1 < n {
			if slp[i+1] == 'D' {
				emitFlat(out, pre, "t", "h", slp[i+2:n], "8.4.62", "purvasavarna", withMeta)
			}
			if isSLPVoiced(slp[i+1]) {
				emitFlat(out, pre, "t", "", suf1, "8.2.39", "jastva", withMeta)
			} else if i >= 2 && isSLPVowel(slp[i+1]) && isSLPVowel(slp[i-1]) {
				// apād eti -> apāt + eti; the pronouns keep the -d of their stem (tad-amṛtam).
				emitFlat(out, pre, dFinal(slp[:i+1]), "", suf1, "8.2.39", "jastva", withMeta)
			}
		}
		// 8.4.55 cartva
		if v == 't' && i+1 < n && tStands(slp[i+1]) {
			emitFlat(out, slp[:i+1], "", "", suf1, "8.4.55", "cartva", withMeta)
		}
		// 8.3.7 naś chavy apraśān & 8.3.23 anusvāra
		if v == 'M' && i+1 < n {
			if i+2 < n {
				s1 := slp[i+1]
				s2 := slp[i+2]
				ok837 := (s1 == 'S' && (s2 == 'c' || s2 == 'C')) ||
					(s1 == 'z' && (s2 == 'w' || s2 == 'W')) ||
					(s1 == 's' && (s2 == 't' || s2 == 'T'))
				if ok837 {
					emitFlat(out, pre, "n", "", slp[i+2:n], "8.3.7", "rutva-sibilant", withMeta)
				}
			}
			if isSLPCons(slp[i+1]) {
				emitFlat(out, pre, "m", "", suf1, "8.3.23", "anusvara", withMeta)
			}
		}
		// 8.2.66 rutva
		// Only after a vowel other than a/ā: aḥ/āḥ become o / lopa (6.1.113-114, 8.3.17-22).
		if v == 'r' && i+1 < n && i >= 1 && isSLPVowel(slp[i-1]) && slp[i-1] != 'a' && slp[i-1] != 'A' && (isSLPVowel(slp[i+1]) || isSLPVoiced(slp[i+1])) {
			emitFlat(out, pre, "H", "", suf1, "8.2.66", "rutva", withMeta)
		}
		// 8.3.34 visarga-sa/śa/ṣa
		if i+1 < n {
			nxt := slp[i+1]
			visMatch := (v == 'S' && (nxt == 'c' || nxt == 'C')) ||
				(v == 'z' && (nxt == 'w' || nxt == 'W')) ||
				(v == 's' && (nxt == 't' || nxt == 'T'))
			if visMatch && i >= 1 && isSLPVowel(slp[i-1]) {
				emitFlat(out, pre, "H", "", suf1, "8.3.34", "visarga", withMeta)
			}
		}
		// r-final padas (svar, punar, antar, prātar) keep r after a/ā before a vowel or voiced
		// sound (8.2.66 ro 'supi); the split leaves the r on the left (स्वर्गते -> स्वर् + गते).
		// The join writes those four indeclinables with visarga in pausa (पुनः + इति -> पुनरिति).
		if v == 'r' && i+1 < n && i >= 2 && (slp[i-1] == 'a' || slp[i-1] == 'A') && (isSLPVowel(slp[i+1]) || isSLPVoiced(slp[i+1])) {
			emitFlat(out, slp[:i+1], "", "", suf1, "8.2.66", "r-pada", withMeta)
			if slp[i-1] == 'a' && i <= 5 && isRFinalPausa(pre) {
				emitFlat(out, pre, "H", "", suf1, "8.2.66", "rutva", withMeta)
			}
		}
	}
}

// GenerateSplitsFlat generates candidate 2-way sandhi splits directly from SLP1 into a reusable FlatSplits buffer.
func GenerateSplitsFlat(slp string, out *FlatSplits) {
	generateSplitsCore(slp, out, false)
}

// GenerateSplitsFlatMeta generates candidate 2-way sandhi splits directly from SLP1 with sūtra & rule metadata
// populated.
func GenerateSplitsFlatMeta(slp string, out *FlatSplits) {
	generateSplitsCore(slp, out, true)
}

// GenerateSplits generates annotated 2-way sandhi splits (with sūtra & rule names) for CLI `panini split` and tests.
func GenerateSplits(seq []phonetics.Phoneme, out *[]SplitCandidate) {
	if len(seq) < 4 {
		return
	}
	var full []byte
	phonetics.EncodeSLP1(seq, &full)
	var flat FlatSplits
	generateSplitsCore(string(full), &flat, true)
	for i := range flat.Count() {
		*out = append(*out, SplitCandidate{
			Left:  []byte(flat.LeftAt(i)),
			Right: []byte(flat.RightAt(i)),
			Sutra: flat.Sutras[i],
			Rule:  flat.Rules[i],
		})
	}
}
