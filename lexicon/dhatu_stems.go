// Verbal stem allomorphs (present, weak/strong, perfect, future and participle bases)
// of frequent dhātus, and irregular finite forms that no stem + ending rule derives.
// Each table names the grade of its stems and so the endings they take (root_grades.go).
// Apache-2.0 clean: lemmas and paradigm forms written from Pāṇinian grammar and the public-domain
// Dhātupāṭha; corpus frequency was used only to choose which lemmas to list first.

package lexicon

// Roots and athematic stems that take every ending: yA-ti, han-ti, kur-vanti.
var DhatuStems = [150]string{
	"BU", "kf", "kur", "kar", "as", "s", "gam", "dfS", "vac", "uk", "Sru", "SfR", "jYA", "jAn",
	"dA", "dad", "DA", "daD", "sTA", "pA", "nI", "hf", "Bf", "biB", "stu", "hu", "juh", "han",
	"Gn", "man", "vid", "yuj", "vf", "vft", "vart", "tF", "ji", "ci", "SAs", "vah", "Ap", "iz",
	"smf", "svap", "yA", "vA", "BA", "mA", "hA", "AsI", "As", "kfR", "kri", "gm", "e",
	"iy", "vak", "uc", "brU", "brav", "bravI", "bru", "ud", "Ah", "Sro", "mn", "dadA", "gfhR", "gfhI",
	"ij", "sf", "dru", "Apn", "Apnu", "tf", "plu", "vAv", "hiMs", "Bid", "Bind", "Cid", "Cind", "trA",
	"jajY", "mf", "SI", "Say", "sas", "jAgf", "jAgar", "Buj", "BuNk", "aS", "aSn", "aSnu", "aSnav", "bhI",
	"BI", "bIB", "DyA", "Dfz", "spfS", "Sakn", "kzi", "kzIR", "KyA", "yuNk", "yunaj", "baDn", "Sri", "gA",
	"duh", "doh", "mfj", "krI", "krIR", "snA", "vfR", "vfRu", "ru", "ruv", "graTn", "glA", "mfdn", "diS",
	"pU", "punA", "punI", "sU", "suv", "sunv", "suzv", "gan", "je", "rund", "runD", "rud", "ruD", "yam",
	"GrA", "Svas", "lih", "leh", "daBn", "stuv", "jinv", "tan", "tanv", "dIdI", "cyu",
}

