// Hal-sandhi (consonant sandhi): 8.2.39, 8.3.23, 8.4.40, 8.4.41, 8.4.55, 8.4.60.

package sandhi

import "github.com/readakshar/panini/phonetics"

func isPalatalTrigger(v phonetics.Varna) bool {
	switch v {
	case phonetics.VarnaSha, phonetics.VarnaCa, phonetics.VarnaCha, phonetics.VarnaJa, phonetics.VarnaJha, phonetics.VarnaNya:
		return true
	}
	return false
}

func isRetroflexTrigger(v phonetics.Varna) bool {
	switch v {
	case phonetics.VarnaSsa, phonetics.VarnaTa, phonetics.VarnaTha, phonetics.VarnaDa, phonetics.VarnaDha, phonetics.VarnaNna:
		return true
	}
	return false
}

func dentalToPalatal(v phonetics.Varna) phonetics.Varna {
	switch v {
	case phonetics.VarnaSa:
		return phonetics.VarnaSha
	case phonetics.VarnaTta:
		return phonetics.VarnaCa
	case phonetics.VarnaTtha:
		return phonetics.VarnaCha
	case phonetics.VarnaDda:
		return phonetics.VarnaJa
	case phonetics.VarnaDdha:
		return phonetics.VarnaJha
	case phonetics.VarnaNa:
		return phonetics.VarnaNya
	}
	return v
}

func dentalToRetroflex(v phonetics.Varna) phonetics.Varna {
	switch v {
	case phonetics.VarnaSa:
		return phonetics.VarnaSsa
	case phonetics.VarnaTta:
		return phonetics.VarnaTa
	case phonetics.VarnaTtha:
		return phonetics.VarnaTha
	case phonetics.VarnaDda:
		return phonetics.VarnaDa
	case phonetics.VarnaDdha:
		return phonetics.VarnaDha
	case phonetics.VarnaNa:
		return phonetics.VarnaNna
	}
	return v
}

func homorganicNasal(v phonetics.Varna) phonetics.Varna {
	switch v {
	case phonetics.VarnaKa, phonetics.VarnaKha, phonetics.VarnaGa, phonetics.VarnaGha, phonetics.VarnaNga:
		return phonetics.VarnaNga
	case phonetics.VarnaCa, phonetics.VarnaCha, phonetics.VarnaJa, phonetics.VarnaJha, phonetics.VarnaNya:
		return phonetics.VarnaNya
	case phonetics.VarnaTa, phonetics.VarnaTha, phonetics.VarnaDa, phonetics.VarnaDha, phonetics.VarnaNna:
		return phonetics.VarnaNna
	case phonetics.VarnaTta, phonetics.VarnaTtha, phonetics.VarnaDda, phonetics.VarnaDdha, phonetics.VarnaNa:
		return phonetics.VarnaNa
	case phonetics.VarnaPa, phonetics.VarnaPha, phonetics.VarnaBa, phonetics.VarnaBha, phonetics.VarnaMa:
		return phonetics.VarnaMa
	}
	return v
}

func homorganicVoicedAsp(v phonetics.Varna) phonetics.Varna {
	switch v {
	case phonetics.VarnaKa, phonetics.VarnaKha, phonetics.VarnaGa, phonetics.VarnaGha:
		return phonetics.VarnaGha
	case phonetics.VarnaCa, phonetics.VarnaCha, phonetics.VarnaJa, phonetics.VarnaJha:
		return phonetics.VarnaJha
	case phonetics.VarnaTa, phonetics.VarnaTha, phonetics.VarnaDa, phonetics.VarnaDha:
		return phonetics.VarnaDha
	case phonetics.VarnaTta, phonetics.VarnaTtha, phonetics.VarnaDda, phonetics.VarnaDdha:
		return phonetics.VarnaDdha
	case phonetics.VarnaPa, phonetics.VarnaPha, phonetics.VarnaBa, phonetics.VarnaBha:
		return phonetics.VarnaBha
	}
	return phonetics.VarnaHa
}

