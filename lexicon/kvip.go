// The last members that a root makes behind its object and nowhere else (3.2.76 kvip ca, 3.2.62 bhajo ṇviḥ, 3.2.3 āto
// 'nupasarge kaḥ, 3.2.4 supi sthaḥ): karma-kṛt, deva-bhāk, tattva-dṛk, svarga-stha, dharma-jña. They are no words by
// themselves (6.2.139, 2.2.19 upapadam atiṅ), so that only a member before them lets them be read.

package lexicon

var KvipStems = [25]string{
	"kft", "Bft", "hft", "jit", "cit", "Cid", "vid", "Srut", "stut", "sft", "vft", "nud", "ruD", "yuD", "buD",
	"BAj", "duh", "dfS", "spfS", "yuj", "Buj", "ruh", "dviz", "muz", "juz",
}

var KaStems = [3]string{"sTa", "jYa", "Gna"}

// 3.2.78 supy ajātau ṇinis tācchīlye, with the upasargas that stand between the object and the root.
var NiniStems = [79]string{
	"kArin", "hArin", "cArin", "DArin", "vArin", "sArin", "vAdin", "vAsin", "vartin", "jIvin", "gAmin", "yAyin",
	"DyAyin", "pAyin", "dAyin", "DAyin", "SAyin", "BAzin", "nASin", "GAtin", "pAtin", "yoDin", "BAgin", "BAvin",
	"Bedin", "Cedin", "veDin", "vedin", "roDin", "boDin", "grAhin", "vAhin", "darSin", "sparSin", "ezin", "kANkzin",
	"sevin", "SAlin", "mAlin", "mAnin", "rUpin", "cAlin", "vAcin", "yAjin", "Bojin", "hAsin", "tApin", "dohin",
	"drohin", "dvezin", "kampin", "lambin", "mardin", "SaMsin", "sTAyin", "kzayin", "tyAgin", "rAgin", "sAkzin",
	"SvAsin", "lAzin", "anuyAyin", "anugAmin", "anusArin", "anuvartin", "upajIvin", "aBilAzin", "anvezin",
	"anurAgin", "anukampin", "aBiDAyin", "aparADin", "pradAyin", "praRASin", "viBedin", "vilambin", "avalambin",
	"samavAyin", "sahacArin",
}

// 3.1.133 ṇvultṛcau, and -ātmaka, -pūrvaka and their like, with which every commentary makes its compounds.
var AkaStems = [78]string{
	"kAraka", "hAraka", "DAraka", "pAWaka", "pAcaka", "vAcaka", "vAdaka", "GAtaka", "pAtaka", "nASaka", "SoDaka",
	"Sozaka", "pozaka", "nAyaka", "dAyaka", "gAyaka", "sTApaka", "jYApaka", "dIpaka", "sADaka", "bADaka", "roDaka",
	"boDaka", "yojaka", "mocaka", "recaka", "Bedaka", "Cedaka", "vedaka", "dyotaka", "kASaka", "darSaka", "lakzaka",
	"rakzaka", "Bakzaka", "cintaka", "nindaka", "hiMsaka", "pAlaka", "BAvaka", "yAcaka", "janaka", "sUcaka",
	"pUjaka", "sevaka", "kzepaka", "grAhaka", "vAhaka", "dAhaka", "sAraka", "tAraka", "mAraka", "leKaka", "pUraka",
	"pUrvaka", "Atmaka", "guRaka", "mAtraka", "mUlaka", "nAmaka", "pratipAdaka", "upapAdaka", "utpAdaka",
	"nizpAdaka", "viGAtaka", "nivAraka", "nivartaka", "pravartaka", "prakASaka", "viBAjaka", "prayojaka",
	"niyAmaka", "pratyAyaka", "vyaYjaka", "vyavacCedaka", "anugrAhaka", "AcCAdaka", "vyavasTApaka",
}

// 4.1.54 svāṅgāc copasarjanād asaṃyogopadhāt, and 3.2.16-21 -kara with its -ī (4.1.15).
var FeminineStems = [8]string{
	"muKI", "karI", "udarI", "stanI", "keSI", "kaRWI", "aNgI", "gAtrI",
}

// The endings a stem in a consonant takes before a vowel; before the others it has its pausa final, which is voiced
// before bh- (8.2.30 coḥ kuḥ, 8.2.62 kvinpratyayasya kuḥ, 8.2.39 jhalāṃ jaśo 'nte).
var KvipEnds = [10]string{"am", "aM", "A", "e", "aH", "Am", "AM", "i", "O", "o"}

