// Śivasūtra Pratyāhāra engine (Aṣṭādhyāyī 1.1.71: ādir antyena sahetā).
// Every pratyāhāra compiles down to a single uint64 bitmask -> 1 CPU instruction membership check.

package phonetics

// SivaSutras are the 14 Māheśvara / Śivasūtras in canonical order (with it-markers).
var SivaSutras = [14]string{
	"a i u Ṇ",
	"ṛ ḷ K",
	"e o Ṅ",
	"ai au C",
	"ha ya va ra Ṭ",
	"la Ṇ",
	"ña ma ṅa ṇa na M",
	"jha bha Ñ",
	"gha ḍha dha Ṣ",
	"ja ba ga ḍa da Ś",
	"kha pha cha ṭha tha ca ṭa ta V",
	"ka pa Y",
	"śa ṣa sa R",
	"ha L",
}

func maskRange(lo, hi Varna) uint64 {
	var m uint64
	for i := lo; i <= hi; i++ {
		m |= uint64(1) << i
	}
	return m
}

// Core Pāṇinian Pratyāhāra bitmasks.
func PratyaharaAc() uint64  { return maskRange(VarnaA, VarnaAu) }
func PratyaharaAk() uint64  { return maskRange(VarnaA, VarnaLl) }
func PratyaharaIk() uint64  { return maskRange(VarnaI, VarnaLl) }
func PratyaharaUk() uint64  { return maskRange(VarnaU, VarnaLl) }
func PratyaharaEn() uint64  { return VarnaBit(VarnaE) | VarnaBit(VarnaO) }
func PratyaharaAic() uint64 { return VarnaBit(VarnaAi) | VarnaBit(VarnaAu) }
func PratyaharaEc() uint64  { return PratyaharaEn() | PratyaharaAic() }
func PratyaharaHal() uint64 { return maskRange(VarnaYa, VarnaLla) }
func PratyaharaYan() uint64 { return maskRange(VarnaYa, VarnaLa) }
func PratyaharaSal() uint64 { return maskRange(VarnaSha, VarnaHa) }
func PratyaharaSar() uint64 { return maskRange(VarnaSha, VarnaSa) }

// PratyaharaJas is jaś: the voiced unaspirated stops (ja, ba, ga, ḍa, da).
func PratyaharaJas() uint64 {
	return VarnaBit(VarnaJa) | VarnaBit(VarnaBa) | VarnaBit(VarnaGa) | VarnaBit(VarnaDa) | VarnaBit(VarnaDda)
}

// PratyaharaJhas is jhaś: the voiced stops (aspirated + unaspirated).
func PratyaharaJhas() uint64 {
	return PratyaharaJas() | VarnaBit(VarnaJha) | VarnaBit(VarnaBha) | VarnaBit(VarnaGha) | VarnaBit(VarnaDha) | VarnaBit(VarnaDdha)
}

// PratyaharaKhar is khar: voiceless stops + sibilants.
func PratyaharaKhar() uint64 {
	return VarnaBit(VarnaKa) | VarnaBit(VarnaKha) | VarnaBit(VarnaCa) | VarnaBit(VarnaCha) |
		VarnaBit(VarnaTa) | VarnaBit(VarnaTha) | VarnaBit(VarnaTta) | VarnaBit(VarnaTtha) |
		VarnaBit(VarnaPa) | VarnaBit(VarnaPha) | PratyaharaSar()
}

// PratyaharaJhal is jhal: all obstruents (stops + sibilants + h).
func PratyaharaJhal() uint64 {
	return PratyaharaJhas() | PratyaharaKhar() | VarnaBit(VarnaHa)
}

// PratyaharaHas is haś: all voiced consonants.
func PratyaharaHas() uint64 {
	return PratyaharaJhas() | PratyaharaYan() | VarnaBit(VarnaHa) | VarnaBit(VarnaLla) |
		VarnaBit(VarnaNga) | VarnaBit(VarnaNya) | VarnaBit(VarnaNna) | VarnaBit(VarnaNa) | VarnaBit(VarnaMa)
}

// InPratyahara is the O(1) pratyāhāra membership check.
func InPratyahara(v Varna, mask uint64) bool {
	return VarnaBit(v)&mask != 0
}

// PratyaharaByName looks up a bitmask by IAST/ASCII name (e.g. "ac", "hal", "ik", "yan", "jas", "khar").
func PratyaharaByName(name string) uint64 {
	switch name {
	case "ac":
		return PratyaharaAc()
	case "ak":
		return PratyaharaAk()
	case "ik":
		return PratyaharaIk()
	case "uk":
		return PratyaharaUk()
	case "en", "eṅ":
		return PratyaharaEn()
	case "aic":
		return PratyaharaAic()
	case "ec":
		return PratyaharaEc()
	case "hal":
		return PratyaharaHal()
	case "yan", "yaṇ":
		return PratyaharaYan()
	case "jas", "jaś":
		return PratyaharaJas()
	case "jhas", "jhaś":
		return PratyaharaJhas()
	case "khar":
		return PratyaharaKhar()
	case "jhal":
		return PratyaharaJhal()
	case "has", "haś":
		return PratyaharaHas()
	case "sal", "śal":
		return PratyaharaSal()
	case "sar", "śar":
		return PratyaharaSar()
	}
	return 0
}
