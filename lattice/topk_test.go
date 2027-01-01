// The readings read from the last state of a decode (topk.go) are those the parse was made from: the best path and
// its first rival are the first two, reading them changes nothing of the decode or of the parse after it, and each
// is shown as ParseToken would show it.

package lattice

import (
	"slices"
	"strings"
	"testing"

	"github.com/readakshar/panini/lexicon"
)

// The index of the `n`th different reading among the paths of `rs`, -1 if there are fewer.
func nthReading(rs *Readings, n int) int {
	seen := 0
	for p := 0; p < rs.Count(); p++ {
		if !rs.IsReading(p) {
			continue
		}
		if seen == n {
			return p
		}
		seen++
	}
	return -1
}

func raw(lx *lexicon.Lexicon, lat *Lattice, w string, rs *Readings, p int, path *Path) string {
	lat.Load(w)
	lat.WriteReading(lx, w, rs, p, path)
	return spell(path)
}

// Both readings of a token the lattice will not choose between, and the rival that a sure token leaves far behind.
func TestReadingsShowTheBestAndItsRivals(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var rs Readings
	var path Path
	tokens := []string{"devArTendra", "tapasyasi", "namasyantaSca", "lokAnnodvijate", "yadAdityagataM"}
	best := []string{"devA arTa indra", "tapasyasi", "namasyantaH ca", "lokAn na udvijate", "yad Aditya gataM"}
	next := []string{"deva arTa indra", "tapasi asi", "namasi antaH ca", "lokAt na udvijate", "yadA Aditya gataM"}
	costs := []int{366, 125, 206, 351, 289}
	gaps := []int{4, 96, 61, 17, 14}
	for i := range tokens {
		must(t, TokenReadings(lx, tokens[i], false, MaxWidened, NoBarCost, MaxReadings, &lat, &rs))
		second := nthReading(&rs, 1)
		must(t, rs.IsReading(0) && second > 0 && rs.Distinct >= 2 && rs.Kept == MaxWidened)
		if rs.Cost[0] != costs[i] || rs.Gap(second) != gaps[i] {
			t.Errorf("%s: %d +%d", tokens[i], rs.Cost[0], rs.Gap(second))
		}
		must(t, rs.Cost[0] == costs[i] && rs.Gap(second) == gaps[i])
		must(t, raw(lx, &lat, tokens[i], &rs, 0, &path) == best[i] && path.Cost == costs[i])
		must(t, raw(lx, &lat, tokens[i], &rs, second, &path) == next[i])
		// The pieces of a path add up to its cost, and a stem stands only before a nominal in every one of them.
		for p := 0; p < rs.Count(); p++ {
			sum := 0
			for k := rs.First[p]; k < rs.First[p+1]; k++ {
				sum += rs.Step[k]
			}
			must(t, sum == rs.Cost[p] && rs.Via[rs.First[p+1]-1] == ViaEnd && rs.At[rs.First[p]] == 0)
			raw(lx, &lat, tokens[i], &rs, p, &path)
			must(t, stemsAreBound(&path) && rs.Of[p] <= p && rs.IsReading(rs.Of[p]))
		}
	}
	// The band and the limit: within 60 tenths of a nat tapasyasi has no rival, and one reading is the best alone.
	must(t, TokenReadings(lx, "tapasyasi", false, MaxWidened, Band, MaxReadings, &lat, &rs) && rs.Distinct == 1)
	must(t, TokenReadings(lx, "devArTendra", false, MaxWidened, Band, MaxReadings, &lat, &rs) && rs.Distinct == 2)
	must(t, rs.Proves(0) && rs.Proves(nthReading(&rs, 1))) // chance allows eleven letters 373
	must(t, TokenReadings(lx, "devArTendra", false, MaxWidened, NoBarCost, 1, &lat, &rs) && rs.Distinct == 1)
	// A token that does not divide, and one that no path covers, have none.
	for _, w := range []string{"ca", "mahAvAhuH", "", "tava eva"} {
		must(t, !TokenReadings(lx, w, false, MaxWidened, NoBarCost, MaxReadings, &lat, &rs) && rs.Count() == 0)
	}
}

