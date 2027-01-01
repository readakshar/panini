// The joins that change no letter: where two words, or two members of a compound, meet as they are written. They are
// the inverse of the forward sandhi as much as the splits are (split.go): a letter stands unchanged at a junction
// only where no rule that must apply would have changed it.

package sandhi

// Whether a final visarga stands before the voiceless `b`: before k, kh, p, ph (8.3.37 kupvoḥ) and, by option, before
// a sibilant (8.3.36 vā śari). Before c, ch, ṭ, ṭh, t, th it is ś, ṣ, s (8.3.34 visarjanīyasya saḥ: rāmaś ca), unless
// a sibilant, `after`, follows that stop (8.3.35 śarpare visarjanīyaḥ: puruṣaḥ tsaruḥ).
func visargaStands(b, after byte) bool {
	switch b {
	case 'k', 'K', 'p', 'P', 'S', 'z', 's':
		return true
	case 'c', 'C', 'w', 'W', 't', 'T':
		return after == 'S' || after == 'z' || after == 's'
	}
	return false
}

// Whether a final t stands before the voiceless `b`: a palatal makes it c and a retroflex stop ṭ (8.4.40 stoḥ ścunā
// ścuḥ, 8.4.41 ṣṭunā ṣṭuḥ: tac ca, tac chivaḥ), but not ṣ (8.4.43 toḥ ṣi).
func tStands(b byte) bool {
	switch b {
	case 'k', 'K', 'p', 'P', 't', 'T', 's', 'z':
		return true
	}
	return false
}

// GenerateJunctionsFlat finds every place where two words or two members of a compound may meet inside `slp`: the
// sandhi splits with their sūtras, and the joins that change no letter, which only show in what stands on either side.
// A stem before a consonant (2.1.3 samāsa: dharma-kṣetre), but not a short vowel before ch, which takes c between them
// (6.1.73 che ca: dharma-cchāyā, a split); a visarga kept before a voiceless sound (antaḥ-karaṇa); a final k, ṭ or p
// before one.
func GenerateJunctionsFlat(slp string, out *FlatSplits) {
	generateSplitsCore(slp, out, true)
	n := len(slp)
	for k := 2; k < n-1; k++ {
		a := slp[k-1]
		b := slp[k]
		if isSLPVowel(a) && isSLPCons(b) {
			if b != 'C' || !isSLPShortVowel(a) {
				emitFlat(out, slp[:k], "", "", slp[k:n], "2.1.3", "samasa", true)
			}
		} else if a == 'H' && visargaStands(b, slp[k+1]) {
			emitFlat(out, slp[:k], "", "", slp[k:n], "8.3.15", "visarga-kept", true)
		} else if (a == 'k' || a == 'w' || a == 'p') && isSLPVoiceless(b) {
			emitFlat(out, slp[:k], "", "", slp[k:n], "8.4.55", "hal-join", true)
		}
	}
}
