// The first consonant of a root behind an upasarga: s made ṣ by an upasarga in i or u (8.3.65 upasargāt sunoti-suvati-
// syati-stauti-stobhati-sthā-senaya-sedha-sica-sañja-svañjām), and n made ṇ by the r of pra, parā, pari and nir
// (8.4.14 upasargād asamāse 'pi ṇopadeśasya). The roots that change so are listed by how their stems begin.

package lexicon

import "strings"

// 8.3.65; 8.3.66 sadir aprateḥ, 8.3.67 stambheḥ, 8.3.70 parinivibhyaḥ seva-sita-saya-sivu-saha-suṭ-stu-svañjām, 8.3.72
// syandateḥ, 8.3.73 skandeḥ, 8.3.76 sphurati-sphulatyoḥ, 8.3.88 suvinirdurbhyaḥ supi-sūti-samāḥ, 8.3.89 ninadībhyāṃ snāteḥ.
var SatvaRoots = [31]string{
	"su", "sU", "sav", "sAv", "sy", "sita", "stu", "stU", "sto", "stav", "stO", "stoB", "sTA", "sTi", "sTI", "siD", "seD", "sic", "sik",
	"siYc", "sec", "sek", "saYj", "saj", "sakt", "svaj", "svaYj", "svakt", "sad", "sAd", "sId",
}

var SatvaRootsMore = [13]string{"sann", "stamB", "stabD", "sev", "sah", "sAh", "soQ", "sIv", "syand", "skan", "sPur", "sPAr", "snA"}

var NatvaRoots = [14]string{"nam", "nan", "nem", "nAm", "nat", "ni", "nI", "nay", "nAy", "naS", "nAS", "nah", "nud", "nAd"}

func beginsWithAny(w string, heads []string) bool {
	for i := 0; i < len(heads); i++ {
		if strings.HasPrefix(w, heads[i]) {
			return true
		}
	}
	return false
}

// Whether the upasarga surface `u` ends in i or u, or in the yaṇ or visarga of one that does.
func causesSatva(u string) bool {
	switch u[len(u)-1] {
	case 'i', 'u':
		return true
	case 'y', 'v', 'H', 'z':
		return len(u) >= 2
	default:
		return false
	}
}

// Whether the r of the upasarga surface `u` reaches the root behind it.
func causesNatvaAfter(u string) bool {
	return strings.HasPrefix(u, "pr") && !strings.HasPrefix(u, "prati") && !strings.HasPrefix(u, "praty") && !(u == "pratI") || strings.HasPrefix(u, "par") || u == "nir"
}

// Writes to `out` what `rest`, which stands behind the upasarga surface `u`, is without the change: siñcati for
// ṣiñcati, and behind the augment as well (abhy-aṣiñcat; 8.3.63 prāk sitād aḍ vyavāye 'pi), sthā- for ṣṭhā-,
// namati for ṇamati. False when `u` changes no such root.
func undoUpasargaChange(u string, rest string, out *[]byte) bool {
	if len(rest) < 3 {
		return false
	}
	var at int
	if rest[0] == 'a' && rest[1] == 'z' && (u[len(u)-1] == 'y' || u[len(u)-1] == 'v') {
		at = 1
	} else {
		at = 0
	}
	*out = (*out)[:0]
	if rest[at] == 'z' && causesSatva(u) {
		*out = append(*out, rest[0:at]...)
		*out = append(*out, 's')
		next := rest[at+1]
		*out = append(*out, func() string {
			if next == 'w' {
				return "t"
			} else if next == 'W' {
				return "T"
			} else if next == 'R' {
				return "n"
			} else {
				return rest[at+1 : at+2]
			}
		}()...)
		*out = append(*out, rest[at+2:]...)
		root := string((*out)[at:])
		return beginsWithAny(root, SatvaRoots[:]) || beginsWithAny(root, SatvaRootsMore[:])
	}
	if rest[0] == 'R' && causesNatvaAfter(u) {
		*out = append(*out, 'n')
		*out = append(*out, rest[1:]...)
		return beginsWithAny(string((*out)), NatvaRoots[:])
	}
	return false
}

// Whether the n of a kṛt suffix at the end of `s` stands as ṇ (8.4.2 aṭkupvāṅnumvyavāye 'pi, 8.4.29 kṛty acaḥ), and
// the word with that n in `out`: vakṣyamāṇa, smaraṇa, varṇanīya.
func undoKrtNatva(s string, out *[]byte) bool {
	var at int
	if strings.HasSuffix(s, "Ra") {
		at = len(s) - 2
	} else if strings.HasSuffix(s, "RIya") {
		at = len(s) - 4
	} else {
		return false
	}
	if at < 3 || (s[at-1] != 'a' && s[at-1] != 'A') || !causesNatva(s[0:at]) {
		return false
	}
	*out = (*out)[:0]
	*out = append(*out, s[0:at]...)
	*out = append(*out, 'n')
	*out = append(*out, s[at+1:]...)
	return true
}

// Whether the n of -ana, -āna or -anīya at the end of `s` should be ṇ after an r or ṣ of the root: *kramana for
// kramaṇa (8.4.2).
func lacksKrtNatva(s string) bool {
	var at int
	if strings.HasSuffix(s, "na") {
		at = len(s) - 2
	} else if strings.HasSuffix(s, "nIya") {
		at = len(s) - 4
	} else {
		return false
	}
	return at >= 3 && (s[at-1] == 'a' || s[at-1] == 'A') && causesNatva(s[0:at-1])
}

// The same after the r of an upasarga (8.4.29 kṛty acaḥ), of a root in -ā alone: *prayāna for prayāṇa. Other roots
// have it by choice or not at all (8.4.31 halaś cej upadhāt, 8.4.34 na bhābhūpūkamigamipyāyīvepām).
func lacksUpasargaNatva(s string) bool {
	n := len(s)
	if n < 6 || !strings.HasSuffix(s, "Ana") || !isSlpCons(s[n-4]) || s[n-4] == 'B' {
		return false
	}
	u := s[0 : n-4]
	return (u == "pra" || u == "parA" || u == "pari" || u == "nir") && causesNatva(s[0:n-3])
}
