package lexicon

import "testing"

func TestGerundsUnderAnUpasarga(t *testing.T) {
	lx := LoadCoreLexicon()
	prefixed := [6]string{"saMBUtvA", "prAptvA", "prahasitvA", "saMsTApayitvA", "aBivAdayitvA", "proktvA"}
	for _, w := range prefixed {
		assertAt(t, lx.GerundShape(w) == GerundShapePrefixed)
	}
	// suptvā from svap; an-uktvā (7.1.37 anañpūrve); samyak kṛtvā; vyāsaṃ natvā; vidyut and the pronoun tvā.
	sound := [6]string{"suptvA", "sunutvA", "anuktvA", "samyakkftvA", "vyAsannatvA", "vidyuttvA"}
	for _, w := range sound {
		assertAt(t, lx.GerundShape(w) == GerundShapeSound)
	}
	none := [5]string{"kftvA", "gatvA", "sUdayitvA", "AdityeByastvA", "rAmaH"}
	for _, w := range none {
		assertAt(t, lx.GerundShape(w) == GerundShapeNone)
	}
}

// On the stem of the infinitive in -tum stand the Veda's own infinitives (3.4.9 kartave, gantavai; 3.4.13 kartoḥ),
// verbs in a Veda and no words elsewhere, and the agent noun, whose genitive is in -uḥ (6.1.111 kartuḥ). The dative
// of a noun in -u is neither.
func TestInfinitivesAndAgentsOnTheTumStem(t *testing.T) {
	lx := LoadCoreLexicon()
	var scratch []byte
	vedic := [6]string{"kartave", "gantave", "dAtave", "gantavE", "kartoH", "drazwave"}
	for i := 0; i < len(vedic); i++ {
		assertAt(t, lx.IsVedicInfinitive(vedic[i]))
		r := lx.ReadPiece(vedic[i], true, &scratch)
		assertAt(t, r.Kind == KindVerb && r.Pada <= CostVerb && r.Nominal == NoCost && r.Stem == NoCost)
	}
	assertAt(t, lx.ReadPiece("gantave", false, &scratch).Pada == NoCost)
	assertAt(t, !lx.IsVedicInfinitive("vasave") && !lx.IsVedicInfinitive("mahe") && !lx.IsVedicInfinitive("guroH"))
	assertAt(t, lx.IsAgentForm("kartuH") && lx.IsAgentForm("vaktuH") && lx.IsAgentForm("BoktAram"))
	assertAt(t, !lx.IsAgentForm("guruH") && !lx.IsAgentForm("paSuH"))
}
