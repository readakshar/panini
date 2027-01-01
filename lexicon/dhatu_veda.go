// Roots of the Dhātupāṭha that the older tables leave out, most of them frequent in the Saṃhitās, by the grade the stem
// shows (root_grades.go). Written from the Dhātupāṭha and the rules for the vikaraṇas (3.1.68-81).

package lexicon

// One grade throughout: avati, avitṛ, āvayat.
var VedaSet = [62]string{
	"maMh", "nakz", "dAS", "sac", "saSc", "Bikz", "tuj", "vrAD", "tvakz", "van", "san", "svaj", "jamB",
	"hez", "narD", "jUrv", "SarD", "dIkz", "inv", "pinv", "vep", "Ij", "cet", "daMS", "Draj", "niMs", "paR",
	"piS", "proT", "Bakz", "Barv", "Byas", "BrAS", "mih", "meT", "raMh", "raB", "lakz", "vaz", "vAS", "viD",
	"Siz", "SumB", "Svit", "sap", "seD", "skaB", "stan", "stuB", "sPUrj", "sriD", "svan", "hary", "hIq", "hras",
	"hlAd", "hvar", "druh", "Sran", "jUr", "cAy", "sPUrD",
}

// The weak grade: nudati, riśāna, pṛkta.
var VedaWeak = [25]string{
	"pfc", "nud", "ruj", "rih", "riS", "mfD", "tuS", "cft", "tviz", "und", "iD", "dfh", "piS", "fD", "tuj",
	"vij", "kzud", "fc", "tur", "Sad", "spfD", "vfj", "tfd", "hU", "jU",
}

// The guṇa grade: marḍitṛ, varjana, havana.
var VedaGuna = [12]string{
	"parc", "cart", "tvez", "eD", "parS", "arD", "arc", "havi", "johav", "varj", "tard", "marq",
}

// Present stems before a vowel: ucchati, ṛñjate, hinvanti, gṛṇīte, hūyate.
var VedaPresent = [53]string{
	"ucC", "fYj", "vfYj", "pfYc", "inD", "und", "hUy", "stUy", "mIy", "jUry", "vfSc", "tfnd", "mfR", "pfR", "riR",
	"gfR", "stfR", "prIR", "hinv", "vanv", "sanv", "fRv", "riRv", "minv", "kzey", "yAv", "hav", "sav", "rizy",
	"uzy", "tfpy", "hfzy", "tfzy", "gfDy", "fDy", "mfjy", "ajy", "sicy", "Sasy", "duhy", "riSy", "ricy", "pfcy",
	"puzy", "iD", "vart", "sTiv", "pyAy", "nudy", "SIy", "riN", "yuv", "fRj",
}

// Present stems before a consonant: hinoti, sanoti, gṛṇāti, kṣeti, veti.
var VedaAthematic = [40]string{
	"hino", "hinu", "vano", "vanu", "sano", "sanu", "fRo", "fRu", "mino", "minu", "riRA", "riRI", "mfRA", "mfRI",
	"gfRA", "gfRI", "pfRA", "pfRI", "stfRA", "stfRI", "prIRA", "prIRI", "minA", "minI", "hfRI", "junA", "kze", "yuyo",
	"yuyu", "iyar", "pipar", "pipf", "biBf", "mimI", "SiSI", "piprI", "DIdI", "vavft", "johavI", "hU",
}

// Perfects and intensives before a vowel: vavakṣuḥ, dadāśa, sasāda.
var VedaPerfect = [46]string{
	"vavakz", "dadAS", "sed", "Sek", "yet", "jagfB", "jagfBr", "ducyav", "cAkan", "vAvaS", "vAvfD", "mAmfj", "tAtfz",
	"dADfz", "jujuz", "Suzuv", "suzuv", "mamad", "mimikz", "vivid", "bubuD", "ririh", "ruruc", "riric", "sisic",
	"cikit", "ciket", "didyut", "tityaj", "tatakz", "dadfh", "dadfS", "Anaj", "AnaS", "AnfD", "Anfc", "mamah", "mamf",
	"tatan", "tast", "babAD", "daDanv", "piprI", "jujuv",
	"tastamB", "tastaB",
}

// Denominatives in -ya (3.1.8 supa ātmanaḥ kyac, 3.1.11 kartuḥ kyaṅ salopaś ca, 3.1.27 kaṇḍvādibhyo yak): duvasyati,
// uruṣyati, ṛtāyate.
var VedaNama = [28]string{
	"duvasy", "sapary", "uruzy", "vAjay", "izaRy", "izay", "turaRy", "damAy", "fGAy", "ftAy", "ftay", "aSvAy",
	"devay", "sumnAy", "sumnay", "vasUy", "Sravasy", "manasy", "kratUy", "BuraRy", "vanuzy", "daSasy", "apasy",
	"aNkUy", "aGAy", "taruzy", "mahay",
	"gavy",
}
