// Sanskrit Phoneme stream -> IAST.

package phonetics

// EncodeIAST appends seq to out in IAST.
func EncodeIAST(seq []Phoneme, out *[]byte) {
	for i := range seq {
		switch seq[i].V {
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
		case VarnaAnusvara:
			*out = append(*out, "ṃ"...)
		case VarnaVisarga:
			*out = append(*out, "ḥ"...)
		case VarnaCandrabindu:
			*out = append(*out, "m̐"...)
		case VarnaAvagraha:
			*out = append(*out, "'"...)
		case VarnaYa:
			*out = append(*out, "y"...)
		case VarnaVa:
			*out = append(*out, "v"...)
		case VarnaRa:
			*out = append(*out, "r"...)
		case VarnaLa:
			*out = append(*out, "l"...)
		case VarnaLla:
			*out = append(*out, "ḻ"...)
		case VarnaKa:
			*out = append(*out, "k"...)
		case VarnaKha:
			*out = append(*out, "kh"...)
		case VarnaGa:
			*out = append(*out, "g"...)
		case VarnaGha:
			*out = append(*out, "gh"...)
		case VarnaNga:
			*out = append(*out, "ṅ"...)
		case VarnaCa:
			*out = append(*out, "c"...)
		case VarnaCha:
			*out = append(*out, "ch"...)
		case VarnaJa:
			*out = append(*out, "j"...)
		case VarnaJha:
			*out = append(*out, "jh"...)
		case VarnaNya:
			*out = append(*out, "ñ"...)
		case VarnaTa:
			*out = append(*out, "ṭ"...)
		case VarnaTha:
			*out = append(*out, "ṭh"...)
		case VarnaDa:
			*out = append(*out, "ḍ"...)
		case VarnaDha:
			*out = append(*out, "ḍh"...)
		case VarnaNna:
			*out = append(*out, "ṇ"...)
		case VarnaTta:
			*out = append(*out, "t"...)
		case VarnaTtha:
			*out = append(*out, "th"...)
		case VarnaDda:
			*out = append(*out, "d"...)
		case VarnaDdha:
			*out = append(*out, "dh"...)
		case VarnaNa:
			*out = append(*out, "n"...)
		case VarnaPa:
			*out = append(*out, "p"...)
		case VarnaPha:
			*out = append(*out, "ph"...)
		case VarnaBa:
			*out = append(*out, "b"...)
		case VarnaBha:
			*out = append(*out, "bh"...)
		case VarnaMa:
			*out = append(*out, "m"...)
		case VarnaSha:
			*out = append(*out, "ś"...)
		case VarnaSsa:
			*out = append(*out, "ṣ"...)
		case VarnaSa:
			*out = append(*out, "s"...)
		case VarnaHa:
			*out = append(*out, "h"...)
		case VarnaSpace:
			*out = append(*out, ' ')
		case VarnaDanda:
			*out = append(*out, " |"...)
		case VarnaDoubleDanda:
			*out = append(*out, " ||"...)
		}
	}
}