var KvipBhiEnds = [4]string{"BiH", "ByaH", "ByAm", "ByAM"}

var KaEndsOf = [29]string{
	"aH", "aM", "am", "o", "ena", "asya", "Aya", "At", "e", "O", "A", "An", "EH", "ezu", "ayoH", "AnAm", "AnAM", "eByaH", "Ani",
	"AM", "Am", "ayA", "AyAH", "AyAm", "AyAM", "AyE", "AH", "ABiH", "Asu",
}

var InEndsOf = [25]string{
	"I", "inaM", "inam", "inA", "ine", "inaH", "inoH", "inO", "ini", "inAm", "inAM", "iBiH", "iByaH", "iByAm", "izu", "i", "Ini",
	"inI", "inIM", "inIm", "inyA", "inyAH", "inIH", "inyO", "inInAM",
}

var IkaEndsOf = [8]string{"ikA", "ikAM", "ikAm", "ikAH", "ikayA", "ikAyAH", "ikAyAM", "ike"}

var IEndsOf = [12]string{"I", "IM", "Im", "yA", "yE", "yAH", "yAM", "yaH", "yO", "IH", "IBiH", "i"}

// -jña and -ghna without the feminine in -ā: a jñā behind -ā is ājñā as well (śivājñayā), and that of -ghna is -ghnī.
var JnaEndsOf = [19]string{
	"aH", "aM", "am", "o", "ena", "asya", "Aya", "At", "e", "O", "An", "EH", "ezu", "ayoH", "AnAm", "AnAM", "eByaH", "Ani", "AH",
}

func pausaOfKvip(last byte) (byte, byte) {
	switch last {
	case 't', 'd', 'D':
		return 't', 'd'
	case 'z':
		return 'w', 'q'
	default:
		return 'k', 'g'
	}
}

func (lx *Lexicon) addUpapada(head string, end string) {
	var form []byte
	form = append(form, head...)
	// 8.4.2 aṭkupvāṅnumvyavāye 'pi: -kāriṇaḥ, -pūrvakeṇa.
	cerebral := causesNatva(head)
	for i := 0; i < len(end); i++ {
		form = append(form, func() byte {
			if end[i] == 'n' && cerebral && i+1 < len(end) {
				return 'R'
			} else {
				return end[i]
			}
		}())
	}
	lx.Upapada.Add(string(form))
}

// The forms of `stem` that `ends` make of it without its last `cut` letters.
func (lx *Lexicon) addUpapadaForms(stem string, cut int, ends []string) {
	for k := 0; k < len(ends); k++ {
		lx.addUpapada(stem[0:len(stem)-cut], ends[k])
	}
}

func loadKvip(lx *Lexicon) {
	for i := 0; i < len(KvipStems); i++ {
		st := KvipStems[i]
		for k := 0; k < len(KvipEnds); k++ {
			lx.addUpapada(st, KvipEnds[k])
		}
		hard, soft := pausaOfKvip(st[len(st)-1])
		var form []byte
		form = append(form, st[0:len(st)-1]...)
		// 8.2.37 ekāco baśo bhaṣ: kāma-dhuk.
		if form[0] == 'd' && st[len(st)-1] == 'h' {
			form[0] = 'D'
		}
		form = append(form, hard)
		lx.addUpapada(string(form), "")
		lx.addUpapada(string(form), func() string {
			if hard == 't' {
				return "su"
			} else {
				return "zu"
			}
		}())
		form = form[:len(form)-1]
		form = append(form, soft)
		for k := 0; k < len(KvipBhiEnds); k++ {
			lx.addUpapada(string(form), KvipBhiEnds[k])
		}
	}
	for i := 0; i < len(KaStems); i++ {
		lx.addUpapadaForms(KaStems[i], 1, func() []string {
			if i == 0 {
				return KaEndsOf[:]
			} else {
				return JnaEndsOf[:]
			}
		}())
	}
	for i := 0; i < len(NiniStems); i++ {
		lx.addUpapadaForms(NiniStems[i], 2, InEndsOf[:])
	}
	for i := 0; i < len(AkaStems); i++ {
		lx.addUpapadaForms(AkaStems[i], 1, KaEndsOf[:])
		lx.addUpapadaForms(AkaStems[i], 3, IkaEndsOf[:])
	}
	for i := 0; i < len(FeminineStems); i++ {
		lx.addUpapadaForms(FeminineStems[i], 1, IEndsOf[:])
	}
	lx.Upapada.IndexShapes()
}
