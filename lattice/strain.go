// What two pieces of a token cost beside each other, over what each of them costs by itself: readings that the letters
// allow and the grammar or the sense does not, where one vowel stands for the end of one word and the beginning of the
// next. The cost is put on the later piece, so that paths of a state keep their order until it is read.

package lattice

import (
	"slices"
	"strings"

	"github.com/readakshar/panini/lexicon"
)

const CostNoUpamana = 45      // iva behind tadā or yadā
const CostEndingLike = 45     // a short word that is spelled as the case ending of the word before it
const CostEndingMisread = 120 // the same of one that hardly begins inside a token: sarvalokaiṣu is -eṣu misprinted, gacchāmī -āmi
const CostHiddenNan = 45      // the negative a- behind an indeclinable in -ā, and an- behind a noun
const CostNoSense = 45        // what isMisread finds

// Whether strain has anything to say of a piece that begins with `first`: one whose first letter a junction restored
// (`hidden`), or in later Sanskrit daiva, āha, uvāca and om.
func (lat *Lattice) mayStrain(hidden bool, first byte) bool {
	return hidden || (!lat.Vedic && (first == 'd' || first == 'A' || first == 'u' || first == 'o'))
}

// The extra cost of the piece `p`, whose first letter is `head`, behind the kept path `e`. `tier`:
// what the reading of `p` as a nominal rests on.
func (lat *Lattice) strain(lx *lexicon.Lexicon, e int, head byte, p string, tier byte) int {
	j := lat.Via[e]
	if j < 0 {
		return 0
	}
	// -eṣu, -etām and -eta are the locative, the dual of the imperative and the optative of what stands before them.
	// Behind an indeclinable they are the words themselves (ca eṣām).
	left := lat.LeftAt(j)
	if len(p) <= 5 && lat.Kind[e] != lexicon.KindParticle {
		if slices.Contains(misreadEndings[:], p) || (endsInA(left) && slices.Contains(misreadBehindA[:], p)) {
			return CostEndingMisread
		}
		if slices.Contains(endingLike[:], p) {
			return CostEndingLike
		}
	}
	if !lat.Vedic && ((len(p) <= 5 && isMisread(left, p)) || (len(left) == 2 && keepsVisarga(left, lat.Head[j]))) {
		return CostNoSense
	}
	if head != 'a' && head != 'i' {
		return 0
	}
	long := left[len(left)-1] == 'A'
	// yathāsthānam is the adverb (2.1.6), and no yathā + asthānam.
	if head == 'a' && !lat.Vedic && left == "yaTA" && lx.ClosesAvyayibhava(p[1:]) {
		return CostEndingMisread
	}
	// iva marks what something is likened to, which is a thing or a deed (2.1.4 vt. ivena), and no adverb of time:
	// tadeva is tad eva.
	if head == 'i' {
		if long && p == "iva" && (strings.HasSuffix(left, "tadA") || strings.HasSuffix(left, "yadA")) {
			return CostNoUpamana
		}
		return 0
	}
	// An a- that no letter shows behind the -ā of an indeclinable is a guess against the word without it (tathābhūta
	// is no tathā + abhūta), and an- behind a noun one against the accusative plural of that noun (varṇān anekān).
	if tier != lexicon.Derived || len(p) < 3 {
		return 0
	}
	closed := lat.Kind[e] == lexicon.KindParticle || lat.Kind[e] == lexicon.KindPronoun
	var guess bool
	if closed {
		guess = long
	} else {
		guess = p[1] == 'n' && isVowel(p[2])
	}
	if guess && lx.IsNegation(p) {
		return CostHiddenNan
	}
	return 0
}

// Whether the word `left` lost a visarga before the vowel `hidden`, which then runs into no vowel before it (8.3.17,
// 8.3.19): kaḥ and yaḥ stand in hiatus there, or as ko 'pi, so that kāpi is kā api.
func keepsVisarga(left string, hidden byte) bool {
	return hidden != 0 && (left == "ka" || left == "ya")
}

// Readings that later Sanskrit has another for, behind the text `left` of the token:
//
//   - sarva daiva, eka daiva for the adverb in -dā (5.3.15 sarvaikānyakiṃyattadaḥ kāle dā) and eva;
//   - yadā aha, yadā āha for yad āha: aha is a word of the Veda, and āha wants what is said more than when;
//   - lokān om for lokānām, and yayā iṣṭam for yatheṣṭam;
//   - devi uvāca for devī uvāca: who speaks is no vocative.
func isMisread(left, p string) bool {
	switch p {
	case "dEva":
		return strings.HasSuffix(left, "sarva") || strings.HasSuffix(left, "eka") || strings.HasSuffix(left, "anya")
	case "aha":
		return left[len(left)-1] == 'A' || left[len(left)-1] == 'a'
	case "om":
		return left[len(left)-1] == 'n'
	case "izwaM", "izwam", "arTaM", "arTam", "arTe", "AtmAnaM":
		return left == "yayA"
	case "Aha":
		return strings.HasSuffix(left, "yadA") || strings.HasSuffix(left, "tadA")
	case "uvAca":
		return left[len(left)-1] == 'i'
	default:
		return false
	}
}

var endingLike = [4]string{"ezAM", "ezAm", "etAM", "etAm"}

// What the -a before it makes the end of an instrumental, of a verb or of -artha.
var misreadBehindA = [8]string{"amI", "amIBiH", "ABiH", "AryaM", "Aryam", "AryaH", "Aryo", "Arya"}
var misreadEndings = [6]string{"ezu", "ezo", "eta", "ita", "eByaH", "eByo"}

func endsInA(left string) bool {
	return left[len(left)-1] == 'a' || left[len(left)-1] == 'A'
}
