// Words that only the Veda has, or has beside the classical ones, and that no stem and ending derive: its particles and
// adverbs, its pronouns, the irregular nouns, and the finite forms of the root aorist, the injunctive (6.4.75 bahulaṃ
// chandasy amāṅyoge 'pi), the imperative in -si and the passive in -i. They are read in a Vedic text only.
//
// The entries are inflected from the sūtras named beside them. Our own editions of the Saṃhitās showed which to write.

package lexicon

// Particles and adverbs. A particle that ends in -o is one word (1.1.15 ot): uto, mo, pro. With them the adverbs in
// -trā (5.4.56), -thā (5.3.111 pratna-pūrva-viśvemāt thāl chandasi), -dhā (5.3.42), -yā (7.1.39 yāc) and -at.
var VedaParticles = [92]string{
	"it", "Im", "sIm", "Ga", "vAva", "uto", "mo", "pro", "o", "upo", "aBo", "eto", "taTo", "nakiH", "mAkiH", "nakIm",
	"mAkIm", "kuvit", "kuvid", "cana", "purutrA", "devatrA", "martyatrA", "asmatrA", "satrA", "pratnaTA", "pUrvaTA",
	"viSvaTA", "imaTA", "ftuTA", "puruDA", "viSvaDA", "viSvaDa", "sarvaDA", "SaSvaDA", "urviyA", "DfzRuyA", "sADuyA",
	"ASuyA", "raGuyA", "amuyA", "kuha", "kuhA", "viSvahA", "viSvaha", "samaha", "kadA", "sanutar", "sanutaH", "jyok",
	"Anuzak", "amA", "tUyam", "anti", "antitaH", "upAke", "aBIke", "ABIke", "prapitve", "aBipitve", "paScA", "uccA",
	"nIcA", "nfRA", "maMhanA", "barhaRA", "dUrakam", "dUrake", "ArAt", "ArAttAt", "parAkAt", "sanAt", "sanA", "tmanA",
	"tman", "tmani", "tmane", "sacA", "sumat", "smat", "mfzA", "tiras", "sajUH", "arvAk", "nyak", "cit",
	"U", "A~", "sed", "sedu", "edu", "predu",
}

// Pronouns: -ebhiḥ (7.1.10 bahulaṃ chandasi), asme, yuṣme and tve for any case (7.1.39 śe), yuvoḥ and the like without
// their -ay-, tyad (1.1.27 sarvādi), and the stems sima, sama and tva.
var VedaPronouns = [71]string{
	"eBiH", "teBiH", "yeBiH", "keBiH", "eteBiH", "viSveBiH", "anyeBiH", "sarveBiH", "sveBiH", "asme", "yuzme", "tve",
	"tvA", "yuvoH", "enoH", "yuvam", "yuvat", "Avat", "tuBya", "mahya", "yuzmAka", "asmAka", "asmAsu", "yuzmAsu",
	"syaH", "sya", "syA", "tyat", "tyam", "tyAm", "tyA", "tye", "tyAni", "tyAn", "tyAH", "tyasya", "tyeBiH", "tyO",
	"simaH", "sima", "sime", "simasmE", "simasmAt", "samaH", "same", "samasmin", "samasmAt", "samasmE", "samasya",
	"tvaH", "tvam", "tvat", "tvasmE", "nema", "neme", "nemasmin", "nemAnAm", "kayasya", "sasmin", "viSvasmE",
	"viSvasmAt", "viSvasmin", "viSvezAm", "viSvasya", "viSve", "avoH", "amoH", "ime", "imasya",
	"kat", "kad",
}

// The forms of yāvat and its like (5.2.39-40), which stand beside eva and iti as the pronouns do. The generators of the
// tables for every text read the list above, and not this one.
var VedaQuantities = [18]string{
	"yAvAn", "tAvAn", "etAvAn", "yAvantaH", "tAvantaH", "etAvantaH", "yAvatI", "tAvatI", "etAvatI", "yAvatIH", "tAvatIH",
	"etAvatA", "yAvatA", "tAvatA", "kiyAn", "iyAn", "iyatI", "iyatIm",
}

