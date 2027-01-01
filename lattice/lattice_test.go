// The contract of the one parse of a token: typed pieces (a compound stem only before a nominal), one verdict
// with one division, abstention between close readings, and compounds shown as their members.

package lattice

import (
	"strings"
	"testing"

	"github.com/readakshar/panini/lexicon"
)

// must fails the test where Fox's assert would.
func must(t *testing.T, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("assertion failed")
	}
}

func spell(path *Path) string {
	var out []string
	for i := 0; i < path.Count(); i++ {
		out = append(out, path.At(i))
	}
	return strings.Join(out, " ")
}

// apadaṃ na prayuñjīta: a compound stem stands before another stem or a declined nominal, and is never last.
func stemsAreBound(path *Path) bool {
	for i := 0; i < path.Count(); i++ {
		if path.Kinds[i] != KindStem {
			continue
		}
		if i+1 == path.Count() {
			return false
		}
		next := path.Kinds[i+1]
		if next != KindStem && next != lexicon.KindNominal {
			return false
		}
	}
	return true
}

// bhakta- + āste, mātrāsparśa- + astu and parayā + upeta- + āste are spelled by the same letters as the readings
// below and are none: no stem stands before a verb, particle or pronoun in any path the lattice returns.
func TestAStemStandsOnlyBeforeANominal(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	tokens := []string{
		"BaktAste", "mAtrAsparSAstu", "parayopetAste", "rUpamasyeha", "BIzmamevABirakzantu", "karmaRyevADikAraste",
		"tvakzaramanirdeSyamavyaktaM", "karmaPalaheturBUrmA", "parayAvizwo", "dehAntaraprAptirDIrastatra", "lokAnnodvijate", "yadAdityagataM",
		"ekatvamanupaSyataH", "paramAtmetyudAhftaH", "sarvaBUtahite", "madBaktaH", "puruzottama",
	}
	best := []string{
		"BaktAH te", "mAtrA sparSAH tu", "parayA upetAH te", "rUpam asya iha", "BIzmam eva aBirakzantu", "karmaRi eva aDikAraH te",
		"tu akzaram anirdeSyam avyaktaM", "karma Pala hetuH BUH mA", "parayA Avizwo",
	}
	for i := range tokens {
		ParseToken(lx, tokens[i], false, &lat, &p)
		if !p.Verified {
			t.Errorf("%s is not verified", tokens[i])
		}
		must(t, p.Verified)
		must(t, stemsAreBound(&p.Best) && stemsAreBound(&p.Second) && stemsAreBound(&p.Whole))
		if i >= len(best) {
			continue
		}
		if spell(&p.Best) != best[i] {
			t.Errorf("%s: %s, expected %s", tokens[i], spell(&p.Best), best[i])
		}
		must(t, p.Confident && spell(&p.Best) == best[i])
	}
}

// A token is verified when a path covers it and only then, by the short verdict as by the full parse; an
// unverified token has no path, and one whose two best readings are within the margin has both and no confidence.
func TestVerdictAndDivisionAreOneParse(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	for _, w := range []string{"mahAvAhuH", "SamavetA", "daDAnoti"} {
		ParseToken(lx, w, false, &lat, &p)
		if p.Verified {
			t.Errorf("%s is verified", w)
		}
		must(t, !p.Verified && !p.Confident && p.Best.Count() == 0)
		must(t, !IsGrammatical(lx, w, &lat))
	}
	for _, w := range []string{"lokAnnodvijate", "yadAdityagataM", "tadAtmAnaM", "madAjYayA", "asyAdya"} {
		ParseToken(lx, w, false, &lat, &p)
		if p.Confident {
			t.Errorf("%s is read with confidence", w)
		}
		must(t, p.Verified && !p.Confident && p.Second.Count() > 0 && p.Margin < Margin)
		must(t, IsGrammatical(lx, w, &lat))
	}
	for _, w := range []string{"kurukzetre", "DanaMjayaH", "vfkodaraH", "DftarAzwra", "vidyADarAn", "praBAvaH"} {
		ParseToken(lx, w, false, &lat, &p)
		if p.Best.Count() != 1 {
			t.Errorf("%s is divided", w)
		}
		must(t, p.Verified && p.Confident && p.Best.Count() == 1)
	}
}

// What a word is made of is shown when its members are surer than it is: an epithet that says what it means, a
// pair of a word and its negation; a stem with its suffix is one word, and so is a compound that the corpus prints
// more than its last member (himācalaḥ).
func TestCompoundsDivideIntoTheirMembers(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	words := []string{"puruzottama", "himAcalaH", "paramAtmA", "lABAlABO", "jayAjayO", "guhyatamam", "mahAbAhuH"}
	members := []string{"puruza uttama", "himAcalaH", "parama AtmA", "lABa alABO", "jaya ajayO", "guhyatamam", "mahA bAhuH"}
	for i := range words {
		ParseToken(lx, words[i], false, &lat, &p)
		if spell(&p.Best) != members[i] {
			t.Errorf("%s: %s, expected %s", words[i], spell(&p.Best), members[i])
		}
		must(t, p.Confident && spell(&p.Best) == members[i])
	}
}

