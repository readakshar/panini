// Vedic & Classical Sanskrit meter identification and OCR syllable-integrity check: the entry points, and the
// order in which the readings of a text are tried. The metres are data (vrtta_sama.go, vrtta_misc.go).

package chandas

import "github.com/readakshar/panini/phonetics"

// MeterKind is the class of metre a text was read as.
type MeterKind uint8

const (
	MeterKindUnknown      MeterKind = iota
	MeterKindSama                   // four equal pādas
	MeterKindUpajati                // a declared mixture of two metres
	MeterKindUpajatiMisra           // any other mixture of pādas of one length
	MeterKindArdhasama
	MeterKindVisama
	MeterKindDandaka
	MeterKindMatra
	MeterKindSloka
	MeterKindFragment    // a half verse or a lone pāda
	MeterKindVedicStruct // by the danda structure, a few syllables off
	MeterKindVedicCount  // by the number of syllables alone
)

// MeterKindName is the name of k as the reports write it.
func MeterKindName(k MeterKind) string {
	switch k {
	case MeterKindSama:
		return "sama"
	case MeterKindUpajati:
		return "upajati"
	case MeterKindUpajatiMisra:
		return "upajati-misra"
	case MeterKindArdhasama:
		return "ardhasama"
	case MeterKindVisama:
		return "visama"
	case MeterKindDandaka:
		return "dandaka"
	case MeterKindMatra:
		return "matra"
	case MeterKindSloka:
		return "sloka"
	case MeterKindFragment:
		return "fragment"
	case MeterKindVedicStruct:
		return "vedic-struct"
	case MeterKindVedicCount:
		return "vedic-count"
	}
	return "unknown"
}

// MeterDefect is a fault in an inexact verse: pāda and syllable, both from 1; syllable 0 where the pāda has a wrong
// length.
type MeterDefect struct {
	Pada     int
	Syllable int
}

// MeterMatch is the verdict on the metre of a text.
type MeterMatch struct {
	Name              string
	Family            string // "vedic" | "classical" | "unknown"
	Syllables         int
	ExpectedSyllables int
	Exact             bool
	Pattern           []byte // 'L' / 'G' string
	Kind              MeterKind
	Alt               string   // another reading of the same weights, or other names of the metre, "A / B"
	Ganas             string   // formula of a pāda, or of each kind of pāda ("ssjg/sbrlg")
	Yati              string   // pauses inside the pāda, in syllables ("4,10")
	YatiSource        string   // "treatise" | "convention"
	Licenses          []string // metrical licences the scansion needs ("prahre")
	Defects           []MeterDefect
}

// MeterOpts says how a text is to be read.
type MeterOpts struct {
	Vedic bool // Vedic or epic text: metres of its own pāda lengths go by syllable count
	Verse bool // the text is known to be metrical, so short fragments and single mātrā halves are named too
}

// Mark marks a text whose name was just set as a classical metre.
func (m *MeterMatch) Mark(kind MeterKind, exact bool) {
	m.Family = "classical"
	m.Kind = kind
	m.Exact = exact
	m.ExpectedSyllables = m.Syllables
}

// AnalyzeMeter analyzes a Devanagari line, hemistich, or full verse for Vedic or Classical Sanskrit meter.
func AnalyzeMeter(text string) MeterMatch {
	return AnalyzeMeterOpts(text, MeterOpts{Vedic: true})
}

// AnalyzeMeterOpts is AnalyzeMeter read as opts says.
func AnalyzeMeterOpts(text string, opts MeterOpts) MeterMatch {
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagari(StripSpeakerLabel(text), &seq)
	return analyzeSeq(seq, opts)
}

// AnalyzeMeterNFC is the fast path when the caller has already NFC-normalized `nfcText`.
func AnalyzeMeterNFC(nfcText string) MeterMatch {
	return AnalyzeMeterNFCOpts(nfcText, MeterOpts{Vedic: true})
}

// AnalyzeMeterNFCOpts is AnalyzeMeterNFC read as opts says.
func AnalyzeMeterNFCOpts(nfcText string, opts MeterOpts) MeterMatch {
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagariNFC(StripSpeakerLabel(nfcText), &seq)
	return analyzeSeq(seq, opts)
}