// The irregular nouns: div and dyo (6.1.131 diva ut, 7.1.84 diva aut), go (7.1.57 goḥ pādānte), nṛ, pathi (7.1.85-88),
// kṣam and gmā, jani, strī and stṛ, vi, rai (7.2.85 rāyo hali), gir, dhur, dvār, ap, nas, dos, hṛd, dhī, bhū, viś.
var VedaNouns = [154]string{
	"dyOH", "dyAm", "dyAvaH", "dyAvo", "dyAvA", "dyavi", "dyUn", "dyuBiH", "dyuzu", "dyoH", "divaH", "divo", "dive",
	"divi", "divA", "divam", "dyAvI", "gOH", "gAvaH", "gAvo", "gAvA", "gAvO", "gAm", "gAH", "gavA", "gave", "goH",
	"gavi", "goBiH", "goByaH", "gonAm", "gavAm", "gozu", "nA", "naram", "naraH", "naro", "narA", "nare", "nFn",
	"nfBiH", "nfByaH", "nfRAm", "nFRAm", "nfzu", "panTAH", "panTAm", "patA", "paTe", "paTaH", "paTi", "paTiBiH",
	"paTizu", "paTAm", "kzAH", "kzAm", "kzami", "kzmayA", "kzamA", "kzamaH", "kzAmA", "gmaH", "jmaH", "jman", "jmayA",
	"stfBiH", "veH", "vayaH", "vayo", "viBiH", "viByaH", "vInAm", "rAyaH", "rAyo", "rAyA", "rAye", "rAyAm", "rayyA",
	"gIH", "gIrBiH", "gIrzu", "DUrzu", "DUH", "purBiH", "pUH", "pUrzu", "pUrBiH", "dvAraH", "dvAro", "duraH", "duro",
	"apAm", "apaH", "apo", "ApaH", "Apo", "adBiH", "adByaH", "apsu", "nasoH", "doH", "hfdi", "hfdA", "hfdaH", "hfde",
	"hfdo", "hfdam", "hftsu", "DIH", "DiyA", "Diye", "DiyaH", "Diyo", "Diyam", "DIBiH", "DInAm", "DIzu", "viw",
	"vikzu", "viqBiH", "rAw", "gnA", "gnAH", "gnABiH",
	"uru", "urum", "uruH", "urO", "uroH", "uravaH", "uruBiH", "fju", "vILu", "usrA", "usrAH", "sAnavi", "sAnunA",
	"ahan", "UDani", "UDaH", "Asani", "udani", "viSi", "viSaH", "viSA", "viSe", "viSam", "maGonaH", "maGonAm",
	"maGone", "maGavA", "jarimA", "janimA", "janima",
}

