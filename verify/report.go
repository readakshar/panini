// Package verify is OCR verification scoring, JSON reporting, and multi-model tie-breaking.
//
// A *lexicon.Lexicon and the scratch types of this package are not safe for use by several goroutines: give each
// goroutine its own. Everything else may be shared.
package verify

import (
	"fmt"
	"unicode/utf8"

	"github.com/readakshar/panini/grammar"
)

const hexDigits = "0123456789abcdef"

// JSONEscape appends s to out as a JSON string literal. Output is always valid UTF-8 JSON (malformed bytes become
// U+FFFD) and safe to embed in JavaScript (U+2028/U+2029 are escaped).
func JSONEscape(out *[]byte, s string) {
	*out = append(*out, '"')
	i := 0
	from := 0 // where the run that is copied as it stands begins
	for i < len(s) {
		c := s[i]
		if c >= 0x20 && c < 0x7F && c != '"' && c != '\\' {
			i++
			continue
		}
		// Devanagari, and whatever else is of three bytes that begin so.
		if c == 0xE0 && i+2 < len(s) && s[i+1]&0xE0 == 0xA0 && s[i+2]&0xC0 == 0x80 {
			i += 3
			continue
		}
		*out = append(*out, s[from:i]...)
		if c >= 0x80 {
			r, n := utf8.DecodeRuneInString(s[i:])
			switch {
			case r == utf8.RuneError && n <= 1:
				*out = append(*out, `\ufffd`...)
				i++
			case r == 0x2028:
				*out = append(*out, `\u2028`...)
				i += n
			case r == 0x2029:
				*out = append(*out, `\u2029`...)
				i += n
			default:
				*out = append(*out, s[i:i+n]...)
				i += n
			}
			from = i
			continue
		}
		switch c {
		case '"':
			*out = append(*out, `\"`...)
		case '\\':
			*out = append(*out, `\\`...)
		case '\n':
			*out = append(*out, `\n`...)
		case '\r':
			*out = append(*out, `\r`...)
		case '\t':
			*out = append(*out, `\t`...)
		default:
			*out = append(*out, `\u00`...)
			*out = append(*out, hexDigits[c>>4], hexDigits[c&0x0F])
		}
		i++
		from = i
	}
	*out = append(*out, s[from:]...)
	*out = append(*out, '"')
}

// ScoreResult computes a deterministic 0.0..1.0 Sanskrit grammatical, lexical & prosodic plausibility score.
func ScoreResult(r *grammar.CompileResult) float64 {
	return clamp01(ScoreResultRaw(r))
}

// ScoreResultRaw is ScoreResult before clamping to 0..1, so clean candidates (which all clamp to 1.0) still compare.
func ScoreResultRaw(r *grammar.CompileResult) float64 {
	base := 1.0
	if r.WordCount > 0 {
		phono := float64(r.ValidWords) / float64(r.WordCount)
		lex := float64(r.VerifiedWords) / float64(r.WordCount)
		base = float64(0.85*phono) + float64(0.15*lex)
	}
	base -= float64(float64(r.ErrorCount) * 0.25)
	base -= float64(float64(r.WarningCount) * 0.03)
	if r.Meter.Exact && r.Meter.Syllables >= 16 {
		base += 0.10
	}
	return base
}

// FormatReportJSON serializes a CompileResult into compact JSON for OCR pipelines and Admin dashboards.
func FormatReportJSON(r *grammar.CompileResult, out *[]byte) {
	*out = append(*out, `{"passed":`...)
	*out = appendBool(*out, r.Passed())
	*out = fmt.Appendf(*out, `,"score":%.4f`, ScoreResult(r))
	*out = append(*out, `,"dialect":`...)
	JSONEscape(out, grammar.DialectName(r.Dialect))
	*out = fmt.Appendf(*out, `,"words":%d,"valid_words":%d,"verified_words":%d`, r.WordCount, r.ValidWords, r.VerifiedWords)
	*out = fmt.Appendf(*out, `,"errors":%d,"warnings":%d,"infos":%d`, r.ErrorCount, r.WarningCount, r.InfoCount)
	*out = append(*out, `,"meter":`...)
	FormatMeterJSON(&r.Meter, out)
	*out = append(*out, `,"diagnostics":[`...)
	for i := range r.Diags {
		if i > 0 {
			*out = append(*out, ',')
		}
		d := &r.Diags[i]
		*out = append(*out, `{"severity":`...)
		JSONEscape(out, grammar.SeverityName(d.Severity))
		*out = append(*out, `,"code":`...)
		JSONEscape(out, d.Code)
		*out = append(*out, `,"sutra":`...)
		JSONEscape(out, d.Sutra)
		*out = append(*out, `,"word":`...)
		JSONEscape(out, string(d.Word))
		*out = append(*out, `,"message":`...)
		JSONEscape(out, string(d.Message))
		*out = append(*out, '}')
	}
	*out = append(*out, "]}"...)
}

func appendBool(out []byte, v bool) []byte {
	if v {
		return append(out, "true"...)
	}
	return append(out, "false"...)
}