// Roots whose personal endings all follow a thematic vowel or a formant: vad-ati, boD-ati, kfz-Aya.
var ThematicStems = [282]string{
	"vad", "paW", "nay", "har", "Bar", "yaj", "jan", "laB", "muc", "siD", "buD", "boD", "pUj", "rakz",
	"tyaj", "sev", "kram", "pat", "car", "tar", "jay", "BrAj", "dIp", "ruh", "roH", "sad", "pad", "Sak",
	"kAm", "smar", "nam", "vas", "ram", "Sam", "BUv", "Bavi", "BAz", "BAzi", "kaT", "kaTi", "Sams", "SaMs",
	"Sas", "darS", "drz", "dfz", "Ikz", "IkzA", "Ikzi", "jJ", "ved", "Srav", "cint", "mantr", "grah", "gfh",
	"lab", "lamB", "lap", "arc", "stav", "tuz", "cIr", "sar", "sfj", "sfz", "sraz", "sarj", "drav", "DAv",
	"DAvi", "Dav", "krAm", "vraj", "yAp", "prAp", "roh", "tIr", "plav", "vfj", "Gan", "vaD", "yuD", "yoD",
	"jez", "mok", "moc", "vyaD", "kzip", "kzep", "Bed", "Ced", "dah", "tap", "rakzi", "pAl", "gup", "gop",
	"gopAy", "naS", "ez", "eS", "ESi", "kAMkz", "yAc", "arT", "prArT", "sup", "SayAn", "KAd", "AS", "ruc",
	"roc", "ruz", "hfz", "harz", "kup", "krud", "kruD", "kroD", "SamaY", "SoB", "SuB", "Bay", "toz", "viS",
	"veS", "sprS", "spfz", "sparS", "kzam", "sah", "kzay", "Suc", "Soc", "jval", "prakAS", "kAS", "BAs", "rAj",
	"nand", "mud", "mod", "lok", "vIkz", "cakz", "cakzz", "Acakz", "yoj", "baD", "bAD", "banD", "Siz", "Sray",
	"jIv", "jIvi", "siv", "sIv", "sAD", "cal", "kamp", "dyut", "dyot", "kfz", "karz", "nft", "nart", "naw",
	"pfcC", "pfz", "Sram", "muh", "moh", "lip", "vfDl", "vfD", "varD", "vAD", "kzuB", "kzoB", "Bram", "duD",
	"mArj", "mfz", "mAj", "sic", "sec", "Sap", "pac", "SiYj", "Sikz", "Dvan", "nad", "rav", "garj", "graT",
	"klam", "pIq", "mfd", "mard", "kzar", "deS", "diz", "dfh", "darh", "vfh", "barh", "bfh", "baMh", "krand",
	"krandi", "cud", "cod", "Sud", "SoD", "vij", "vej", "udvij", "lajj", "pratIkz", "parIkz", "mand", "mad", "mAd",
	"madi", "sUy", "svar", "arh", "kir", "Dam", "draz", "yod", "bud", "jap", "eD", "kalp", "rod", "varz",
	"vfz", "takz", "svad", "mfL", "sUd", "mar", "Baj", "varj", "arz", "krIq", "kUj", "viraj", "lamb", "cumb",
	"Anand", "liK", "leK", "kart", "Cad", "mil", "lay", "sfp", "sarp", "skaBn", "staBn", "mfq", "kruS", "kroS",
	"has", "tvar", "varR", "Suz", "Soz", "tir", "daB", "yat", "granT", "kIrt", "kxp", "klfp", "vand", "druh",
	"droh", "cyav",
}

// The vṛddhi grade of the causative and of kṛt suffixes: kAr-ayati, nAy-aka.
var VrddhiStems = [48]string{
	"nAS", "BAv", "kAr", "yAt", "vAd", "SrAv", "smAr", "grAh", "nAy", "hAr", "BAr", "vAh", "cAr", "sAr", "pAt",
	"vrAj", "sAd", "pAd", "tAr", "nAm", "sTAp", "GAn", "tyAj", "dAh", "mAr", "svAp", "SAm", "vAs", "kzAm",
	"sAh", "jvAl", "KyAp", "cAl", "gAp", "SrAm", "BrAm", "kzAl", "DvAn", "nAd", "rAv", "klAm", "kzAr", "pAv",
	"vAr", "tAq", "svAd", "BAj", "hAs",
}

// Present, passive and future stems: gacC-ati, dfSy-ate, vakz-yati; sidDy- is the doubled print of siDy-.
var PresentStems = [114]string{
	"kurv", "sidDy", "Bav", "gacC", "paSy", "tizW", "pib", "many", "jAy", "yuYj", "muYc", "sId", "pady", "icC", "gaMs", "yAy",
	"vakz", "vacy", "ucy", "udy", "drakz", "dfSy", "jYAy", "jYAs", "vidy", "vind", "buDy", "cintay", "dIy", "dAs",
	"dAy", "DAy", "DIy", "gfhy", "nIy", "hriy", "Bfy", "uhy", "yajy", "ijy", "sfjy", "kraMs", "kramy", "Apsy",
	"Apy", "hany", "vaDy", "yuDy", "yotsy", "jIy", "mokz", "viDy", "vyaDy", "hiMsy", "dahy", "tapy", "trAy", "mriy",
	"mfy", "naSy", "EcC", "kAMkzay", "Bokz", "pAy", "raMs", "kupy", "kruDy", "SAmy", "tuzy", "DyAy", "Dyay", "viSy",
	"spfSy", "kzamy", "sahy", "Saky", "Sakz", "kzIy", "dIpy", "KyAy", "yujy", "baDy", "Sriy", "siDy", "sAdy", "kfzy",
	"gAy", "pracC", "prakz", "SrAmy", "muhy", "limp", "kzuBy", "BrAmy", "siYc", "Iqy", "snAy", "pacy", "SiNkz", "vriy",
	"glAy", "mardy", "diSy", "pava", "pav", "BaYj", "vfzy", "rizy", "yacC", "kfnt", "lIy", "jiGr", "lihy", "druhy",
}

