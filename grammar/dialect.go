// Package grammar is the layered Sanskrit dialect compiler (Laukika / Chāndasa / Ārṣa / 19c-print).
// It keeps core Pāṇinian Laukika pure while layering Vedic Prātiśākhya and Epic/Purāṇic extensions.
package grammar

import "github.com/readakshar/panini/sandhi"

// Dialect is the layer of Sanskrit a text is compiled as.
type Dialect uint8

const (
	DialectLaukika  Dialect = iota // Layer 0: Strict Classical Pāṇini (Aṣṭādhyāyī + Vārttikas)
	DialectChandasa                // Layer 1: Vedic Sanskrit (Pāṇini chandasi rules + Śākhā Prātiśākhyas)
	DialectArsa                    // Layer 2: Epic & Purāṇic Sanskrit (Mahābhārata, Gītā, Rāmāyaṇa, Bhāgavatam)
)

// CompilerConfig says how a text is compiled. Make one with DefaultConfig: RerankBand is not zero by default.
type CompilerConfig struct {
	Dialect        Dialect
	Shakha         sandhi.Shakha
	Allow19cOrtho  bool // Layer 3: tolerate 19th-century Calcutta/Leipzig/Bombay conventions (e.g. धर्म्म)
	CheckMeter     bool
	GanaTerms      bool // --domain=chandas: the gaṇa strings of a treatise on metre are words
	VaForBa        bool // --print=bengali: a press that prints ब as व
	Verse          bool // every text is metrical: name short fragments of a verse too
	NoAccents      bool // padaccheda of a Vedic text by its letters alone, whatever accents it has (lattice/accent.go)
	NoRerank       bool // padaccheda by the lattice alone, without the trained choice between readings (verify/rerank.go)
	RerankBand     int  // candidate cost band, 60 by default; wider bands need fresh calibration
	OverrideMargin int  // zero uses the shipped scorer threshold
	RescueMargin   int  // positive enables candidate-zero withheld rescue at this score lead
}

// DefaultConfig is the configuration of the command line without flags.
func DefaultConfig() CompilerConfig {
	return CompilerConfig{
		Dialect:       DialectLaukika,
		Shakha:        sandhi.ShakhaGeneric,
		Allow19cOrtho: true,
		CheckMeter:    true,
		RerankBand:    60,
	}
}

// ParseDialect reads a dialect name; an unknown one is Laukika.
func ParseDialect(name string) Dialect {
	switch name {
	case "chandasa", "vedic", "chāndasa":
		return DialectChandasa
	case "arsa", "epic", "puranic", "ārṣa":
		return DialectArsa
	default:
		return DialectLaukika
	}
}

// ParseShakha reads a śākhā name; an unknown one is Generic.
func ParseShakha(name string) sandhi.Shakha {
	switch name {
	case "rigveda", "rv", "rk":
		return sandhi.ShakhaRigveda
	case "yajurveda", "shukla-yajurveda", "syv", "vajasaneyi":
		return sandhi.ShakhaShuklaYajurveda
	case "samaveda", "sv", "benfey":
		return sandhi.ShakhaSamaveda
	default:
		return sandhi.ShakhaGeneric
	}
}

// DialectName is the name of d.
func DialectName(d Dialect) string {
	switch d {
	case DialectChandasa:
		return "chandasa"
	case DialectArsa:
		return "arsa"
	}
	return "laukika"
}

// DiagSeverity grades a Diagnostic.
type DiagSeverity uint8

const (
	DiagSeverityInfo DiagSeverity = iota
	DiagSeverityWarning
	DiagSeverityError
)

// SeverityName is the name of s.
func SeverityName(s DiagSeverity) string {
	switch s {
	case DiagSeverityWarning:
		return "warning"
	case DiagSeverityError:
		return "error"
	}
	return "info"
}

// Diagnostic is one finding of the compiler.
type Diagnostic struct {
	Severity DiagSeverity
	Code     string
	Sutra    string
	Word     []byte
	Message  []byte
}

// MaxEchoBytes is the longest quotation of the word at fault: a long token with a fault per letter quotes itself each
// time.
const MaxEchoBytes = 128

// `s`, or its beginning and an ellipsis when it is longer than MaxEchoBytes.
func appendEcho(out *[]byte, s string) {
	if len(s) <= MaxEchoBytes {
		*out = append(*out, s...)
		return
	}
	end := MaxEchoBytes - len("…")
	for end > 0 && (s[end]&0xC0) == 0x80 { // whole characters only
		end--
	}
	*out = append(*out, s[:end]...)
	*out = append(*out, "…"...)
}

// PushDiag appends a diagnostic to out.
func PushDiag(out *[]Diagnostic, sev DiagSeverity, code, sutra, word, msg string) {
	d := Diagnostic{Severity: sev, Code: code, Sutra: sutra}
	appendEcho(&d.Word, word)
	d.Message = append(d.Message, msg...)
	*out = append(*out, d)
}
