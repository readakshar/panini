// Sanskrit Phoneme stream -> clean NFC Devanagari UTF-8 encoder.

package phonetics

import "unicode/utf8"

func appendRune(out *[]byte, r rune) {
	*out = utf8.AppendRune(*out, r)
}

func putAccent(acc Accent, out *[]byte) {
	switch acc {
	case AccentAnudatta:
		appendRune(out, '\u0952')
	case AccentSvarita:
		appendRune(out, '\u0951')
	case AccentSamaveda1:
		appendRune(out, '\uA8E1')
	case AccentSamaveda2:
		appendRune(out, '\uA8E2')
	case AccentSamaveda3:
		appendRune(out, '\uA8E3')
	}
}

// EncodeDevanagari encodes a Sanskrit Phoneme stream back into clean NFC Devanagari UTF-8.
func EncodeDevanagari(seq []Phoneme, out *[]byte) {
	i := 0
	for i < len(seq) {
		p := seq[i]
		switch p.V {
		case VarnaSpace:
			*out = append(*out, ' ')
			i++
			continue
		case VarnaDanda:
			appendRune(out, '।')
			i++
			continue
		case VarnaDoubleDanda:
			appendRune(out, '॥')
			i++
			continue
		case VarnaAvagraha:
			appendRune(out, 'ऽ')
			i++
			continue
		case VarnaAnusvara:
			appendRune(out, 'ं')
			i++
			continue
		case VarnaVisarga:
			appendRune(out, 'ः')
			i++
			continue
		case VarnaCandrabindu:
			appendRune(out, 'ँ')
			i++
			continue
		}
		if IsVowel(p.V) {
			appendRune(out, devaIndep(p.V))
			putAccent(p.Accent, out)
			i++
			continue
		}
		if IsConsonant(p.V) {
			appendRune(out, devaCons(p.V))
			if i+1 < len(seq) && IsVowel(seq[i+1].V) {
				nxt := seq[i+1]
				if nxt.V != VarnaA {
					appendRune(out, devaMatra(nxt.V))
				}
				putAccent(nxt.Accent, out)
				i += 2
			} else {
				appendRune(out, '्')
				i++
			}
			continue
		}
		if p.Raw != 0 {
			appendRune(out, rune(p.Raw))
		}
		i++
	}
}
