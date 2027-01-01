// Further roots of the Dhātupāṭha, by the grade the stem shows (root_grades.go), and finite forms no stem + ending rule
// derives. Paradigms written from the Aṣṭādhyāyī.

package lexicon

// One grade throughout: jvarati, jvarita, jvarayati.
var SetDhatus = [78]string{
	"gad", "SaNk", "tark", "Barts", "BUz", "mel", "mIl", "Kel", "cezw", "vezw", "SlAG", "gAh", "jfmB", "stamB",
	"skand", "sraMs", "DvaMs", "BraMS", "valg", "SIl", "nind", "niMd", "syand", "sTag", "Baz", "las", "laNG", "Uh",
	"Iz", "ej", "sPAy", "pyAy", "jalp", "spand", "luW", "gaR", "rUp", "kal", "pUr", "kumB", "arj", "Ir",
	"loc", "daRq", "KaRq", "miSr", "mArg", "rac", "vaRw", "vaYc", "cUrR", "sUc", "sAntv", "yantr", "piRq", "arp",
	"lamB", "kuYc", "praT", "raYj", "bimb", "vimb", "dol", "pall", "puzp", "lal", "glap", "vyaT", "rAD", "vyaj",
	"vIj", "jvar", "vraSc", "aYj", "majj", "mUrC", "jYap",
	"karR",
}

// Class 6 and its like, weak throughout: sphurati, sphuraṇa.
var Class6Dhatus = [10]string{
	"mil", "gUh", "sPuw", "sPur", "gir", "gil", "miz", "vil", "graT", "mfg",
}

// The weak grade: tudati, luptvā, dviṣṭa.
var WeakDhatus = [34]string{
	"gras", "tras", "vap", "banD", "laB", "guh", "dviz", "dih", "nu", "snu", "Is", "vas", "Sliz", "snih",
	"luB", "tfp", "dfp", "tfz", "kliS", "Kid", "svid", "puz", "tud", "kfz", "juz", "ric", "vic", "piz",
	"muz", "lup", "kIr", "jIr", "stF", "BraS",
}

// The guṇa grade of kṛt suffixes and the causative: dveṣṭum, tarpaṇa, todayati.
var GunaDhatus = [28]string{
	"vap", "banD", "laB", "hve", "sPow", "dvez", "deh", "Slez", "sneh", "loB", "tarp", "darp", "tarz", "kleS",
	"Ked", "sved", "poz", "sPor", "tod", "joz", "vec", "rec", "roD", "moz", "lop", "saNkoc", "marS", "star",
}

// The vṛddhi grade of the causative: trāsayati, dūṣita, dhāraṇa.
var VrddhiDhatus = [16]string{
	"gAd", "lAs", "vAp", "trAs", "tAn", "cAy", "SrAv", "pAr", "DAr", "sTAp", "jYAp", "GAt", "dUz", "lAl",
	"dAr", "vAs",
}

// Present stems before a consonant: cinoti, vinakti, stauti.
var AthematicDhatus = [35]string{
	"rodi", "stO", "rO", "nO", "nu", "dviz", "dvez", "Is", "cinu", "cino", "suno", "sunu", "Sakno", "Saknu",
	"Apno", "aSno", "Duno", "Dunu", "DUno", "tano", "tanu", "vfRo", "vinak", "Bunak", "yunak", "Cinat", "Binat", "pinaz",
	"hinas", "anak", "ruRad", "jihA", "jihre", "lA", "KyA",
}

// Present stems before a vowel: smayate, dīvyati, bhuñjate.
var PresentDhatus = [37]string{
	"smay", "hvay", "sUy", "dIvy", "kliSy", "lAy", "layay", "asy", "cinv", "cIy", "Saknuv", "riYc", "viYc", "BuYj",
	"piMz", "kliSn", "lump", "raYjay", "anurajj", "driy", "jihre", "jihriy", "Buv", "ceS", "hve", "lA", "KyA", "gras",
	"tras", "vap", "banD", "laB",
	"hIy", "gIy", "pIy", "sTIy", "mIy",
}

