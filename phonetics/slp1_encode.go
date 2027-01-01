// Sanskrit Phoneme stream -> SLP1 (1 ASCII byte per Sanskrit phoneme, ideal for lexicon tables).

package phonetics

// EncodeSLP1 appends seq to out in SLP1.
func EncodeSLP1(seq []Phoneme, out *[]byte) {
	for i := range seq {
		switch seq[i].V {
		case VarnaA:
			*out = append(*out, 'a')
		case VarnaAa:
			*out = append(*out, 'A')
		case VarnaI:
			*out = append(*out, 'i')
		case VarnaIi:
			*out = append(*out, 'I')
		case VarnaU:
			*out = append(*out, 'u')
		case VarnaUu:
			*out = append(*out, 'U')
		case VarnaR:
			*out = append(*out, 'f')
		case VarnaRr:
			*out = append(*out, 'F')
		case VarnaL:
			*out = append(*out, 'x')
		case VarnaLl:
			*out = append(*out, 'X')
		case VarnaE:
			*out = append(*out, 'e')
		case VarnaAi:
			*out = append(*out, 'E')
		case VarnaO:
			*out = append(*out, 'o')
		case VarnaAu:
			*out = append(*out, 'O')
		case VarnaAnusvara:
			*out = append(*out, 'M')
		case VarnaVisarga:
			*out = append(*out, 'H')
		case VarnaCandrabindu:
			*out = append(*out, '~')
		case VarnaAvagraha:
			*out = append(*out, '\'')
		case VarnaKa:
			*out = append(*out, 'k')
		case VarnaKha:
			*out = append(*out, 'K')
		case VarnaGa:
			*out = append(*out, 'g')
		case VarnaGha:
			*out = append(*out, 'G')
		case VarnaNga:
			*out = append(*out, 'N')
		case VarnaCa:
			*out = append(*out, 'c')
		case VarnaCha:
			*out = append(*out, 'C')
		case VarnaJa:
			*out = append(*out, 'j')
		case VarnaJha:
			*out = append(*out, 'J')
		case VarnaNya:
			*out = append(*out, 'Y')
		case VarnaTa:
			*out = append(*out, 'w')
		case VarnaTha:
			*out = append(*out, 'W')
		case VarnaDa:
			*out = append(*out, 'q')
		case VarnaDha:
			*out = append(*out, 'Q')
		case VarnaNna:
			*out = append(*out, 'R')
		case VarnaTta:
			*out = append(*out, 't')
		case VarnaTtha:
			*out = append(*out, 'T')
		case VarnaDda:
			*out = append(*out, 'd')
		case VarnaDdha:
			*out = append(*out, 'D')
		case VarnaNa:
			*out = append(*out, 'n')
		case VarnaPa:
			*out = append(*out, 'p')
		case VarnaPha:
			*out = append(*out, 'P')
		case VarnaBa:
			*out = append(*out, 'b')
		case VarnaBha:
			*out = append(*out, 'B')
		case VarnaMa:
			*out = append(*out, 'm')
		case VarnaYa:
			*out = append(*out, 'y')
		case VarnaRa:
			*out = append(*out, 'r')
		case VarnaLa:
			*out = append(*out, 'l')
		case VarnaLla:
			*out = append(*out, 'L')
		case VarnaVa:
			*out = append(*out, 'v')
		case VarnaSha:
			*out = append(*out, 'S')
		case VarnaSsa:
			*out = append(*out, 'z')
		case VarnaSa:
			*out = append(*out, 's')
		case VarnaHa:
			*out = append(*out, 'h')
		case VarnaSpace:
			*out = append(*out, ' ')
		case VarnaDanda:
			*out = append(*out, '|')
		case VarnaDoubleDanda:
			*out = append(*out, "||"...)
		}
	}
}
