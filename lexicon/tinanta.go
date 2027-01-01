// Tiṅanta / kṛdanta analysis against dhātu stem allomorphs (DHATU_STEMS): up to two upasargas
// in their sandhi shapes (pra+īkṣ -> prekṣ, abhi+a -> abhya, sam -> saṃ), the past-tense augment
// a-/ā- (6.4.71-72), tense/voice formants (-sya-, -iṣya-, -aya-, -ya-), personal endings, and
// reduplicated liṭ perfects (6.1.8 liṭi dhātor anabhyāsasya: ja-gām-a, vi-vyādh-a, ba-bhūv-a).

package lexicon

import "strings"

func (lx *Lexicon) isVerbBase(b string) bool {
	return lx.isBaseFor(b, AnyEnding)
}

// A root stem open to the ending groups `needs`, or a root before a tense or voice formant its grade allows.
func (lx *Lexicon) isBaseFor(b string, needs byte) bool {
	if lx.IsRootFor(b, needs) {
		return true
	}
	if needs&Thematic == 0 { // a stem with a formant takes only the endings that begin with a vowel
		return false
	}
	if len(b) < 3 || (b[len(b)-1] != 'y' && b[len(b)-1] != 's' && b[len(b)-1] != 'z') { // every formant ends so
		return false
	}
	for i := 0; i < len(TenseFormants); i++ {
		p := TenseFormants[i]
		// The passive has the vowel of the root long (7.4.25 akṛtsārvadhātukayor dīrghaḥ): stūyate, no *stuyate,
		// but āpnuyāt and kṣiyanti, whose y is another.
		if len(b) > 2 && len(p) == 1 && p[0] == 'y' && (b[len(b)-2] == 'i' || b[len(b)-2] == 'u') && b[len(b)-3] != 'n' && b[len(b)-3] != 'z' {
			continue
		}
		if len(b) >= len(p)+2 && strings.HasSuffix(b, p) && lx.IsRootFor(b[0:len(b)-len(p)], formantNeeds(p)) {
			return true
		}
	}
	return false
}

// Whether the last consonant of `base` cannot stand before the consonant that opens `ending`: no voiced stop before
// t-/th- (8.4.55 khari ca), no dental after ṣ and no retroflex after anything else (8.4.41 ṣṭunā ṣṭuḥ), dh- only
// after the voiced stop it shares (8.2.40 jhaṣas tathor dho 'dhaḥ), and -tha of the second plural after no consonant.
func clashesWithT(base string, ending string) bool {
	if len(ending) == 0 {
		return false
	}
	last := base[len(base)-1]
	switch ending[0] {
	case 't', 'T':
		switch last {
		case 'g', 'G', 'j', 'J', 'd', 'D', 'b', 'B', 'z', 'c', 'C', 'S':
			return true
		default:
			return ending == "Ta" && isSlpCons(last)
		}
	case 'w':
		return last != 'z' && last != 'q'
	default:
		return false
	}
}

// Endings that also follow a tense or voice formant (kāriṣyamāṇa, kriyamāṇa, bhaviṣyat); the rest join the root or
// its causative in -ay- (kārayitvā, but no *gaṇy-ana).
func isParticipleEnding(e string) bool {
	own := [5]string{"mAna", "amAna", "Ana", "at", "ant"}
	return isOneOf(e, own[:])
}

// -na after a long vowel, r, a nasal or a palatal or guttural that was one (lūna, pūrṇa, bhugna, yajña, praśna; 8.2.42-45),
// never after another consonant or a short vowel: no *tṛpna, *sthina.
func takesNa(c byte) bool {
	switch c {
	case 'A', 'I', 'U', 'e', 'r', 'n', 'g', 'j', 'S':
		return true
	default:
		return false
	}
}

// The roots in -ā that lose it before the t- of a suffix with k (7.4.40 dyatisyatimāsthām it ti kiti, 7.4.42 dadhāter hiḥ,
// 7.4.46 do dad ghoḥ, 6.4.66 ghumāsthāgāpājahātisāṃ hali): sthita, hita, datta, mita, gīta; no *sthāta, *dhāta, *dāta.
var ChangedARoots = [6]string{"DA", "dA", "mA", "sTA", "gA", "hA"}

