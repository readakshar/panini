// Words of the Veda that a rule makes of a stem or root of the tables, where later Sanskrit has them seldom or not at all:
// abstracts in -ti in every case (apahatyai, samaṣṭyai: 3.3.94 striyāṃ ktin, the dative of purpose of the Brāhmaṇas),
// -tāti and -tvana (4.4.142 sarvadevāt tātil, 4.4.143-144), the possessive's feminine in -inī (5.2.115 ata iniṭhanau,
// 4.1.5 ṛnnebhyo ṅīp), and the precative (3.4.116 liṅ āśiṣi, 3.4.104 kid āśiṣi): bhūyāsam, kriyāsma, stheyāma.

package lexicon

import "strings"

var TiEnds = [16]string{"iH", "im", "iM", "yE", "yA", "yAH", "yAm", "yAM", "aye", "eH", "I", "ayaH", "IH", "iBiH", "InAm", "yoH"}

var TatiEnds = [10]string{"tAtim", "tAtiM", "tAtaye", "tAtA", "tAtiBiH", "tAtiH", "tvanam", "tvanA", "tvanAya", "tvanAni"}

var IniEnds = [9]string{"inI", "inIm", "inIM", "inIH", "inyaH", "inyA", "inyAH", "inIBiH", "inIzu"}

var PrecativeEnds = [9]string{"yAsam", "yAsaM", "yAsma", "yAsva", "yAsta", "yAstam", "yAstAm", "yAsuH", "yAH"}

const MinDerivedBase = 3

const CostTati = 40 // of the suffix, over the stem before it

// Whether `x` is the participle in -ta of a root, under upasargas or not, without its -a. That in -ita makes no -ti
// (7.2.9 ti-tu-tra-ta-tha-si-su-sara-kaseṣu ca).
func (lx *Lexicon) isTiBase(x string) bool {
	if len(x) < MinDerivedBase {
		return false
	}
	last := x[len(x)-1]
	if (last != 't' && last != 'w' && last != 'D' && last != 'Q') || x[len(x)-2] == 'i' {
		return false
	}
	var form []byte
	form = append(form, x...)
	form = append(form, 'a')
	return lx.isKrtWithUpasarga(string(form))
}

func (lx *Lexicon) vedaNominalCost(p string, scratch *[]byte) int {
	for i := 0; i < len(TiEnds); i++ {
		if strings.HasSuffix(p, TiEnds[i]) && lx.isTiBase(p[0:max(0, len(p)-len(TiEnds[i]))]) {
			return CostKrt
		}
	}
	for i := 0; i < len(TatiEnds); i++ {
		if len(p) < len(TatiEnds[i])+MinDerivedBase || !strings.HasSuffix(p, TatiEnds[i]) {
			continue
		}
		stem := lx.readStem(p[0:len(p)-len(TatiEnds[i])], true, NoStops, scratch)
		if stem < NoCost {
			return stem + CostTati
		}
	}
	natva := strings.Contains(p, "iR")
	var form []byte
	for i := 0; i < len(IniEnds); i++ {
		e := IniEnds[i]
		n := len(p) - len(e)
		if n < MinDerivedBase || p[n] != 'i' || int(p[n+1]) != (func() int {
			if natva {
				return 'R'
			} else {
				return 'n'
			}
		}()) || !strings.HasSuffix(p, e[2:]) || natva != causesNatva(p[0:n]) {
			continue
		}
		form = form[:0]
		form = append(form, p[0:n]...)
		form = append(form, 'a')
		stem := lx.readStem(string(form), true, NoStops, scratch)
		if stem < NoCost {
			return stem + CostTati
		}
	}
	return NoCost
}

// The root is weak, as before the -y- of the passive: kriyāsam beside kriyate, stūyāt; or has -e- for -ā (6.4.67 er liṅi).
func (lx *Lexicon) isPrecative(p string) bool {
	var form []byte
	for i := 0; i < len(PrecativeEnds); i++ {
		n := len(p) - len(PrecativeEnds[i])
		if n < 2 || !strings.HasSuffix(p, PrecativeEnds[i]) {
			continue
		}
		root := p[0:n]
		if lx.IsRootFor(root, Passive) || lx.IsRootFor(p[0:n+1], Thematic) {
			return true
		}
		if root[n-1] == 'U' || root[n-1] == 'e' {
			form = form[:0]
			form = append(form, root[0:n-1]...)
			form = append(form, func() byte {
				if root[n-1] == 'e' {
					return 'A'
				} else {
					return 'u'
				}
			}())
			if lx.IsDhatu(string(form)) {
				return true
			}
		}
	}
	return false
}

// Reads `p`, which nothing else reads, by those rules into `r`. `whole`: `p` is a printed token.
func (lx *Lexicon) readVedaDerived(p string, whole bool, scratch *[]byte, r *Reading) {
	if len(p) < MinFreePada || min(r.Pada, r.Nominal) < NoCost || !hasTail(&lx.VedaTails, p) {
		return
	}
	if lx.isPrecative(p) {
		r.Pada = CostVerb
		r.Kind = KindVerb
		return
	}
	if !whole && len(p) < MinTablePada {
		return
	}
	r.Nominal = lx.vedaNominalCost(p, scratch)
	if r.Nominal == NoCost {
		return
	}
	r.Pada = r.Nominal
	r.Kind = KindNominal
	r.Tier = Derived
}

// The endings of this file for the index of the beginnings of words (reach.go), and their last letters.
func (lx *Lexicon) reachAddDerived() {
	for _, e := range TiEnds {
		for _, c := range []byte("twDQ") {
			pair := [2]byte{c, e[0]}
			noteTail(&lx.VedaTails, func() string {
				if len(e) == 1 {
					return string(pair[:])
				} else {
					return e
				}
			}())
		}
	}
	for _, e := range TatiEnds {
		noteTail(&lx.VedaTails, e)
	}
	for _, e := range IniEnds {
		noteTail(&lx.VedaTails, e)
	}
	noteTail(&lx.VedaTails, "iRI")
	for _, e := range PrecativeEnds {
		noteTail(&lx.VedaTails, e)
	}
	lx.reachAddAll(NominalClass, TiEnds[:])
	lx.reachAddAll(NominalClass, TatiEnds[:])
	lx.reachAddAll(NominalClass, IniEnds[:])
	var form []byte
	for i := 0; i < len(IniEnds); i++ {
		form = form[:0]
		form = append(form, "iR"...)
		form = append(form, IniEnds[i][2:]...)
		lx.reachAdd(NominalClass, string(form), 0)
	}
	for i := 0; i < len(PrecativeEnds); i++ {
		lx.reachAdd(FiniteClass, PrecativeEnds[i], 0)
		lx.reachAdd(FiniteClass, PrecativeEnds[i][1:], 0)
		form = form[:0]
		form = append(form, 'e')
		form = append(form, PrecativeEnds[i]...)
		lx.reachAdd(FiniteClass, string(form), 0)
	}
	for i := 0; i < lx.Dhatus.Len(); i++ {
		root := lx.Dhatus.Word(i)
		if root[len(root)-1] != 'u' {
			continue
		}
		form = form[:0]
		form = append(form, root[0:len(root)-1]...)
		form = append(form, 'U')
		lx.reachAdd(RootClass, string(form), bit(len(root)))
	}
}