// The root aorist and its injunctive (2.4.77 gātisthā..., 2.4.80 mantre ghasahvara...): dhāḥ, akran, abhūma; the
// imperative (6.4.102 śruśṛṇupṝ... dhi, 3.4.88 vā chandasi): bodhi, śagdhi, kṛdhi; -si (3.1.34, 3.1.85): neṣi, parṣi.
var VedaAorists = [137]string{
	"dAH", "dAt", "dAma", "dAta", "dAtam", "dAtAm", "dAtu", "DAH", "DAt", "DAma", "DAta", "DAtam", "DAtAm", "DAtu",
	"DuH", "aDuH", "duH", "aduH", "sTAH", "sTAt", "sTAma", "sTAta", "sTuH", "asTuH", "gAH", "gAt", "gAma", "gAta",
	"gAtam", "guH", "aguH", "gan", "agan", "aganma", "ganma", "gman", "agman", "gata", "ganta", "gantana", "gatam",
	"gantam", "gahi", "gaDi", "BUH", "BUt", "BUma", "BUta", "BUtam", "BUtu", "BUvan", "BuvaH", "Buvat", "boDi", "kaH",
	"kar", "akaH", "akar", "akran", "kran", "akarma", "karma", "karta", "kartana", "kartam", "kfTaH", "kfDi", "kfta",
	"kfzva", "kfDvam", "akfta", "akrata", "krantu", "karati", "karat", "karaH", "karAma", "vaH", "var", "avar",
	"AvaH", "vfDi", "vran", "avran", "Srot", "aSrot", "SroSu", "SruDi", "Sruta", "Srutam", "Srotu", "Srota", "SagDi",
	"Sakat", "yanDi", "yanta", "yantam", "yamat", "yaman", "gDi", "vidDi", "yuDi", "joDi", "pUrDi", "aprA",
	"aprAH", "aprAt", "prAH", "neTa", "neza", "nezi", "parzi", "jezi", "vezi", "darzi", "matsi", "matsva", "rAsi",
	"satsi", "yaMsi", "Srozi", "stozi", "hozi", "kzezi", "nakzi", "Bakzi", "dakzi", "pAnti", "pAnta", "pAta", "pAtam",
	"pAtAm", "Anaw", "naw", "vark", "Dak", "aBUma",
}

// The passive aorist in -i (3.1.66 ciṇ bhāvakarmaṇoḥ), with the augment and without it.
var VedaPassives = [34]string{
	"akAri", "kAri", "aDAyi", "DAyi", "adAyi", "dAyi", "asAvi", "sAvi", "asarji", "sarji", "adarSi", "darSi", "ayoji",
	"yoji", "ayuji", "amoci", "moci", "aBrAji", "BrAji", "avAci", "vAci", "aSrAvi", "SrAvi", "agAmi", "gAmi", "aBAri",
	"BAri", "aroci", "roci", "ajani", "aceti", "ceti", "avedi", "asAdi",
}

// Finite forms of the presents, perfects and s-aorists that the rules for stem and ending leave out.
var VedaFinite = [209]string{
	"vazwi", "vaSmi", "uSmasi", "uSanti", "Iqe", "Iqate", "ILe", "ILate", "ISize", "Iyase",
	"Iyate", "Iyante", "Imahe", "ImahE", "havate", "hUmahe", "huve", "huvema", "ahUzata", "anUzata", "adfkzata",
	"asfkzata", "ayukta", "ayukzata", "arAsata", "maMsate", "maMsImahi", "maMsi", "BakzImahi", "BakzIya", "masIya",
	"rAsate", "rAsat", "rAsatAm", "trAsITAm", "trAsate", "yAsizwam", "yAsIzwa", "pawIzwa", "padIzwa", "janizwa",
	"ajanizwa", "avizwu", "avizwam", "avizwAm", "aviqQi", "avyata", "voca", "vocat", "vocaH", "vocam", "vocan",
	"vocAma", "vocema", "voceya", "SagDi", "SiSIhi", "SiSIte", "SiSAti", "didIhi", "dIdihi", "dIdAya", "dIdayat",
	"pIpAya", "pIpayat", "pIpayanta", "pIpeH", "pIpihi", "mamattu", "mamadDi", "mamandat", "jajAna", "jajYize",
	"jaBAra", "jaBruH", "jaBre", "jaBrire", "vavftsva", "vavftyAm", "vavftyAt", "vavarta", "vivyAca", "mimyakza",
	"mimikzuH", "cakraTuH", "cakra", "cakfma", "cakfmahe", "cikidDi", "ciketa", "ciketati", "cikite", "cake",
	"dadASa", "dadASati", "dadASuH", "dadfSre", "dadfSe", "duduhre", "duhre", "duhIyat", "SfRvire", "sunvire",
	"hinvire", "daDanvire", "daDire", "daDize", "daDizva", "daDiDve", "DatTa", "DatTaH", "DatsvaH",
	"Datsva", "jigftam", "jigfta", "jAgAra", "jAgfhi", "piprIhi", "pipartu", "pipartana", "pipftam", "pipfta",
	"yuyota", "yuyoDi", "yuyotana", "yuyutam", "sizakti",
	"avatam", "Avatam", "Avat", "avasi", "avata", "AvaTuH", "AviTa", "Avita", "AvuH", "dayate", "dayase", "dayasva",
	"navate", "navante", "navanta", "navAmahe", "vavakzuH", "vaSat", "ukzatam", "ukzate",
	"ukzanti", "ukzan", "rejate", "rejante", "rejete", "rejaTe", "panyase", "jarate", "jarante", "jarasva",
	"jarasE", "raRyati", "raRanti", "rAranDi", "nasate", "nasanta", "nasTa", "dasyati", "dasyanti",
	"CadayaTa", "cAtayate", "riricre", "pedire", "yamate", "yamAmahe", "yaMsat", "vaMsva", "vanAmahe", "vanema",
	"vanate", "vanuyAma", "vanvan",
	"mamire", "sisrate", "jiGnate", "jiGnase", "varanta", "varate", "marjayanta", "yayaTuH", "yaya", "cakre",
	"rIyate", "roravIti", "ronumaH", "nonumaH", "nonAva", "Didva", "Dizva", "sizaktu", "saScire", "rirIhi",
	"mimAti", "didfkze", "arirecIt", "vyantu", "vetu", "Scotanti", "edDi", "eDi", "sedire", "cikituH",
}

