// A printed word beside words of the closed classes. A piece of a token needs more letters or better evidence than the
// same letters printed alone (lexicon/reading.go), so that short words do not fit together by chance. Three places in
// a token are no place for chance, and there a piece is the printed word it would be by itself:
//
//   - a noun before the enclitics that end the token (kṛpaḥ ca, heyam iti). ca, vā, tu, hi, eva and their like begin
//     no clause and enter no compound (8.1.18 anudāttaṃ sarvam apādādau, 8.1.24 na ca-vā-hāhaiva-yukte): they lean on
//     a finished word. A verb that only an analysis of root and ending finds is not sure enough (śaknāvaḥ tu);
//   - a verb that ends the token behind a pronoun or indeclinable of at least MinUnseenClosed letters (tvam uttiṣṭha,
//     punar āgamaḥ): no verb is a member of a compound (2.1.4 saha supā), so what stands before it is a pada. It has
//     the length that any noun or verb needs;
//   - eti (iṇ gatau) at the end of the token (siddhim eti), which is too short to stand elsewhere.
//
// The junction must show in a consonant, as only the end of a pada does (8.2.39 jhalāṃ jaśo 'nte, 8.3.15, 8.3.23):
// vowels that coalesce leave open how long they were and where a word ended, and a printed -aiti is as soon a
// misprint of -eti, which is iti. The decoder asks for these readings only where a token has no parse without them, so
// that none that has one is read otherwise.

package lattice

import (
	"slices"
	"strings"

	"github.com/readakshar/panini/lexicon"
)

var enclitics = [9]string{"ca", "vA", "tu", "hi", "eva", "iva", "api", "iti", "cet"}
var encliticPairs = [9]string{"cEva", "cApi", "ceti", "vEva", "vApi", "veti", "tveva", "hyeva", "ityeva"} // in sandhi

const EncliticTails = "ca vA tu hi va pi ti et me te aH mA Gi Di Bi Qi" // their last two letters; hi after a stop (8.4.62)
const MaxEnclitics = 6                                                  // letters of the longest of these, and of what stands in the token for it

func isEnclitic(s string) bool {
	return slices.Contains(enclitics[:], s) || slices.Contains(encliticPairs[:], s)
}

// The enclitic pronouns (8.1.22-23) are spelled as endings are: te 3.4.79, tvā 3.4.21, vaḥ 3.4.78, naḥ 8.2.42 (avyāpannaḥ
// is no avyāpat naḥ). They show a word only behind an indeclinable, which takes no ending.
var pronounEnclitics = [6]string{"me", "te", "vaH", "naH", "tvA", "mA"}

func isEncliticPronoun(s string) bool {
	return slices.Contains(pronounEnclitics[:], s)
}

// Whether junction `j` shows in a consonant that the end of a pada stood there.
func (lat *Lattice) isMarked(j int) bool {
	switch lat.Flat.Rules[j] {
	case "hal-join-split":
		return isVowel(lat.RightAt(j)[0])
	case "visarga", "rutva", "utva-purvarupa", "purvarupa", "ayadi", "jastva", "purvasavarna", "cartva", "scutva", "chatva":
		return true
	case "anunasika", "parasavarna", "rutva-sibilant", "anusvara", "namut":
		return true
	default:
		return false
	}
}

// The reading of `p` as a printed word, when its letters may be one.
func (lat *Lattice) readPrinted(lx *lexicon.Lexicon, p string) lexicon.Reading {
	if lx.WordReach(p) < len(p) {
		return lexicon.NoReading()
	}
	seen := lx.WordSeen()
	return lx.ReadPrinted(p, lat.Vedic, seen, &lat.Scratch)
}

// Whether the token is worth a second pass: enclitics end it behind a word that is read as printed.
func (lat *Lattice) leans(lx *lexicon.Lexicon, w string) bool {
	if len(w) < 4 || !strings.Contains(EncliticTails, w[len(w)-2:]) {
		return false
	}
	reach := lx.TokenReach(w)
	for j := 0; j < len(lat.Next); j++ {
		if len(w)-lat.Next[j] > MaxEnclitics || lat.Shared[j] > reach {
			continue
		}
		r := lat.RightAt(j)
		if r == "hi" && lat.Flat.Rules[j] == "samasa" {
			return true
		}
		if lat.isClosedUp(j, lat.LeftAt(j), r) && lx.IsClosedClass(lat.LeftAt(j)) {
			return true
		}
		if lat.readLeaning(lx, j, lat.LeftAt(j)).Pada < lexicon.NoCost {
			return true
		}
	}
	return false
}

