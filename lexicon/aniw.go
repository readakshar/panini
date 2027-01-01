// Stems of the verb that the gaṇa tables do not list, by the grammar of their formation.

package lexicon

// The strong stem of the roots without the augment i (7.2.10 ekāca upadeśe 'nudāttāt), as it stands before t and s:
// guṇa (7.3.84, 7.3.86), or ra and rā for ṛ (6.1.58 sṛjidṛśor jhaly am akiti), and the final that sandhi gives it (8.2.30
// coḥ kuḥ, 8.2.36 vraścabhrasja-, 8.4.55 khari ca). bhoktum, bhokṣyati, bhoktā, bhoktavya; draṣṭum, drakṣyati.
var AniwStems = [168]string{
	"Ap", "BA", "BaNk", "Bak", "Bant", "Bar", "Be", "Bet", "Boj", "Bok", "Bot", "Cet", "DA", "Dak", "Dar", "Dek", "Dok",
	"DyA", "Gas", "Gat", "GrA", "Ket", "KyA", "Sap", "Sek", "Sez", "Slek", "Slez", "Sod", "Sok", "Sot", "Soz", "Sro",
	"at", "band", "bod", "ce", "cyo", "dA", "daMz", "daNk", "dag", "deg", "dek", "dez", "dog", "dok", "doz", "drak",
	"draz", "dro", "dvek", "dvez", "gA", "gaM", "gan", "grahI", "hA", "han", "har", "ho", "hre", "jYA", "je", "kar",
	"kark", "karz", "krak", "kraz", "kre", "krod", "krok", "krot", "kroz", "kze", "kzep", "kzod", "kzot", "lab", "lap",
	"lep", "lop", "mA", "mArk", "mArz", "maM", "maNk", "man", "mar", "mok", "mrak", "mraz", "naM", "nad", "nan", "nat",
	"ne", "not", "pA", "pak", "pat", "pek", "pez", "plo", "pok", "poz", "rAd", "rAt", "raM", "raNk", "rab", "ran",
	"rap", "rek", "rod", "rok", "rot", "sAd", "sAt", "sTA", "saNk", "sar", "sarp", "sat", "sed", "sek", "set", "smar",
	"sme", "snA", "snek", "so", "sparz", "sprak", "spraz", "srak", "srap", "sraz", "star", "sto", "svap", "tap", "tarI",
	"tok", "tot", "toz", "trA", "tyak", "vA", "vak", "vap", "var", "varI", "vas", "vat", "vek", "vet", "vez", "vyad",
	"vyat", "yA", "yaM", "yak", "yan", "yaz", "yod", "yok", "yot",
}

// Present stems: the passive in -ya- with the changes of 7.4.25 akṛtsārvadhātukayor dīrghaḥ (śrūyate), 7.4.28 riṅ
// (kriyate), 7.4.29 guṇa (smaryate) and 7.1.100 ṝta id dhātoḥ (śīryate); roots of the fourth class (śudhyati), of the first
// (ghaṭate, spardhate), and the present of i with parā (8.2.19 palāyate).
var YakStems = [123]string{
	"Apnuv", "BAs", "Bikz", "BrAj", "BrAmy", "BraSy", "Briy", "Driy", "Gaw", "Pal", "SAmy", "SIry", "SaNk",
	"Samy", "Sikz", "Slizy", "SoB", "Soc", "SrAmy", "SrIR", "SrUy", "SuDy", "Suzy", "Uh", "aSn", "arj", "buDy", "cIy",
	"cal", "dAmy", "dIp", "dIry", "dfpy", "driy", "druhy", "duzy", "fcC", "gIry", "gacC", "garj", "gfDy", "gfhR", "hIy",
	"hUy", "hfzy", "hriy", "icC", "jAgary", "jAn", "jIry", "jIy", "jalp", "jval", "kAS", "kIry", "kUrd", "kamp",
	"klAmy", "kliSy", "krIR", "krand", "kriy", "kruDy", "kupy", "kvaR", "kzAmy", "kzuDy", "lag", "lal", "lamB", "lamb",
	"las", "lok", "luB", "luW", "lupy", "mAdy", "mod", "mriy", "muhy", "muzR", "nIy", "naSy", "naw", "nind", "pUry",
	"paW", "palAy", "pfcC", "pluz", "prIR", "puzR", "puzy", "rADy", "rAj", "raR", "rajy", "roc", "ruc", "siDy", "sidDy",
	"samIh", "skal", "smary", "snihy", "spand", "spard", "stIry", "stUy", "stan", "stary", "svan", "syand", "tAmy", "tIry",
	"tarj", "tfpy", "tuzy", "vand", "varj", "vraj", "yacC", "yuDy",
}
