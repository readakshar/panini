// Varṇa -> Devanagari letter tables of the encoder (deva_encode.go).

package phonetics

func devaIndep(v Varna) rune {
	switch v {
	case VarnaA:
		return 'अ'
	case VarnaAa:
		return 'आ'
	case VarnaI:
		return 'इ'
	case VarnaIi:
		return 'ई'
	case VarnaU:
		return 'उ'
	case VarnaUu:
		return 'ऊ'
	case VarnaR:
		return 'ऋ'
	case VarnaRr:
		return 'ॠ'
	case VarnaL:
		return 'ऌ'
	case VarnaLl:
		return 'ॡ'
	case VarnaE:
		return 'ए'
	case VarnaAi:
		return 'ऐ'
	case VarnaO:
		return 'ओ'
	case VarnaAu:
		return 'औ'
	}
	return '?'
}

func devaMatra(v Varna) rune {
	switch v {
	case VarnaAa:
		return 'ा'
	case VarnaI:
		return 'ि'
	case VarnaIi:
		return 'ी'
	case VarnaU:
		return 'ु'
	case VarnaUu:
		return 'ू'
	case VarnaR:
		return 'ृ'
	case VarnaRr:
		return 'ॄ'
	case VarnaL:
		return 'ॢ'
	case VarnaLl:
		return 'ॣ'
	case VarnaE:
		return 'े'
	case VarnaAi:
		return 'ै'
	case VarnaO:
		return 'ो'
	case VarnaAu:
		return 'ौ'
	}
	return 0
}

func devaCons(v Varna) rune {
	switch v {
	case VarnaKa:
		return 'क'
	case VarnaKha:
		return 'ख'
	case VarnaGa:
		return 'ग'
	case VarnaGha:
		return 'घ'
	case VarnaNga:
		return 'ङ'
	case VarnaCa:
		return 'च'
	case VarnaCha:
		return 'छ'
	case VarnaJa:
		return 'ज'
	case VarnaJha:
		return 'झ'
	case VarnaNya:
		return 'ञ'
	case VarnaTa:
		return 'ट'
	case VarnaTha:
		return 'ठ'
	case VarnaDa:
		return 'ड'
	case VarnaDha:
		return 'ढ'
	case VarnaNna:
		return 'ण'
	case VarnaTta:
		return 'त'
	case VarnaTtha:
		return 'थ'
	case VarnaDda:
		return 'द'
	case VarnaDdha:
		return 'ध'
	case VarnaNa:
		return 'न'
	case VarnaPa:
		return 'प'
	case VarnaPha:
		return 'फ'
	case VarnaBa:
		return 'ब'
	case VarnaBha:
		return 'भ'
	case VarnaMa:
		return 'म'
	case VarnaYa:
		return 'य'
	case VarnaRa:
		return 'र'
	case VarnaLa:
		return 'ल'
	case VarnaLla:
		return 'ळ'
	case VarnaVa:
		return 'व'
	case VarnaSha:
		return 'श'
	case VarnaSsa:
		return 'ष'
	case VarnaSa:
		return 'स'
	case VarnaHa:
		return 'ह'
	}
	return '?'
}
