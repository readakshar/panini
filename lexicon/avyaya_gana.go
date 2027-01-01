// Indeclinables of the svarādi and cādi gaṇas (1.1.37, 1.4.57), adverbs in the taddhita suffixes -tra, -taḥ, -dā,
// -rhi, -dhā, -śaḥ (5.3-5.4), and the numeral forms the core tables lack. Public-domain grammar only.

package lexicon

var GanaAvyayas = [159]string{
	"uttaratra", "pUrvatra", "itaraTA", "yaTAruci",
	// -tra, -tas, -dā, -rhi (5.3.7-22)
	"atra", "ekatra", "bahutra", "paratra", "aparatra", "itaratra", "kutracit", "etarhi", "adyApi",
	"agrataH", "purataH", "parataH", "pfzWataH", "pArSvataH", "AditaH", "antataH", "svataH", "sarvataH", "anyataH",
	"itastataH", "viSezataH", "tattvataH", "tattvato", "vastuto", "vastutaH",
	// -dhā, -śas, -vat (5.3.42, 5.4.43, 5.1.115)
	"ekaDA", "dveDA", "treDA", "caturDA", "paYcaDA", "zoqA", "saptaDA", "azwaDA", "navaDA", "anekaDA",
	"SataDA", "kramaSaH", "nityaSaH", "anekaSaH", "ekaSaH", "prAyaSaH", "yadvat", "etadvat", "pUrvavat",
	// svarādi
	"samyak", "samyag", "yugapat", "yugapad", "ArAt", "sAkzAt", "sakft", "sakfd", "asakft", "asakfd",
	"ASu", "maNkzu", "sapadi", "Jawiti", "ahnAya", "svEram", "atyantam", "aBIkzRam",
	"anvak", "arvAk", "avAk", "pratyak", "udak", "tiraH", "AviH", "prAduH", "miTaH", "sanA",
	"sanAt", "ciram", "cirAya", "cirasya", "dozA", "sAmi", "antarA", "antareRa", "fte", "samayA",
	"nikazA", "jozam", "aDastAt", "uparizwAt", "pretya", "satrA",
	"aharniSam", "aharniSaM", "divAniSam", "divAniSaM",
	"pratyahaM", "satataM", "nityaM", "ajasram", "ajasraM", "aniSam", "aniSaM", "santatam", "santataM",
	// cādi
	"aTavA", "yadvA", "kiMvA", "kintu", "kiMtu", "kimuta", "pratyuta", "parantu", "paraMtu", "utAho",
	"Ahosvit", "ataeva", "kiYca", "kimapi", "jAtu",
	"prAgvat",
	// 5.3.42-46 saṃkhyāyā vidhārthe dhā, 5.3.22 sadyaḥparutparāri-, 5.4.43 -śas, and locatives of time
	"zoQA", "dvAdaSaDA", "zoqaSaDA", "aSItiDA", "viMSatiDA", "jAtucit", "paredyuH", "pUrvedyuH", "anyedyuH",
	"aparedyuH", "uBayedyuH", "adyapraBfti", "parut", "parAri", "EzamaH", "JaTiti", "drAk", "anizam",
	"KaRqaSaH", "paNktiSaH", "aDyAyaSaH", "pAdaSaH", "akzaraSaH", "varRaSaH", "viSvak", "anvaham", "vOzaw",
	"SrOzaw", "kiccit", "prage", "prAhRe", "pUrvAhRe", "aparAhRe", "maDyAhne", "sAyAhne", "arDarAtre",
	"yaTecCam", "yaTAyaTam",
}

var SankhyaForms = [49]string{
	"dvayoH", "dvAByAM", "dvitayam", "dvitayaM", "dvayam", "dvayaM", "trayam", "trayaM",
	"tritayam", "tritayaM", "trIn", "triBiH", "trizu", "trayo", "tisfBiH", "tisfzu", "tisfRAm", "tisfRAM",
	"caturaH", "caturRAm", "caturRAM", "caturBiH", "caturzu", "caturByaH", "catasfBiH", "catuzwayam", "catuzwayaM", "paYcasu",
	"zaRRAm", "zaRRAM", "zaqBiH", "zaqByaH", "zawsu", "saptaBiH", "saptasu", "saptAnAm", "saptAnAM", "azwaBiH",
	"azwABiH", "azwAsu", "azwAnAm", "azwAnAM", "navaBiH", "navasu", "navAnAm", "navAnAM", "daSaBiH", "daSasu",
	"daSAnAm",
}

// Vedic particles (6.3.133 ṛci tunughamakṣu...), known as words but too short to count as a piece of another.
var VedicParticles = [5]string{"zu", "nU", "nahI", "makzU", "Sam"}
