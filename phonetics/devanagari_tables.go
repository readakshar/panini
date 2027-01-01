// Devanagari letter -> varṇa tables of the decoder (devanagari.go).

package phonetics

func indepVowel(r uint32) Varna {
	switch r {
	case 'अ':
		return VarnaA
	case 'आ':
		return VarnaAa
	case 'इ':
		return VarnaI
	case 'ई':
		return VarnaIi
	case 'उ':
		return VarnaU
	case 'ऊ':
		return VarnaUu
	case 'ऋ':
		return VarnaR
	case 'ॠ':
		return VarnaRr
	case 'ऌ':
		return VarnaL
	case 'ॡ':
		return VarnaLl
	case 'ए':
		return VarnaE
	case 'ऐ':
		return VarnaAi
	case 'ओ':
		return VarnaO
	case 'औ':
		return VarnaAu
	}
	return VarnaUnknown
}

func matraVowel(r uint32) Varna {
	switch r {
	case 'ा':
		return VarnaAa
	case 'ि':
		return VarnaI
	case 'ी':
		return VarnaIi
	case 'ु':
		return VarnaU
	case 'ू':
		return VarnaUu
	case 'ृ':
		return VarnaR
	case 'ॄ':
		return VarnaRr
	case 'ॢ':
		return VarnaL
	case 'ॣ':
		return VarnaLl
	case 'े':
		return VarnaE
	case 'ै':
		return VarnaAi
	case 'ो':
		return VarnaO
	case 'ौ':
		return VarnaAu
	}
	return VarnaUnknown
}

func consonantOf(r uint32) Varna {
	switch r {
	case 'क':
		return VarnaKa
	case 'ख':
		return VarnaKha
	case 'ग':
		return VarnaGa
	case 'घ':
		return VarnaGha
	case 'ङ':
		return VarnaNga
	case 'च':
		return VarnaCa
	case 'छ':
		return VarnaCha
	case 'ज':
		return VarnaJa
	case 'झ':
		return VarnaJha
	case 'ञ':
		return VarnaNya
	case 'ट':
		return VarnaTa
	case 'ठ':
		return VarnaTha
	case 'ड':
		return VarnaDa
	case 'ढ':
		return VarnaDha
	case 'ण':
		return VarnaNna
	case 'त':
		return VarnaTta
	case 'थ':
		return VarnaTtha
	case 'द':
		return VarnaDda
	case 'ध':
		return VarnaDdha
	case 'न':
		return VarnaNa
	case 'प':
		return VarnaPa
	case 'फ':
		return VarnaPha
	case 'ब':
		return VarnaBa
	case 'भ':
		return VarnaBha
	case 'म':
		return VarnaMa
	case 'य':
		return VarnaYa
	case 'र':
		return VarnaRa
	case 'ल':
		return VarnaLa
	case 'ळ':
		return VarnaLla
	case 'व':
		return VarnaVa
	case 'श':
		return VarnaSha
	case 'ष':
		return VarnaSsa
	case 'स':
		return VarnaSa
	case 'ह':
		return VarnaHa
	}
	return VarnaUnknown
}
