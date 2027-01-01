// `panini candidates` shows every reading the lattice kept, under the verdict that `analyze` gives, and leaves what
// `analyze`, `check`, `parse` and `tokenize` print as it was.

package verify

import (
	"fmt"
	"strings"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lattice"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
)

func candidatesJSON(lx *lexicon.Lexicon, text string, cfg *grammar.CompilerConfig, band int, cs *CandidateScratch, out *[]byte) string {
	opts := DefaultCandidateOpts()
	opts.Band = band
	*out = (*out)[:0]
	FormatCandidatesJSON(lx, text, cfg, opts, cs, out)
	return string(*out)
}

// Both readings of देवार्थेन्द्र, which is shown whole because they are four tenths of a nat apart; the rival of a
// token that is read with confidence only where the band reaches it.
func TestCandidatesShowWhatTheLatticeWeighed(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := config(grammar.DialectArsa)
	var cs CandidateScratch
	var out []byte
	has := strings.Contains
	js := candidatesJSON(lx, "देवार्थेन्द्र", &cfg, lattice.Band, &cs, &out)
	must(t, has(js, `"verified":true,"confident":false,"margin":4,"parts":["देवार्थेन्द्र"]`))
	must(t, has(js, `"rank":1,"cost":366,"gap":0`) && has(js, `"shown_deva":["देवा","अर्थ","इन्द्र"]`))
	must(t, has(js, `"rank":2,"cost":370,"gap":4,"cuts":1,"proven":true,"twin":true`))
	must(t, has(js, `"shown_deva":["देव","अर्थ","इन्द्र"]`) && !has(js, `"rank":3`))
	must(t, has(js, `{"slp1":"devA","kind":"nominal","cost":112,"at":0,"rule":"savarna-dirgha","sutra":"6.1.101"}`))
	sure := []string{"तपस्यसि", "नमस्यन्तश्च"}
	rival := []string{`"shown_deva":["तपसि","असि"]`, `"shown_deva":["नमसि","अन्तः","च"]`}
	parts := []string{`"parts":["तपस्यसि"]`, `"parts":["नमस्यन्तः","च"]`}
	for i := range sure {
		js = candidatesJSON(lx, sure[i], &cfg, lattice.Band, &cs, &out)
		must(t, has(js, `"verified":true,"confident":true`) && has(js, parts[i]))
		must(t, has(js, `"rank":1`) && !has(js, `"rank":2`))
		js = candidatesJSON(lx, sure[i], &cfg, 100, &cs, &out)
		must(t, has(js, `"rank":2`) && has(js, rival[i]))
	}
	// A word that does not divide has no readings to weigh, nor has one that no path covers; one whose only path
	// does not beat chance is unverified, and that path is still shown.
	js = candidatesJSON(lx, "च महावाहुः", &cfg, lattice.Band, &cs, &out)
	must(t, !has(js, `"rank":1`) && has(js, `"verified":true`) && has(js, `"verified":false`))
	js = candidatesJSON(lx, "कुसुमोद्गमश्रीः", &cfg, lattice.Band, &cs, &out)
	must(t, has(js, `"verified":false,"confident":false`) && has(js, `"parts":["कुसुमोद्गमश्रीः"]`))
	must(t, has(js, `"rank":1`) && has(js, `"proven":false`) && has(js, `"shown_deva":["कुसुम","उद्गम","श्रीः"]`))
	out = out[:0]
	FormatCandidates(lx, "देवार्थेन्द्र", &cfg, DefaultCandidateOpts(), &cs, &out)
	must(t, strings.HasPrefix(string(out), "devArTendra verified=true confident=false margin=4 bar=373 kept=16 found=2 readings=2 band=60\n  1 366 +0 cuts=1:"))
}

