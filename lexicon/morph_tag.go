// Concrete morphological glosses (English linguistic tag + Sanskrit vibhakti/lakāra label)
// for panini analyze / ReadAkshar hover tooltips / Hindi & English translation pre-processing.

package lexicon

// Returns (tag_en, tag_sa) for a classified pratyaya suffix (plus avyaya/sarvanāma override).
func DescribePratyaya(kind PratyayaKind, suf string, isAvyaya bool, isSarvanama bool) (string, string) {
	if isAvyaya && (kind == PratyayaKindNone || len(suf) <= 1) {
		return "indecl", "अव्यय"
	}
	if isSarvanama && (kind == PratyayaKindNone || len(suf) <= 1) {
		return "pron", "सर्वनाम"
	}
	switch kind {
	case PratyayaKindVedicSubanta:
		if suf == "AsaH" {
			return "nom/voc.pl.ved", "प्रथमा बहुवचन (वैदिक)"
		}
		if suf == "eBiH" {
			return "ins.pl.ved", "तृतीया बहुवचन (वैदिक)"
		}
		return "subanta.ved", "सुबन्त (वैदिक)"
	case PratyayaKindVedicTinanta:
		if suf == "masi" {
			return "1pl.pres.act.ved", "लट् उ.पु. बहुवचन (वैदिक)"
		}
		if suf == "tana" || suf == "Tana" {
			return "2pl.impv.ved", "म.पु. बहुवचन (वैदिक)"
		}
		if suf == "Ati" {
			return "3sg.subj.ved", "लेट् प्र.पु. एकवचन (वैदिक)"
		}
		if suf == "Asi" {
			return "2sg.subj.ved", "लेट् म.पु. एकवचन (वैदिक)"
		}
		return "tinanta.ved", "तिङन्त (वैदिक)"
	case PratyayaKindSubanta:
		if suf == "eByaH" || suf == "AByaH" {
			return "dat/abl.pl", "चतुर्थी/पञ्चमी बहुवचन"
		}
		if suf == "AByAm" {
			return "ins/dat/abl.du", "तृतीया/चतुर्थी/पञ्चमी द्विवचन"
		}
		if suf == "AnAm" || suf == "AnAM" || suf == "InAm" || suf == "UnAm" {
			return "gen.pl", "षष्ठी बहुवचन"
		}
		if suf == "ezu" || suf == "Asu" || suf == "izu" || suf == "uzu" {
			return "loc.pl", "सप्तमी बहुवचन"
		}
		if suf == "asya" {
			return "gen.sg", "षष्ठी एकवचन"
		}
		if suf == "Aya" || suf == "ave" || suf == "aye" {
			return "dat.sg", "चतुर्थी एकवचन"
		}
		if suf == "ena" || suf == "eRa" || suf == "ayA" {
			return "ins.sg", "तृतीया एकवचन"
		}
		if suf == "At" || suf == "Ad" {
			return "abl.sg", "पञ्चमी एकवचन"
		}
		if suf == "pate" || suf == "ar" {
			return "voc.sg", "सम्बोधन एकवचन"
		}
		if suf == "asmin" || suf == "AyAm" || suf == "e" {
			return "loc.sg", "सप्तमी एकवचन"
		}
		if suf == "AyAH" {
			return "abl/gen.sg.f", "पञ्चमी/षष्ठी एकवचन (स्त्री.)"
		}
		if suf == "n" {
			return "voc.sg/stem", "सम्बोधन एकवचन/प्रातिपदिक (नकारान्त)"
		}
		if suf == "i" {
			return "loc.sg", "सप्तमी एकवचन"
		}
		if suf == "An" || suf == "In" || suf == "Un" || suf == "Fn" {
			return "acc.pl.m", "द्वितीया बहुवचन (पुं.)"
		}
		if suf == "am" || suf == "aM" || suf == "im" || suf == "iM" || suf == "um" || suf == "uM" {
			return "acc/nom.sg", "द्वितीया/प्रथमा एकवचन"
		}
		if suf == "O" {
			return "nom/acc.du", "प्रथमा/द्वितीया द्विवचन"
		}
		if suf == "AH" {
			return "nom/acc.pl", "प्रथमा/द्वितीया बहुवचन"
		}
		if suf == "aH" || suf == "iH" || suf == "uH" || suf == "IH" || suf == "UH" || suf == "o" {
			return "nom.sg", "प्रथमा एकवचन"
		}
		return "subanta", "सुबन्त"
	case PratyayaKindTinanta:
		if suf == "anti" {
			return "3pl.pres.act", "लट् प्र.पु. बहुवचन (परस्मै.)"
		}
		if suf == "ante" {
			return "3pl.pres.mid", "लट् प्र.पु. बहुवचन (आत्मने.)"
		}
		if suf == "syati" || suf == "syate" || suf == "syanti" {
			return "fut", "लृट् (भविष्यत्)"
		}
		if suf == "AmaH" {
			return "1pl.pres.act", "लट् उ.पु. बहुवचन"
		}
		if suf == "Amahe" {
			return "1pl.pres.mid", "लट् उ.पु. बहुवचन (आत्मने.)"
		}
		if suf == "aTaH" {
			return "2du.pres.act", "लट् म.पु. द्विवचन"
		}
		if suf == "AvaH" {
			return "1du.pres.act", "लट् उ.पु. द्विवचन"
		}
		if suf == "ataH" {
			return "3du.pres.act/pres.part.abl-gen.sg", "लट् प्र.पु. द्विवचन / शतृ पञ्चमी-षष्ठी एकवचन"
		}
		if suf == "ati" || suf == "ti" || suf == "Ati" {
			return "3sg.pres.act", "लट् प्र.पु. एकवचन"
		}
		if suf == "ate" || suf == "te" {
			return "3sg.pres.mid", "लट् प्र.पु. एकवचन (आत्मने.)"
		}
		if suf == "asi" || suf == "si" {
			return "2sg.pres.act", "लट् म.पु. एकवचन"
		}
		if suf == "ase" || suf == "se" {
			return "2sg.pres.mid", "लट् म.पु. एकवचन (आत्मने.)"
		}
		if suf == "Ami" || suf == "mi" {
			return "1sg.pres.act", "लट् उ.पु. एकवचन"
		}
		if suf == "aTa" {
			return "2pl/du.act", "म.पु. बहु/द्विवचन"
		}
		if suf == "antu" || suf == "tu" {
			return "3.impv.act", "लोट् (आज्ञार्थ)"
		}
		if suf == "antAm" || suf == "tAm" {
			return "3.impv.mid", "लोट् (आत्मने.)"
		}
		if suf == "eran" || suf == "Ita" || suf == "eyuH" {
			return "opt", "विधिलिङ्"
		}
		if suf == "ta" || suf == "t" || suf == "n" || suf == "m" {
			return "past/impf", "लङ्/लुङ् (भूतकाल)"
		}
		return "tinanta", "तिङन्त"
	case PratyayaKindKrt:
		if suf == "tvA" {
			return "gerund", "क्त्वा (पूर्वकालिक)"
		}
		if suf == "tum" {
			return "inf", "तुमुन् (हेत्वर्थ)"
		}
		if suf == "tavyam" || suf == "anIya" {
			return "gerundive", "तव्यत्/अनीयर् (योग्य/कर्तव्य)"
		}
		if suf == "mAnaH" || suf == "mAnam" || suf == "mAnA" {
			return "pres.part.mid", "शानच् (वर्तमान कृदन्त)"
		}
		if suf == "itaH" {
			return "past.part.nom.sg", "क्त (भूत कृदन्त) प्रथमा एकवचन"
		}
		if suf == "an" {
			return "pres.part.act.nom.sg", "शतृ (वर्तमान कृदन्त) प्रथमा एकवचन"
		}
		if suf == "antaH" || suf == "antam" {
			return "pres.part.act", "शतृ (वर्तमान कृदन्त)"
		}
		if suf == "taH" || suf == "tam" || suf == "tA" {
			return "past.part", "क्त (भूत कृदन्त)"
		}
		return "krt", "कृदन्त"
	case PratyayaKindNone:
		if suf == "tas" { // samāsataḥ (1.1.38)
			return "indecl", "अव्यय"
		}
		if isSarvanama {
			return "pron", "सर्वनाम"
		}
		if isAvyaya {
			return "indecl", "अव्यय"
		}
		return "", ""
	}
	panic("unreachable")
}
