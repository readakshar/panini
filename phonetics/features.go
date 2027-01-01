// Phonological features: Sthāna (place of articulation), Savarṇa (1.1.9),
// Guṇa (1.1.2) and Vṛddhi (1.1.1) vowel grades, and stop-series transforms.

package phonetics

// Sthana is a place of articulation.
type Sthana uint8

const (
	SthanaKantha       Sthana = iota // velar / glottal (a, ku, h, visarga)
	SthanaTalu                       // palatal (i, cu, y, ś)
	SthanaMurdha                     // retroflex (ṛ, ṭu, r, ṣ, ḷa)
	SthanaDanta                      // dental (ḷ, tu, l, s)
	SthanaOshtha                     // labial (u, pu)
	SthanaKanthaTalu                 // e, ai
	SthanaKanthaOshtha               // o, au
	SthanaDantaOshtha                // v
	SthanaNasika                     // anusvāra
	SthanaOther
)

func SthanaOf(v Varna) Sthana {
	switch v {
	case VarnaA, VarnaAa, VarnaKa, VarnaKha, VarnaGa, VarnaGha, VarnaNga, VarnaHa, VarnaVisarga:
		return SthanaKantha
	case VarnaI, VarnaIi, VarnaCa, VarnaCha, VarnaJa, VarnaJha, VarnaNya, VarnaYa, VarnaSha:
		return SthanaTalu
	case VarnaR, VarnaRr, VarnaTa, VarnaTha, VarnaDa, VarnaDha, VarnaNna, VarnaRa, VarnaSsa, VarnaLla:
		return SthanaMurdha
	case VarnaL, VarnaLl, VarnaTta, VarnaTtha, VarnaDda, VarnaDdha, VarnaNa, VarnaLa, VarnaSa:
		return SthanaDanta
	case VarnaU, VarnaUu, VarnaPa, VarnaPha, VarnaBa, VarnaBha, VarnaMa:
		return SthanaOshtha
	case VarnaE, VarnaAi:
		return SthanaKanthaTalu
	case VarnaO, VarnaAu:
		return SthanaKanthaOshtha
	case VarnaVa:
		return SthanaDantaOshtha
	case VarnaAnusvara, VarnaCandrabindu:
		return SthanaNasika
	}
	return SthanaOther
}

// 1.1.9 tulyāsyaprayatnaṃ savarṇam (vowels share savarṇa across short/long; ṛ & ḷ per vārttika).
func IsSavarnaVowel(a Varna, b Varna) bool {
	switch [2]Varna{a, b} {
	case [2]Varna{VarnaA, VarnaA}, [2]Varna{VarnaA, VarnaAa}, [2]Varna{VarnaAa, VarnaA}, [2]Varna{VarnaAa, VarnaAa}:
		return true
	case [2]Varna{VarnaI, VarnaI}, [2]Varna{VarnaI, VarnaIi}, [2]Varna{VarnaIi, VarnaI}, [2]Varna{VarnaIi, VarnaIi}:
		return true
	case [2]Varna{VarnaU, VarnaU}, [2]Varna{VarnaU, VarnaUu}, [2]Varna{VarnaUu, VarnaU}, [2]Varna{VarnaUu, VarnaUu}:
		return true
	case [2]Varna{VarnaR, VarnaR}, [2]Varna{VarnaR, VarnaRr}, [2]Varna{VarnaRr, VarnaR}, [2]Varna{VarnaRr, VarnaRr}:
		return true
	case [2]Varna{VarnaL, VarnaL}, [2]Varna{VarnaL, VarnaLl}, [2]Varna{VarnaLl, VarnaL}, [2]Varna{VarnaLl, VarnaLl}:
		return true
	case [2]Varna{VarnaR, VarnaL}, [2]Varna{VarnaL, VarnaR}:
		return true
	}
	return false
}

