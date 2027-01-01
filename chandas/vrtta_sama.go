// Samavṛtta catalog: the metres of four equal pādas defined by the Chandomañjarī (cm) and the
// Vṛttaratnākara (vrn), as "name|gaṇas|yati". The gaṇa letters are those of the sūtras (m y r s t j b n, l g;
// b is bha); yati are the pauses inside the pāda, counted in syllables from its start, where a treatise
// states them. After each row, the verses that define it. Data only: vrtta_misc.go has the synonyms.

package chandas

// Sorted by pāda length; within one length the metres of SamaCore come first.
var Sama = [...]string{
	// 1
	"Śrī|g|", // cm 2.1, vrn 3.1
	// 2
	"Strī|gg|", // cm 2.3, vrn 3.2
	// 3
	"Nārī|m|", // cm 2.5, vrn 3.3
	"Mṛgī|r|", // cm 2.7, vrn 3.4
	// 4
	"Kanyā|mg|", // cm 2.9, vrn 3.5
	"Satī|ng|",  // cm 2.11
	// 5
	"Paṅkti|bgg|", // cm 2.13, vrn 3.6
	"Priyā|slg|",  // cm 2.15
	// 6
	"Tanumadhyā|ty|",  // cm 2.17, vrn 3.7
	"Śaśivadanā|ny|",  // cm 2.19, vrn 3.8
	"Somarājī|yy|",    // cm 2.21
	"Vidyullekhā|mm|", // cm 2.23, vrn 3.9
	"Vasumatī|ts|",    // vrn 3.10
	// 7
	"Madhumatī|nng|",    // cm 2.25, vrn 3.13
	"Kumāralalitā|jsg|", // cm 2.27, vrn 3.14
	"Madalekhā|msg|",    // cm 2.29, vrn 3.11
	"Haṃsamālā|srg|",    // vrn 3.12
	"Cūḍāmaṇi|tbg|",     // vrn 3.15
	// 8
	"Citrapadā|bbgg|",   // cm 2.31, vrn 3.16
	"Māṇavaka|btlg|",    // cm 2.33, vrn 3.18
	"Vidyunmālā|mmgg|4", // cm 2.35, vrn 3.17
	"Samānikā|rjgl|",    // cm 2.37, vrn 3.20
	"Pramāṇikā|jrlg|",   // cm 2.39, vrn 3.21
	"Gajagati|nblg|",    // cm 2.41
	"Haṃsaruta|mngg|",   // vrn 3.19
	// 9
	"Bhujagaśiśubhṛtā|nnm|7", // cm 2.43, vrn 3.24
	"Maṇimadhya|bms|",        // cm 2.45
	"Bhujaṅgasaṅgatā|sjr|",   // cm 2.47
	"Halamukhī|rns|3",        // vrn 3.23
	"Bhadrikā (9)|rnr|",      // vrn 3.25
	// 10
	"Rukmavatī|bmsg|5",   // cm 2.49, vrn 3.29
	"Mattā|mbsg|4",       // cm 2.51, vrn 3.30
	"Tvaritagati|njng|",  // cm 2.53
	"Manoramā|nrjg|",     // cm 2.55, vrn 3.31
	"Śuddhavirāj|msjg|",  // vrn 3.26
	"Paṇava|mnyg|5",      // vrn 3.27
	"Mayūrasāriṇī|rjrg|", // vrn 3.28
	"Upasthitā|tjjg|2",   // vrn 3.32
	// 11
	"Indravajrā|ttjgg|",        // cm 2.57, vrn 3.33
	"Upendravajrā|jtjgg|",      // cm 2.59, vrn 3.34
	"Śālinī|mttgg|4",           // cm 2.70, vrn 3.38
	"Rathoddhatā|rnrlg|",       // cm 2.78, vrn 3.42
	"Sumukhī|njjlg|",           // cm 2.68, vrn 3.36
	"Dodhaka|bbbgg|",           // cm 2.82, vrn 3.37
	"Vātormī|mbtgg|4",          // cm 2.72, vrn 3.39
	"Bhramaravilasita|mbnlg|4", // cm 2.74, vrn 3.41
	"Anukūlā|btngg|5",          // cm 2.76, vrn 3.40 3.46
	"Svāgatā|rnbgg|",           // cm 2.80, vrn 3.43
	"Moṭanaka|tjjlg|",          // cm 2.84
	"Śyenī|rjrlg|",             // cm 2.86
	"Vṛttā|nnsgg|",             // vrn 3.44
	"Bhadrikā (11)|nnrlg|",     // vrn 3.45
	"Upasthita|jstgg|",         // vrn 3.47
	"Upacitra (sama)|ssslg|",   // vrn 3.48
	"Kupuruṣajanitā|nnrgg|",    // vrn 3.49
	"Anavasitā|nybgg|",         // vrn 3.50
	// 12
	"Vaṃśastha|jtjr|",        // cm 2.90, vrn 3.52
	"Indravaṃśā|ttjr|",       // cm 2.92, vrn 3.53
	"Bhujaṅgaprayāta|yyyy|",  // cm 2.96, vrn 3.60
	"Drutavilambita|nbbr|",   // cm 2.106, vrn 3.55
	"Toṭaka|ssss|",           // cm 2.98, vrn 3.54
	"Candravartma|rnbs|4",    // cm 2.88, vrn 3.51
	"Puṭa|nnmy|8",            // vrn 3.56
	"Pramuditavadanā|nnrr|7", // cm 2.108, vrn 3.57 3.70
	"Kusumavicitrā|nyny|6",   // cm 2.110, vrn 3.58
	"Jaloddhatagati|jsjs|6",  // cm 2.94, vrn 3.59
	"Sragviṇī|rrrr|",         // cm 2.100, vrn 3.61
	"Priyaṃvadā|nbjr|",       // vrn 3.62
	"Maṇimālā|tyty|6",        // cm 2.116, vrn 3.63
	"Lalitā|tbjr|",           // vrn 3.64
	"Pramitākṣarā|sjss|",     // cm 2.104, vrn 3.65
	"Ujjvalā|nnbr|",          // vrn 3.66
	"Vaiśvadevī|mmyy|5",      // cm 2.102, vrn 3.67
	"Jaladharamālā|mbsm|4",   // cm 2.118, vrn 3.68
	"Navamālikā|njby|",       // vrn 3.69
	"Mālatī|njjr|",           // cm 2.114, vrn 3.71
	"Tāmarasa|njjy|",         // cm 2.112, vrn 3.72
	// 13
	"Praharṣiṇī|mnjrg|3",   // cm 2.120, vrn 3.74
	"Rucirā|jbsjg|4",       // cm 2.122, vrn 3.75
	"Kṣamā|nnttg|7",        // cm 2.130, vrn 3.73
	"Mattamayūra|mtysg|4",  // cm 2.124, vrn 3.76
	"Mañjubhāṣiṇī|sjsjg|",  // cm 2.128 2.134, vrn 3.77
	"Caṇḍī|nnssg|",         // cm 2.126
	"Kalahaṃsa|sjssg|",     // cm 2.132
	"Mṛgendramukha|njjrg|", // cm 2.136
	// 14
	"Vasantatilakā|tbjjgg|",    // cm 2.140, vrn 3.81
	"Asambādhā|mtnsgg|5",       // cm 2.138, vrn 3.78
	"Aparājitā|nnrslg|7",       // cm 2.142, vrn 3.79
	"Praharaṇakalikā|nnbnlg|7", // cm 2.144, vrn 3.80
	"Induvadanā|bjsngg|",       // vrn 3.83
	"Lolā|msmbgg|7",            // cm 2.148, vrn 3.84
	"Vāsantī|mtnmgg|",          // cm 2.146
	"Nāndīmukhī|nnttgg|7",      // cm 2.150
	// 15
	"Mālinī|nnmyy|8",      // cm 2.158, vrn 3.87
	"Śaśikalā|nnnns|",     // cm 2.152 2.154 2.156, vrn 3.85
	"Prabhadraka|njbjr|",  // vrn 3.88
	"Elā|sjnny|5",         // vrn 3.89
	"Candralekhā|mrmyy|7", // cm 2.166, vrn 3.90
	"Līlākhela|mmmmm|",    // cm 2.160
	"Vipinatilaka|nsnrr|", // cm 2.162
	"Tūṇaka|rjrjr|",       // cm 2.164
	"Citrā|mmmyy|",        // cm 2.168
	// 16
	"Ṛṣabhagajavilasita|brnnng|7", // cm 2.172, vrn 3.91
	"Vāṇinī|njbjrg|",              // cm 2.180, vrn 3.92
	"Citra|rjrjrl|",               // cm 2.170
	"Cakitā|bsmtng|8",             // cm 2.174
	"Pañcacāmara|jrjrjg|",         // cm 2.176
	"Madanalalitā|mbnmng|4,10",    // cm 2.178
	"Pravaralalita|ymnsrg|",       // cm 2.182
	"Acaladhṛti|nnnnnl|",          // cm 2.184
	"Garuḍaruta|njbjtg|",          // cm 2.186
	// 17
	"Śikhariṇī|ymnsblg|6",         // cm 2.188, vrn 3.93
	"Mandākrāntā|mbnttgg|4,10",    // cm 2.194, vrn 3.97
	"Hariṇī|nsmrslg|6,10",         // cm 2.196, vrn 3.96
	"Pṛthvī|jsjsylg|8",            // cm 2.190, vrn 3.94
	"Vaṃśapatrapatita|brnbnlg|10", // cm 2.192, vrn 3.95
	"Nardaṭaka|njbjjlg|",          // cm 2.198 2.200, vrn 3.98 3.99
	"Hāriṇī|mbnmylg|4,10",         // cm 2.202
	"Bhārākrāntā|mbnrslg|4,10",    // cm 2.204
	// 18
	"Kusumitalatāvellitā|mtnyyy|5,11", // cm 2.206, vrn 3.100
	"Nandana|njbjrr|11",               // cm 2.208
	"Nārāca|nnrrrr|",                  // cm 2.210
	"Citralekhā|mbnyyy|",              // cm 2.212
	"Śārdūlalalita|msjsts|12",         // cm 2.214
	// 19
	"Śārdūlavikrīḍita|msjsttg|12",   // cm 2.220, vrn 3.101
	"Meghavisphūrjitā|ymnsrrg|6,12", // cm 2.216
	"Chāyā|ymnsttg|6,12",            // cm 2.218
	"Surasā|mrbnyng|7,14",           // cm 2.222
	"Phulladāman|mggnnttgg|5,12",    // cm 2.224
	// 20
	"Suvadanā|mrbnyblg|7,14", // cm 2.226, vrn 3.102
	"Gītikā|sjjbrslg|",       // cm 2.228
	"Vṛtta|rjrjrjgl|",        // cm 2.230, vrn 3.103
	"Śobhā|ymnnttgg|6,13",    // cm 2.232
	// 21
	"Sragdharā|mrbnyyy|7,14", // cm 2.234, vrn 3.104
	"Sarasī|njbjjjr|",        // cm 2.236
	// 22
	"Haṃsī|mmggnnnngg|8",   // cm 2.238
	"Madirā|bbbbbbbg|",     // cm 2.240
	"Bhadraka|brnrnrng|10", // vrn 3.105
	// 23
	"Adritanayā|njbjbjblg|11",   // cm 2.242, vrn 3.106
	"Mattākrīḍā|mmtnnnnlg|8,13", // cm 2.244, vrn 3.107
	// 24
	"Tanvī|btnsbbny|5,12", // cm 2.246, vrn 3.108
	// 25
	"Krauñcapadā|bmsbnnnng|5,10,18", // cm 2.248, vrn 3.109
	// 26
	"Bhujaṅgavijṛmbhita|mmtnnnrslg|8,19", // cm 2.250, vrn 3.110
	"Apavāha|mnnnnnnsgg|9,15,21",         // vrn 3.111
}

// SamaStart is the first row of each pāda length; the rows of length q are SamaStart[q]..SamaStart[q+1].
var SamaStart = [...]int{
	0, 0, 1, 2, 4, 6, 8, 13, 18, 25, 30, 38, 56, 77,
	85, 93, 102, 111, 119, 124, 129, 133, 135, 138, 140, 141, 142, 144,
}

// SamaCore is how many rows at the head of each length are the common classical metres, the only ones tried on Vedic text
// at the pāda lengths it uses itself.
var SamaCore = [...]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 5, 2, 1, 1, 0, 4, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0}
