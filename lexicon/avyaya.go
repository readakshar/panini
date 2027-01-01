// Core Avyayas (indeclinables), the 22 Pāṇinian Upasargas (prādayaḥ, 1.4.58),
// and core Sarvanāma (pronominal) forms in SLP1.

package lexicon

var CoreAvyayas = [64]string{
	"ca", "vA", "tu", "hi", "na", "mA", "api", "eva", "evam", "iti",
	"yadi", "ced", "aTa", "tatra", "yatra", "kutra", "sarvatra", "tadA", "yadA", "kadA",
	"sadA", "adya", "yaTA", "taTA", "kaTam", "kim", "kutaH", "ataH", "tataH", "yataH",
	"iva", "saha", "vinA", "namaH", "svAhA", "svaDA", "om", "ha", "sma", "u",
	"vE", "nu", "svid", "id", "aDa", "uta", "no", "punar", "puraH", "purA",
	"antar", "bahis", "prAtar", "sAyam", "alam", "Kalu", "kila", "nUnam", "prAyaH", "tUzRIm",
	"cEva", "nEva", "taTEva", "yaTEva",
}

const UpasargaHeads = 0x69401200000002 // the first letters of CORE_UPASARGAS: A a d n p s u v

var CoreUpasargas = [26]string{
	"pra", "parA", "apa", "sam", "saM", "anu", "ava", "nis", "nir", "niH",
	"dus", "dur", "duH", "vi", "A", "ni", "aDi", "api", "ati", "su",
	"ud", "ut", "aBi", "prati", "pari", "upa",
}
