// Package sandhi: Aṣṭādhyāyī forward/inverse sandhi and Vedic Prātiśākhya legality checks.
// Ac-sandhi (vowel sandhi): 6.1.77, 6.1.78, 6.1.87, 6.1.88, 6.1.101, 6.1.109.
package sandhi

import "github.com/readakshar/panini/phonetics"

// SandhiOutcome says whether a rule applied at a junction, and which.
type SandhiOutcome struct {
	Applied bool
	Sutra   string
	Rule    string
}

func applied(sutra, rule string) SandhiOutcome {
	return SandhiOutcome{Applied: true, Sutra: sutra, Rule: rule}
}

func push(out *[]phonetics.Phoneme, v phonetics.Varna) {
	*out = append(*out, phonetics.MakePhoneme(v))
}

// ApplySvaraSandhi applies ac-sandhi at the junction (last phoneme of left, first phoneme of right).
// Appends the fused result to `out` and returns the sūtra metadata.
func ApplySvaraSandhi(left, right []phonetics.Phoneme, out *[]phonetics.Phoneme) SandhiOutcome {
	if len(left) == 0 || len(right) == 0 {
		return SandhiOutcome{}
	}
	a := left[len(left)-1].V
	b := right[0].V

	// 6.1.73 che ca (short vowel + ch -> short vowel + c + ch, e.g. पाद + छेदनम् -> पादच्छेदनम्)
	if phonetics.IsShortVowel(a) && b == phonetics.VarnaCha {
		*out = append(*out, left...)
		push(out, phonetics.VarnaCa)
		*out = append(*out, right...)
		return applied("6.1.73", "tuk-agama")
	}

	if !phonetics.IsVowel(a) || !phonetics.IsVowel(b) {
		return SandhiOutcome{}
	}

	// Copy left prefix (all but last)
	*out = append(*out, left[:len(left)-1]...)

	// 6.1.101 akaḥ savarṇe dīrghaḥ
	if phonetics.InPratyahara(a, phonetics.PratyaharaAk()) && phonetics.IsSavarnaVowel(a, b) {
		push(out, phonetics.SavarnaLong(a))
		*out = append(*out, right[1:]...)
		return applied("6.1.101", "savarna-dirgha")
	}

	// 6.1.87 ād guṇaḥ (a/ā + i/u/ṛ/ḷ -> e/o/ar/al)
	if (a == phonetics.VarnaA || a == phonetics.VarnaAa) && phonetics.InPratyahara(b, phonetics.PratyaharaIk()) {
		if b == phonetics.VarnaR || b == phonetics.VarnaRr {
			push(out, phonetics.VarnaA)
			push(out, phonetics.VarnaRa)
		} else if b == phonetics.VarnaL || b == phonetics.VarnaLl {
			push(out, phonetics.VarnaA)
			push(out, phonetics.VarnaLa)
		} else {
			push(out, phonetics.GunaOf(b))
		}
		*out = append(*out, right[1:]...)
		return applied("6.1.87", "guna")
	}

	// 6.1.88 vṛddhir eci (a/ā + e/ai/o/au -> ai/au)
	if (a == phonetics.VarnaA || a == phonetics.VarnaAa) && phonetics.InPratyahara(b, phonetics.PratyaharaEc()) {
		push(out, phonetics.VrddhiOf(b))
		*out = append(*out, right[1:]...)
		return applied("6.1.88", "vrddhi")
	}

	// 6.1.77 iko yaṇ aci (i/u/ṛ/ḷ + dissimilar vowel -> y/v/r/l + vowel)
	if phonetics.InPratyahara(a, phonetics.PratyaharaIk()) {
		push(out, phonetics.YanOf(a))
		*out = append(*out, right...)
		return applied("6.1.77", "yan")
	}

	// 6.1.109 eṅaḥ padāntād ati (final e/o + initial a -> e/o + avagraha)
	if (a == phonetics.VarnaE || a == phonetics.VarnaO) && b == phonetics.VarnaA {
		push(out, a)
		push(out, phonetics.VarnaAvagraha)
		*out = append(*out, right[1:]...)
		return applied("6.1.109", "purvarupa")
	}

	// 8.3.19 lopaḥ śākalyasya (padānta e + non-a vowel -> a + space + vowel; ai + vowel -> ā + space + vowel)
	if a == phonetics.VarnaE || a == phonetics.VarnaAi {
		if a == phonetics.VarnaE {
			push(out, phonetics.VarnaA)
		} else {
			push(out, phonetics.VarnaAa)
		}
		push(out, phonetics.VarnaSpace)
		*out = append(*out, right...)
		return applied("8.3.19", "sakalya-lopa")
	}

	// 6.1.78 eco'yavāyāvaḥ (o/au + vowel -> av/āv + vowel, e.g. सुतौ + अपि -> सुतावपि)
	if a == phonetics.VarnaO || a == phonetics.VarnaAu {
		if a == phonetics.VarnaO {
			push(out, phonetics.VarnaA)
		} else {
			push(out, phonetics.VarnaAa)
		}
		push(out, phonetics.VarnaVa)
		*out = append(*out, right...)
		return applied("6.1.78", "ayadi")
	}

	*out = (*out)[:0]
	return SandhiOutcome{}
}
