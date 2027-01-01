// Words that are one although two shorter ones fit their letters: proper names, and derivatives whose suffix looks
// like a word (hant-āram, tattva-taḥ, dīpti-mantam).

package lexicon

import "strings"

// Proper names (saṃjñā): of the persons and places of the epics, of the seers and gods, and of Kālidāsa's geography.
// A name is one lexical unit whatever its letters spell (vṛka + udara, dhṛta + rāṣṭra), so the lattice reads its forms
// as one cheap word and never as the compound; an epithet that says what it means (puruṣa + uttama, hima + acala) is
// no name and is divided. Written from the public-domain texts themselves; a stem with a nasal before a stop stands
// in both spellings.
var SamjnaStems = [15]string{
	"DftarAzwra kurukzetra kfpa duryoDana yuyuDAna virAwa drupada Dfzwaketu cekitAna kASirAja purujit kuntiBoja",
	"yuDAmanyu uttamOjas sOBadra drOpadeya aSvatTAman vikarRa sOmadatti hfzIkeSa pAYcajanya devadatta",
	"vfkodara anantavijaya yuDizWira sahadeva suGoza maRipuzpaka SiKaRqin Dfzwadyumna DfzwadyuMna sAtyaki",
	"guqAkeSa DanaMjaya DanaYjaya maDusUdana janArdana vAsudeva vArzReya paraMtapa parantapa saMjaya saYjaya",
	"nArAyaRa citraraTa uccEHSravas ErAvata vAsuki prahlAda vEnateya jAhnavI bfhaspati hiraRyagarBa",
	"prajApati vESvAnara jAtavedas mAtariSvan viSvakarman viSvAmitra jamadagni paraSurAma BaradvAja",
	"yAjYavalkya naciketas Svetaketu uddAlaka daSaraTa ayoDyA SatruGna sugrIva viBIzaRa kumBakarRa indrajit",
	"hanumat lakzmaRa rAvaRa vAlmIki ikzvAku himAlaya hastinApura indraprasTa dvArakA maTurA vfndAvana",
	"rAmagiri alakA kElAsa ujjayinI vidiSA daSapura daSArRa AmrakUwa citrakUwa vetravatI nirvinDyA ganDavatI",
	"carmaRvatI brahmAvarta kanaKala mahAkAla devagiri aruMDatI arunDatI kArttikeya purUravas SakuntalA",
	"duzyanta duzmanta sudakziRA indumatI aMgiras aNgiras pulastya vasizWa mArkaRqeya Sukadeva",
	"balarAma yaSodA devakI vasudeva rukmiRI satyaBAmA praDyumna anirudDa aBimanyu Gawotkaca",
	"jayadraTa BUriSravas Salya Sakuni duHSAsana vidura gAnDArI kuntI mAdrI drOpadI suBadrA uttarA",
	"parIkzit janamejaya vESampAyana vESaMpAyana SOnaka lomaharzaRa nEmiza ugraSravas kurunandana",
	"arjuna BIzma pARqava kOrava keSava mADava govinda kOnteya nakula BArata parASara narasiMha",
}

// Loads the names as stems of their own, declined and compounded like any other. `attested`: only those that the
// corpus has as stems already, for a lexicon of strict provenance.
func LoadNames(lx *Lexicon, attested bool) {
	for i := 0; i < len(SamjnaStems); i++ {
		row := SamjnaStems[i]
		a := 0
		for k := 0; k < len(row)+1; k++ {
			if k == len(row) || row[k] == ' ' {
				if !attested || lx.Samasa.Find(row[a:k]) >= 0 {
					lx.Names.Add(row[a:k])
					addMember(lx, row[a:k])
				}
				a = k + 1
			}
		}
	}
}

var AgentEnds = [6]string{"Aram", "AraM", "ArO", "AraH", "Aras", "uH"}

// Whether `base` and -um make the infinitive of a root under its upasargas: kart-, bhokt-, draṣṭ-, labdh-, voḍh-.
func (lx *Lexicon) isTumStem(base string, tum *[]byte) bool {
	if len(base) < 2 || (base[len(base)-1] != 't' && base[len(base)-1] != 'w' && base[len(base)-1] != 'D' && base[len(base)-1] != 'Q') {
		return false
	}
	*tum = (*tum)[:0]
	*tum = append(*tum, base...)
	*tum = append(*tum, "um"...)
	return lx.isKrtWithUpasarga(string((*tum)))
}

// hantāram, bhoktāraḥ, kartuḥ (3.1.133 ṇvul-tṛcau, 6.4.11, 6.1.111 ṛta ut): the agent noun of a root, made on the
// stem of its infinitive.
func (lx *Lexicon) IsAgentForm(w string) bool {
	for i := 0; i < len(AgentEnds); i++ {
		if !strings.HasSuffix(w, AgentEnds[i]) {
			continue
		}
		base := w[0 : len(w)-len(AgentEnds[i])]
		var tum []byte
		if len(base) < 3 {
			return false
		}
		if lx.isTumStem(base, &tum) || (base[0] == 'a' && len(base) >= 4 && lx.isTumStem(base[1:], &tum)) {
			return true
		}
		if len(tum) == 0 {
			return false
		}
		// bhoktavya shows the same stem.
		tum = tum[:0]
		tum = append(tum, base...)
		tum = append(tum, "avya"...)
		return lx.IsStem(string(tum))
	}
	return false
}

var VedicTumEnds = [3]string{"ave", "avE", "oH"}

// The Veda's infinitives on the stem of the one in -tum: kartave, gantavai (3.4.9 tumarthe ... tavai-taveṅ-tavenaḥ),
// -adhyai on that of the present, and kartoḥ (3.4.13 īśvare tosun-kasunau, 3.4.16).
func (lx *Lexicon) IsVedicInfinitive(w string) bool {
	var tum []byte
	for i := 0; i < len(VedicTumEnds); i++ {
		e := VedicTumEnds[i]
		if len(w) >= len(e)+2 && strings.HasSuffix(w, e) && lx.isTumStem(w[0:len(w)-len(e)], &tum) {
			return true
		}
	}
	// -adhyai on a stem that ends as the present does: yajadhyai, pibadhyai, mādayadhyai.
	return len(w) >= 7 && (strings.HasSuffix(w, "aDyE") || strings.HasSuffix(w, "aDyA")) && lx.IsRootFor(w[0:len(w)-4], Thematic)
}

var TasilEnds = [3]string{"taH", "tas", "to"}

var MatupEnds = [6]string{"mantam", "mantaM", "mantaH", "vantam", "vantaM", "vantaH"}

// tattvataḥ (5.3.7 pañcamyās tasil), dīptimantam (5.2.94 matup) on a noun stem: with `corpus`, on one that the
// corpus declines, and not on a stem of the hand-written tables alone.
func (lx *Lexicon) isStemWith(w string, ends []string, corpus bool) bool {
	for i := 0; i < len(ends); i++ {
		if len(w) >= len(ends[i])+5 && strings.HasSuffix(w, ends[i]) {
			stem := w[0 : len(w)-len(ends[i])]
			// sarva-gataḥ is no sarvaga-tas, tatas tataḥ no tatasta-tas.
			return (isSlpVowel(stem[len(stem)-1]) || lx.IsCorpusStem(stem)) && !strings.HasSuffix(stem, "ga") && !strings.HasSuffix(stem, "tasta") && (lx.IsMemberStem(stem) || (!corpus && lx.IsStem(stem)))
		}
	}
	return false
}
