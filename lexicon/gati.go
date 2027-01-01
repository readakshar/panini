// The gatis beside the upasargas (1.4.60-79): words that lean on a verb as an upasarga does, so that they stand among
// UPA_SURFACES. Those in -ī and -ū are the cvi forms of a nominal (5.4.50 abhūtatadbhāve kṛbhvastiyoge sampadyakartari
// cviḥ, 7.4.32 asya cvau, 7.4.26 cvau ca), which only kṛ, bhū and as follow: svīkṛtya, ekībhūta, bhasmīkaroti. Of the
// others each stands with its own few roots: alaṅkṛtya (1.4.64), puraskṛtya (1.4.67), astaṃgata (1.4.68), antardhāya
// (1.4.65), tirohita (1.4.71), tiraskṛtya (1.4.72), sākṣātkṛta (1.4.74).

package lexicon

import "strings"

var KrBegins = [9]string{"kf", "kar", "kAr", "kur", "kri", "cak", "cik", "akar", "akur"}

var BhuBegins = [6]string{"BU", "Bav", "BAv", "baB", "aBU", "aBav"}

var DhaBegins = [8]string{"DA", "hit", "Dat", "daD", "DIy", "Df", "Di", "aD"}

var GamBegins = [6]string{"ga", "gA", "yA", "it", "jag", "ey"}

func beginsAs(rest string, list []string) bool {
	for i := 0; i < len(list); i++ {
		if strings.HasPrefix(rest, list[i]) {
			return true
		}
	}
	return false
}

// Whether the surface `u` is a cvi form, and no upasarga whose final vowel is long by sandhi.
func isCvi(u string) bool {
	last := u[len(u)-1]
	if len(u) < 3 || (last != 'I' && last != 'U') {
		return false
	}
	switch u {
	case "aBI", "aDI", "atI", "apI", "anU", "pratI", "parI":
		return false
	default:
		return true
	}
}

// Whether `u` is one of the gatis of this file. Most are so by option (1.4.74 sākṣātprabhṛtīni ca, 1.4.75-79), so that
// -tvā may stand behind them as well as -ya: namaskṛtvā, namaskṛtya.
func isGati(u string) bool {
	switch u {
	case "alaM", "alaN", "puras", "tiras", "namas", "sAkzAt", "Aviz", "prAduz", "sat", "Avir", "prAdur", "tiro", "puro", "antar", "astaM":
		return true
	default:
		return isCvi(u)
	}
}

// Whether `rest` may follow the surface `u`: true of every upasarga.
func gatiJoins(u string, rest string) bool {
	if len(u) < 3 {
		return true
	}
	if isCvi(u) {
		return beginsAs(rest, KrBegins[:]) || beginsAs(rest, BhuBegins[:])
	}
	switch u {
	case "alaM", "alaN", "puras", "tiras", "namas", "sAkzAt", "Aviz", "prAduz", "sat":
		return beginsAs(rest, KrBegins[:])
	case "Avir", "prAdur":
		return beginsAs(rest, BhuBegins[:])
	case "tiro", "puro":
		return beginsAs(rest, DhaBegins[:]) || beginsAs(rest, BhuBegins[:])
	case "antar":
		return beginsAs(rest, DhaBegins[:]) || beginsAs(rest, GamBegins[:]) || beginsAs(rest, BhuBegins[:])
	case "astaM":
		return beginsAs(rest, GamBegins[:])
	default:
		return true
	}
}