// The stems in a long vowel that no -na follows: krīta, nīta, gṛhīta, bhūta, hūta (8.2.44-45 have it of lī, dī, pī, kṣi and their like).
var NoNaRoots = [7]string{"krI", "nI", "gfhI", "BI", "prI", "BU", "hU"}

// Whether the suffix `e` finds the root stem `b` in another grade than it asks for.
func changesBefore(b string, e string) bool {
	if e == "na" {
		return isOneOf(b, NoNaRoots[:])
	}
	weak := e[0] == 't' && len(e) > 1 && (e[1] == 'a' || e[1] == 'i' || (e[1] == 'v' && e[2] == 'A')) && !strings.HasPrefix(e, "tavy")
	return weak && isOneOf(b, ChangedARoots[:])
}

func (lx *Lexicon) isKrtBase(b string, e string) bool {
	if e == "na" && !takesNa(b[len(b)-1]) {
		return false
	}
	if e == "tya" && !isSlpShortVowel(b[len(b)-1]) { // kft-ya, no *yat-tya (6.1.71)
		return false
	}
	if changesBefore(b, e) {
		return false
	}
	needs := krtNeeds(e)
	if isParticipleEnding(e) {
		return lx.isBaseFor(b, needs)
	}
	// The passive stem takes no kṛt but the participles: ucyate, never *ucyana.
	if len(b) > 2 && b[len(b)-1] == 'y' && isSlpCons(b[len(b)-2]) {
		return false
	}
	if lx.IsRootFor(b, needs) {
		return true
	}
	return len(b) >= 4 && strings.HasSuffix(b, "ay") && lx.IsRootFor(b[0:len(b)-2], Causative)
}

func reduplicantOf(c byte) byte {
	switch c {
	case 'k', 'K', 'c', 'C':
		return 'c'
	case 'g', 'G', 'h', 'j', 'J':
		return 'j'
	case 'w', 'W':
		return 'w'
	case 'q', 'Q':
		return 'q'
	case 't', 'T':
		return 't'
	case 'd', 'D':
		return 'd'
	case 'p', 'P':
		return 'p'
	case 'b', 'B':
		return 'b'
	case 'n', 'm', 'y', 'r', 'l', 'v', 'S', 'z', 's':
		return c
	default:
		return 0
	}
}

// Root candidates hidden under the strong/vṛddhi grades of a perfect stem (gām -> gam, bhūv -> bhū).
func (lx *Lexicon) isDegradedRoot(s string) bool {
	if len(s) >= 2 && lx.IsDhatu(s) {
		return true
	}
	var c []byte
	for k := 0; k < len(s); k++ {
		if s[k] == 'A' {
			c = c[:0]
			c = append(c, s[0:k]...)
			c = append(c, 'a')
			c = append(c, s[k+1:]...)
			if lx.IsDhatu(string(c)) {
				return true
			}
			break
		}
	}
	finals := [8]string{"Ay", "Av", "Uv", "ar", "Ar", "ay", "av", "uv"}
	roots := [8]string{"i", "u", "U", "f", "f", "I", "u", "U"}
	for i := 0; i < len(finals); i++ {
		if len(s) > len(finals[i]) && strings.HasSuffix(s, finals[i]) {
			c = c[:0]
			c = append(c, s[0:len(s)-len(finals[i])]...)
			c = append(c, roots[i]...)
			if len(c) >= 2 && lx.IsDhatu(string(c)) {
				return true
			}
		}
	}
	// guṇa vowel before a final consonant: bed -> bid, roh -> ruh
	if len(s) >= 3 && (s[len(s)-2] == 'e' || s[len(s)-2] == 'o') {
		c = c[:0]
		c = append(c, s[0:len(s)-2]...)
		c = append(c, func() byte {
			if s[len(s)-2] == 'e' {
				return 'i'
			} else {
				return 'u'
			}
		}())
		c = append(c, s[len(s)-1])
		if lx.IsDhatu(string(c)) {
			return true
		}
	}
	return false
}

