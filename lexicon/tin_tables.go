// GENERATED: tiṅ endings (sorted by last byte), kṛt suffixes, liṭ endings, tense/voice stem
// formants, and upasarga surface variants (sorted by first byte) under external sandhi with the root-initial vowels they
// can hide ("+" = the variant already contains the past-tense augment, e.g. prA- = pra + a).

package lexicon

var TinEnds = [89]string{
	"AnA", "AYcakruH", "AmAsatuH", "AmAsuH", "AmaH", "AnaH", "AvaH", "aTaH", "eTAH", "etaH",
	"eyuH", "maH", "taH", "vaH", "yAH", "yuH", "aH", "eH", "uH", "AmbaBUva",
	"AmAsa", "asva", "yeta", "Ana", "Ita", "aTa", "ata", "ema", "eta", "Ta",
	"a", "AYcakre", "yAmahe", "Amahe", "Avahe", "yante", "aDve", "ante", "yase", "yate",
	"Ane", "Ate", "ase", "ate", "eTe", "ete", "se", "te", "ye", "e",
	"anti", "Ami", "asi", "ati", "Di", "hi", "mi", "si", "ti", "aDvam",
	"antAm", "yatAm", "Anam", "AtAm", "atAm", "eyam", "etAm", "eTAm", "tAm", "yAm",
	"Am", "am", "m", "Iran", "eran", "an", "s", "IyAt", "tAt", "yAt",
	"It", "at", "et", "t", "antu", "yatu", "atu", "ntu", "tu",
}

// Grouped by last letter, for the buckets in Lexicon.
var KrtEnds = [36]string{
	"itvA", "DvA", "tvA", "wvA", "tuM", "DuM", "wuM", "itavya", "amAna", "anIya", "tavya",
	"wavya", "mAna", "Ana", "aka", "ana", "ita", "tya", "Da", "na",
	"ta", "wa", "ya", "itf", "tf", "ti", "itum", "Dum", "tum",
	"wum", "in", "vas", "tavat", "ant", "vat", "at",
}

var PerfEnds = [18]string{
	"atuH", "iran", "uzaH", "AtuH", "ivAn", "ima", "iva", "iRe", "ire", "uzi",
	"iTa", "Ate", "uH", "ur", "Ta", "a", "e", "O",
}

var TenseFormants = [9]string{
	"ayizy", "izy", "zy", "sy", "ay", "y", "iz", "s", "Ay",
}

var UpaSurfaces = [213]string{
	"Ar", "A", "A", "AkulI", "AtmI", "Avir", "Aviz", "BasmI", "BinnI", "E", "GanI", "O", "SItalI", "SUnyI", "SakalI",
	"SiTilI", "SudDI", "SuklI", "SyAmI", "UrI", "apAr", "avAr", "aBI", "aBi", "aBy", "aDI", "aDi", "aDy", "anU",
	"anu", "anv", "apA", "apA", "apE", "apI", "apO", "apa", "ape", "api", "apo", "apy", "atI", "ati", "aty", "avA",
	"avA", "avE", "avO", "ava", "ave", "avo", "aBimuKI", "aDarI", "aNgI", "alaM", "alaN", "alpI", "antar", "anukUlI",
	"arDI", "aruRI", "astaM", "bahU", "bahulI", "cUrRI", "citrI", "duH", "duS", "dur", "dus", "duz", "dIrGI", "dUrI",
	"dfQI", "dravI", "e", "ekI", "ekarUpI", "goSpadI", "hInI", "hrasvI", "jarjarI", "kaluzI", "karburI", "kfzRI",
	"krUrI", "kroqI", "kuRqalI", "laGU", "lakzI", "mUkI", "malinI", "mandI", "mfdU", "miTunI", "muKarI", "niH", "niS",
	"nir", "nis", "niz", "nI", "ni", "ny", "nIlI", "namas", "navI", "niSpalI", "nizPalI", "nyUnI", "o", "parAr",
	"pratI", "prati", "praty", "parA", "parA", "parE", "parI", "parO", "pare", "pari", "paro", "pary", "prAr", "prA",
	"prA", "prE", "prO", "pra", "pre", "pro", "pARqU", "pAtrI", "parANmuKI", "pavitrI", "prAdur", "prAduz",
	"pradakziRI", "praguRI", "prakawI", "pratikUlI", "puYjI", "puras", "puro", "raktI", "saM", "saR", "saY", "sam",
	"san", "sU", "su", "sv", "sAkzAt", "sAkzI", "sArTI", "sTUlI", "sTirI", "sUkzmI", "saMkzepI", "saNkIrRI",
	"saNkarI", "saNkucI", "saPalI", "sajjI", "samI", "sammuKI", "sat", "spazwI", "stabDI", "sulaBI", "svI", "tIkzRI",
	"tanU", "tfRI", "tiras", "tiro", "upAr", "upA", "upA", "upE", "upO", "upa", "upe", "upo", "ub", "uc", "ud", "ug",
	"uj", "ul", "un", "ut", "udAharaRI", "upahArI", "urI", "urarI", "uttarI", "vI", "vi", "vy", "vaSI", "vakrI",
	"viDeyI", "viPalI", "vikalI", "vimuKI", "virUpI", "viralI", "vistIrRI", "vyAkulI", "vyaktI",
}

var UpaRestores = [213]string{
	"f", "aA", "", "", "", "", "", "", "", "eE", "", "oO", "", "", "", "", "", "", "", "", "f", "f", "iI", "",
	"aAuUeoEOf", "iI", "", "aAuUeoEOf", "uU", "", "aAiIeoEOf", "aA", "+", "eE", "iI", "oO", "", "iIe", "", "uUo",
	"aAuUeoEOf", "iI", "", "aAuUeoEOf", "aA", "+", "eE", "oO", "", "iIe", "uUo", "", "", "", "", "", "", "", "", "",
	"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "iIe", "", "", "", "", "", "", "", "", "", "", "", "",
	"", "", "", "", "", "", "", "", "", "", "", "", "", "iI", "", "aAuUeoEOf", "", "", "", "", "", "", "uUo", "f",
	"iI", "", "aAuUeoEOf", "aA", "", "eE", "iI", "oO", "iIe", "", "uUo", "aAuUeoEOf", "f", "aA", "+", "eE", "oO", "",
	"iIe", "uUo", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "uU", "", "aAiIeoEOf",
	"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "f", "aA", "+",
	"eE", "oO", "", "iIe", "uUo", "", "", "", "", "", "", "", "", "", "", "", "", "", "iI", "", "aAuUeoEOf", "", "",
	"", "", "", "", "", "", "", "", "",
}
