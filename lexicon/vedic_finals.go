// Forms of the Veda whose last letters differ from the classical ones by a rule of the Veda alone (bahulaṃ chandasi).
// The analysis knows the classical form; a Vedic text has beside it, or in place of it, the one that the rule makes. A
// spelling that nothing else reads is read as the classical form that it stands for:
//
//   - a short final vowel lengthened in the verse: ṛci tu-nu-gha-makṣu-taṅ-ku-tra-uruṣyāṇām (6.3.133), dvyaco 'tas
//     tiṅaḥ (6.3.135), nipātasya ca (6.3.136), anyeṣām api dṛśyate (6.3.137): adyā, yenā, cakṛmā, śrudhī, tū;
//   - -ā for the dual -au, and in the plural -āsaḥ for -āḥ and -ebhiḥ for -aiḥ: supāṃ su-luk-pūrvasavarṇa-ā... (7.1.39),
//     āj jaser asuk (7.1.50), bahulaṃ chandasi (7.1.10): mātarā, viśvebhiḥ;
//   - -masi for -maḥ, -tana and -thana for -ta and -tha: idanto masi (7.1.46), tap-tanap-tana-thanāś ca (7.1.45);
//   - gerunds in -tvī and -tvāya: snātvyādayaś ca (7.1.49), ktvo yak (7.1.47);
//   - a vocative in -vaḥ and -maḥ of the stems in -vat, -vas and -mat: matuvaso ru saṃbuddhau chandasi (8.3.1): vajrivaḥ;
//   - a closed-class word that lost its -y or -ḥ before a vowel (8.3.19 lopaḥ śākalyasya): asmā, ta;
//   - -iy- for the -y- of a feminine in -ī, as the Taittirīyas write it: gāyatriyai, rātriyāḥ;
//   - a final -ān, -īn, -ūn before a vowel, whose n leaves a nasal vowel: dīrghād aṭi samānapāde (8.3.9), āto 'ṭi nityam
//     (8.3.3): asmām̐, vidvām̐.
//
// Between vowels the Ṛgveda has ḷ and ḷh for ḍ and ḍh (Ṛk-Prātiśākhya 1.52): iḷā, mīḷhuṣe.
//
// The first letter has rules of its own: after i, u and the like a pada loses the dental it begins with (8.3.105-107
// pūrvapadāt, suñaḥ; 8.4.27 naś ca dhātusthoruṣubhyaḥ): ṣu, ṣma, ṇaḥ. No other word begins with ṣ or ṇ (6.1.64
// dhātvādeḥ ṣaḥ saḥ, 6.1.65 ṇo naḥ) but ṣaṣ and its kin.

package lexicon

import "strings"

const CostVedic = 10 // of a form that only the Veda has, beside the classical one

const CostAugmentHidden = 15 // of ā before an augment, beside the augment alone (lattice/parse.go TWIN_MARGIN)

const TakesWord byte = 1 // a particle or a pronoun

const TakesVerb byte = 2

const TakesNominal byte = 4

type VedicFinal struct {
	Printed   string
	Classical string
	Takes     byte // the kinds of word of which the rule speaks
}

