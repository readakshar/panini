// Spellings that the tables and their endings give and later Sanskrit does not have as a word: inside a longer token
// each is one letter off a word that every verse has (atyam, aryam and maho for anyam, artham and mahā), and a path
// through one is a misprint far more often than a word of the Veda.

package lexicon

// Forms of words of the Veda alone: atya a steed, ápas work, arí, tana and tánas offspring, toka a child, sani a gain,
// mahas and mahi greatness, van a wood.
var VedicPieces = [49]string{
	"atya", "atyaH", "atyo", "atyaM", "atyam", "atyasya", "atyAn", "apasA", "apasaH", "apaso", "apasaM", "apasam", "apasi",
	"aryaH", "aryo", "aryaM", "aryam", "arya", "aryAH", "aryasya", "tanaH", "tano", "tanaM", "tanam", "tanA", "tanAH", "toka", "tokaH", "toko",
	"tokaM", "tokam", "tokAH", "tokAn", "toke", "tokO", "tokena", "sani", "maho", "mahi", "vanAM", "vanAm", "vanaH", "vano",
	"neta", "manti", "tamA", "jagan", "aBi", "aBI",
}

// Spellings that no word has, given by a stem of the tables that is itself a printed form or lacks its gender: anna is a
// neuter, and yatī and yatīni are what is left of kārayati and kārayanti behind a stem that sounds like their root.
var NoPieces = [35]string{
	"manAM", "manAm", "yatI", "yatIni", "namaM", "namam", "namA", "maTa", "maTaH", "maTo", "maTaM", "maTam", "maTasya", "maTAH",
	"marvA", "marva", "marvaM", "marvaH", "annaH", "anno", "praya", "yajat", "tayo", "tayaH", "yamyA", "yamya", "netaH", "sanya", "sanyaH", "sanyo", "tAtAM", "tAtAm", "tyA", "mAni", "ijasi",
}

// Nouns in -i and -u that are masculine alone, by themselves or at the end of a compound: their accusative plural is
// in -īn and -ūn (6.1.103 tasmāc chaso naḥ puṃsi), so that agnīḥ and hetūḥ are forms of none.
var Masculines = [41]string{
	"agni", "pati", "kavi", "muni", "fzi", "giri", "atiTi", "kapi", "pARi", "rASi", "raSmi", "viDi", "niDi", "saMDi", "sanDi",
	"samADi", "upADi", "vyADi", "udaDi", "jalaDi", "vahni", "arTi", "aYjali", "hetu", "manu", "vAyu", "Satru", "SiSu",
	"sinDu", "ftu", "setu", "ketu", "taru", "meru", "paSu", "bAhu", "vizRu", "BAnu", "sUnu", "mftyu", "Bikzu",
}

func loadMisread(lx *Lexicon) {
	for i := 0; i < len(VedicPieces); i++ {
		lx.NoPiece.Add(VedicPieces[i])
	}
	for i := 0; i < len(NoPieces); i++ {
		lx.NoPiece.Add(NoPieces[i])
	}
	lx.NoPiece.IndexShapes()
}

func endsAsMasculine(p string) bool {
	n := len(p)
	if n < 5 || p[n-1] != 'H' || (p[n-2] != 'I' && p[n-2] != 'U') {
		return false
	}
	var final int
	if p[n-2] == 'I' {
		final = 'i'
	} else {
		final = 'u'
	}
	for i := 0; i < len(Masculines); i++ {
		m := Masculines[i]
		k := len(m) - 1
		if int(m[k]) == final && n-2 >= k && p[n-2-k:n-2] == m[0:k] {
			return true
		}
	}
	return false
}

// Whether later Sanskrit has no such word as `p`; `token`: `p` is printed by itself, which clears it of what only a
// join of two words would make of it.
func (lx *Lexicon) isNoWord(p string, token bool) bool {
	// vātha, apyasya and apyasti are vā + atha, api + asya and api + asti, by themselves too.
	if p == "vATa" || p == "apyasya" || p == "apyasti" {
		return true
	}
	return (!token && lx.NoPiece.Has(p)) || endsAsMasculine(p)
}