// Desideratives, whose stem takes every ending in a vowel (3.1.5-7).
var DerivedDhatus = [11]string{
	"jihAs", "buButs", "vidits", "jijYAs", "mumukz", "didfkz", "pipAs", "cikIrz", "mImAMs", "titikz", "bIBats",
}

// Denominatives in -ya of the nouns that the sūtras name: tapas-ya-ti (3.1.15 karmaṇo romanthatapobhyāṃ
// varticaroḥ), namas-ya-ti and varivas-ya-ti (3.1.19 namovarivaścitraṅaḥ kyac). The stem is a root of its own
// (3.1.32 sanādyantā dhātavaḥ): tapasyasi, namasyantaḥ, namasyita. So are sakhī-ya-ti (3.1.8 supa ātmanaḥ kyac) and
// mahī-ya-te of the kaṇḍvādi (3.1.27 kaṇḍvādibhyo yak).
var NamaDhatus = [5]string{"tapasy", "namasy", "varivasy", "saKIy", "mahIy"}

// Roots of DHATU_STEMS whose present stem is not the root itself: it has a vikaraṇa or a reduplication (3.1.68 kartari
// śap ... 3.1.81 kryādibhyaḥ śnā, 2.4.75 juhotyādibhyaḥ śluḥ), or another grade. The root takes the kṛt suffixes and
// the formants, and a personal ending only in the aorist and the benedictive: kṛ-ta, kṛ-tvā and a-kṛ-ta, but karoti.
// Listed with them are the grades that stand before a kṛt suffix alone (uk-ta, ud-ita, gan-tum).
var VikaranaRoots = [61]string{
	"BU", "kf", "kar", "gam", "dfS", "uk", "Sru", "jYA", "dA", "DA", "sTA", "nI", "hf", "Bf", "hu", "man", "yuj",
	"vf", "vft", "tF", "ji", "ci", "Ap", "iz", "smf", "hA", "kri", "gm", "uc", "ud", "Sro", "mn", "gfhI", "ij",
	"sf", "dru", "tf", "plu", "Bid", "Cid", "mf", "Buj", "aS", "bhI", "BI", "DyA", "Dfz", "kzi", "kzIR", "Sri",
	"gA", "krI", "glA", "pU", "gan", "je", "ruD", "yam", "GrA", "tan", "cyu",
}

// Participle stems in -ta/-na that no root + suffix rule gives (8.2.42-61 niṣṭhā-natva and the samprasāraṇa roots).
var NizwaStems = [124]string{
	"avadAta", // of daip, which 7.4.46 leaves out (dādhā ghv adāp, 1.1.20)
	"Binna", "Cinna", "Kinna", "panna", "sanna", "pUrRa", "jIrRa", "SIrRa", "tIrRa", "kIrRa", "stIrRa", "gIrRa", "dIrRa", "kzIRa", "hIna", "lIna",
	"dIna", "magna", "lagna", "Bugna", "rugRa", "vigna", "mlAna", "glAna", "Suzka", "pakva", "kzAma", "UQa", "gUQa", "lIQa",
	"rUQa", "mUQa", "dfQa", "digDa", "dugDa", "snigDa", "mugDa", "dagDa", "vidDa", "sidDa",
	"rudDa", "budDa", "yudDa", "krudDa", "SudDa", "banDya", "badDa", "vfdDa", "labDa", "rabDa", "lubDa", "kzubDa", "stabDa", "supta", "ukta",
	"uzita", "izwa", "pfzwa", "sfzwa", "mfzwa", "dfzwa", "spfzwa", "hfzwa", "tuzwa", "puzwa", "duzwa", "dvizwa", "vizwa", "nazwa", "kfzwa",
	"Brazwa", "Slizwa", "Sizwa", "juzwa", "ruzwa", "rikta", "vikta", "yukta", "Bukta", "mukta", "tyakta", "sikta", "Bakta", "akta", "rakta", "sakta", "Sakta",
	"vyakta", "Arta", "gata", "nata", "hata", "mata", "tata", "rata", "yata", "kzata", "jAta", "KAta", "sTita", "smita", "mita", "hita", "gIta", "pIta", "datta",
	"DyAta", "Santa", "kAnta", "dAnta", "krAnta", "BrAnta", "SrAnta", "klAnta", "kzAnta", "vAnta", "mUrta", "mUrCita", "hUta", "sUta", "pUta", "DUta", "lUna",
}

