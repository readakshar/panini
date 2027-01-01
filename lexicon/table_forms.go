// Entries of the hand-written stem tables that are printed forms of another stem, and no stem to decline themselves:
// the nominative of a stem in -in (6.4.13: yogī of yogin), the locative of one in -ṛ (7.3.110: mātari), and finite
// verbs. Declined further they would make *yogībhiḥ, *svāmītvāt, *mātarī and *karotū. As words they stay known.

package lexicon

var PrintedForms = [70]string{
	"BAvI", "BogI", "DanI", "DarmI", "SaSI", "SiKaRqI", "avivekI", "balI", "brahmacArI", "brahmavAdI", "dehI", "hastI", "hitEzI",
	"jYAnI", "kAmI", "kAmarUpI", "kuSalI", "mAnI", "mAyAvI", "manIzI", "manasvI", "mantrI", "meDAvI", "pApI", "pakzI", "paramezWI",
	"prARI", "pramAdI", "pratApI", "rogI", "saMyamI", "sanyAsI", "suKI", "svAmI", "tapasvI", "tejasvI", "tyAgI", "vajrI",
	"vijayI", "vivekI", "yaSasvI", "yogI", "mAtari", "pitari", "ABAnti", "AKyAhi", "AyAnti", "Dunoti", "Saknomi",
	"aDIhi", "anujAnIhi", "cetati", "dIdihi", "karotu", "niDehi", "prayAhi", "prEti", "saMtu", "saMyunaktu",
	"sametu", "stuhi", "tadvidDi", "tadviDehi", "trAhi", "vidDi", "viDehi", "vijAnIhi", "vyetu", "yaMtu",
	"etadAKyAhi",
}

func loadPrintedForms(lx *Lexicon) {
	for i := 0; i < len(PrintedForms); i++ {
		lx.Printed.Add(PrintedForms[i])
	}
	lx.Printed.IndexShapes()
}