// The reading of `p`, which begins the token and ends at junction `j`, as a printed word, if enclitics are all that
// follows.
func (lat *Lattice) readLeaning(lx *lexicon.Lexicon, j int, p string) lexicon.Reading {
	pronoun := isEncliticPronoun(lat.RightAt(j))
	if (!pronoun && !isEnclitic(lat.RightAt(j))) || !lat.isMarked(j) {
		return lexicon.NoReading()
	}
	r := lat.readPrinted(lx, p)
	if (pronoun && r.Kind != lexicon.KindParticle) || (r.Kind == lexicon.KindVerb && r.Pada >= lexicon.CostUnseen) {
		return lexicon.NoReading()
	}
	return r
}

// Whether the word `p`, read as `rd`, and the enclitic behind it may be written as one word though the two change
// nothing at their junction `j`: tathā hi, and in the printed books of later Sanskrit na ca, na tu, tathā ca. No other
// word ends in -hi but an imperative (3.4.87 ser hy apic ca), and no indeclinable is the stem of one.
func (lat *Lattice) isPlainEnclitic(j int, p string, rd lexicon.Reading) bool {
	if !lat.Leaning || rd.Kind != lexicon.KindParticle {
		return false
	}
	r := lat.RightAt(j)
	if len(p) >= lexicon.MinUnseenClosed && r == "hi" {
		return true
	}
	return lat.isClosedUp(j, p, r)
}

// Whether `r` is ca, tu or vā closed up to the indeclinable `p`, na or a longer one.
func (lat *Lattice) isClosedUp(j int, p, r string) bool {
	if len(r) != 2 || lat.Flat.Rules[j] != "samasa" {
		return false
	}
	return (len(p) >= lexicon.MinUnseenClosed || p == "na") && (r == "ca" || r == "tu" || r == "vA")
}

// Extends to the end of the token `w`, by a verb read as a printed word, the paths that it may end: those that are one
// word of the closed classes, and before eti any whose last junction shows. Whether there is one.
func (lat *Lattice) extendByVerb(lx *lexicon.Lexicon, w string, k int) bool {
	endsInEti := strings.HasSuffix(w, "eti")
	if !lat.ClosedFirst && !endsInEti {
		return false
	}
	found := false
	for j := 0; j < len(lat.Next); j++ {
		hc := headCode(lat.Head[j])
		s0 := state(lat.Next[j], hc, false)
		if lat.Count[s0] == 0 || !lat.isMarked(j) {
			continue
		}
		p := piece(&lat.Piece, headLetter(hc), w, lat.Next[j])
		eti := endsInEti && p == "eti"
		if !eti && (len(p) < lexicon.MinFreePada || len(lat.LeftAt(j)) < lexicon.MinUnseenClosed) {
			continue
		}
		n := int(lat.Count[s0])
		for q := 0; q < n; q++ {
			e := s0*k + q
			if lat.Via[e] != j || !(eti || lat.beginsClosed(j, lat.Kind[e], lat.From[e])) {
				continue
			}
			// The tables list eti as it stands, and as a piece it is read as no more than that.
			cost := lexicon.CostVerb
			if !eti {
				rd := lat.readPrinted(lx, p)
				if rd.Kind != lexicon.KindVerb || rd.Pada == lexicon.NoCost {
					break
				}
				cost = rd.Pada
			}
			lat.keep(k, lat.End(w), lat.Cost[e]+cost, e, ViaEnd, lexicon.KindVerb)
			found = true
		}
	}
	return found
}

// Whether a path that goes on from the kept path `from` through junction `j`, its last piece a word of `kind`, is one
// word of the closed classes at the head of the token.
func (lat *Lattice) beginsClosed(j int, kind byte, from int) bool {
	if kind != lexicon.KindParticle && kind != lexicon.KindPronoun {
		return false
	}
	return lat.Via[from] == ViaStart && len(lat.LeftAt(j)) >= lexicon.MinUnseenClosed && lat.isMarked(j)
}
