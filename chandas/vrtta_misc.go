// Catalog of the metres with unlike pādas, of the samavṛttas that mix, and of second names. Data only.
// Chandomañjarī (cm) and Vṛttaratnākara (vrn) verses that define a row follow it.

package chandas

// Ardhasamavṛtta, "name|odd pāda/even pāda". The first ArdhaCore rows are also tried on Vedic text.
const ArdhaCore = 3

var Ardha = [...]string{
	"Puṣpitāgrā|nnry/njjrg", // cm 3.9, vrn 4.10
	"Viyoginī|ssjg/sbrlg",   // cm 3.11
	"Aupacchandasika|ssjgg/sbry",
	"Upacitra|ssslg/bbbgg",         // cm 3.1, vrn 4.1
	"Drutamadhyā|bbbgg/njjy",       // vrn 4.2
	"Vegavatī|sssg/bbbgg",          // cm 3.3, vrn 4.3
	"Bhadravirāj|tjrg/msjgg",       // vrn 4.4
	"Ketumatī|sjsg/brngg",          // vrn 4.5
	"Ākhyānakī|ttjgg/jtjgg",        // vrn 4.6
	"Viparītākhyānakī|jtjgg/ttjgg", // vrn 4.7
	"Hariṇaplutā|ssslg/nbbr",       // cm 3.5, vrn 4.8
	"Aparavaktra|nnrlg/njjr",       // cm 3.7, vrn 4.9
	"Yavamatī|rjrj/jrjrg",          // vrn 4.11
}

// Viṣamavṛtta, "name|pāda 1/pāda 2/pāda 3/pāda 4". The last four are the Padacaturūrdhva metres, whose pādas of
// 8, 12, 16 and 20 syllables are all laghu but for two gurus at the end.
var Visama = [...]string{
	"Udgatā|sjsl/nsjg/bnjlg/sjsjg",              // cm 4.3, vrn 5.6
	"Saurabhaka|sjsl/nsjg/rnbg/sjsjg",           // cm 4.5, vrn 5.7
	"Lalita|sjsl/nsjg/nnss/sjsjg",               // cm 4.7, vrn 5.8
	"Upasthitapracupita|msjbgg/snjrg/nns/nnnjy", // vrn 5.9
	"Vardhamāna|msjbgg/snjrg/nnsnns/nnnjy",      // vrn 5.10
	"Śuddhavirāḍṛṣabha|msjbgg/snjrg/tjr/nnnjy",  // vrn 5.11
	"Āpīḍa|nngg/nnnlgg/nnnnllgg/nnnnnngg",
	"Kalikā|nnnlgg/nngg/nnnnllgg/nnnnnngg",
	"Lavalī|nnnlgg/nnnnllgg/nngg/nnnnnngg",
	"Amṛtadhārā|nnnlgg/nnnnllgg/nnnnnngg/nngg",
}

// Samavṛttas whose pādas mix freely in one verse, an exact Upajāti: "name|name|gaṇas|yati|name of the mixture".
var Upajati = [...]string{
	"Indravajrā|Upendravajrā|ttjgg/jtjgg||",
	"Vaṃśastha|Indravaṃśā|jtjr/ttjr||",
	"Śālinī|Vātormī|mttgg/mbtgg|4|Upajāti (Śālinī-Vātormī)",
	"Rathoddhatā|Svāgatā|rnrlg/rnbgg||Upajāti (Rathoddhatā-Svāgatā)",
}

// Other names of one pattern, "name|names".
var Synonyms = [...]string{
	"Anukūlā|Śrī / Mauktikamālā",
	"Pramuditavadanā|Mandākinī / Prabhā",
	"Kṣamā|Candrikā",
	"Mañjubhāṣiṇī|Prabodhitā",
	"Śaśikalā|Srak / Maṇiguṇanikara",
	"Nardaṭaka|Kokilaka",
	"Adritanayā|Aśvalalita",
	"Viyoginī|Sundarī",
	"Aupacchandasika|Mālabhāriṇī",
}