var VedicFinals = [29]VedicFinal{
	{Printed: "A~", Classical: "An", Takes: 5},
	{Printed: "I~", Classical: "In", Takes: 4},
	{Printed: "U~", Classical: "Un", Takes: 4},
	{Printed: "A", Classical: "a", Takes: 3},
	{Printed: "enA", Classical: "ena", Takes: 4},
	{Printed: "eRA", Classical: "eRa", Takes: 4},
	{Printed: "asyA", Classical: "asya", Takes: 4},
	{Printed: "A", Classical: "O", Takes: 5},
	{Printed: "I", Classical: "i", Takes: 2},
	{Printed: "U", Classical: "u", Takes: 3},
	{Printed: "masi", Classical: "maH", Takes: 2},
	{Printed: "tana", Classical: "ta", Takes: 2},
	{Printed: "tana", Classical: "tu", Takes: 2},
	{Printed: "Tana", Classical: "Ta", Takes: 2},
	{Printed: "tvI", Classical: "tvA", Takes: 2},
	{Printed: "tvAya", Classical: "tvA", Takes: 2},
	{Printed: "eBiH", Classical: "EH", Takes: 5},
	{Printed: "eBir", Classical: "EH", Takes: 5},
	{Printed: "AsaH", Classical: "AH", Takes: 4},
	{Printed: "Aso", Classical: "AH", Takes: 4},
	{Printed: "vaH", Classical: "vAn", Takes: 4},
	{Printed: "maH", Classical: "mAn", Takes: 4},
	{Printed: "A", Classical: "E", Takes: 1},
	{Printed: "a", Classical: "e", Takes: 1},
	{Printed: "a", Classical: "aH", Takes: 1},
	{Printed: "iyA", Classical: "yA", Takes: 4},
	{Printed: "iyE", Classical: "yE", Takes: 4},
	{Printed: "iyAH", Classical: "yAH", Takes: 4},
	{Printed: "iyAm", Classical: "yAm", Takes: 4},
}

const VedicLasts = "~~~AAAAAIUiaaaIaHrHoHHAaaAEHm" // the last letter of each `printed`

func takesKind(takes byte, r Reading) bool {
	switch r.Kind {
	case KindParticle, KindPronoun:
		return takes&TakesWord != 0
	case KindVerb:
		return takes&TakesVerb != 0
	case KindNominal:
		return takes&TakesNominal != 0
	default:
		return false
	}
}

// Whether `c` may read as a particle or a pronoun, which takes no analysis to tell: in the spelling it has, or in
// one that _classify_piece tries in its place.
func (lx *Lexicon) mayBeClosed(c string) bool {
	if isCerebralized(c) || innerAnusvara(c) != 0 || hasRetroflexL(c) {
		return true
	}
	return lx.IsClosedClass(c) || lx.IsFreeUpasarga(c) || lx.vedaKind(c) != KindNone || lx.isIndefinite(c) || c == "cana"
}

// The reading of the last piece `p` of a Vedic token, or of the whole of it, as the classical form it stands for, which
// goes to `restored`; no reading when it stands for none. `reach` and `seen`: as for read_final_piece.
func (lx *Lexicon) readVedicFinal(p string, whole bool, reach int, seen Seen, scratch *[]byte, restored *[]byte) Reading {
	best := NoReading()
	last := p[len(p)-1]
	// Inside a token -nnā is the doubled n of a pada and the upasarga ā (8.3.32), and no nā.
	if !whole && len(p) < 3 {
		return best
	}
	var form []byte
	if strings.IndexByte(VedicLasts, last) < 0 {
		return best
	}
	for i := 0; i < len(VedicFinals); i++ {
		if VedicLasts[i] != last {
			continue
		}
		f := VedicFinals[i]
		if len(p) < len(f.Printed)+1 || !strings.HasSuffix(p, f.Printed) {
			continue
		}
		kept := len(p) - len(f.Printed)
		if reach < kept {
			continue
		}
		form = form[:0]
		form = append(form, p[0:kept]...)
		form = append(form, f.Classical...)
		c := string(form)
		if f.Takes == TakesWord && !lx.mayBeClosed(c) {
			continue
		}
		known := seen.Upto(kept)
		var r Reading
		if whole {
			r = lx.classifyPiece(c, true, true, known, scratch)
		} else {
			r = lx.ReadPieceIn(c, true, known, scratch)
		}
		if r.Pada+CostVedic >= best.Pada || !takesKind(f.Takes, r) {
			continue
		}
		var nominal int
		if f.Takes&TakesNominal != 0 {
			nominal = min(r.Nominal+CostVedic, NoCost)
		} else {
			nominal = NoCost
		}
		best = Reading{Pada: r.Pada + CostVedic, Kind: r.Kind, Nominal: nominal, Stem: NoCost, Tier: r.Tier}
		*restored = (*restored)[:0]
		*restored = append(*restored, c...)
	}
	return best
}

// Whether the token `w` begins with the cerebral that a pada has for its dental.
func isCerebralized(w string) bool {
	return len(w) >= 2 && (w[0] == 'z' || w[0] == 'R')
}

