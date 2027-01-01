// Subanta (sup), Tiṅanta (tiṅ), Kṛt, Taddhita, and Vedic-specific pratyaya suffix tables in SLP1.

package lexicon

import "strings"

type PratyayaKind uint8

const (
	PratyayaKindNone PratyayaKind = iota
	PratyayaKindSubanta
	PratyayaKindTinanta
	PratyayaKindKrt
	PratyayaKindVedicSubanta // chāndasa: -āsaḥ, -ebhiḥ, -ā (neut. pl.)
	PratyayaKindVedicTinanta // chāndasa: -masi, -tana, subjunctive leṭ
)

// Ordered longest-first so longest suffix matches cleanly.
var VedicSupSuffixes = [2]string{"AsaH", "eBiH"}

var VedicTinSuffixes = [4]string{"masi", "tana", "Tana", "Ati"}

var SubantaSuffixes = [38]string{
	"eByaH", "AByAm", "AByaH", "AnAm", "AnAM", "InAm", "UnAm", "eBiH", "ezu", "Asu", "izu", "uzu",
	"asya", "Aya", "ena", "eRa", "At", "Ad", "asmin", "ayA", "AyAH", "AyAm",
	"O", "AH", "aH", "iH", "uH", "IH", "UH", "An", "am", "aM", "im", "iM", "um", "uM", "e", "o",
}

var TinantaSuffixes = [32]string{
	"anti", "ante", "syati", "syate", "syanti", "AmaH", "Amahe", "aTa", "aTaH",
	"ati", "ate", "asi", "ase", "Ami", "ati", "antu", "antAm", "eran", "Ita", "eyuH",
	"ati", "ti", "te", "si", "se", "mi", "tu", "tAm", "ta", "t", "n", "m",
}

var KrtSuffixes = [14]string{
	"mAnaH", "mAnam", "mAnA", "tvA", "tum", "tavyam", "anIya", "antaH", "antam",
	"taH", "tam", "tA", "ya", "na",
}

func matchList(slp1 string, kind PratyayaKind, list []string) (PratyayaKind, string) {
	for i := 0; i < len(list); i++ {
		suf := list[i]
		if len(slp1) > len(suf)+1 && strings.HasSuffix(slp1, suf) {
			return kind, suf
		}
	}
	return PratyayaKindNone, ""
}