const MinVedaPrinted = 3 // letters of a noun or verb of these tables that the corpus prints alone, inside a token

func addVeda(lx *Lexicon, tbl []string, kind byte) {
	for i := 0; i < len(tbl); i++ {
		id := lx.Veda.AddSeeded(tbl[i], 0)
		if id == len(lx.VedaKinds) {
			lx.VedaKinds = append(lx.VedaKinds, kind)
		}
	}
}

func loadVeda(lx *Lexicon) {
	addVeda(lx, VedaParticles[:], KindParticle)
	addVeda(lx, VedaPronouns[:], KindPronoun)
	addVeda(lx, VedaQuantities[:], KindPronoun)
	addVeda(lx, VedaNouns[:], KindNominal)
	addVeda(lx, VedaAorists[:], KindVerb)
	addVeda(lx, VedaPassives[:], KindVerb)
	addVeda(lx, VedaFinite[:], KindVerb)
	lx.Veda.IndexShapes()
}

// The kind of `p` in the tables of this file, with -m for a final anusvāra (8.3.23); KIND_NONE when they lack it.
func (lx *Lexicon) vedaKind(p string) byte {
	id := lx.Veda.FindListed(p)
	if id < 0 && len(p) >= 2 && p[len(p)-1] == 'M' && lx.Veda.HasShape(len(p), p[0], 'm') {
		var form []byte
		form = append(form, p[0:len(p)-1]...)
		form = append(form, 'm')
		id = lx.Veda.Find(string(form))
	}
	if id >= 0 {
		return lx.VedaKinds[id]
	} else {
		return KindNone
	}
}

// Reads `p` by the tables of this file into `r`, which has no reading of it as a pada. Inside a token a word has the
// letters that any of its kind needs there, unless the corpus prints it alone.
func (lx *Lexicon) readVeda(p string, whole bool, prior int, r *Reading) {
	kind := lx.vedaKind(p)
	if kind == KindNone {
		return
	}
	closed := kind == KindParticle || kind == KindPronoun
	var least int
	if prior != NoPrior {
		if closed {
			least = 2
		} else {
			least = MinVedaPrinted
		}
	} else if closed {
		least = MinUnseenClosed
	} else {
		least = MinFreePada
	}
	if !whole && len(p) < least {
		return
	}
	if prior != NoPrior {
		r.Pada = min(prior, CostClosed)
	} else {
		r.Pada = CostClosed
	}
	r.Kind = kind
	if kind == KindNominal {
		r.Nominal = r.Pada
	}
}