// Causative and class 10 stems in -ay-.
var CausativeStems = [75]string{
	"grAhay", "vAhay", "pUjay", "arcay", "tozay", "pAtay", "patay", "ropay", "vartay", "sTApay", "rakzay", "pAlay", "janay", "mAray",
	"nASay", "kAmay", "yAcay", "arTay", "prArTay", "Bojay", "KAday", "pAyay", "ramay", "rocay", "rozay", "SoBay", "vAsay", "veSay",
	"kzapay", "Sokay", "dIpay", "jvalay", "kASay", "BAsay", "rAjay", "nanday", "moday", "lokay", "yojay", "banDay", "SAsay", "jIvay",
	"sevay", "sADay", "calay", "kampay", "nartay", "mohay", "varDay", "BrAmay", "kzAlay", "snApay", "Sikzay", "varay", "nAday", "garjay",
	"pIqay", "deSay", "baMhay", "kopay", "coday", "SoDay", "lajjay", "arhay", "tAqay", "kalpay", "pUray", "krIqay", "lambay", "CAday",
	"mfqay", "varRay", "kIrtay", "tApay",
	"karRay",
}

// Reduplicated perfect stems, which take only the vowel endings: cakr-e, cakr-uH.
var ReduplicatedStems = [70]string{
	"cakr", "cakf", "SuSru", "jagrAh", "nInI", "cer", "sasf", "sasarj", "dudrAv", "dudruv", "pet", "sasAd", "ruroh", "nem",
	"vav", "tasTu", "jaGn", "jaGAn", "yuyuD", "jigy", "mumoc", "mumuc", "tatyAj", "vivyAD", "ciKy", "cikzep", "biBed", "ciCed",
	"dadAh", "tatAp", "jaj", "mamAr", "nanAS", "vavf", "suzup", "SiSy", "rem", "ruroc", "cukop", "SuSuB", "biBy", "uvAs",
	"viviS", "pasparS", "sez", "SaSAk", "SuSoc", "jajvAl", "rej", "nanand", "mumud", "yuyuj", "SiSriy", "jijIv", "sizev", "cel",
	"papracC", "mumoh", "vavfD", "sizic", "SaSAp", "papAc", "vavre", "vavr", "nanAd", "diDiz", "cakrand", "BaBaYj", "ruroD", "vavarz",
}

// Participle and agent stems as sandhi leaves them, no verb by themselves: mūḍh-, gat-, vett-(āsi).
var ParticipleStems = [94]string{
	"vett", "Asa", "Ass", "gat", "gant", "Saz", "Aha", "budD", "mat", "mant", "dat", "Dat", "hit", "hft",
	"hfS", "Bft", "UQ", "krAnt", "sett", "patt", "Apt", "rUQ", "tIrR", "nat", "sTit", "sTi", "tasTi", "hat",
	"yudD", "jit", "jig", "jet", "mukt", "tyakt", "vidD", "viDya", "kzipt", "Binn", "Cinn", "dagD", "tapt", "trAt",
	"jAt", "mft", "nazw", "vftt", "izw", "supt", "Bukt", "pIt", "aSIt", "rant", "krudD", "Sant", "BIt", "tuzw",
	"DyAt", "vizw", "kzAnt", "soQ", "Sakt", "Sok", "dIpt", "KyAt", "yukt", "badD", "Sizw", "Srit", "sidD", "gIt",
	"SrAnt", "mUQ", "mugD", "lipt", "vfdD", "kzuBD", "BrAnt", "dugD", "sikt", "Sapt", "krIt", "snAt", "pakv", "grath",
	"klAnt", "dyuti", "dfQ", "SudD", "matt", "pavas", "sut", "Sraddh", "Suzk", "lIQ",
}