// Classifies the most specific matching Sanskrit inflectional/derivational ending on an SLP1 word.
// Dispatches on the final SLP1 byte so only suffixes sharing that ending are tested (exact same priority order).
func MatchPratyaya(slp1 string) (PratyayaKind, string) {
	if len(slp1) < 3 {
		return PratyayaKindNone, ""
	}
	last := slp1[len(slp1)-1]
	switch last {
	case 'H':
		v := [2]string{"AsaH", "eBiH"}
		k0, s0 := matchList(slp1, PratyayaKindVedicSubanta, v[:])
		if k0 != PratyayaKindNone {
			return k0, s0
		}
		t := [3]string{"AmaH", "aTaH", "eyuH"}
		k1, s1 := matchList(slp1, PratyayaKindTinanta, t[:])
		if k1 != PratyayaKindNone {
			return k1, s1
		}
		s := [10]string{"eByaH", "AByaH", "eBiH", "AyAH", "AH", "aH", "iH", "uH", "IH", "UH"}
		k2, s2 := matchList(slp1, PratyayaKindSubanta, s[:])
		if k2 != PratyayaKindNone {
			return k2, s2
		}
		k := [3]string{"mAnaH", "antaH", "taH"}
		return matchList(slp1, PratyayaKindKrt, k[:])
	case 'i':
		vt := [2]string{"masi", "Ati"}
		k0, s0 := matchList(slp1, PratyayaKindVedicTinanta, vt[:])
		if k0 != PratyayaKindNone {
			return k0, s0
		}
		t := [9]string{"anti", "syati", "syanti", "ati", "asi", "Ami", "ti", "si", "mi"}
		return matchList(slp1, PratyayaKindTinanta, t[:])
	case 'a':
		vt := [2]string{"tana", "Tana"}
		k0, s0 := matchList(slp1, PratyayaKindVedicTinanta, vt[:])
		if k0 != PratyayaKindNone {
			return k0, s0
		}
		t := [3]string{"aTa", "Ita", "ta"}
		k1, s1 := matchList(slp1, PratyayaKindTinanta, t[:])
		if k1 != PratyayaKindNone {
			return k1, s1
		}
		s := [4]string{"asya", "Aya", "ena", "eRa"}
		k2, s2 := matchList(slp1, PratyayaKindSubanta, s[:])
		if k2 != PratyayaKindNone {
			return k2, s2
		}
		k := [3]string{"anIya", "ya", "na"}
		return matchList(slp1, PratyayaKindKrt, k[:])
	case 'e':
		if len(slp1) >= 4 && strings.HasSuffix(slp1, "pate") {
			return PratyayaKindSubanta, "pate"
		}
		t := [6]string{"ante", "syate", "Amahe", "ate", "ase", "te"}
		k1, s1 := matchList(slp1, PratyayaKindTinanta, t[:])
		if k1 != PratyayaKindNone {
			return k1, s1
		}
		if len(slp1) > 3 && strings.HasSuffix(slp1, "se") {
			return PratyayaKindTinanta, "se"
		}
		if len(slp1) > 4 && strings.HasSuffix(slp1, "ave") {
			return PratyayaKindSubanta, "ave"
		}
		if len(slp1) > 4 && strings.HasSuffix(slp1, "aye") {
			return PratyayaKindSubanta, "aye"
		}
		return PratyayaKindSubanta, "e"
	case 'm':
		t := [2]string{"antAm", "tAm"}
		k1, s1 := matchList(slp1, PratyayaKindTinanta, t[:])
		if k1 != PratyayaKindNone {
			return k1, s1
		}
		s := [8]string{"AByAm", "AnAm", "InAm", "UnAm", "AyAm", "am", "im", "um"}
		k2, s2 := matchList(slp1, PratyayaKindSubanta, s[:])
		if k2 != PratyayaKindNone {
			return k2, s2
		}
		k := [5]string{"mAnam", "tavyam", "antam", "tum", "tam"}
		k3, s3 := matchList(slp1, PratyayaKindKrt, k[:])
		if k3 != PratyayaKindNone {
			return k3, s3
		}
		return PratyayaKindTinanta, "m"
	case 'M':
		s := [4]string{"AnAM", "aM", "iM", "uM"}
		return matchList(slp1, PratyayaKindSubanta, s[:])
	case 'n':
		if len(slp1) > 5 && strings.HasSuffix(slp1, "eran") {
			return PratyayaKindTinanta, "eran"
		}
		s := [2]string{"asmin", "An"}
		k2, s2 := matchList(slp1, PratyayaKindSubanta, s[:])
		if k2 != PratyayaKindNone {
			return k2, s2
		}
		return PratyayaKindTinanta, "n"
	case 'u':
		t := [2]string{"antu", "tu"}
		k1, s1 := matchList(slp1, PratyayaKindTinanta, t[:])
		if k1 != PratyayaKindNone {
			return k1, s1
		}
		s := [4]string{"ezu", "Asu", "izu", "uzu"}
		return matchList(slp1, PratyayaKindSubanta, s[:])
	case 't':
		if len(slp1) > 3 && strings.HasSuffix(slp1, "At") {
			return PratyayaKindSubanta, "At"
		}
		return PratyayaKindTinanta, "t"
	case 'd':
		if len(slp1) > 3 && strings.HasSuffix(slp1, "Ad") {
			return PratyayaKindSubanta, "Ad"
		}
		return PratyayaKindNone, ""
	case 'A':
		if len(slp1) > 4 && strings.HasSuffix(slp1, "ayA") {
			return PratyayaKindSubanta, "ayA"
		}
		k := [3]string{"mAnA", "tvA", "tA"}
		return matchList(slp1, PratyayaKindKrt, k[:])
	case 'O':
		return PratyayaKindSubanta, "O"
	case 'o':
		return PratyayaKindSubanta, "o"
	default:
		return PratyayaKindNone, ""
	}
}
