package verify

import (
	"strings"
	"testing"

	"github.com/readakshar/panini/chandas"
	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
)

// The first five fields keep their names and order; the later ones follow in every report.
func TestMeterFieldsAndFaults(t *testing.T) {
	m := chandas.AnalyzeMeterOpts("प्रचण्डसूर्यः स्पृहणीयचन्द्रमाः सदावगाहक्षतवारिसंचयः । दिनान्तरम्योऽभ्यूपशान्तमन्मथो निदाघकालोऽयमुपागतः प्रिये", chandas.MeterOpts{})
	var out []byte
	FormatMeterJSON(&m, &out)
	js := string(out)
	must(t, strings.HasPrefix(js, `{"name":"Vaṃśastha","family":`))
	must(t, strings.Contains(js, `"syllables":48,"exact":false,"pattern":"LGLGGLLG`))
	must(t, strings.HasSuffix(js, `"licenses":[],"defects":[{"pada":3,"syllable":6}]}`))
}

// Prosody and the metre verdict tell the same yati.
func TestYatiComesFromTheMetre(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var out []byte
	FormatAnalyzeJSON(lx, "कश्चित्कान्ताविरहगुरुणा स्वाधिकारात्प्रमत्तः शापेनास्तङ्गमितमहिमा वर्षभोग्येण भर्तुः । यक्षश्चक्रे जनकतनयास्नानपुण्योदकेषु स्निग्धच्छायातरुषु वसतिं रामगिर्याश्रमेषु", &cfg, false, &out)
	js := string(out)
	must(t, strings.Contains(js, `"yati":[4,10]`))
	must(t, strings.Contains(js, `"yati_source":"treatise"`))
}

// --no-meter: no pattern, and so nothing for the pitches to be out of step with.
func TestDisabledProsodyIsEmpty(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	cfg.CheckMeter = false
	var out []byte
	FormatAnalyzeJSON(lx, "रामः", &cfg, false, &out)
	js := string(out)
	must(t, strings.Contains(js, `"matra":[],"pitch":[]`))
	must(t, !strings.Contains(js, "prosody-misaligned"))
}