// Finite forms that no stem and ending derive.
var VerbForms = [287]string{
	"uvAca", "UcuH", "Ucatu", "Uce", "Ucire", "Aha", "AhuH", "Ahatu", "AsIt", "AsIH",
	"Asan", "Asam", "Asa", "AsuH", "AsIn", "AsatuH", "Aste", "Asate",
	"bravIti", "bravIzi", "bravImi", "brUhi", "brUte", "bruvate",
	"bruvatAm", "abravIt", "abruvan", "abravam", "abravIH", "asti", "santi", "asmi",
	"asi", "smaH", "sTaH", "sTa", "astu", "santu", "syAt", "syAm", "syAH", "syuH",
	"eti", "yanti",
	"emi", "ezi", "ehi", "Ihi", "ayAt", "Ayan", "Ayat",
	"hanti", "Gnanti", "jahi", "hanyAt", "hanyate", "hanyante", "jaGAna", "jaGnuH", "jaGnatuH",
	"Sete", "Serate", "SiSye", "Seze", "vetti", "vidmaH",
	"vidyAt", "veda", "vida", "viduH", "vidma", "vettu", "dadAti", "dadati",
	"dadAmi", "dadAsi", "dadyAt", "dadyuH", "dehi", "dadO", "daduH", "dade", "dadatuH",
	"daDAti", "daDati", "daDAmi", "Dehi", "daDO", "daDuH",
	"daDe", "daDire", "dDAti", "jahAti", "jahO", "jahuH", "juhoti", "juhuvuH", "juhAva", "biBeti",
	"biBIhi", "biBAya", "biByuH", "tizWati", "tasTO", "tasTuH", "tasTe", "tasTatuH", "tasTire", "tasTima", "tizWa",
	"pibati", "papO", "papuH", "pibet", "pibanti", "baBUva", "baBUvuH", "baBUvatuH", "baBUvire",
	"cakAra", "cakre", "cakruH", "cakrire", "cakratuH", "cakrur", "jagAma", "jagmuH", "jagmatuH", "jagmur",
	"jagrAha", "jagfhuH", "jagfhe", "uvAsa", "UzuH", "iyAya", "IyuH", "dadarSa", "dadfSuH", "dadfSe",
	"dadfSire", "SuSrAva", "SuSruvuH", "SuSruve", "jajYe", "jajYire", "mamAra", "mamruH", "nanAma", "nemuH",
	"babanDa", "SaSAsa", "vivyADa", "viviSuH", "viveSa", "dadAha", "cacAra", "ceruH", "papAta", "petuH",
	"tatyAja", "jagO", "jaguH", "kurute", "kurvate", "kurvanti", "karoti", "karomi", "karozi", "kuru",
	"kuruta", "kurmaH", "kuryAt", "kuryuH", "kurvIta",
	"apaSyam", "apaSyaM", "vAcayati", "vAcayet", "kurutaH", "kuruTaH", "kurvaH", "kuruTa", "kurutAm", "kurutAM", "kurmahe", "kurvahe", "kurvATe",
	"akarot", "akurvan", "akurvata", "akaroH", "SfRu", "SfRotu", "SfRoti", "SfRomi", "SfRvanti", "SfRuta",
	"SfRvantu", "SfRuyAt", "aSnute", "aSnuvate", "aSnoti", "Apnoti", "Apnuvanti", "ApnuyAt",
	"Apa", "Apuh", "ApuH", "avApa", "avApnoti", "avApnuyAt", "jAnAti", "jAnanti", "jAnAmi", "jAnAsi",
	"jAnIhi", "jAnIzva", "jAnIte", "jAnIyAt", "jAnIyuH", "ajAnAt", "gfhRAti", "gfhRanti",
	"gfhIte", "gfhRIta", "gfhRAtu", "gfhARa",
	"daDAsi", "daDAtu", "daDmaH", "daDmahe", "Datte", "Datse", "daDate", "Datta", "DatsE", "dadAtu",
	"dadmaH", "dadmahe", "datte", "datse", "dadate", "jahAsi", "jahAmi", "jahAtu", "jahati", "jahyAt",
	"juhomi", "juhozi", "juhotu", "juhumaH", "juhvati", "juhuyAt", "juhute", "juhvate", "biBemi", "biBezi",
	"biBetu", "biByati", "biBarti", "biBarzi", "biBarmi", "biBartu", "biBrati", "biBfmaH", "mimIte", "mimate",
	"mimIze", "jigAti", "jigAsi", "jihIte",
	"mimAya", "jAgarti", "jAgarzi", "vetsi", "vedmi",
	"kfRuta", "kfRutam", "kfRutaM", "kfRutAm", "kfRutAM",
	"avocam", "avocaM", "avocat", "avocaH", "avocan", "avocAma",
}

