// What classical books print and the corpus stems do not show: taddhitas on participles and compounds, verbs under an
// upasarga that changed their first letter, particles closed up in print, and readings that the letters allow and the
// sense does not.

package lattice

import (
	"testing"

	"github.com/readakshar/panini/lexicon"
)

// 5.1.119 -tva and -tā, 5.1.115 -vat, 3.2.102 -tavat; 8.2.9 keeps -vat and -mat apart, and an ablative is no stem.
func TestTaddhitasOfParticiplesAndCompounds(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	whole := []string{"uktatvAt", "aprayuktatvAt", "heyatvena", "dattavAn", "pratiBAnavAn", "svaBAvavAn", "prAgvat", "prakftivat"}
	assertDivisions(t, lx, whole, whole)
	tokens := []string{"kopapAtratAm", "kIrtiSezatAm"}
	want := []string{"kopa pAtratAm", "kIrti SezatAm"}
	assertDivisions(t, lx, tokens, want)
	refused := []string{"svaBAvamAn", "sTitAtAm", "nirdfzwAttA"}
	assertUnproven(t, lx, refused)
}

// 8.3.59-65 and 8.4.14-29: the ṣ and ṇ that an upasarga makes, and no other; 6.4.134: the cases of -man without its a,
// which 6.4.137 forbids behind a conjunct.
func TestUpasargasCerebralizeAndManDropsItsVowel(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	whole := []string{"aBizicya", "pratiziDyate", "pariRamate", "saMparizvajya", "praRanAma", "parihIyate", "sAmne", "mahimnA", "karmaRI"}
	assertDivisions(t, lx, whole, whole)
	refused := []string{"anuRamate", "prazicya", "karmne", "sarvAtmne"}
	assertUnproven(t, lx, refused)
}

// na ca, na tu, tathā ca without a space, and an avagraha behind a long vowel (6.1.101).
func TestParticlesClosedUpInPrint(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	tokens := []string{"naca", "natu", "taTAca", "taTA'pi", "vA'pi", "ityAdi", "ityAkarRya", "duHKAkulaM"}
	want := []string{"na ca", "na tu", "taTA ca", "taTA api", "vA api", "iti Adi", "iti AkarRya", "duHKa AkulaM"}
	assertDivisions(t, lx, tokens, want)
}

// Of two readings of the same letters the one that later Sanskrit means (strain.go).
func TestTheSenseSettlesATie(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	tokens := []string{"sarvadEva", "tadeva", "evAsya", "yadAha", "yadAham", "devyuvAca", "mAtaH", "cEzAM"}
	want := []string{"sarvadA eva", "tad eva", "eva asya", "yad Aha", "yadA aham", "devI uvAca", "mAtaH", "ca ezAM"}
	assertDivisions(t, lx, tokens, want)
}
