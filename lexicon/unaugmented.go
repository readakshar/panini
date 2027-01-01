// Past forms without their augment. laṅ, luṅ and lṛṅ have it (6.4.71 luṅlaṅlṛṅkṣv aḍ udāttaḥ) but in the Veda and beside
// mā (6.4.74-75), so that of a printed word of later Sanskrit that no corpus has, and no table, -aḥ, -am and -ata on a
// bare verbal stem are no verb: *visahaḥ, *pataṭhaḥ, *sammanam are misprints of other words. A noun under an upasarga
// is spelled so too (2.2.18 kugatiprādayaḥ: abhyudayaḥ, vivarṇam), and is one where the corpus declines the noun.

package lexicon

import "strings"

var PastOnlyEnds = [8]string{"aH", "o", "AH", "aM", "am", "ata", "ATa", "Ata"}

// Whether `w`, a finite verb by its letters, is one only without the augment that it wants.
func (lx *Lexicon) lacksAugment(w string, scratch *[]byte) bool {
	if len(w) < MinFreePada || !endsWithOne(w, PastOnlyEnds[:]) || lx.Known.Has(w) || lx.VerbForms.Has(w) || lx.IsSureFinite(w) {
		return false
	}
	if strings.HasSuffix(w, "maH") || strings.HasSuffix(w, "taH") || strings.HasSuffix(w, "TaH") || strings.HasSuffix(w, "vaH") {
		return false
	}
	if lx.isAugmented(w, AnyLength, NoAugment) {
		return false
	}
	// su- and dur- make a noun of any root (3.3.126 īṣadduḥsuṣu khal: duścaram), and so does kvip behind an upasarga of
	// a root in -d, -ś or -j (3.2.61 satsūdviṣa-: pariṣadaḥ, pradiśaḥ).
	if strings.HasPrefix(w, "su") || strings.HasPrefix(w, "du") {
		return false
	}
	var end int
	if w[len(w)-1] == 'o' {
		end = len(w) - 1
	} else {
		end = len(w) - 2
	}
	finalOf := w[end-1]
	if (finalOf == 'd' || finalOf == 'S' || finalOf == 'j') && lx.beginsWithUpasarga(w) {
		return false
	}
	fb := int(w[0])
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if len(w) < len(u)+4 || !strings.HasPrefix(w, u) {
			continue
		}
		if lx.AttestedRank(w[len(u):], scratch) >= 0 {
			return false
		}
		rs := UpaRestores[i]
		for k := 0; k < len(rs); k++ {
			if rs[k] == '+' {
				return false
			}
			var c []byte
			c = append(c, rs[k])
			c = append(c, w[len(u):]...)
			if lx.AttestedRank(string(c), scratch) >= 0 || lx.isAugmented(string(c), AnyLength, NoAugment) {
				return false
			}
		}
	}
	return true
}