// At the width of ParseToken the first reading is its best path and the next reading its rival, at the margin it
// gives; and the parse of a token is the same before and after its readings are read.
func TestReadingsAreThoseOfTheParse(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	var rs Readings
	var path Path
	tokens := []string{
		"devArTendra", "tapasyasi", "namasyantaSca", "lokAnnodvijate", "yadAdityagataM", "tadAtmAnaM", "madAjYayA", "asyAdya",
		"paramAtmetyudAhftaH", "dehAntaraprAptirDIrastatra", "puruzottama", "mahAbAhuH", "kurukzetre", "karmaRyevADikAraste",
		"pramAdAlasyanidrABistannibaDnAti", "anekabAhUdaravaktranetraM",
	}
	for i := 0; i < len(tokens)*2; i++ {
		w := tokens[i%len(tokens)]
		vedic := i >= len(tokens)
		ParseToken(lx, w, vedic, &lat, &p)
		verified := p.Verified
		confident := p.Confident
		margin := p.Margin
		a := spell(&p.Best) + "|" + spell(&p.Second)
		must(t, TokenReadings(lx, w, vedic, AsParsed, NoBarCost, MaxReadings, &lat, &rs))
		// A token that is unverified because its one path does not beat chance still has that path to read.
		if !verified {
			must(t, !rs.Proves(0) && rs.Cost[0] == p.Whole.Cost && w == "anekabAhUdaravaktranetraM")
			continue
		}
		second := nthReading(&rs, 1)
		if (second < 0) != (margin == NoRival) || (second >= 0 && rs.Gap(second) != margin) {
			t.Errorf("%s: margin %d", w, margin)
		}
		must(t, (second < 0) == (margin == NoRival) && (second < 0 || rs.Gap(second) == margin))
		must(t, rs.Cost[0] == p.Best.Cost && (rs.Kept == MaxKept || rs.Kept == MaxWidened))
		if second >= 0 {
			must(t, raw(lx, &lat, w, &rs, second, &path) == spell(&p.Second))
		}
		// Shown as the best path of a sure parse is: its known words joined, its compounds divided.
		ShowReading(lx, w, &rs, 0, &lat, &path, &p)
		if confident {
			must(t, strings.HasPrefix(a, spell(&p.Best)+"|"))
		}
		ParseToken(lx, w, vedic, &lat, &p)
		b := spell(&p.Best) + "|" + spell(&p.Second)
		must(t, p.Verified == verified && p.Confident == confident && p.Margin == margin && a == b)
	}
}

// Reading the last state leaves the decode as it was: every kept path, its cost and where it came from.
func TestReadingTheLastStateLeavesTheDecode(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var rs, again Readings
	for _, w := range []string{"paramAtmetyudAhftaH", "devArTendra", "anekabAhUdaravaktranetraM", "BIzmamevABirakzantu"} {
		lat.Vedic = false
		lat.Load(w)
		kept := lat.DecodeReadings(lx, w)
		cost := slices.Clone(lat.Cost)
		from := slices.Clone(lat.From)
		via := slices.Clone(lat.Via)
		count := slices.Clone(lat.Count)
		lat.ReadReadings(w, kept, NoBarCost, MaxReadings, &rs)
		lat.ReadReadings(w, kept, NoBarCost, MaxReadings, &again)
		must(t, rs.Count() > 0 && rs.Count() == again.Count() && rs.Distinct == again.Distinct && rs.Found == int(lat.Count[lat.End(w)]))
		for p := 0; p < rs.Count(); p++ {
			must(t, rs.Cost[p] == again.Cost[p] && rs.Of[p] == again.Of[p] && rs.First[p+1] == again.First[p+1])
		}
		must(t, len(lat.Count) == len(count) && len(lat.Cost) == len(cost))
		for k := range count {
			must(t, lat.Count[k] == count[k])
		}
		for k := range cost {
			must(t, lat.Cost[k] == cost[k] && lat.From[k] == from[k] && lat.Via[k] == via[k])
		}
	}
}

// A wider decode finds more cuts and never another best: the readings of the width of ParseToken head those of a
// wider one, at the same costs.
func TestAWiderDecodeKeepsTheReadingsOfANarrower(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var narrow, wide Readings
	for _, w := range []string{"paramAtmetyudAhftaH", "devArTendra", "lokAnnodvijate", "dehAntaraprAptirDIrastatra", "BaktAste", "rUpamasyeha"} {
		must(t, TokenReadings(lx, w, false, MaxKept, NoBarCost, MaxReadings, &lat, &narrow))
		must(t, TokenReadings(lx, w, false, MaxWidth, NoBarCost, MaxReadings, &lat, &wide))
		must(t, wide.Kept == MaxWidth && wide.Found >= narrow.Found && wide.Cost[0] == narrow.Cost[0])
		for q := 0; q < narrow.Found; q++ {
			must(t, q >= wide.Count() || q >= narrow.Count() || wide.Cost[q] == narrow.Cost[q])
		}
	}
}