var GanaVerbForms = [135]string{
	"utsahe", "utsahate", "arhaTa",
	// perfects of roots in single consonants (6.4.120 ata ekahalmadhye) and others
	"pede", "pedire", "menire", "mene", "leBe", "leBire", "reme", "remire", "sasmAra", "jahAra", "jahruH", "babrAja", "ninAya", "ninyuH",
	"rurAva", "ruroda", "ruruduH", "jaharza", "juhuve", "jagAda", "jagaduH", "cikAya", "tatAna", "tene", "tenire", "jijYAsate",
	"sasarja", "cicCeda", "biBeda", "yuyuje", "Araba", "yayO", "yayuH", "Uhe", "jigIzati", "cikIrzati", "pipAsati", "mumukzate",
	"buBukzate", "jijYAsati", "didfkzate", "jihAsati", "jihIrzati", "vivakzati", "titIrzati",
	// class 2 and 7 forms changed by sandhi
	"roditi", "rudanti", "rOti", "nOti", "stOti", "stuvanti", "dvezwi", "yunakti", "Bunakti", "BuNkte", "yuNkte", "Cinatti", "Binatti",
	"ruRadDi", "runDanti", "runDe", "runDyAt", "vinakti", "pinazwi", "hinasti", "hiMsanti", "vyanakti", "anakti", "Iwwe", "Izwe", "ISate", "lezwi", "deDi", "degDi", "dogDi", "caste", "cazwe",
	"adDi", "atti", "adyAt", "asyati", "asyet", "siYcati", "SAsti", "SizyAt",
	// imperatives of classes 5, 8 (6.4.106 utaś ca)
	"cinu", "cinuyAt", "tanute", "atanuta", "tanuyAt", "Saknoti", "SaknuyAt", "Saknuvanti", "vfRute", "vfRoti", "Apnuhi",
	// roots in -ā and short presents
	"mfSati", "mfSet", "raBate", "yAti", "yAnti", "yAtu", "yAhi", "yAyAt", "vAti", "BAti", "BAnti", "pAti", "pAtu", "pAhi", "snAti", "snAyAt", "jAyate", "DyAyati", "DyAyet",
	"gAyati", "mriyate", "mriyeta", "jIryati", "jIryate", "AyAti", "AyAnti", "nizIdati", "sIdati", "yacCati", "yacCet",
	"avati", "avanti", "avatu", "avantu",
	"upAste", "upAsate",
}

// Finite forms of the Saṃhitās: the class-5 kṛ- (kṛṇoti), leṭ, luṅ and vowel-lengthened imperatives.
var VedicVerbForms = [67]string{
	"Dattam", "DattaM", "Dattana", "kfRoti", "kfRotu", "kfRozi", "kfRomi", "kfRuhi", "kfRu", "kfRute", "kfRuzva", "kfRota", "kfRutA", "kfRavaH", "kfRavat", "kfRvanti", "kfRvate",
	"kfRvantu", "kfRotana", "akfRoH", "akfRot", "akfRvan", "juzasva", "yemire", "yeme", "Imahe", "Imahi", "hvaye", "hvayante", "hvayAmahe", "havante", "etu", "etA", "yantu",
	"jinva", "jinvaTa", "jinvatam", "rAsva", "gfBAya", "rizAma", "ajIjanat", "ajIjanan", "sunoti", "sunota", "sunotA", "nizeduH", "SfRuzva", "SfRuhI", "SfRuDi",
	"SfRve", "SfRutam", "SfRutaM", "SfRutA", "jahI", "satsi", "tizWA", "sTana", "juhota", "juhotA", "mAdayAse",
	"SruDi", "SruDI", "yakzi", "vakzi", "mAdayasva", "yuNkzva", "yukzvA",
}
