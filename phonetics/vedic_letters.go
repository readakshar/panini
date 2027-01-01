// Roman letters of consonants and accented vowels for the romanizer (vedic_iast.go).

package phonetics

func emitConsIAST(r uint32, hasNuktaSign bool, out *[]byte) {
	if hasNuktaSign {
		switch r {
		case 'क':
			*out = append(*out, "q"...)
			return
		case 'ख':
			*out = append(*out, "k\u035Fh"...)
			return
		case 'ग':
			*out = append(*out, "ġ"...)
			return
		case 'ज':
			*out = append(*out, "z"...)
			return
		case 'ड':
			*out = append(*out, "ḻ"...)
			return
		case 'ढ':
			*out = append(*out, "ḻh"...)
			return
		case 'फ':
			*out = append(*out, "f"...)
			return
		case 'य':
			*out = append(*out, "ẏ"...)
			return
		}
	}
	switch r {
	case 'क':
		*out = append(*out, "k"...)
	case 'ख':
		*out = append(*out, "kh"...)
	case 'ग':
		*out = append(*out, "g"...)
	case 'घ':
		*out = append(*out, "gh"...)
	case 'ङ':
		*out = append(*out, "ṅ"...)
	case 'च':
		*out = append(*out, "c"...)
	case 'छ':
		*out = append(*out, "ch"...)
	case 'ज':
		*out = append(*out, "j"...)
	case 'झ':
		*out = append(*out, "jh"...)
	case 'ञ':
		*out = append(*out, "ñ"...)
	case 'ट':
		*out = append(*out, "ṭ"...)
	case 'ठ':
		*out = append(*out, "ṭh"...)
	case 'ड':
		*out = append(*out, "ḍ"...)
	case 'ढ':
		*out = append(*out, "ḍh"...)
	case 'ण':
		*out = append(*out, "ṇ"...)
	case 'त':
		*out = append(*out, "t"...)
	case 'थ':
		*out = append(*out, "th"...)
	case 'द':
		*out = append(*out, "d"...)
	case 'ध':
		*out = append(*out, "dh"...)
	case 'न':
		*out = append(*out, "n"...)
	case 'प':
		*out = append(*out, "p"...)
	case 'फ':
		*out = append(*out, "ph"...)
	case 'ब':
		*out = append(*out, "b"...)
	case 'भ':
		*out = append(*out, "bh"...)
	case 'म':
		*out = append(*out, "m"...)
	case 'य':
		*out = append(*out, "y"...)
	case 'र':
		*out = append(*out, "r"...)
	case 'ल':
		*out = append(*out, "l"...)
	case 'ळ':
		*out = append(*out, "ḻ"...)
	case 'व':
		*out = append(*out, "v"...)
	case 'श':
		*out = append(*out, "ś"...)
	case 'ष':
		*out = append(*out, "ṣ"...)
	case 'स':
		*out = append(*out, "s"...)
	case 'ह':
		*out = append(*out, "h"...)
	default:
		appendRune(out, rune(r))
	}
}

func emitAccentedVowel(v Varna, acc uint8, out *[]byte) {
	if acc == VaccNone {
		switch v {
		case VarnaA:
			*out = append(*out, "a"...)
		case VarnaAa:
			*out = append(*out, "ā"...)
		case VarnaI:
			*out = append(*out, "i"...)
		case VarnaIi:
			*out = append(*out, "ī"...)
		case VarnaU:
			*out = append(*out, "u"...)
		case VarnaUu:
			*out = append(*out, "ū"...)
		case VarnaR:
			*out = append(*out, "ṛ"...)
		case VarnaRr:
			*out = append(*out, "ṝ"...)
		case VarnaL:
			*out = append(*out, "ḷ"...)
		case VarnaLl:
			*out = append(*out, "ḹ"...)
		case VarnaE:
			*out = append(*out, "e"...)
		case VarnaAi:
			*out = append(*out, "ai"...)
		case VarnaO:
			*out = append(*out, "o"...)
		case VarnaAu:
			*out = append(*out, "au"...)
		}
		return
	}
	// Precomposed for short vowels and diphthongs (second letter); combining U+0301/U+0300 for ā/ī/ū/ṛ/ṝ/ḷ/ḹ
	var acute, grave string
	switch v {
	case VarnaA:
		acute, grave = "á", "à"
	case VarnaAa:
		acute, grave = "ā\u0301", "ā\u0300"
	case VarnaI:
		acute, grave = "í", "ì"
	case VarnaIi:
		acute, grave = "ī\u0301", "ī\u0300"
	case VarnaU:
		acute, grave = "ú", "ù"
	case VarnaUu:
		acute, grave = "ū\u0301", "ū\u0300"
	case VarnaR:
		acute, grave = "ṛ\u0301", "ṛ\u0300"
	case VarnaRr:
		acute, grave = "ṝ\u0301", "ṝ\u0300"
	case VarnaL:
		acute, grave = "ḷ\u0301", "ḷ\u0300"
	case VarnaLl:
		acute, grave = "ḹ\u0301", "ḹ\u0300"
	case VarnaE:
		acute, grave = "é", "è"
	case VarnaAi:
		acute, grave = "aí", "aì"
	case VarnaO:
		acute, grave = "ó", "ò"
	case VarnaAu:
		acute, grave = "aú", "aù"
	}
	if acc == VaccAcute {
		*out = append(*out, acute...)
	} else {
		*out = append(*out, grave...)
	}
}