// Forms of the same roots that are no finite verb: participles (kurvan, āsīnaḥ, sati), gerunds (gatvā) and
// infinitives (dātum), and the Vedic adverbs that stood among the verbs (dvitā, sacā); and forms that are the
// participle in -ta as much as a verb (dattaḥ, itaḥ, vyākṛta). Each is a word wherever a listed verb form is one
// (load.go), and a verb for certain nowhere (tinanta_sure.go).
var NonFiniteForms = [119]string{
	"AsIna", "AsInaH", "AsInam", "bruvan", "bruvantam", "bruvantaH", "bruvARaH", "bruvARam", "sat", "san",
	"santam", "santaH", "satA", "sati", "satAm", "sataH", "itvA", "etum", "hantum", "hatvA", "SayAnaH", "SayAnam",
	"SayAnA", "vittvA", "viditvA", "dattvA", "dAtum", "tasTivAn", "tasTuzaH", "tasTivAMsam", "tasTivAMsaH",
	"tizWan", "tizWantam", "kurvan", "kurvantam", "kurvARaH", "kurvARam", "kurvantaH", "SfRvan", "ApnuvanAH",
	"jAnan", "jAnantam", "gfhItvA", "badDvA", "DftvA", "hftvA", "kftvA", "gatvA", "SrutvA", "dfzwvA", "uktvA",
	"tyaktvA", "BUtvA", "jitvA", "nItvA", "sTitvA", "pItvA", "vidDvA", "yuktvA", "muktvA", "labDvA", "suptvA",
	"cikitvAn", "cikitvaH", "cikitvAMsam", "SoSucAnaH", "SoSucAnam", "SoSucAnaM", "SoSucat", "SoSucan", "rudan",
	"lIya", "mfSya", "raBya", "rarARaH", "dvitA", "eha", "ihA", "canaH", "cano", "AsA", "sacAM", "sate", "itaH",
	"datta", "dattam", "dattaH", "vyAkfta",
	"hitvA", "matvA", "BittvA", "CittvA", "budDvA", "BuktvA", "jYAtvA", "natvA", "snAtvA", "smftvA", "stutvA",
	"DyAtvA", "spfzwvA", "tIrtvA", "hutvA", "izwvA", "dagDvA",
	"datvA", "CitvA", "BitvA", "uzitvA", "smitvA", "roQum", "voQum", "soQum", "leQum", "moQum", "roQuM", "voQuM", "soQuM", "leQuM",
}
