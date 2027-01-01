// Nominals the generated tables lack, listed by hand: Pāṇinian derivatives that the included books seldom
// inflect, and forms of monosyllabic stems.

package lexicon

// Compound members and declension heads. -ādi and -īśa, under the generated table's four-letter floor, close
// more compounds than any other stem; -prada (3.2.6 pre dā-jñaḥ) stands only there. The rest are ghañ and ac
// nouns under upasargas (3.3.18 bhāve, 3.3.56 er ac; ājñā is 3.3.106 ātaś copasarge), superlatives of pronouns and dvandvas of them.
var ExtraMembers = [103]string{
	"Adi", "ISa", "SrI", "prada", "parAkrama", "saMtApa", "santApa", "saMtAna", "santAna", "viparyaya", "SvAsa", "viSvAsa", "nyAsa", "vinyAsa", "AjYA",
	"vivAsa", "parAvara", "parApara", "satra", "durAtman", "AScarya", "anyatama", "vaMdAru", "yamunA", "tIra", "amfta", "acyuta", "yakza",
	"AyAta", "svasti", "SamI", "vedi", "vasati", "canas", "jIveSa", "antara", "aMtara", "vismaya", "saNgata", "saMgata", "yaTA",
	"aBAva", "upakAra", "vyaBicAra", "anusAra", "parihAra", "anuBAva", "AcAra", "durAcAra", "pracAra", "vilAsa", "anuroDa", "vilopa", "pariKeda", "saMpAda", "vitAna",
	// 3.3.94 striyAM ktin
	"yukti", "prasidDi", "utpatti", "suzupti", "tuzwi", "vyavahfti", "gIti",
	// The classes of metres by syllables in the pāda (Piṅgala, Vṛttaratnākara 1.19-22), whose verses are not in the catalog.
	"atyukTA", "ukTA", "pratizWA", "supratizWA", "gAyatrI", "bfhatI", "trizwuB", "anuzwuB", "atijagatI", "SakvarI", "SarkarI",
	"atiSakvarI", "atyazwi", "atiDfti", "prakfti", "Akfti", "vikfti", "saNkfti", "atikfti", "utkfti", "daRqaka",
	// Consonant stems other than those in -at, -an, -in, -as, which the generator does not look for.
	"marut", "vidyut", "yozit", "sarit", "taqit", "harit", "Apad", "sampad", "saMpad", "vipad", "upanizad", "parizad", "saMsad", "suhfd", "Sarad", "kakuB", "spfD", "sriD", "vIruD",
}

// Forms in iyaṅ (6.4.77) of monosyllables, the footless apād (5.4.138-140), and the correlatives in -vat and -dṛś
// (3.2.60, 5.2.39), as short and as fixed as particles.
var FixedNominals = [42]string{
	"SriyA", "DiyA", "BiyA", "hriyA", "apAt", "DIH", "SrIH", "DiyaH", "DiyAm", "DiyaM", "Diyo", "Siro", "tAvatA", "yAvatA", "etAvatA", "kiyatA", "tAvatI", "yAvatI",
	"gAH", "gOH", "rAyaH", "rAyA", "rAye", "nfRAm", "nfRAM", "pumAn", "pumAMsam", "pumAMsaM", "puMsaH", "puMsA", "tAdfk", "yAdfk", "kIdfk", "IdfSaH", "tAdfSaH", "yAdfSaH", "kIdfSaH", "tAdfSI", "yAdfSI", "IdfSI", "kIdfSI", "yAdfSam",
}
