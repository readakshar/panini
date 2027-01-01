// Stems that open compounds without being attested members of the corpus: indeclinables, and stems and participles
// that only the hand-written tables or a root give. The lattice reads them at the cost of an unattested word.

package lexicon

// nānā-vidha, sadā-śiva, mithyā-cāra, svayaṃ-bhū.
var PurvapadaAvyayas = [8]string{"nAnA", "sadA", "miTyA", "svayam", "svayaM", "sAkzAt", "pfTak", "sarvatra"}

// The first and second person before the next member: mad- and tvad- of one (7.2.98 pratyayottarapadayoś ca),
// asmad- and yuṣmad- of several, with the -t that a voiceless letter leaves (mat-para, tvat-prasāda). The stem
// stands for the genitive there (mad-bhakta = mama bhakta), and costs what the corpus says that does.
var PurvapadaPronouns = [8]string{"mad", "mat", "tvad", "tvat", "asmad", "asmat", "yuzmad", "yuzmat"}

var PronounGenitives = [8]string{"mama", "mama", "tava", "tava", "asmAkam", "asmAkam", "yuzmAkam", "yuzmAkam"}

func (lx *Lexicon) pronounStemCost(p string, vedic bool) int {
	if len(p) < 3 || len(p) > 6 || (p[len(p)-1] != 'd' && p[len(p)-1] != 't') {
		return NoCost
	}
	for i := 0; i < len(PurvapadaPronouns); i++ {
		if p == PurvapadaPronouns[i] {
			prior := lx.PadaPrior(PronounGenitives[i], vedic)
			if prior != NoPrior {
				return min(prior, CostClosed)
			} else {
				return CostClosed
			}
		}
	}
	return NoCost
}

// Table entries that are forms, not stems (manaśca, devasya, devena).
var FormEnds = [5]string{"Sca", "ena", "eRa", "Ani", "ezu"}

func (lx *Lexicon) isDisplayMember(l string) bool {
	if len(l) < 4 {
		return false
	}
	if lx.IsClosedClass(l) {
		return isOneOf(l, PurvapadaAvyayas[:])
	}
	c := l[len(l)-1]
	if len(l) < 5 || (c != 'a' && c != 'i' && c != 'u' && c != 'f') || endsWithAny(l, FormEnds[:]) {
		return false
	}
	return lx.IsStem(l) || (endsLikeKrt(l) && lx.isKrtWithUpasarga(l))
}

// Forms of as, bhū, i, yā, dā, sthā, kṛ and vid too short or too common to need the length an open word needs.
var ShortFinite = [25]string{
	"asi", "syAt", "syuH", "santi", "Bavet", "Bavati", "Bavanti", "BaveyuH", "Bavatu", "BUyAt", "aBUt", "BUt", "BUH", "AsIt",
	"yAti", "yAnti", "dadyAt", "tizWet", "tizWati", "kuryAt", "karoti", "vidyAt", "vadet", "labet", "Aha",
}

// The participle that closes a definition as a finite verb would (iti smṛtaḥ): as short, and no finite verb.
var ShortPredicates = [2]string{"smftaH", "smftA"}
