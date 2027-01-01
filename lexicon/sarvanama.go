// Complete Classical & Vedic Sanskrit Sarvanāma (pronominal) and numeral paradigms in SLP1.
// Public-domain grammatical paradigms (Aṣṭādhyāyī 1.1.27 sarvādīni sarvanāmāni).

package lexicon

var CoreSarvanamas = [332]string{
	// asmad (1st person)
	"aham", "ahaM", "mAm", "mAM", "mA", "mayA", "mahyam", "mahyaM", "me", "mat", "mad", "mama", "mayi",
	"AvAm", "AvAM", "nO", "AvAByAm", "AvAByAM", "AvayoH",
	"vayam", "vayaM", "asmAn", "naH", "asmABiH", "asmaByam", "asmaByaM", "asmat", "asmad", "asmAkam", "asmAkaM", "asmAsu",
	// yuṣmad (2nd person)
	"tvam", "tvaM", "tvAm", "tvAM", "tvA", "tvayA", "tuByam", "tuByaM", "te", "tvat", "tvad", "tava", "tvayi",
	"yuvAm", "yuvAM", "vAm", "vAM", "yuvAByAm", "yuvAByAM", "yuvayoH",
	"yUyam", "yUyaM", "yuzmAn", "vaH", "yuzmABiH", "yuzmaByam", "yuzmaByaM", "yuzmat", "yuzmad", "yuzmAkam", "yuzmAkaM", "yuzmAsu",
	// tad (that / he / she / it)
	"saH", "sa", "so", "sA", "tat", "tad", "tam", "taM", "tAm", "tAM", "tena", "tayA", "tasmE", "tasyE",
	"tasmAt", "tasmAd", "tasyAH", "tasya", "tasmin", "tasyAm", "tasyAM",
	"tO", "te", "tAByAm", "tAByAM", "tayoH",
	"tAH", "tAni", "tAn", "tEH", "tABiH", "teByaH", "tAByaH", "tezAm", "tezAM", "tAsAm", "tAsAM", "tezu", "tAsu",
	// etad (this)
	"ezaH", "eza", "ezo", "ezA", "etat", "etad", "etam", "etaM", "etAm", "etAM", "etena", "etayA",
	"etasmE", "etasyE", "etasmAt", "etasmAd", "etasyAH", "etasya", "etasmin", "etasyAm", "etasyAM",
	"etO", "ete", "etAByAm", "etayoH", "etAH", "etAni", "etAn", "etEH", "etABiH", "eteByaH", "etAByaH",
	"etezAm", "etezAM", "etAsAm", "etezu", "etAsu",
	// idam (this)
	"ayam", "ayaM", "iyam", "iyaM", "idam", "idaM", "imam", "imaM", "imAm", "imAM", "anena", "anayA",
	"asmE", "asyE", "asmAt", "asmAd", "asyAH", "asya", "asmin", "asyAm", "asyAM",
	"imO", "ime", "AByAm", "anayoH", "imAH", "imAni", "imAn", "eBiH", "ABiH", "eByaH", "AByaH",
	"ezAm", "ezAM", "AsAm", "ezu", "Asu",
	// adas (yonder)
	"asO", "adaH", "amum", "amuM", "amUm", "amunA", "amuyA", "amuzmE", "amuzmAt", "amuzmin", "amuzmAd",
	"amU", "amI", "amIH", "amUni", "amUn", "amIBiH", "amIByaH", "amIzAm", "amIzu",
	// yad (relative)
	"yaH", "ya", "yo", "yA", "yat", "yad", "yam", "yaM", "yAm", "yAM", "yena", "yayA",
	"yasmE", "yasyE", "yasmAt", "yasmAd", "yasyAH", "yasya", "yasmin", "yasyAm", "yasyAM",
	"yO", "ye", "yAByAm", "yayoH", "yAH", "yAni", "yAn", "yEH", "yABiH", "yeByaH", "yAByaH",
	"yezAm", "yezAM", "yAsAm", "yezu", "yAsu",
	// kim (interrogative)
	"kaH", "ka", "ko", "kA", "kim", "kiM", "kam", "kaM", "kAm", "kAM", "kena", "kayA",
	"kasmE", "kasyE", "kasmAt", "kasmAd", "kasyAH", "kasya", "kasmin", "kasyAm", "kasyAM",
	"kO", "ke", "kAByAm", "kayoH", "kAH", "kAni", "kAn", "kEH", "kABiH", "keByaH", "kAByaH",
	"kezAm", "kezAM", "kAsAm", "kezu", "kAsu",
	// sarva / anya / numerals
	"sarvaH", "sarvA", "sarvam", "sarvaM", "sarve", "sarvAH", "sarvARi", "sarvAn", "sarveRa", "sarvasya",
	"sarvasmin", "sarvezAm", "sarvezAM", "sarvezu", "sarvAsu",
	"anyaH", "anyA", "anyat", "anyad", "anye", "anyasya", "anyasmAt", "anyasmin", "anyezAm",
	"ekaH", "ekA", "ekam", "ekaM", "ekena", "ekasya", "ekasmin", "dvO", "dve", "dvAByAm",
	"trayaH", "trIRi", "tisraH", "triBiH", "triByaH", "trayARAm", "catvAraH", "catvAri", "catasraH",
	"paYca", "paYcaBiH", "paYcaByaH", "paYcAnAm", "zaw", "sapta", "azwa", "azwO", "nava", "daSa",
	"svaH", "svA", "svam", "svaM", "svena", "svasya", "svasmin", "svAn", "svezu",
}