func (lx *Lexicon) isPerfect(w string, sure bool) bool {
	// A perfect starts with its reduplicant syllable: an unaspirated consonant + a/i/u/ā.
	if len(w) < 5 || reduplicantOf(w[0]) != w[0] {
		return false
	}
	if w[1] != 'a' && w[1] != 'i' && w[1] != 'u' && w[1] != 'A' {
		return false
	}
	// The letter it repeats is the third, or the fourth after s.
	sibilant := w[2] == 's' || w[2] == 'S'
	if reduplicantOf(w[2]) != w[0] && !(sibilant && reduplicantOf(w[3]) == w[0]) {
		return false
	}
	for i := 0; i < len(PerfEnds); i++ {
		e := PerfEnds[i]
		if len(w) < len(e)+4 || !strings.HasSuffix(w, e) {
			continue
		}
		b := w[0 : len(w)-len(e)]
		rv := b[1]
		if rv != 'a' && rv != 'i' && rv != 'u' && rv != 'A' {
			continue
		}
		s := b[2:]
		f := s[0]
		if (f == 's' || f == 'S') && len(s) > 1 && reduplicantOf(s[1]) != 0 && s[1] != 'n' && s[1] != 'm' && s[1] != 'y' && s[1] != 'r' && s[1] != 'l' && s[1] != 'v' {
			f = s[1] // s + stop reduplicates the stop: ta-sthau
		}
		r := reduplicantOf(f)
		if r == 0 || r != b[0] || (sure && !reduplicantFits(rv, s)) {
			continue
		}
		if lx.isDegradedRoot(s) {
			return true
		}
	}
	return false
}

const AnyLength uint64 = 0xFFFFFFFFFFFFFFFF // of a personal ending: nothing is known of where the stems stop

const MaxGatedEnding = 15 // the lengths of an ending that a caller may rule out

// Finite verb (no upasarga): irregular form, stem + ending, or perfect. `ends`: bit per length of a personal ending
// that may leave a verbal stem before it; a caller that has walked the word knows the others leave none.
func (lx *Lexicon) isFinite(w string, ends uint64) bool {
	if lx.VerbForms.Has(w) {
		return true
	}
	if len(w) < 3 {
		return false
	}
	from, to := lx.Tin.Range(w)
	var last int
	if lx.mayStartRoot(w) {
		last = to
	} else {
		last = from
	}
	for k := from; k < last; k++ {
		e := TinEnds[lx.Tin.Ids[k]]
		if (ends>>(uint64(len(e))))&1 == 0 {
			continue
		}
		if len(w) >= len(e)+2 && endsAs(w, e) && !clashesWithT(w[0:len(w)-len(e)], e) && lx.isBaseFor(w[0:len(w)-len(e)], finiteNeeds(e)) {
			return true
		}
	}
	return lx.isPerfect(w, false) || isClass9Form(w) || lx.isPeriphrasticFuture(w)
}

func (lx *Lexicon) isKrt(s string) bool {
	return len(s) >= 3 && !lacksKrtNatva(s) && lx.isPlainKrt(s)
}

// The same of a word with the n of its suffix as it was before 8.4.2.
func (lx *Lexicon) isPlainKrt(s string) bool {
	// One -y- after a consonant (8.4.64 halo yamāṃ yami lopaḥ): āścaryya is the doubled print of āścarya.
	if len(s) > 5 && s[len(s)-2] == 'y' && s[len(s)-3] == 'y' && isSlpCons(s[len(s)-4]) {
		return false
	}
	from, to := lx.Krt.Range(s)
	var last int
	if lx.mayStartRoot(s) {
		last = to
	} else {
		last = from
	}
	for k := from; k < last; k++ {
		e := KrtEnds[lx.Krt.Ids[k]]
		if len(s) >= len(e)+2 && endsAs(s, e) && !clashesWithT(s[0:len(s)-len(e)], e) && lx.isKrtBase(s[0:len(s)-len(e)], e) {
			return true
		}
	}
	if lx.Nizwa.Has(s) {
		return true
	}
	var plain []byte
	if undoKrtNatva(s, &plain) {
		return lx.isPlainKrt(string(plain))
	}
	// Gerundive of a root in -ā (6.4.65 īd yati): deya, peya, jñeya.
	if len(s) >= 4 && strings.HasSuffix(s, "eya") {
		var root []byte
		root = append(root, s[0:len(s)-3]...)
		root = append(root, 'A')
		return lx.IsDhatu(string(root))
	}
	return false
}