// The verdict, the parts and the first reading of a word are those of `analyze`, in each dialect: what is shown
// of a word read with confidence is its first reading, and a word shown whole has a rival within the margin, a
// path that does not beat chance, or more cuts of one reading than the decode of ParseToken keeps.
func TestCandidatesCarryTheVerdictOfAnalyze(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var cs CandidateScratch
	var ts TokenScratch
	var parts SplitParts
	var slp, line, deva, out, want []byte
	var seq []phonetics.Phoneme
	words := []string{
		"धर्मक्षेत्रे", "कुरुक्षेत्रे", "भीष्ममेवाभिरक्षन्तु", "लोकान्नोद्विजते", "परमात्मेत्युदाहृतः", "कर्मण्येवाधिकारस्ते", "पुरुषोत्तम", "इत्युक्त्वा",
		"भार्य्या", "देवासः", "अग्निमीळे", "तदात्मानं", "महात्मा", "शमवेता",
	}
	has := strings.Contains
	for _, d := range []grammar.Dialect{grammar.DialectLaukika, grammar.DialectArsa, grammar.DialectChandasa} {
		cfg := config(d)
		for _, word := range words {
			verified := grammar.CompileText(lx, word, &cfg).VerifiedWords == 1
			SplitWordMulti(lx, word, false, &cfg, &ts, &parts, &slp)
			confident := parts.Confident && verified
			line = line[:0]
			appendPadas(word, &parts, &seq, &deva, &line)
			want = fmt.Appendf(want[:0], `"verified":%t,"confident":%t,"margin":%d,"parts":`, verified, confident, parts.Margin)
			jsonWords(&want, string(line))
			js := candidatesJSON(lx, word, &cfg, lattice.Band, &cs, &out)
			if !has(js, string(want)) {
				t.Logf("%s: %s, expected %s", word, js, want)
			}
			must(t, has(js, string(want)))
			if !confident {
				continue
			}
			// Its first reading is shown as its parts are; a word of one piece has `parts` as printed.
			must(t, has(js, `"rank":1,`))
			if parts.Count() > 1 {
				want = append(want[:0], `"shown_deva":`...)
				jsonWords(&want, string(line))
				if !has(js, string(want)) {
					t.Logf("%s: %s, expected %s", word, js, want)
				}
				must(t, has(js, string(want)))
			}
		}
	}
}

// What the other commands print of a text is the same before and after its candidates are asked for, with the
// lexicon and its memory shared between them.
func TestCandidatesChangeNoOtherOutput(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	var cs CandidateScratch
	var before, after, out []byte
	texts := []string{
		"धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः । मामकाः पाण्डवाश्चैव किमकुर्वत सञ्जय ॥",
		"देवार्थेन्द्र तपस्यसि नमस्यन्तश्च लोकान्नोद्विजते परमात्मेत्युदाहृतः देहान्तरप्राप्तिर्धीरस्तत्र",
		"कर्मण्येवाधिकारस्ते मा फलेषु कदाचन । मा कर्मफलहेतुर्भूर्मा ते सङ्गोऽस्त्वकर्मणि ॥",
		"अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् । होता॑रं रत्न॒धात॑मम् ॥",
		"अस्त्युत्तरस्यां दिशि देवतात्मा हिमालयो नाम नगाधिराजः । भार्य्या महावाहुः शमवेता च",
	}
	for round := range 2 {
		sink := &before
		if round == 1 {
			sink = &after
		}
		for _, d := range []grammar.Dialect{grammar.DialectLaukika, grammar.DialectArsa, grammar.DialectChandasa} {
			cfg := config(d)
			for _, text := range texts {
				FormatAnalyzeJSON(lx, text, &cfg, false, sink)
				res := grammar.CompileText(lx, text, &cfg)
				FormatReportJSON(&res, sink)
				FormatParseTrace(lx, text, &cfg, sink)
				TokenizeSanskritText(lx, text, &cfg, sink)
				*sink = append(*sink, '\n')
				if round > 0 {
					continue
				}
				// Between the two rounds: every reading of every word, at each width.
				opts := DefaultCandidateOpts()
				opts.Band = 9999
				for _, width := range []int{lattice.AsParsed, lattice.MaxWidened, lattice.MaxWidth} {
					opts.Width = width
					out = out[:0]
					FormatCandidatesJSON(lx, text, &cfg, opts, &cs, &out)
					FormatCandidates(lx, text, &cfg, opts, &cs, &out)
					must(t, len(out) > 0)
				}
			}
		}
	}
	must(t, len(before) > 20000 && string(before) == string(after))
}