// AnalyzeMeterRunes is AnalyzeMeterNFCOpts of a text whose code points, `runes`, the caller has already read
// (phonetics.PushRunes).
func AnalyzeMeterRunes(nfcText string, runes []uint32, opts MeterOpts) MeterMatch {
	if len(StripSpeakerLabel(nfcText)) != len(nfcText) {
		return AnalyzeMeterNFCOpts(nfcText, opts)
	}
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagariRunes(runes, &seq)
	return analyzeSeq(seq, opts)
}

func analyzeSeq(seq []phonetics.Phoneme, opts MeterOpts) MeterMatch {
	m := MeterMatch{Name: "Unknown", Family: "unknown"}
	ScanWeights(seq, &m.Pattern)
	m.Syllables = len(m.Pattern)
	if opts.Vedic {
		classifyVedic(&m, seq)
	} else {
		classifyClassical(&m, seq, opts)
	}
	m.SettleYati()
	return m
}

// The common classical metres, ślokas, and the syllable counts that define a Vedic metre.
func classifyVedic(m *MeterMatch, seq []phonetics.Phoneme) {
	pat := string(m.Pattern)
	opts := MeterOpts{Vedic: true}
	if MatchSamaVerse(m, pat, nil, true, true) || MatchMixedUpajati(m, pat) || MatchArdhasama(m, pat, 4, true) {
		return
	}
	if MatchSamaFragment(m, pat, 2, opts, true) || MatchSamaFragment(m, pat, 1, opts, true) {
		return
	}
	if MatchSloka(m, pat) || MatchSlokaLength(m, pat) || MatchVedicCount(m, len(pat), true) {
		return
	}
	var segs []int
	SegmentLengths(seq, &segs)
	if !MatchNear(m, seq, segs, true) {
		matchStructure(m, segs)
	}
}

// Every metre of the catalogs. Fixed patterns come before mātrā readings and those before fragments; counts and
// the danda structure only name what nothing else explains, and are never exact.
func classifyClassical(m *MeterMatch, seq []phonetics.Phoneme, opts MeterOpts) {
	var s []int
	SegmentLengths(seq, &s)
	pat := string(m.Pattern)
	if MatchSamaVerse(m, pat, s, false, false) || MatchMixedUpajati(m, pat) || MatchDandaka(m, pat, 4) {
		return
	}
	if MatchArdhasama(m, pat, 4, false) || MatchVisama(m, pat) || MatchSamaVerse(m, pat, s, false, true) {
		return
	}
	// The doubled Pramāṇikā is the one half verse that is also a śloka's.
	if len(pat) == 16 && matchFragment(m, pat, s, opts) {
		return
	}
	if MatchSloka(m, pat) || MatchSlokaNear(m, pat, s) {
		return
	}
	if len(s) == 2 && MatchMatraVerse(m, pat[:s[0]], pat[s[0]:]) {
		return
	}
	if matchFragment(m, pat, s, opts) || MatchMatrasamaka(m, pat, s) {
		return
	}
	if MatchNear(m, seq, s, false) {
		return
	}
	if MatchSlokaLength(m, pat) {
		NoteSlokaDefects(m, pat, s)
		return
	}
	if MatchVedicCount(m, len(pat), false) {
		return
	}
	matchStructure(m, s)
	if m.Kind == MeterKindSloka {
		NoteSlokaDefects(m, pat, s)
	}
}

// Two pādas or one. Without a danda between them the longer pāda is the likelier reading of the two.
func matchFragment(m *MeterMatch, pat string, segs []int, opts MeterOpts) bool {
	first := 1
	if len(segs) >= 2 {
		first = 2
	}
	if MatchSamaFragment(m, pat, first, opts, false) || MatchSamaFragment(m, pat, 3-first, opts, false) {
		return true
	}
	if MatchArdhasama(m, pat, 2, false) || MatchSamaFragment(m, pat, 2, opts, true) {
		return true
	}
	return (opts.Verse && len(segs) <= 1 && MatchMatraHalf(m, pat)) || MatchDandaka(m, pat, 1)
}

// The danda-delimited pāda structure, for verses whose count is a little off.
func matchStructure(m *MeterMatch, segs []int) {
	name, family, expected, _ := ClassifyByStructure(segs)
	if name == "" {
		return
	}
	m.Name = name
	kind := MeterKindVedicStruct
	if family == "classical" {
		kind = MeterKindSloka
	}
	m.Mark(kind, false)
	m.Family = family
	m.ExpectedSyllables = expected
}