// Sandhi is undone only as it is done. A final -o is -av before a vowel where the word ends in -o by itself; the
// -o that stands for -aḥ never is (samavetān is no samaḥ + etān). A finite verb as short as asi is a pada.
func TestJunctionsAreThoseThatSandhiMakes(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var lat Lattice
	var p Parse
	tokens := []string{"samavetAn", "vizRaviha", "pAdAvupagamya", "tattvamasi", "tvamasi", "priyo'si"}
	best := []string{"samavetAn", "vizRo iha", "pAdO upagamya", "tattvam asi", "tvam asi", "priyaH asi"}
	for i := range tokens {
		ParseToken(lx, tokens[i], false, &lat, &p)
		if spell(&p.Best) != best[i] {
			t.Errorf("%s: %s, expected %s", tokens[i], spell(&p.Best), best[i])
		}
		must(t, p.Verified && p.Confident && spell(&p.Best) == best[i])
	}
}

func isRead(r lexicon.Reading) bool {
	return r.Pada < lexicon.NoCost || r.Nominal < lexicon.NoCost || r.Stem < lexicon.NoCost
}

// The kind of a reading that is no pada says nothing, nor does the tier of one that is no nominal.
func readsAlike(a, b lexicon.Reading) bool {
	if a.Pada != b.Pada || a.Nominal != b.Nominal || a.Stem != b.Stem {
		return false
	}
	return (a.Pada >= lexicon.NoCost || a.Kind == b.Kind) && (a.Nominal >= lexicon.NoCost || a.Tier == b.Tier)
}

// Every piece that begins at place `at` of the loaded token `w`, behind the restored letter `head`, as the decoder
// takes it: left unread, it has no reading in `plain`; read by `hinted` with what the walk saw, it is read as
// `plain` reads it.
func checkPlace(t *testing.T, lat *Lattice, hinted, plain *lexicon.Lexicon, w string, at int, head byte) {
	var textBuf, pieceBuf, scratch []byte
	extra := 1
	if head == 0 {
		extra = 0
	}
	text := piece(&textBuf, head, w, at)
	whole := at == 0 && head == 0
	reach := reachOf(hinted, text, whole)
	var seen lexicon.Seen
	if len(text) < MinWalked {
		seen = lexicon.NoSeen()
	} else if whole {
		seen = hinted.TokenSeen(text)
	} else {
		seen = hinted.WordSeen()
	}
	for q := 0; q < len(lat.Next); q++ {
		j := lat.Order[q]
		// The junctions after a place are those from First[at] on.
		must(t, (q >= lat.First[at]) == (lat.Next[j] > at))
		l := lat.LeftAt(j)
		length := len(l) - at + extra
		if lat.Next[j] <= at || at > lat.Shared[j] || length < 2 || length > lexicon.MaxPieceBytes {
			continue
		}
		must(t, l[:lat.Shared[j]] == w[:lat.Shared[j]])
		p := piece(&pieceBuf, head, l, at)
		beyond := lat.Least[q]-at+extra > reach
		unread := beyond || (length > reach && l[at:at+reach+1-extra] == w[at:at+reach+1-extra])
		want := plain.ReadPiece(p, lat.Vedic, &scratch)
		if unread {
			if isRead(want) {
				t.Errorf("%s: %s at %d is left unread", w, p, at)
			}
			must(t, !isRead(want))
			continue
		}
		got := hinted.ReadPieceIn(p, lat.Vedic, seen.Upto(lat.Shared[j]-at+extra), &scratch)
		if !readsAlike(got, want) {
			t.Errorf("%s: %s at %d is read otherwise with what the walk saw", w, p, at)
		}
		must(t, readsAlike(got, want))
	}
}

// The walk over the beginnings of words (lexicon/reach_walk.go) spares the decoder the pieces that are no words
// and the analyses that find nothing, and changes no reading, in either dialect.
func TestTheWalkChangesNoReading(t *testing.T) {
	hinted := lexicon.LoadCoreLexicon()
	plain := lexicon.LoadCoreLexicon()
	hinted.LoadVeda()
	plain.LoadVeda()
	must(t, hinted.ReachOn)
	var lat Lattice
	tokens := []string{
		"BIzmamevABirakzantu", "dehAntaraprAptirDIrastatra", "tvakzaramanirdeSyamavyaktaM", "karmaRyevADikAraste",
		"paramAtmetyudAhftaH", "janmamftyujarAvyADiduHKadozAnudarSanam", "pramAdAlasyanidrABistannibaDnAti",
		"aSocyAnanvaSocastvaM", "anekabAhUdaravaktranetraM", "nAkfteneha", "yuktasvapnAvaboDasya", "vismayAvizwo",
		"BogESvaryaprasaktAnAM", "samavetAn", "upasaMgamyAcAryamabravIt", "agnimILe", "ratnaDAtamam", "pUrveBirfziBirIqyo",
		"viSvAnyaSnavat", "aMgirastava", "BavaMtyanye", "havaMte", "yaMtu",
	}
	for i := 0; i < len(tokens)*2; i++ {
		w := tokens[i%len(tokens)]
		lat.Vedic = i >= len(tokens)
		lat.Load(w)
		checkPlace(t, &lat, hinted, plain, w, 0, 0)
		for j := 0; j < len(lat.Next); j++ {
			if lat.Next[j] > 0 && lat.Next[j] < len(w) {
				checkPlace(t, &lat, hinted, plain, w, lat.Next[j], lat.Head[j])
			}
		}
	}
}