// ApplyHalSandhi applies consonant sandhi at the junction of left and right.
func ApplyHalSandhi(left, right []phonetics.Phoneme, out *[]phonetics.Phoneme) SandhiOutcome {
	if len(left) == 0 || len(right) == 0 {
		return SandhiOutcome{}
	}
	a := left[len(left)-1].V
	b := right[0].V
	if !phonetics.IsConsonant(a) {
		return SandhiOutcome{}
	}

	*out = append(*out, left[:len(left)-1]...)

	// 8.3.23 mo'nusvāraḥ (final m + consonant -> anusvāra + consonant)
	if a == phonetics.VarnaMa && phonetics.IsConsonant(b) {
		push(out, phonetics.VarnaAnusvara)
		*out = append(*out, right...)
		return applied("8.3.23", "anusvara")
	}

	// Consonant + vowel direct orthographic fusion (e.g. कर्तव्यम् + इति -> कर्तव्यमिति, फलम् + आप्नोति -> फलमाप्नोति,
	// पुनर् + अपि -> पुनरपि)
	if (a == phonetics.VarnaMa || a == phonetics.VarnaNa || a == phonetics.VarnaNga || a == phonetics.VarnaNna || a == phonetics.VarnaRa) && phonetics.IsVowel(b) {
		// 8.3.32 ṅamo hrasvād aci ṅamuṇ nityam: short vowel + ṅ/ṇ/n + vowel doubles the nasal
		doubleNasal := (a == phonetics.VarnaNga || a == phonetics.VarnaNna || a == phonetics.VarnaNa) && len(left) >= 2 && phonetics.IsShortVowel(left[len(left)-2].V)
		push(out, a)
		if doubleNasal {
			push(out, a)
		}
		*out = append(*out, right...)
		if doubleNasal {
			return applied("8.3.32", "namut-agama")
		}
		return applied("hal-ac", "hal-vowel-join")
	}

	// 8.3.7 naś chavy apraśān (final n + voiceless c/ch/ṭ/ṭh/t/th -> anusvāra + homorganic sibilant + stop)
	if a == phonetics.VarnaNa && (b == phonetics.VarnaCa || b == phonetics.VarnaCha || b == phonetics.VarnaTa || b == phonetics.VarnaTha || b == phonetics.VarnaTta || b == phonetics.VarnaTtha) {
		push(out, phonetics.VarnaAnusvara)
		if b == phonetics.VarnaCa || b == phonetics.VarnaCha {
			push(out, phonetics.VarnaSha)
		} else if b == phonetics.VarnaTa || b == phonetics.VarnaTha {
			push(out, phonetics.VarnaSsa)
		} else {
			push(out, phonetics.VarnaSa)
		}
		*out = append(*out, right...)
		return applied("8.3.7", "rutva-sibilant")
	}

	// 8.4.60 torli (dental stop + l -> l + l)
	if (a == phonetics.VarnaTta || a == phonetics.VarnaDda) && b == phonetics.VarnaLa {
		push(out, phonetics.VarnaLa)
		*out = append(*out, right...)
		return applied("8.4.60", "torli")
	}

	// 8.4.63 śaś cho'ṭi (dental t/d/n + ś followed by vowel/semivowel -> c/ñ + ch, e.g. स्नायात् + शीतेन -> स्नायाच्छीतेन, तान् + शृणु -> ताञ्छृणु)
	if (a == phonetics.VarnaTta || a == phonetics.VarnaDda || a == phonetics.VarnaNa) && b == phonetics.VarnaSha && len(right) >= 2 && (phonetics.IsVowel(right[1].V) || right[1].V == phonetics.VarnaYa || right[1].V == phonetics.VarnaVa || right[1].V == phonetics.VarnaRa || right[1].V == phonetics.VarnaLa || right[1].V == phonetics.VarnaHa) {
		if a == phonetics.VarnaNa {
			push(out, phonetics.VarnaNya)
		} else {
			push(out, phonetics.VarnaCa)
		}
		push(out, phonetics.VarnaCha)
		*out = append(*out, right[1:]...)
		return applied("8.4.63", "chatva")
	}

	// 8.4.40 stoḥ ścunā ścuḥ (s/dental + ś/palatal -> ś/palatal)
	if (a == phonetics.VarnaSa || a == phonetics.VarnaTta || a == phonetics.VarnaTtha || a == phonetics.VarnaDda || a == phonetics.VarnaDdha || a == phonetics.VarnaNa) && isPalatalTrigger(b) {
		mapped := dentalToPalatal(a)
		if mapped == phonetics.VarnaCa && phonetics.IsVoiced(b) {
			mapped = phonetics.VarnaJa
		} else if mapped == phonetics.VarnaJa && phonetics.IsVoiceless(b) {
			mapped = phonetics.VarnaCa
		}
		push(out, mapped)
		*out = append(*out, right...)
		return applied("8.4.40", "scutva")
	}

	// 8.4.41 ṣṭunā ṣṭuḥ (s/dental + ṣ/retroflex -> ṣ/retroflex)
	if (a == phonetics.VarnaSa || a == phonetics.VarnaTta || a == phonetics.VarnaTtha || a == phonetics.VarnaDda || a == phonetics.VarnaDdha || a == phonetics.VarnaNa) && isRetroflexTrigger(b) {
		mapped := dentalToRetroflex(a)
		if mapped == phonetics.VarnaTa && phonetics.IsVoiced(b) {
			mapped = phonetics.VarnaDa
		} else if mapped == phonetics.VarnaDa && phonetics.IsVoiceless(b) {
			mapped = phonetics.VarnaTa
		}
		push(out, mapped)
		*out = append(*out, right...)
		return applied("8.4.41", "stutva")
	}

	// 8.4.55 khari ca (voiced stop + voiceless khar -> voiceless unaspirated car)
	if phonetics.IsStop(a) && !phonetics.IsNasal(a) && phonetics.InPratyahara(b, phonetics.PratyaharaKhar()) {
		push(out, phonetics.ToCar(a))
		*out = append(*out, right...)
		return applied("8.4.55", "cartva")
	}

	// 8.4.45 yaro'nunāsike'nunāsiko vā (oral stop + nasal m/n -> homorganic nasal + nasal, e.g. तत् + मे -> तन्मे)
	if phonetics.IsStop(a) && !phonetics.IsNasal(a) && phonetics.IsNasal(b) {
		push(out, homorganicNasal(a))
		*out = append(*out, right...)
		return applied("8.4.45", "anunasika")
	}

	// 8.4.62 jhayo ho'nyatarasyām (oral stop + h -> voiced stop + homorganic voiced aspirate, e.g. एतत् + हि -> एतद्धि)
	if phonetics.IsStop(a) && !phonetics.IsNasal(a) && b == phonetics.VarnaHa {
		push(out, phonetics.ToJas(a))
		push(out, homorganicVoicedAsp(a))
		*out = append(*out, right[1:]...)
		return applied("8.4.62", "purvasavarna")
	}

	// 8.2.39 jhalāṃ jaśo'nte (stop + vowel or voiced consonant -> voiced unaspirated jaś)
	if phonetics.IsStop(a) && !phonetics.IsNasal(a) && phonetics.IsVoiced(b) {
		push(out, phonetics.ToJas(a))
		*out = append(*out, right...)
		return applied("8.2.39", "jastva")
	}

	*out = (*out)[:0]
	return SandhiOutcome{}
}
