// The prints that leave out the avagraha of 6.1.109 eṅaḥ padāntād ati: sopi, soham, namostu for so 'pi, so 'ham,
// namo 'stu. The a- is taken to be lost only where one of a few words, each of which begins so in every second verse,
// goes on behind the -o.

package sandhi

import "strings"

// The words api, asti, asmi, astu, asau, aham, ayam, atra, asmākam, asmān, abhūt and abhavat without their a-.
var hiddenWords = [...]string{
	"pi", "sti", "smi", "stu", "sO", "haM", "ham", "yaM", "yam", "tra", "smAkaM", "smAkam", "smAn", "BUt", "Bavat",
}

// The four of them that end in -i and -u, before a vowel (6.1.77 iko yaṇ aci).
var hiddenBeforeVowel = [...]string{"py", "sty", "smy", "stv"}

func hidesAWord(rest string) bool {
	for _, h := range hiddenWords {
		if strings.HasPrefix(rest, h) {
			return true
		}
	}
	for _, h := range hiddenBeforeVowel {
		if len(rest) > len(h) && strings.HasPrefix(rest, h) && isSLPVowel(rest[len(h)]) {
			return true
		}
	}
	return false
}

// AddLostAvagrahaFlat adds to the junctions of `slp`, which `out` holds, those of an -o that swallowed an a- no sign
// shows.
func AddLostAvagrahaFlat(slp string, out *FlatSplits) {
	for i := 1; i < len(slp)-2; i++ {
		if slp[i] == 'o' && hidesAWord(slp[i+1:]) {
			emitFlat(out, slp[:i], "aH", "a", slp[i+1:], "6.1.113", "utva-purvarupa", true)
		}
	}
}
