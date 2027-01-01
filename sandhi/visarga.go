// Visarga-sandhi (6.1.113-114, 8.3.15, 8.3.34) and unified apply_sandhi entry point.

package sandhi

import "github.com/readakshar/panini/phonetics"

func isRFinalIndeclinable(left []phonetics.Phoneme) bool {
	var slp []byte
	phonetics.EncodeSLP1(left, &slp)
	return IsRFinalIndeclinableSLP(string(slp))
}

// IsRFinalIndeclinableSLP reports the etymological r-final indeclinables written with visarga in pausa (SLP1); shared
// with the splitter so split and join agree.
func IsRFinalIndeclinableSLP(s string) bool {
	return s == "punaH" || s == "prAtaH" || s == "antaH" || s == "svaH"
}

// ApplyVisargaSandhi applies visarga sandhi at the junction of left and right.
func ApplyVisargaSandhi(left, right []phonetics.Phoneme, out *[]phonetics.Phoneme) SandhiOutcome {
	if len(left) < 2 || len(right) == 0 {
		return SandhiOutcome{}
	}
	if left[len(left)-1].V != phonetics.VarnaVisarga {
		return SandhiOutcome{}
	}
	prev := left[len(left)-2].V
	b := right[0].V

	// Etymological r-final indeclinables (punaḥ, prātaḥ, antaḥ, svaḥ) -> r before any vowel or voiced sound (except r)
	if isRFinalIndeclinable(left) && (phonetics.IsVowel(b) || (phonetics.IsVoiced(b) && b != phonetics.VarnaRa)) {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaRa)
		*out = append(*out, right...)
		return applied("8.2.66", "rutva-avyaya")
	}

	// 6.1.113 ato ror aplutād aplute (aḥ + a -> o + avagraha)
	if prev == phonetics.VarnaA && b == phonetics.VarnaA {
		*out = append(*out, left[:len(left)-2]...)
		push(out, phonetics.VarnaO)
		push(out, phonetics.VarnaAvagraha)
		*out = append(*out, right[1:]...)
		return applied("6.1.113", "utva-purvarupa")
	}

	// 8.3.19 lopaḥ śākalyasya (aḥ + non-a vowel -> a + space + vowel, e.g. कृष्णः + उवाच -> कृष्ण उवाच)
	if prev == phonetics.VarnaA && phonetics.IsVowel(b) && b != phonetics.VarnaA {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaSpace)
		*out = append(*out, right...)
		return applied("8.3.19", "visarga-lopa")
	}

	// 6.1.114 haśi ca (aḥ + voiced consonant -> o + space + consonant)
	if prev == phonetics.VarnaA && phonetics.InPratyahara(b, phonetics.PratyaharaHas()) {
		*out = append(*out, left[:len(left)-2]...)
		push(out, phonetics.VarnaO)
		push(out, phonetics.VarnaSpace)
		*out = append(*out, right...)
		return applied("6.1.114", "utva-hasi")
	}

	// 8.3.34 visarjanīyasya saḥ + ścutva/ṣṭutva
	if b == phonetics.VarnaCa || b == phonetics.VarnaCha {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaSha)
		*out = append(*out, right...)
		return applied("8.3.34", "visarga-sha")
	}
	if b == phonetics.VarnaTa || b == phonetics.VarnaTha {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaSsa)
		*out = append(*out, right...)
		return applied("8.3.34", "visarga-ssa")
	}
	if b == phonetics.VarnaTta || b == phonetics.VarnaTtha {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaSa)
		*out = append(*out, right...)
		return applied("8.3.34", "visarga-sa")
	}

	// āḥ + vowel or voiced consonant -> ā (visarga lopa, 8.3.17)
	if prev == phonetics.VarnaAa && (phonetics.IsVowel(b) || phonetics.IsVoiced(b)) {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaSpace)
		*out = append(*out, right...)
		return applied("8.3.17", "visarga-lopa")
	}

	// Non-a/ā vowel + ḥ + voiced sound (except r) -> r (rutva, 8.2.66)
	if prev != phonetics.VarnaA && prev != phonetics.VarnaAa && phonetics.IsVowel(prev) && (phonetics.IsVowel(b) || (phonetics.IsVoiced(b) && b != phonetics.VarnaRa)) {
		*out = append(*out, left[:len(left)-1]...)
		push(out, phonetics.VarnaRa)
		*out = append(*out, right...)
		return applied("8.2.66", "rutva")
	}

	return SandhiOutcome{}
}

// JoinDevanagari is the unified forward sandhi across Devanagari UTF-8 words.
func JoinDevanagari(leftStr, rightStr string, out *[]byte) SandhiOutcome {
	var lseq, rseq []phonetics.Phoneme
	phonetics.DecodeDevanagari(leftStr, &lseq)
	phonetics.DecodeDevanagari(rightStr, &rseq)

	var fused []phonetics.Phoneme

	res := ApplySvaraSandhi(lseq, rseq, &fused)
	if !res.Applied {
		fused = fused[:0]
		res = ApplyVisargaSandhi(lseq, rseq, &fused)
	}
	if !res.Applied {
		fused = fused[:0]
		res = ApplyHalSandhi(lseq, rseq, &fused)
	}
	if !res.Applied {
		fused = append(fused, lseq...)
		push(&fused, phonetics.VarnaSpace)
		fused = append(fused, rseq...)
	}
	phonetics.EncodeDevanagari(fused, out)
	return res
}
