// The metre verdict as JSON, the same object in every report.

package verify

import (
	"fmt"

	"github.com/readakshar/panini/chandas"
)

// FormatMeterJSON appends the metre verdict m to out.
func FormatMeterJSON(m *chandas.MeterMatch, out *[]byte) {
	*out = append(*out, `{"name":`...)
	JSONEscape(out, m.Name)
	*out = append(*out, `,"family":`...)
	JSONEscape(out, m.Family)
	*out = fmt.Appendf(*out, `,"syllables":%d,"exact":%t,"pattern":`, m.Syllables, m.Exact)
	JSONEscape(out, string(m.Pattern))
	*out = append(*out, `,"kind":`...)
	JSONEscape(out, chandas.MeterKindName(m.Kind))
	*out = append(*out, `,"alt":`...)
	JSONEscape(out, m.Alt)
	*out = append(*out, `,"ganas":`...)
	JSONEscape(out, m.Ganas)
	*out = append(*out, `,"yati":[`...)
	*out = append(*out, m.Yati...)
	*out = append(*out, `],"yati_source":`...)
	JSONEscape(out, m.YatiSource)
	*out = append(*out, `,"licenses":[`...)
	for i := range m.Licenses {
		if i > 0 {
			*out = append(*out, ',')
		}
		JSONEscape(out, m.Licenses[i])
	}
	*out = append(*out, `],"defects":[`...)
	for i, d := range m.Defects {
		if i > 0 {
			*out = append(*out, ',')
		}
		*out = fmt.Appendf(*out, `{"pada":%d,"syllable":%d}`, d.Pada, d.Syllable)
	}
	*out = append(*out, "]}"...)
}
