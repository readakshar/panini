// Short words of later Sanskrit that a grammar has (samit, jetā, suṣvāpa) and no table here derives, each printed by itself in
// several of the CC0 works that the tables are trained on. They are too short to be looked for inside a token: only a
// printed token is read as one.

package lexicon

var WholeWords = [234]string{
	// nominals
	"daDat", "dadat", "vidan", "Bajan", "nayan", "jetA", "trAtA", "yantA", "jawI", "tapI", "samit", "ftvik", "sarpiH", "sarpizA", "BIH", "gIH",
	"pUH", "ASAH", "acCa", "vawe", "tawe", "BAle", "keSe", "nATe", "kaRWe", "dive", "vipatsu", "muDA", "kruDA", "gArgi", "tAvanti", "mahAnti",
	"balavanti", "pumAMso", "pumAMsaH", "nErftyAM", "gORyA", "pitarO", "nfByo", "nfByaH", "tridinaM", "maheSituH", "viBuDaH", "ruzaH", "kruDaH", "Sriyo",
	"BruvaH", "BruvO", "Buvo",
	// finite verbs and gerunds
	"suzvApa", "svapiti", "rodizi", "viSvasiti", "samASvasihi", "viSinazwi", "prasajyeta", "prasajyate", "prIyante", "prIyatAM", "prIyatAm",
	"sehe", "ayantu", "vAnti", "vAtu", "Ahara", "Aroha", "gamaya", "praSADi", "SADi", "boDi", "Acakzva", "SfRuDvaM", "draQayati", "ehyehi", "arhaTa",
	"dApayet", "niDApayet",
	// the same of two or more works
	"ahaH", "ahaSca", "dviH", "ekAM", "kilvizI", "Svasan", "mAgaDI", "gADiH", "suziH", "jyok", "syaH", "mAmikA", "virAw", "samrAw",
	"AtmaBUH", "janmaBUH", "dampatyoH", "daMpatyoH", "mAtApitroH", "mAtApitfByAM", "yUnAM", "santO", "pitfRAM", "nFRAM", "nfRAM", "ahiH",
	"fjuH", "fcaM", "saMvit", "saMvidA", "enasA", "lokI", "kfpAluH", "vyasuH", "sakTinI", "jAnunI", "jAnvoH", "uwaje", "mAtAmahI",
	"camUpatiH", "gopatiH", "vAkpatiH", "drAkzA", "niSAmekAM", "dviWaH", "ISitA", "vinetA", "smartA", "kretA", "sektA", "yoktA", "hasitA",
	"AdAtA", "pAlayitrI", "varayitrI", "prahasan", "dahan", "vindan", "lihan", "krAman", "jAnAnA", "muzA", "bruvantu", "sASrunayanaH",
	"dvitrA", "vyAttaM", "adBiH", "mfqAnI", "SAtodarI", "sudatI", "sarojinI", "cEtraM", "yavIyasI", "laGIyasA", "mahAntyapi", "vastunI",
	"jyotizI", "vapUMzi", "havIzi", "anIkinI", "samarotTAni", "kzamasva", "GIraH", "pratipadi", "parvaRi", "SraddaDAti", "saMskaroti",
	"vikasati", "sriyate", "nidrAti", "sparDate", "jugupsate", "avAdIt", "cakAse", "sehire", "virejatuH", "UcatuH", "vavuH", "prajigAya",
	"nanarda", "ninAya", "spfhayanti", "spfhayate", "brUma", "hiMsIt", "upAssva", "BinDi", "kfDi", "prIRayati", "prIRaya", "homayet",
	"lepayet", "vAcayet", "parivezayet", "sampradApayet", "nimajya", "vyapASritya", "samAliNgya", "samutTApya", "pratyutTAya", "jAnIyAma",
	"vyApriyate", "AcakANkze", "ASvAsayAmAsa", "vAcayAmAsa", "visarjayitvA", "nivedayitvA", "mokzayitvA", "vaYcayitvA", "dUzayitvA",
	"lepayitvA", "vimocayitvA", "nivartayitvA", "dApayitvA", "BaNktvA", "siktvA", "kzAtvA", "KanitvA", "SikzayitvA", "mokzayizyati",
	"Darizyati", "Palizyati", "prApsyAsi", "pragalBate", "dUyase", "jAnIze", "ajanizwa", "prasehe", "jaGnire", "biBrataM", "Sape", "kzipa",
	"viDyati", "adanti", "dAnuM", "mAzAH", "dvirvacanaM",
}

func loadWholeWords(lx *Lexicon) {
	for i := 0; i < len(WholeWords); i++ {
		lx.WholeWords.Add(WholeWords[i])
	}
	lx.WholeWords.IndexShapes()
}