// Savarṇa long vowel result (6.1.101 akaḥ savarṇe dīrghaḥ).
func SavarnaLong(a Varna) Varna {
	switch a {
	case VarnaA, VarnaAa:
		return VarnaAa
	case VarnaI, VarnaIi:
		return VarnaIi
	case VarnaU, VarnaUu:
		return VarnaUu
	case VarnaR, VarnaRr, VarnaL, VarnaLl:
		return VarnaRr
	}
	return a
}

// 6.1.77 iko yaṇ aci: semivowel corresponding to ik vowel.
func YanOf(v Varna) Varna {
	switch v {
	case VarnaI, VarnaIi:
		return VarnaYa
	case VarnaU, VarnaUu:
		return VarnaVa
	case VarnaR, VarnaRr:
		return VarnaRa
	case VarnaL, VarnaLl:
		return VarnaLa
	}
	return v
}

// 1.1.2 adeṅ guṇaḥ: guṇa substitute for a simple vowel (with 'a' + vowel -> guṇa).
func GunaOf(v Varna) Varna {
	switch v {
	case VarnaA, VarnaAa:
		return VarnaA
	case VarnaI, VarnaIi:
		return VarnaE
	case VarnaU, VarnaUu:
		return VarnaO
	}
	return v
}

// 1.1.1 vṛddhir ādaic: vṛddhi substitute for a vowel.
func VrddhiOf(v Varna) Varna {
	switch v {
	case VarnaA, VarnaAa:
		return VarnaAa
	case VarnaI, VarnaIi, VarnaE, VarnaAi:
		return VarnaAi
	case VarnaU, VarnaUu, VarnaO, VarnaAu:
		return VarnaAu
	}
	return v
}

// 8.2.39 jhalāṃ jaśo'nte: third letter (voiced unaspirated) of a stop's varga.
func ToJas(v Varna) Varna {
	switch v {
	case VarnaKa, VarnaKha, VarnaGa, VarnaGha:
		return VarnaGa
	case VarnaCa, VarnaCha, VarnaJa, VarnaJha:
		return VarnaJa
	case VarnaTa, VarnaTha, VarnaDa, VarnaDha:
		return VarnaDa
	case VarnaTta, VarnaTtha, VarnaDda, VarnaDdha:
		return VarnaDda
	case VarnaPa, VarnaPha, VarnaBa, VarnaBha:
		return VarnaBa
	}
	return v
}

// 8.4.55 khari ca: first letter (voiceless unaspirated) of a stop's varga.
func ToCar(v Varna) Varna {
	switch v {
	case VarnaKa, VarnaKha, VarnaGa, VarnaGha:
		return VarnaKa
	case VarnaCa, VarnaCha, VarnaJa, VarnaJha:
		return VarnaCa
	case VarnaTa, VarnaTha, VarnaDa, VarnaDha:
		return VarnaTa
	case VarnaTta, VarnaTtha, VarnaDda, VarnaDdha:
		return VarnaTta
	case VarnaPa, VarnaPha, VarnaBa, VarnaBha:
		return VarnaPa
	}
	return v
}

// Homorganic nasal (pañcamākṣara) for a stop's varga (8.4.58 anusvārasya yayi parasavarṇaḥ).
func HomorganicNasal(v Varna) Varna {
	switch v {
	case VarnaKa, VarnaKha, VarnaGa, VarnaGha, VarnaNga:
		return VarnaNga
	case VarnaCa, VarnaCha, VarnaJa, VarnaJha, VarnaNya:
		return VarnaNya
	case VarnaTa, VarnaTha, VarnaDa, VarnaDha, VarnaNna:
		return VarnaNna
	case VarnaTta, VarnaTtha, VarnaDda, VarnaDdha, VarnaNa:
		return VarnaNa
	case VarnaPa, VarnaPha, VarnaBa, VarnaBha, VarnaMa:
		return VarnaMa
	}
	return VarnaAnusvara
}
