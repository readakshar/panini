// The verb of the Veda by rule: a stem that a sūtra makes of a known root, and the endings that follow it. The stems are
// those that the CC0-dedicated editions print (VEDA_VERB_STEMS of veda_words.go, by tools/gen_veda.py, which reads the
// endings here); with a stem all its endings are read, printed there or not. In a Vedic text only.

package lexicon

// The a-aorist (3.1.52-59 aṅ), the reduplicated one (3.1.48 caṅ) and that in -sa (3.1.45 ksa), and the same stems as a
// subjunctive, an injunctive and an optative (3.4.7 liṅarthe leṭ, 3.4.94 leṭo 'ḍāṭau, 6.4.75, 3.1.86 liṅy āśiṣy aṅ):
// gamāma, vocema, dīdharat, mṛkṣata. The desiderative (3.1.5-7 san) has these endings too: vivāsati.
var VedaThematicPast = [14]string{"at", "aH", "an", "am", "Ama", "Ava", "ata", "atam", "atAm", "anta", "aTAH", "Amahi", "e", "etAm"}

var VedaThematicEnds = [33]string{
	"ati", "asi", "Ami", "anti", "aTaH", "ate", "ase", "ante", "atu", "antu", "asva", "aDvam", "antAm", "Ati", "Asi", "At",
	"AH", "An", "Ani", "Amahe", "AmahE", "et", "eH", "ema", "eta", "etam", "eyam", "eyuH", "emahi", "eya", "Ate", "AtE", "ADvE",
}

var VedaDesiderativeParticiples = [16]string{
	"antam", "antaH", "antA", "atA", "ate", "ataH", "atAm", "antI", "antIm", "antIH", "atI", "atIm", "atIH", "amAnaH", "amAnam", "amAnAH",
}

// The s-aorist (3.1.44 cleḥ sic) and the subjunctive in -s- (3.1.34 sib bahulaṃ leṭi): ajaiṣma, neṣat, maṃsīmahi.
var VedaSPast = [10]string{"It", "IH", "am", "uH", "ma", "va", "ata", "i", "mahi", "AtAm"}

var VedaSEnds = [10]string{"at", "ati", "ate", "an", "aH", "asi", "ase", "Ama", "Iya", "Imahi"}

// The same with iṭ (7.2.35): akramiṣam, vadhīt, janiṣīṣṭa.
var VedaIsPast = [10]string{"izam", "It", "IH", "izma", "izwa", "izwam", "izwAm", "izuH", "izi", "izata"}

var VedaIsEnds = [7]string{"izat", "izaH", "izAma", "izIya", "izImahi", "izIzwa", "izIzWAH"}

// The perfect (3.4.6 chandasi luṅ-laṅ-liṭaḥ), its optative, and its participles (3.2.106-107 liṭaḥ kānaj vā, kvasuś ca):
// vāvṛdhuḥ, vavṛtyāt, sasṛvāṃsam, tatṛṣāṇaḥ.
var VedaPerfectEnds = [23]string{
	"a", "Ta", "iTa", "aTuH", "atuH", "uH", "ma", "ima", "e", "ize", "ise", "ire", "re", "Ate", "imahe", "yAt", "yAm", "yAma",
	"yuH", "yAH", "Ita", "Imahi", "yAtam",
}

var VedaPerfectParticiples = [16]string{
	"vAn", "ivAn", "vAMsam", "vAMsaH", "vAMsA", "ivAMsam", "ivAMsaH", "uzaH", "uzA", "uze", "uzI", "uzIm", "uzIH", "uzAm", "uzi", "uzoH",
}

// The intensive (3.1.22 yaṅ, 2.4.74 yaṅo 'ci ca, 7.4.65): johavīti, marmṛjyate, carkṛṣat.
var VedaIntensiveEnds = [15]string{"at", "aH", "ati", "atam", "an", "Iti", "Imi", "Imahi", "ma", "mi", "ti", "hi", "Di", "yate", "yante"}

var VedaIntensiveParticiples = [7]string{"ataH", "atI", "atIm", "atIH", "yamAnaH", "yamAnam", "yamAnA"}

// Of the middle voice, after a perfect or an intensive (3.2.106 kānac, 3.4.78): vāvṛdhānaḥ, marmṛjānaḥ.
var VedaAnaParticiples = [10]string{"AnaH", "Anam", "AnA", "AnAH", "Anasya", "AnAya", "AnAn", "AnAsaH", "Ane", "Anezu"}

const MinVedaFormed = 6 // letters of a form that no edition need print: a shorter one is a misprint of too many

const CostVedaFormed = 20 // of a form that the stem tells of, over what the stem costs

// Adds each stem with each of `ends`, behind the augment where `past` (6.4.71), as words of the kind `kind`.
func addVedaForms(lx *Lexicon, stem string, cost int, ends []string, kind byte, past bool) {
	if past && isSlpVowel(stem[0]) { // E-, O- (6.4.72): no stem in a consonant's place
		return
	}
	var form []byte
	for i := 0; i < len(ends); i++ {
		e := ends[i]
		if clashesWithT(stem, e) {
			continue
		}
		form = form[:0]
		if past {
			form = append(form, 'a')
		}
		form = append(form, stem...)
		natva := len(e) > 2 && e[1] == 'n' && e[0] == 'A' && causesNatva(stem)
		if natva {
			form = append(form, "AR"...)
		}
		form = append(form, func() string {
			if natva {
				return e[2:]
			} else {
				return e
			}
		}()...)
		if len(form) < MinVedaFormed {
			continue
		}
		lx.addVedaWord(string(form), cost, kind)
	}
}

// The forms of a stem of VEDA_VERB_STEMS, whose first letter names its class.
func addVedaVerb(lx *Lexicon, row string, listed int) {
	stem := row[1:]
	cost := listed + CostVedaFormed
	switch row[0] {
	case 'a', 'd':
		addVedaForms(lx, stem, cost, VedaThematicPast[:], KindVerb, true)
		addVedaForms(lx, stem, cost, VedaThematicPast[:], KindVerb, false)
		addVedaForms(lx, stem, cost, VedaThematicEnds[:], KindVerb, false)
		if row[0] == 'd' {
			addVedaForms(lx, stem, cost, VedaDesiderativeParticiples[:], KindNominal, false)
		}
	case 's':
		addVedaForms(lx, stem, cost, VedaSPast[:], KindVerb, true)
		addVedaForms(lx, stem, cost, VedaSPast[:], KindVerb, false)
		addVedaForms(lx, stem, cost, VedaSEnds[:], KindVerb, false)
	case 'i':
		addVedaForms(lx, stem, cost, VedaIsPast[:], KindVerb, true)
		addVedaForms(lx, stem, cost, VedaIsPast[:], KindVerb, false)
		addVedaForms(lx, stem, cost, VedaIsEnds[:], KindVerb, false)
	case 'p':
		addVedaForms(lx, stem, cost, VedaPerfectEnds[:], KindVerb, false)
		addVedaForms(lx, stem, cost, VedaPerfectParticiples[:], KindNominal, false)
		addVedaForms(lx, stem, cost, VedaAnaParticiples[:], KindNominal, false)
	case 'n':
		addVedaForms(lx, stem, cost, VedaIntensiveEnds[:], KindVerb, false)
		addVedaForms(lx, stem, cost, VedaIntensiveParticiples[:], KindNominal, false)
		addVedaForms(lx, stem, cost, VedaAnaParticiples[:], KindNominal, false)
	default:
	}
}