// Augmented past forms: a-bhavat, ā-sīt (from as), ai-cchat (from iṣ). `ends`: as for _is_finite. `sure`: NO_AUGMENT
// for any ending, else only with an ending that the past has behind such an augment (tinanta_sure.go).
func (lx *Lexicon) isAugmented(w string, ends uint64, sure byte) bool {
	if len(w) < 4 {
		return false
	}
	var c []byte
	f := w[0]
	if f == 'a' {
		if sure != NoAugment {
			return lx.hasSureEnding(w[1:], sure, ends)
		} else {
			return lx.isFinite(w[1:], ends)
		}
	}
	var alts string
	if f == 'A' {
		alts = "aA"
	} else if f == 'E' {
		alts = "iIe"
	} else if f == 'O' {
		alts = "uUo"
	} else {
		alts = ""
	}
	for k := 0; k < len(alts); k++ {
		c = c[:0]
		c = append(c, alts[k])
		c = append(c, w[1:]...)
		if sure != NoAugment {
			if lx.hasSureEnding(string(c), HiddenAugment, ends) {
				return true
			}
		} else if lx.isFinite(string(c), ends) {
			return true
		}
	}
	return false
}

// Endings of the present, imperative, optative and future, which follow no augment (6.4.71 luṅlaṅlṛṅkṣv aḍ udāttaḥ).
var UnaugmentedEnds = [17]string{
	"mi", "asi", "Asi", "ati", "Ati", "anti", "Anti", "yate", "ante", "atu", "antu", "mahe", "et", "eta", "Ita", "yAt", "eyuH",
}

// What stands for an upasarga in a- at the head of a verb: adhyāsyanti, adhīyīta.
var AUpasargas = [12]string{"apa", "api", "ava", "anu", "anv", "aBi", "aBy", "aBI", "aDy", "aDI", "aty", "atI"}

// `w` reads as a verb only with the augment on a form that takes none: *a-gamyate, *a-dadyāt, *a-jagāma. What opens
// with an upasarga is left alone.
func (lx *Lexicon) IsMisaugmented(w string) bool {
	// an- before a vowel is the negative: anṛta- is no a-nṛt-.
	if len(w) < 5 || w[0] != 'a' || !isSlpCons(w[1]) || (w[1] == 'n' && isSlpVowel(w[2])) || lx.isFinite(w, AnyLength) || lx.IsSubantaForm(w) {
		return false
	}
	for i := 0; i < len(AUpasargas); i++ {
		if strings.HasPrefix(w, AUpasargas[i]) {
			return false
		}
	}
	verb := w[1:]
	if strings.HasSuffix(verb, "nIta") || strings.HasSuffix(verb, "RIta") { // avṛṇīta, class 9
		return false
	}
	if (w[len(w)-1] == 'a' || w[len(w)-1] == 'e') && lx.isPerfect(verb, false) {
		return true
	}
	return endsWithAny(verb, UnaugmentedEnds[:]) && lx.isFinite(verb, AnyLength)
}

// What _strip_upasargas looks for under the upasargas: a kṛt stem, a finite verb, either, or a finite verb that is
// one for certain (tinanta_sure.go): any, one whose first letter the long vowel of an upasarga hid, or only the
// imperative in -a.
const WantAny byte = 0

const WantKrt byte = 1

const WantFinite byte = 2

const WantSure byte = 3

const WantSureHidden byte = 4

const WantSureBare byte = 5

const WantLyap byte = 6 // the gerund in -ya (lyap.go)

