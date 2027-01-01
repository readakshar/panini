// The gerund behind an upasarga or gati (7.1.37 samāse 'nañpūrve ktvo lyap): the root in its weak grade and -ya, with
// t behind a short vowel (6.1.71 hrasvasya piti kṛti tuk: ni-hatya, atī-tya), or the causative without its -i
// (6.4.51 ṇer aniṭi), with -ayya behind a light syllable (6.4.56 lyapi laghupūrvāt). The letters of a gerundive are
// the same, but the roots here and the upasarga before them are no chance, however short the word is.

package lexicon

import "strings"

// What stands behind the upasarga, sorted.
var LyapForms = [358]string{
	"Amya", "Apya", "ArBya", "Asya", "BAvya", "BAya", "BAzya", "BIya", "BUya", "BUzya", "Bajya", "Bakzya", "Bartsya",
	"Bazya", "Bedya", "Bftya", "Bidya", "Bramya", "Bujya", "Buzya", "CAdya", "Cadya", "Cedya", "Cidya", "DApya",
	"DArya", "DAvya", "DAya", "DUya", "Dftya", "DvaMsya", "DyAya", "GAtya", "Gawya", "Gowya", "Gozya", "GrAya", "Ikzya",
	"Jawya", "KaRqya", "Kanya", "Kaqya", "Kaya", "Kedya", "Kelya", "Kidya", "KyAya", "SIrya", "SIya", "SaNkya", "Sakya",
	"Samayya", "Samya", "Sankya", "Sapya", "Sikzya", "Sizya", "SlAGya", "Slizya", "Sozya", "SrAvya", "Sritya", "Srutya",
	"SuBya", "Suya", "Suzya", "Uhya", "aSya", "aYjya", "arTya", "arcya", "arhya", "arpya", "baDya", "banDya", "boDya",
	"buDya", "cArya", "cUrRya", "cakzya", "calya", "camya", "cezwya", "cihnya", "cintya", "citya", "cumbya", "cyAvya",
	"cyutya", "dApya", "dAya", "dIkzya", "dIrya", "dIvya", "dUzya", "daRqya", "dahya", "damya", "darSya", "darpya",
	"deSya", "dfSya", "dftya", "diSya", "dihya", "drAvya", "druhya", "drutya", "duhya", "dvizya", "gAhya", "gAya",
	"gIrya", "gaRayya", "gamayya", "gamya", "garjya", "gatya", "gfhya", "glAya", "gopya", "grasya", "guhya", "hArya",
	"hAsya", "hAya", "hUya", "hanya", "harzya", "hatya", "hftya", "hfzya", "hlAdya", "hutya", "hvIya", "ijya", "itya",
	"izya", "jIrya", "jIvya", "jYApya", "jYAya", "jalpya", "janayya", "janya", "japya", "jfmBya", "jitya", "kANkzya",
	"kArya", "kIrya", "kaTayya", "kalpya", "kampya", "karzya", "kftya", "kfzya", "kleSya", "kopya", "krIqya", "krIya",
	"kramya", "krandya", "kruDya", "kruSya", "kupya", "kxpya", "kzamya", "kzepya", "kzipya", "kzitya", "kzuBya",
	"kzuDya", "lIya", "lUya", "laBya", "laNGya", "lakzya", "lamBya", "lapya", "lepya", "liSya", "lihya", "lipya",
	"locya", "lopya", "luBya", "luWya", "lulya", "lupya", "mApya", "mArya", "mAya", "mIlya", "mUlya", "maRqya",
	"majjya", "mantrya", "manya", "marjya", "matya", "mfSya", "mfjya", "mfzya", "mlAya", "modya", "mozya", "muRqya",
	"mucya", "mudya", "muhya", "muzya", "nASya", "nAdya", "nIya", "naSya", "nahya", "namayya", "namya", "natya",
	"nindya", "nirAsya", "nodya", "nudya", "nutya", "pAdya", "pArya", "pAsya", "pAtya", "pAya", "pIqya", "pUjya",
	"pUrya", "pUya", "paWya", "pacya", "padya", "peSya", "piRqya", "pizya", "plAvya", "plutya", "poSya", "prIya",
	"puzya", "qIya", "rADya", "raBya", "raYjya", "racayya", "racya", "rajya", "rakzya", "ramayya", "ramya", "ricya",
	"roDya", "ropya", "ruDya", "rudya", "ruhya", "sADya", "sAdya", "sAntvya", "sArya", "sAvya", "sAya", "sIvya",
	"sTApya", "sTAya", "sUcya", "sUya", "sadya", "sajya", "sedya", "sevya", "sfjya", "sfpya", "sftya", "siDya", "sicya",
	"skanDya", "skandya", "smArya", "smftya", "snAya", "spfSya", "sraMsya", "stIrya", "staBya", "stamBya", "stftya",
	"stutya", "supya", "svAdya", "svapya", "syandya", "tAnya", "tArya", "tIrya", "tanya", "tapya", "tarjya", "tarkya",
	"tatya", "todya", "tozya", "trAsya", "trAya", "trasya", "tudya", "tuzya", "tyajya", "ucya", "uhya", "upya", "uzya",
	"vAdya", "vAhya", "vArya", "vAsya", "vAya", "vIkzya", "vacya", "vahya", "valya", "vandya", "vapya", "varDya",
	"varRya", "varjya", "vartya", "vatya", "veSya", "vedya", "vezwya", "vfRya", "vfjya", "vftya", "vfzya", "viDya",
	"viGawayya", "viSya", "vicya", "vidya", "vizya", "vrajya", "vyaDya", "vyajya", "wIkya", "yAya", "yamya", "yantrya",
	"yatya", "yuDya", "yujya", "yutya", "zWIvya",
}

// Bhāguri's upasargas without their a- (vaṣṭi bhāgurir allopam avāpyor upasargayoḥ): api and ava before a few roots.
var BhaguriForms = [3]string{"piDAya", "vagAhya", "pinahya"}

// Whether `p` is such a gerund.
func (lx *Lexicon) IsLyap(p string) bool {
	if len(p) < MinFreePada || !strings.HasSuffix(p, "ya") {
		return false
	}
	if isOneOf(p, BhaguriForms[:]) {
		return true
	}
	return lx.beginsWithUpasarga(p) && !lx.Lyap.Has(p) && lx.stripUpasargas(p, 2, WantLyap, AnyLength)
}
