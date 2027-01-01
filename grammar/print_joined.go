// Padas a printer set as one word without their sandhi: a fault of spacing, not of the language.

package grammar

import (
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

const MinJoined = 3 // letters of a part; shorter ones verify by chance

// Whether `slp` is a word, or two known words in sandhi (sac-cit, evātra).
func isKnownPart(lx *lexicon.Lexicon, slp string, cfg *CompilerConfig, ws *WordScratch) bool {
	if len(slp) < MinJoined {
		return false
	}
	if IsWordVerified(lx, slp, false, cfg, &ws.Lat, &ws.Regular) {
		return true
	}
	if len(slp) > lexicon.MaxSegmentBytes || lexicon.HasHiatus(slp) {
		return false
	}
	ws.Lat.Load(slp)
	for i := 0; i < ws.Lat.Flat.Count(); i++ {
		l := ws.Lat.LeftAt(i)
		r := ws.Lat.RightAt(i)
		if len(l) >= MinJoined && len(r) >= MinJoined && lx.IsKnownWord(l) && lx.IsKnownWord(r) {
			return true
		}
	}
	return false
}

// Vowels that stay apart between two padas: after a visarga or -e lost before another vowel (ata eva, 8.3.17,
// 8.3.19) and after a dual in -ī, -ū, -e (1.1.11). `seq[p]` and `seq[p + 1]` are the two vowels.
func isJoinedHiatus(lx *lexicon.Lexicon, seq []phonetics.Phoneme, p int, cfg *CompilerConfig, ws *WordScratch) bool {
	switch seq[p].V {
	case phonetics.VarnaA:
		if seq[p+1].V == phonetics.VarnaA {
			return false // -aḥ + a- is -o '-
		}
	case phonetics.VarnaAa, phonetics.VarnaIi, phonetics.VarnaUu, phonetics.VarnaE:
	default:
		return false
	}
	// An avagraha is a printed boundary: the pada before the hiatus begins there.
	from := 0
	for i := 0; i < p; i++ {
		if seq[i].V == phonetics.VarnaAvagraha {
			from = i
		}
	}
	var left, right []byte
	phonetics.EncodeSLP1(seq[from:p+1], &left)
	phonetics.EncodeSLP1(seq[p+1:], &right)
	if left[0] == '\'' {
		left[0] = 'a'
	}
	l := string(left)
	if len(l) < MinJoined || !isKnownPart(lx, string(right), cfg, ws) {
		return false
	}
	if seq[p].V == phonetics.VarnaA || seq[p].V == phonetics.VarnaAa {
		return lx.IsKnownPadaFinal(l)
	}
	return len(l) > MinJoined && lx.IsKnownForm(l)
}

// Two known padas that meet at a stop clash with the virāma still written (pṛthak bhūte): `seq[p]` ends the first.
func isUnsandhiedJunction(lx *lexicon.Lexicon, seq []phonetics.Phoneme, p int, cfg *CompilerConfig, ws *WordScratch) bool {
	// त्भ is how OCR misreads त्म (आत्भजः): never a junction.
	if !IsValidPadanta(seq[p].V) || (seq[p].V == phonetics.VarnaTta && seq[p+1].V == phonetics.VarnaBha) {
		return false
	}
	var left, right []byte
	phonetics.EncodeSLP1(seq[:p+1], &left)
	phonetics.EncodeSLP1(seq[p+1:], &right)
	return isKnownPart(lx, string(left), cfg, ws) && isKnownPart(lx, string(right), cfg, ws)
}