// Strips up to `depth` upasargas (with their sandhi variants) and tests the remainder as `want` says. `ends`: as
// for _is_finite, of the word that all the remainders end as.
func (lx *Lexicon) stripUpasargas(w string, depth int, want byte, ends uint64) bool {
	if want == WantLyap {
		if lx.Lyap.Has(w) {
			return true
		}
	} else if want == WantSureBare {
		if lx.joinsAsVerb(w, "a", NoAugment, 0) {
			return true
		}
	} else if want >= WantSure {
		if lx.isSureFinite(w, want == WantSureHidden, ends) {
			return true
		}
	} else {
		if want != WantKrt && (lx.isFinite(w, ends) || lx.isAugmented(w, ends, NoAugment)) {
			return true
		}
		if want != WantFinite && lx.isKrt(w) {
			return true
		}
	}
	if depth == 0 || len(w) < 2 {
		return false
	}
	// An upasarga begins with the first two letters of `w`, or none does.
	fb := int(w[0])
	if (lx.UpaSecond[fb]>>(uint64(bits6(w[1]))))&1 == 0 {
		return false
	}
	var c []byte
	for i := lx.UpaLo[fb]; i < lx.UpaHi[fb]; i++ {
		u := UpaSurfaces[i]
		if (len(u) > 1 && u[1] != w[1]) || len(w) < len(u)+2 || !strings.HasPrefix(w, u) || !upasargaJoins(u, w[len(u):]) {
			continue
		}
		if want >= WantSure && isNominalPrefix(u) {
			continue
		}
		rest := w[len(u):]
		if u == "un" && rest[0] != 'n' && rest[0] != 'm' { // vicCidya, pracCanna: ch is doubled after a vowel (6.1.73 che ca).
			continue
		}
		if len(rest) > 3 && rest[0] == 'c' && rest[1] == 'C' && isSlpVowel(u[len(u)-1]) {
			rest = rest[1:]
		}
		// ud-Dfta of hf, uc-Crita of Sri: the root's first consonant after ud (8.4.62 jhayo ho 'nyatarasyām, 8.4.63).
		var changed byte
		if rest[0] == 'D' && u[len(u)-1] == 'd' {
			changed = 'h'
		} else if rest[0] == 'C' && u[len(u)-1] == 'c' {
			changed = 'S'
		} else {
			changed = 0
		}
		if changed != 0 {
			c = c[:0]
			c = append(c, changed)
			c = append(c, rest[1:]...)
			if lx.stripUpasargas(string(c), 0, want, ends) {
				return true
			}
		}
		// abhi-ṣicya of sic, pra-ṇamati of nam, praṇi-patya (satva.go).
		if (rest[0] == 'z' || rest[0] == 'R' || rest[0] == 'a') && undoUpasargaChange(u, rest, &c) {
			if lx.stripUpasargas(string(c), func() int {
				if rest[0] == 'R' {
					return depth - 1
				} else {
					return 0
				}
			}(), want, ends) {
				return true
			}
		}
		rs := UpaRestores[i]
		if len(rs) == 0 || isYanSurface(u) {
			// vyA-jahAra, praty-agacCat: the vowel after a yaṇ-changed upasarga is still written.
			if lx.stripUpasargas(rest, depth-1, want, ends) {
				return true
			}
		} else if rs[0] == '+' {
			if want >= WantSure {
				if want < WantSureBare && lx.hasSureEnding(rest, HiddenAugment, ends) {
					return true
				}
			} else if want != WantKrt && lx.isFinite(rest, ends) {
				return true
			}
		} else {
			for k := 0; k < len(rs); k++ {
				c = c[:0]
				c = append(c, rs[k])
				c = append(c, rest...)
				// A restored root vowel ends the prefix chain unless it is the upasarga ā itself.
				var d int
				if rs[k] == 'A' {
					d = depth - 1
				} else {
					d = 0
				}
				var under byte
				if want != WantSure && want != WantSureHidden {
					under = want
				} else if rs[k] == 'a' {
					under = WantSureHidden
				} else {
					under = WantSure
				}
				if lx.stripUpasargas(string(c), d, under, ends) {
					return true
				}
			}
		}
	}
	return false
}

func (lx *Lexicon) isKrtWithUpasarga(s string) bool {
	return !lacksUpasargaNatva(s) && lx.stripUpasargas(s, 2, WantKrt, AnyLength)
}

// True if `w` is a finite verb, gerund/infinitive, or bare kṛt form of a known dhātu.
func (lx *Lexicon) IsTinantaForm(w string) bool {
	if len(w) < 3 {
		return false
	}
	return lx.stripUpasargas(w, 2, WantAny, AnyLength)
}

// A finite verb under its upasargas and augment, without the participles and gerunds is_tinanta_form also takes.
func (lx *Lexicon) IsFiniteForm(w string) bool {
	return len(w) >= 3 && (lx.VerbForms.Has(w) || lx.stripUpasargas(w, 2, WantFinite, AnyLength))
}
