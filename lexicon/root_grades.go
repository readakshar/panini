// Which endings the grade of a root stem takes. The Dhātupāṭha tables list each root in several grades (duṣ, doṣ,
// dūṣ), and a stem is a verb only together with an ending of its own grade: dūṣ- has dūṣayati and dūṣita but no
// *dūṣṭa, tras- has trasati but no *trāsti.

package lexicon

import "strings"

const Thematic byte = 1 // personal endings and participles that begin with a vowel: gad-ati, tud-ant

const Athematic byte = 2 // personal endings that begin with a consonant: cino-ti, stO-ti

const Passive byte = 4 // -ya- of the passive and class 4, gerundive and gerund in -ya

const Kit byte = 8 // suffixes that leave the root weak, joined directly: -ta, -tvā, -ti

const Tum byte = 16 // suffixes that strengthen it, joined directly: -tum, -tavya, -tṛ, -sya-

const It byte = 32 // the same two groups with the augment i: -ita, -itvā, -itum, -iṣya-

const Ana byte = 64 // -ana, -anīya, -aka, -in

const Causative byte = 128 // -ay-

const AnyEnding byte = 255

const NoEnding byte = 0

const ThematicRoot byte = 255 ^ 2 // vad, boD: every group but the consonant endings

const CausativeStem byte = 1 | 4 | 16 | 32 // cintay: cintay-ati, cintay-itum

const PerfectStem byte = 1 // cakr

const SetRoot byte = 1 | 4 | 32 | 64 | 128 // one grade throughout, with the augment i: gad, gada-ti, gad-ita

const WeakRoot byte = 1 | 4 | 8 | 32 // tud, dviṣ, luB

const Class6Root byte = 1 | 4 | 8 | 32 | 64 // sPur: sphuraṇa beside sphurati

const GunaRoot byte = 4 | 16 | 32 | 64 | 128 // dvez, tod

const VrddhiRoot byte = 4 | 32 | 64 | 128 // trAs, dUz: the causative and its derivatives

const AthematicStem byte = 2 // cino, vinak

const PresentStem byte = 1 | 4 // smay, dIvy, viYc

const DerivedStem byte = 1 | 4 | 32 | 64 // desideratives (3.1.7): mumukz-ate, mumukz-ita

const NamaStem byte = 1 | 32 // denominatives in -ya (3.1.8-19): namasy-ati, namasy-ita

// The groups of which one must be open to a personal ending.
func finiteNeeds(e string) byte {
	if len(e) == 0 {
		return AnyEnding
	}
	switch e[0] {
	case 'a', 'e', 'o':
		return Thematic
	// -āte, -āna, -īta follow every kind of present stem.
	case 'A', 'I', 'i', 'u':
		return Thematic | Athematic
	case 'y':
		if e == "yAt" || e == "yAm" || e == "yuH" || e == "yAH" {
			return Athematic | Passive
		} else {
			return Passive
		}
	case 's':
		if strings.HasPrefix(e, "sya") {
			return Tum
		} else {
			return Athematic
		}
	default:
		return Athematic
	}
}

// The same for a kṛt suffix.
func krtNeeds(e string) byte {
	switch e[0] {
	case 'i':
		if strings.HasPrefix(e, "in") {
			return Ana
		} else {
			return It
		}
	case 'a':
		if strings.HasPrefix(e, "ana") || strings.HasPrefix(e, "anI") || strings.HasPrefix(e, "aka") {
			return Ana
		} else {
			return Thematic
		}
	case 'A':
		return Thematic | Athematic
	case 'm':
		return Thematic
	case 'y':
		return Passive
	case 'v':
		return Kit | Athematic
	case 't', 'w':
		if len(e) > 1 && e[1] == 'y' {
			return Passive
		}
		strong := len(e) > 1 && (e[1] == 'u' || e[1] == 'f' || (strings.HasSuffix(e, "vya") || strings.HasSuffix(e, "vyam")))
		if strong {
			return Tum
		} else {
			return Kit
		}
	case 'D':
		if len(e) > 1 && e[1] == 'u' {
			return Tum
		} else {
			return Kit
		}
	default:
		return Kit
	}
}

func formantNeeds(p string) byte {
	switch p {
	case "ayizy", "ay":
		return Causative
	case "izy", "iz":
		return It
	case "zy", "sy", "s":
		return Tum
	case "y":
		return Passive
	default:
		return Thematic
	}
}

// Adds root stems that take the endings of `takes`; a stem listed twice takes those of both lists.
func addRoots(lx *Lexicon, tbl []string, takes byte) {
	if len(lx.RootPrefix) == 0 {
		lx.RootPrefix = resize(lx.RootPrefix, 4096, 0)
	}
	for i := 0; i < len(tbl); i++ {
		id := lx.Dhatus.AddSeeded(tbl[i], 0)
		if id == len(lx.DhatuTakes) {
			lx.DhatuTakes = append(lx.DhatuTakes, 0)
		}
		lx.DhatuTakes[id] = lx.DhatuTakes[id] | takes
		r := tbl[i]
		if len(r) < 2 {
			continue
		}
		at := bits6(r[0])*64 + bits6(r[1])
		// After a root of two letters the third is any ending's.
		lx.RootPrefix[at] = lx.RootPrefix[at] | (func() uint64 {
			if len(r) == 2 {
				return ^(uint64(0))
			} else {
				return (uint64(1)) << (uint64(r[2] & 63))
			}
		}())
	}
}

// False only when no root stem, and nothing formed from one by an ending alone, begins like `w`, of three letters or more.
func (lx *Lexicon) mayStartRoot(w string) bool {
	return (lx.RootPrefix[bits6(w[0])*64+bits6(w[1])]>>(uint64(w[2]&63)))&1 == 1
}

// Whether `w` is a root stem open to one of the ending groups in `needs`.
func (lx *Lexicon) IsRootFor(w string, needs byte) bool {
	if len(w) < 2 || !lx.Dhatus.HasShape(len(w), w[0], w[len(w)-1]) {
		return false
	}
	id := lx.Dhatus.Find(w)
	return id >= 0 && lx.DhatuTakes[id]&needs != 0
}
