// IAST letter -> varṇa tables of the decoder (iast.go).

package phonetics

// iastSingle is the varṇa of a single-rune IAST letter (lower case).
func iastSingle(r uint32) Varna {
	switch r {
	case 'a':
		return VarnaA
	case 'ā':
		return VarnaAa
	case 'i', 'ï':
		return VarnaI
	case 'ī':
		return VarnaIi
	case 'u', 'ü':
		return VarnaU
	case 'ū':
		return VarnaUu
	case 'ṛ':
		return VarnaR
	case 'ṝ':
		return VarnaRr
	case 'ḷ':
		return VarnaL
	case 'ḹ':
		return VarnaLl
	case 'e':
		return VarnaE
	case 'o':
		return VarnaO
	case 'ṃ', 'ṁ':
		return VarnaAnusvara
	case 'ḥ':
		return VarnaVisarga
	case '\'', '\u2019':
		return VarnaAvagraha
	case 'k':
		return VarnaKa
	case 'g':
		return VarnaGa
	case 'ṅ':
		return VarnaNga
	case 'c':
		return VarnaCa
	case 'j':
		return VarnaJa
	case 'ñ':
		return VarnaNya
	case 'ṭ':
		return VarnaTa
	case 'ḍ':
		return VarnaDa
	case 'ṇ':
		return VarnaNna
	case 't':
		return VarnaTta
	case 'd':
		return VarnaDda
	case 'n':
		return VarnaNa
	case 'p':
		return VarnaPa
	case 'b':
		return VarnaBa
	case 'm':
		return VarnaMa
	case 'y':
		return VarnaYa
	case 'r':
		return VarnaRa
	case 'l':
		return VarnaLa
	case 'ḻ':
		return VarnaLla
	case 'v':
		return VarnaVa
	case 'ś':
		return VarnaSha
	case 'ṣ':
		return VarnaSsa
	case 's':
		return VarnaSa
	case 'h':
		return VarnaHa
	case '।':
		return VarnaDanda
	case '॥':
		return VarnaDoubleDanda
	}
	return VarnaUnknown
}

// iastAspirate is the varṇa written as stop + h.
func iastAspirate(r uint32) Varna {
	switch r {
	case 'k':
		return VarnaKha
	case 'g':
		return VarnaGha
	case 'c':
		return VarnaCha
	case 'j':
		return VarnaJha
	case 'ṭ':
		return VarnaTha
	case 'ḍ':
		return VarnaDha
	case 't':
		return VarnaTtha
	case 'd':
		return VarnaDdha
	case 'p':
		return VarnaPha
	case 'b':
		return VarnaBha
	}
	return VarnaUnknown
}
