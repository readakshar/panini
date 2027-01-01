// The feminine in -ī and the neuter dual of the present participle (4.1.6 ugitaś ca, 7.1.19 napuṃsakāc ca). Behind the
// vikaraṇas śap and śyan it always has the n of num (7.1.81 śapśyanor nityam: tiṣṭhantī, dīvyantī, never *tiṣṭhatī),
// behind śa of the sixth class, the future and a root in -ā by option (7.1.80 āc chīnadyor num: tudatī, tudantī), and
// behind any other never (kurvatī, dadatī, *kurvantī). A finite verb in -ati with its last vowel misprinted is such a
// feminine in the letters alone.

package lexicon

import "strings"

// Stems of the first class that are common and no stem of another one.
var SapStems = [92]string{
	"Bav", "gacC", "tizW", "pib", "paSy", "vad", "pat", "car", "cal", "jval", "has", "nam", "tyaj", "yaj", "pac", "rakz",
	"krIq", "nind", "smar", "drav", "sarp", "Soc", "kroS", "roh", "vah", "vas", "jIv", "DAv", "kAMkz", "kANkz", "jalp", "garj",
	"harz", "yacC", "sId", "tap", "dah", "vraj", "Bram", "BaR", "Bakz", "lap", "naw", "naq", "arc", "arh", "cumb", "gad",
	"jap", "jay", "nay", "har", "Bar", "Dar", "tar", "sar", "karz", "varz", "vart", "varD", "Srav", "sev",
	"krand", "nand", "spand", "vand", "kUj", "gAy", "DyAy", "glAy", "mlAy", "trAy", "Sikz", "Bikz",
	"Ikz", "Baj", "SaMs", "saMs", "DvaMs", "ram", "krAm", "sKal", "lag", "raw", "svan", "Dvan", "stan", "cyav",
	"plav", "sraMs", "Barts", "mUrC",
}

// Present stems before a vowel of the second, third, fifth and seventh to ninth class.
var LukStems = [38]string{
	"kurv", "kfRv", "SfRv", "cinv", "sunv", "tanv", "Apnuv", "Saknuv", "Dunv", "jAn", "gfhR", "krIR", "prIR", "baDn", "aSn", "muzR", "puzR",
	"dad", "daD", "jah", "juhv", "biBr", "biBy", "jAgr", "BuYj", "yuYj", "runD", "Bind", "Cind", "piMz", "hiMs", "bruv", "stuv", "rud",
	"svap", "Svas", "Gn", "duh",
}

// Whether the participle in -at of the verbal stem `b` may stand before the feminine -ī with the n (`num`) or without.
func (lx *Lexicon) takesNum(b string, num bool) bool {
	if num {
		return !lx.isPrefixedMember(b, LukStems[:], 2)
	}
	n := len(b)
	if b == "Bav" { // bhavatī of the address bhavat, which is no participle
		return true
	}
	if n >= 4 && b[n-1] == 'y' {
		if b[n-2] == 'a' { // -ay- of the tenth class
			return false
		}
		if isSlpCons(b[n-2]) && b[n-2] != 's' && b[n-2] != 'z' { // śyan; -sya- is the future
			return false
		}
	}
	return !lx.isPrefixedMember(b, SapStems[:], 2)
}

// Whether the ending `e` of `w`, which stands for the stem final `fin`, gives a participle of its verb the feminine that
// 7.1.80-81 give it. True of every other stem and ending.
func (lx *Lexicon) numHolds(w string, e string, fin string) bool {
	n := len(w) - len(e)
	if len(fin) == 0 {
		if n < 4 || w[n-1] != 't' || (e[0] != 'I' && e[0] != 'y') {
			return true
		}
		if w[n-2] == 'a' {
			return lx.takesNum(w[0:n-2], false)
		}
		return n < 5 || w[n-2] != 'n' || w[n-3] != 'a' || lx.takesNum(w[0:n-3], true)
	}
	if n < 2 || len(e) < 4 || !(fin == "at") || !strings.HasPrefix(e, "ant") || (e[3] != 'I' && e[3] != 'y') {
		return true
	}
	return lx.takesNum(w[0:n], true)
}
