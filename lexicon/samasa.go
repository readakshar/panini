// Samāsa members: the stems that stand inside a compound and the declined member that closes it
// (kāntā-viraha-guruṇā, svādhikāra-pramattaḥ). The search over a token is the sandhi lattice (../lattice).

package lexicon

import "strings"

var AdiForms = [27]string{
	"AdayaH", "Adayo", "AdIn", "AdiBiH", "AdiByaH", "AdInAm", "AdInAM", "Adizu", "Adim", "AdiM", "AdiH",
	"Adi", "AdO", "AdIni", "Adikam", "AdikaM", "Adike", "AdikA", "AdikaH", "Adikezu", "AdyE", "AdyEH", "AdyAH", "AdinA", "AdeH", "Ader", "AdayaS",
}

// Ranks of a last member known without a corpus stem; a corpus stem's rank is its place in the
// frequency-ordered table.
const RankCoreStem = 1000000

const RankKrt = 2000000

// A non-final member as it stands before the next one: the bare stem; an n-stem without its n
// (rājan -> rāja-, hastin -> hasti-, 8.2.7 nalopaḥ prātipadikāntasya); an s-stem as -aḥ/-o or -iḥ/-uḥ;
// a d-stem in pausa -t; mahat as mahā- (6.3.46).
func (lx *Lexicon) isInnerMember(l string, scratch *[]byte) bool {
	if len(l) < 4 {
		return l == "SrI"
	}
	if lx.IsMemberStem(l) || l == "mahA" {
		return true
	}
	if l == "maha" { // only mahā- (6.3.46)
		return false
	}
	head := l[0 : len(l)-1]
	*scratch = (*scratch)[:0]
	switch l[len(l)-1] {
	case 'a', 'i':
		*scratch = append(*scratch, l...)
		*scratch = append(*scratch, 'n')
	case 'o':
		*scratch = append(*scratch, head...)
		*scratch = append(*scratch, "as"...)
	case 'H':
		*scratch = append(*scratch, head...)
		*scratch = append(*scratch, 's')
	case 't':
		*scratch = append(*scratch, head...)
		*scratch = append(*scratch, 'd')
	default:
		return false
	}
	return lx.IsMemberStem(string((*scratch)))
}

func (lx *Lexicon) IsCompoundMember(w string, scratch *[]byte) bool {
	return lx.isInnerMember(w, scratch)
}

// The last member carries the case ending: a declined nominal or participle of 4+ letters. Returns
// its rank (lower is more frequent), or -1. `core` also admits the core stem table.
func (lx *Lexicon) finalMemberRank(r string, core bool, scratch *[]byte) int {
	if len(r) < 4 || HasHiatus(r) {
		return -1
	}
	stem := lx.AttestedRank(r, scratch)
	if stem >= 0 {
		return stem
	}
	degree := degreeSuffix(r)
	if degree == 0 {
		return -1
	}
	if core && len(r) >= MinOpenClass && lx.IsSubantaForm(r) {
		return RankCoreStem
	}
	// A long form listed in the core table as it stands (vīrudhaḥ).
	if len(r) >= 6 {
		if lx.Known.Has(r) {
			return RankCoreStem
		}
	}
	if lx.declinesFrom(r, true, false, NoStops, scratch) >= 0 {
		return RankKrt
	}
	return -1
}

// Index of a final -ādi form after a compound member (surādayaḥ, yajñotsavādikam), or -1.
func AdiTail(w string) int {
	for i := 0; i < len(AdiForms); i++ {
		e := AdiForms[i]
		if len(w) >= len(e)+3 && strings.HasSuffix(w, e) {
			return len(w) - len(e)
		}
	}
	return -1
}

// viṣādibhiḥ, pramādinām: the possessive -in of a noun in -āda (5.2.115 ata iniṭhanau), not X + ādi.
func (lx *Lexicon) IsAdinForm(w string) bool {
	k := AdiTail(w)
	if k < 0 {
		return false
	}
	var noun []byte
	noun = append(noun, w[0:k]...)
	noun = append(noun, "Ada"...)
	n := string(noun)
	return lx.IsCorpusStem(n) || lx.IsStem(n)
}

