package verify

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/neural"
)

type testProposal struct {
	Parts      []string `json:"parts"`
	SLP1       []string `json:"slp1"`
	Kinds      []string `json:"kinds"`
	Assumed    int      `json:"assumed"`
	Margin     float64  `json:"margin"`
	Damage     float64  `json:"damage"`
	Damaged    bool     `json:"damaged"`
	Accepted   bool     `json:"accepted"`
	None       bool     `json:"none"`
	Candidates int      `json:"candidates"`
}

type testToken struct {
	Surface   string        `json:"surface"`
	SLP1      string        `json:"slp1"`
	Parts     []string      `json:"parts"`
	Verified  bool          `json:"verified"`
	Confident bool          `json:"confident"`
	Proposed  bool          `json:"proposed"`
	Proposal  *testProposal `json:"proposal"`
}

type testDoc struct {
	Roman     string      `json:"roman"`
	SLP1      string      `json:"slp1"`
	Tokenized string      `json:"tokenized"`
	Tokens    []testToken `json:"tokens"`
}

func parseDoc(t *testing.T, data []byte) testDoc {
	t.Helper()
	var doc testDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// testModel returns the embedded model for the pinned checkpoint, or loads PANINI_NEURAL_MODEL when set.
func testModel(t *testing.T, sha string) *neural.Model {
	t.Helper()
	if sha == "" || sha == neural.ModelSHA256 {
		m, err := neural.Embedded()
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	path := os.Getenv("PANINI_NEURAL_MODEL")
	if path == "" {
		t.Skip("PANINI_NEURAL_MODEL not set")
	}
	m, err := neural.Load(path, sha)
	if err != nil {
		t.Skip(err)
	}
	return m
}

// analyzeWith is the analysis of text; with nil options, that without a model.
func analyzeWith(lx *lexicon.Lexicon, text string, sc *TextScratch, model *neural.Model, opts neural.Options) []byte {
	cfg := grammar.DefaultConfig()
	var out []byte
	AnalyzeTextWith(lx, text, &cfg, false, sc, &out, model, opts)
	return out
}

func applying(change func(*neural.Options)) neural.Options {
	o := neural.DefaultOptions()
	o.Apply = true
	if change != nil {
		change(&o)
	}
	return o
}

func TestNeuralProposalsPreserveSymbolicEvidence(t *testing.T) {
	model := testModel(t, "")
	text := "स्थितप्रज्ञस्य का भाषा समाधिस्थस्य केशव । स्थितधीः किं प्रभाषेत किमासीत व्रजेत किम् ॥"
	lx := lexicon.LoadCoreLexicon()
	var sc TextScratch
	baseline := analyzeWith(lx, text, &sc, nil, neural.Options{})
	annotated := analyzeWith(lx, text, &sc, model, neural.DefaultOptions())
	applied := analyzeWith(lx, text, &sc, model, applying(nil))
	a := parseDoc(t, baseline).Tokens
	b := parseDoc(t, annotated).Tokens
	c := parseDoc(t, applied).Tokens
	eq(t, len(a), len(b))
	proposals := 0
	for i := range a {
		eq(t, a[i].Verified, b[i].Verified)
		eq(t, a[i].Confident, b[i].Confident)
		must(t, reflect.DeepEqual(a[i].Parts, b[i].Parts))
		if c[i].Proposed {
			proposals++
			must(t, !c[i].Verified)
			must(t, !c[i].Confident)
			must(t, c[i].Proposal.Accepted)
		}
	}
	must(t, proposals > 0)
	again := analyzeWith(lx, text, &sc, nil, neural.Options{})
	eq(t, string(baseline), string(again))
}

func TestSkipFastpathSkipsNeuralOnConfidentVerses(t *testing.T) {
	model := testModel(t, neural.ModelSHA256)
	lx := lexicon.LoadCoreLexicon()
	var sc TextScratch
	verses := []string{
		"धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः",
		"रामः वनं गच्छति",
		"विद्या ददाति विनयम्",
	}
	for _, verse := range verses {
		base := analyzeWith(lx, verse, &sc, nil, neural.Options{})
		fast := analyzeWith(lx, verse, &sc, model, applying(nil))
		must(t, !sc.neuralBegun)
		eq(t, string(fast), string(base))
	}
}

func TestSkipFastpathBitExactEquivalence(t *testing.T) {
	model := testModel(t, neural.ModelSHA256)
	lx := lexicon.LoadCoreLexicon()
	var scFast, scFull TextScratch
	verses := []string{
		"धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः",
		"स्थितप्रज्ञस्य का भाषा समाधिस्थस्य केशव । स्थितधीः किं प्रभाषेत किमासीत व्रजेत किम् ॥",
		"का का स्थितप्रज्ञस्य का भाषा समाधिस्थस्य केशव",
		"अग्निमीळे पुरोहितं यज्ञस्य देवमृत्विजम् । होतारं रत्नधातमम् ॥",
		"जनकतनयास्नानपुण्योदकेषु मेघालोके भवति सुखिनोऽप्यन्यथावृत्ति चेतः",
		"यदा यदा हि धर्मस्य ग्लानिर्भवति भारत । अभ्युत्थानमधर्मस्य तदात्मानं सृजाम्यहम् ॥",
		"कर्मण्येवाधिकारस्ते मा फलेषु कदाचन । मा कर्मफलहेतुर्भूर्मा ते सङ्गोऽस्त्वकर्मणि ॥",
	}
	skippedVerses, appliedTokens, eligibleTokens, skippedTokens := 0, 0, 0, 0
	for _, verse := range verses {
		baseBuf := analyzeWith(lx, verse, &scFast, nil, neural.Options{})
		fastBuf := analyzeWith(lx, verse, &scFast, model, applying(nil))
		if !scFast.neuralBegun {
			skippedVerses++
		}
		fullBuf := analyzeWith(lx, verse, &scFull, model, applying(func(o *neural.Options) { o.AnnotateAll = true }))

		base := parseDoc(t, baseBuf)
		fast := parseDoc(t, fastBuf)
		full := parseDoc(t, fullBuf)

		eq(t, fast.Roman, full.Roman)
		eq(t, fast.SLP1, full.SLP1)
		eq(t, fast.Tokenized, full.Tokenized)

		eq(t, len(fast.Tokens), len(full.Tokens))
		eq(t, len(base.Tokens), len(fast.Tokens))
		for i := range fast.Tokens {
			bt, ft, at := base.Tokens[i], fast.Tokens[i], full.Tokens[i]
			eq(t, ft.Surface, at.Surface)
			eq(t, ft.SLP1, at.SLP1)
			eq(t, ft.Verified, at.Verified)
			eq(t, ft.Confident, at.Confident)
			eq(t, ft.Proposed, at.Proposed)
			if ft.Proposed {
				appliedTokens++
			}
			must(t, reflect.DeepEqual(ft.Parts, at.Parts))
			if IsNeuralEligible(bt.Verified, bt.Confident) {
				eligibleTokens++
				eq(t, ft.Proposal != nil, at.Proposal != nil)
				if ft.Proposal != nil {
					must(t, reflect.DeepEqual(ft.Proposal, at.Proposal))
				}
			} else {
				skippedTokens++
				must(t, ft.Proposal == nil)
				must(t, at.Proposal != nil)
			}
		}
	}
	must(t, skippedVerses > 0)
	must(t, appliedTokens > 0)
	must(t, eligibleTokens > 0)
	must(t, skippedTokens > 0)
}

func tokenNamed(t *testing.T, doc testDoc, surface string) testToken {
	t.Helper()
	for _, token := range doc.Tokens {
		if token.Surface == surface {
			return token
		}
	}
	t.Fatal("no such token")
	return testToken{}
}

// A verified word left whole has the wider damage budget; an unverified one keeps the narrow one, and one flat
// threshold for both gives the gate as it was.
func TestVerifiedWordsHaveTheirOwnDamageBudget(t *testing.T) {
	model := testModel(t, neural.ModelSHA256)
	lx := lexicon.LoadCoreLexicon()
	var sc TextScratch
	cases := []struct {
		verse, word string
		verified    bool
	}{
		{"नारायणकथासक्तो जीवेद्वर्षशतं सुखी", "नारायणकथासक्तो", true},
		{"जनकतनयास्नानपुण्योदकेषु मेघालोके भवति सुखिनोऽप्यन्यथावृत्ति चेतः", "मेघालोके", false},
	}
	for _, c := range cases {
		b := parseDoc(t, analyzeWith(lx, c.verse, &sc, nil, neural.Options{}))
		f := parseDoc(t, analyzeWith(lx, c.verse, &sc, model, applying(func(o *neural.Options) { o.VerifiedDamage = 0.02822 })))
		tiered := parseDoc(t, analyzeWith(lx, c.verse, &sc, model, applying(nil)))
		eq(t, tokenNamed(t, b, c.word).Verified, c.verified)
		must(t, tokenNamed(t, f, c.word).Proposal.Damaged)
		must(t, !tokenNamed(t, f, c.word).Proposed)
		eq(t, tokenNamed(t, tiered, c.word).Proposed, c.verified)
	}
}