// read_final_piece, for a piece that it does not read, of the last word of a Vedic token.
func (lx *Lexicon) ReadVedicFinal(p string, reach int, seen Seen, scratch *[]byte, restored *[]byte) Reading {
	if len(p) < 2 || len(p) > MaxPieceBytes {
		return NoReading()
	}
	return lx.readVedicFinal(p, false, reach, seen, scratch, restored)
}

// Whether `p` is an upasarga that the closed classes do not have as a word, and may stand by itself: dus makes nouns.
func (lx *Lexicon) IsFreeUpasarga(p string) bool {
	return len(p) >= 2 && len(p) <= 5 && lx.IsUpasarga(p) && !lx.IsClosedClass(p) && (p[0] != 'd' || p[1] != 'u')
}

// `w` with the dental that its first letter stands for, and with that of a stop or n after ṣ (8.4.41 ṣṭunā ṣṭuḥ).
func restoreDental(w string, out *[]byte) {
	*out = (*out)[:0]
	*out = append(*out, w...)
	if w[0] == 'R' {
		(*out)[0] = 'n'
		return
	}
	(*out)[0] = 's'
	switch w[1] {
	case 'w':
		(*out)[1] = 't'
	case 'W':
		(*out)[1] = 'T'
	case 'R':
		(*out)[1] = 'n'
	default:
	}
}

// Whether `w` looks like the aorist in -sa- of a root in -a-, which has none (3.1.45 śala igupadhād aniṭaḥ ksaḥ: only
// one with i, u or ṛ before its ś, ṣ or h).
func isFalseKsa(w string) bool {
	ends := [5]string{"akzaH", "akzat", "akzan", "akzam", "akzata"}
	return endsWithAny(w, ends[:])
}

// The reading of the last piece `p` of a Vedic token, which nothing else reads, as a finite verb: the reader of pieces
// asks for the endings that no noun shares (tinanta.go), and leaves out the second persons of the dual and plural and
// the like (pibatam). A verb ends its clause, so that only the end of a token is asked for one; its
// -eva is not the dual (3.4.99 nityaṃ ṅitaḥ) but iva behind -a or -ā (6.1.87 ād guṇaḥ: jāyā iva). It costs what a word
// that the corpus never prints does. `reach` and `seen`: as for read_final_piece.
func (lx *Lexicon) ReadOtherFinite(p string, reach int, seen Seen, scratch *[]byte) Reading {
	r := NoReading()
	if reach < len(p) || len(p) < MinTablePada || len(p) > MaxPieceBytes || lx.IsClosedClass(p) {
		return r
	}
	var form []byte
	form = append(form, p...)
	if p[len(p)-1] == 'M' {
		form[len(p)-1] = 'm'
	}
	if !lx.isSureFiniteIn(string(form), endingLengths(len(p), seen.Finite)) || isFalseKsa(string(form)) || strings.HasSuffix(p, "eva") {
		return r
	}
	r.Kind = KindVerb
	r.Pada = CostUnseen
	if p[0] != 'A' {
		return r
	}
	// Where the past tense has the augment alone, the upasarga ā before it is one part more: yathā + abhavat.
	form[0] = 'a'
	plain := lx.ReadPiece(string(form), true, scratch).Pada
	if plain < NoCost {
		r.Pada = max(plain, CostUnseen) + CostAugmentHidden
	}
	return r
}

func hasRetroflexL(w string) bool {
	for _, c := range []byte(w) {
		if c == 'L' {
			return true
		}
	}
	return false
}

// `w` with ḍ and ḍh for ḷ and ḷh.
func restoreRetroflexStops(w string, out *[]byte) {
	*out = (*out)[:0]
	i := 0
	for i < len(w) {
		if w[i] == 'L' && i+1 < len(w) && w[i+1] == 'h' {
			*out = append(*out, 'Q')
			i += 1
		} else {
			*out = append(*out, func() byte {
				if w[i] == 'L' {
					return 'q'
				} else {
					return w[i]
				}
			}())
		}
		i += 1
	}
}