// `w` declines (SUP_ENDS) from a stem of the attested table (returning its rank), or, with `krt`, from
// a participle/gerundive of a known dhātu (returning 0); -1 if it does not. The entry of SUP_ENDS it declined by
// goes to lx.form_end, and whether its stem is the participle of a verb spelled so to lx.form_kin. With `verbal`,
// `w` is a verb, and no form of such a stem (_is_verb_kin). `stops`: where a walk has seen the stems stop that the
// caller asks about (Seen); an ending that begins elsewhere stands behind none.
func (lx *Lexicon) declinesFrom(w string, krt bool, verbal bool, stops uint64, scratch *[]byte) int {
	lx.FormKin = false
	if len(w) < 4 || (!krt && !lx.mayStartStem(w)) {
		return -1
	}
	best := -1
	from, to := lx.Sup.Range(w)
	for k := from; k < to; k++ {
		i := lx.Sup.Ids[k]
		e := SupEnds[i]
		fin := SupFinals[i]
		if len(w) < len(e)+2 || !stopsAt(stops, len(w)-len(e)) || !endsAs(w, e) || (len(fin) == 2 && fin[0] == '*') {
			continue
		}
		if len(fin) == 0 && !bareEndingFits(w[len(w)-len(e)-1], e) {
			continue
		}
		if krt {
			n := len(w) - len(e)
			var b byte
			if len(fin) > 0 {
				b = fin[len(fin)-1]
			} else {
				b = w[n-1]
			}
			var a byte
			if len(fin) > 1 {
				a = fin[len(fin)-2]
			} else if len(fin) == 1 {
				a = w[n-1]
			} else {
				a = w[n-2]
			}
			if !isKrtFinal(a, b) && !declinesAgent(a, b, e) {
				continue
			}
		} else if !lx.Samasa.HasShape(len(w)-len(e)+len(fin), w[0], func() byte {
			if len(fin) > 0 {
				return fin[len(fin)-1]
			} else {
				return w[len(w)-len(e)-1]
			}
		}()) {
			continue
		}
		if !natvaHolds(w, e) {
			continue
		}
		*scratch = (*scratch)[:0]
		*scratch = append(*scratch, w[0:len(w)-len(e)]...)
		*scratch = append(*scratch, fin...)
		s := string((*scratch))
		if verbal && isVerbKin(s) {
			continue
		}
		if !lx.numHolds(w, e, fin) && !lx.IsAttested(w, false) {
			continue
		}
		if krt {
			if len(s) >= 4 && lx.isKrtWithUpasarga(s) {
				lx.FormEnd = i
				return 0
			}
		} else {
			r := lx.Samasa.Find(s)
			if r >= 0 && (best < 0 || r < best) {
				best = r
				lx.FormEnd = i
				lx.FormKin = isVerbKin(s)
			}
		}
	}
	return best
}

// Rank of the most frequent attested stem `w` is a form of, or -1.
func (lx *Lexicon) AttestedRank(w string, scratch *[]byte) int {
	if !lx.mayStartStem(w) {
		return -1
	}
	bare := lx.StemRank(w)
	if bare >= 0 {
		return bare
	}
	declined := lx.declinesFrom(w, false, false, NoStops, scratch)
	if declined >= 0 || len(w) < 8 {
		return declined
	}
	// puṇyatamam, vātatamāḥ
	degree := degreeSuffix(w)
	if degree >= 4 && lx.IsMemberStem(w[0:degree]) {
		return lx.StemRank(w[0:degree])
	} else {
		return -1
	}
}

// `w` is a declined form of an attested corpus stem.
func (lx *Lexicon) IsAttestedForm(w string) bool {
	var scratch []byte
	return lx.AttestedRank(w, &scratch) >= 0
}

// `w` is a form of a corpus stem, or of a core-table stem of four letters or more.
func (lx *Lexicon) HasLongStem(w string) bool {
	if lx.IsAttestedForm(w) {
		return true
	}
	var stem []byte
	from, to := lx.Sup.Range(w)
	for k := from; k < to; k++ {
		i := lx.Sup.Ids[k]
		e := SupEnds[i]
		fin := SupFinals[i]
		if len(w) < len(e)+2 || !endsAs(w, e) || !natvaHolds(w, e) || (len(fin) == 2 && fin[0] == '*') {
			continue
		}
		if len(fin) == 0 && !bareEndingFits(w[len(w)-len(e)-1], e) {
			continue
		}
		stem = stem[:0]
		stem = append(stem, w[0:len(w)-len(e)]...)
		stem = append(stem, fin...)
		if len(stem) >= 4 && lx.IsStem(string(stem)) {
			return true
		}
	}
	return false
}

func (lx *Lexicon) IsDeclinedKrt(w string) bool {
	var scratch []byte
	return lx.declinesFrom(w, true, false, NoStops, &scratch) >= 0
}

// Declined -tama/-tara (5.3.55 atiśāyane tamabiṣṭhanau, 5.3.57), without the neuter tamas.
var DegreeEnds = [12]string{"o", "AH", "AM", "Am", "An", "ena", "Aya", "asya", "e", "O", "ezu", "A"}

// Where the superlative or comparative suffix of `r` begins (priya|tamam, vāta|tamāḥ), or -1.
func degreeSuffix(r string) int {
	k := len(r) - 4
	for k >= 0 && k >= len(r)-7 {
		if r[k] == 't' && r[k+1] == 'a' && (r[k+2] == 'm' || r[k+2] == 'r') {
			// -ḥ and -m follow the stem's -a, every other ending replaces it.
			tail := r[k+3:]
			bare := len(tail) == 2 && tail[0] == 'a' && (tail[1] == 'H' || tail[1] == 'M' || tail[1] == 'm')
			if bare || (len(tail) > 0 && isOneOf(tail, DegreeEnds[:])) {
				return k
			}
		}
		k -= 1
	}
	return -1
}

// Forms of -mat and -vat that no other stem has (5.2.94 tad asyāsty asminn iti matup).
var MatupForms = [14]string{"mAn", "vAn", "matAm", "matAM", "vatAm", "vatAM", "mantaH", "manto", "vantaH", "vanto", "mantam", "mantaM", "vantam", "vantaM"}

// Whether `r` after a stem is a taddhita suffix and no member of a compound: the degree suffixes (guhya-tamam is
// no guhya + tamas), -mat and -vat, and the plural of denominative -yu (devayavaḥ; 3.2.170). The stem and the
// suffix are one word.
func IsSuffixForm(r string) bool {
	return r == "yavaH" || r == "yavo" || degreeSuffix(r) == 0 || isOneOf(r, MatupForms[:])
}
