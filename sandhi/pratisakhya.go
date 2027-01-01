// Vedic Prātiśākhya & orthography legality verifier (Ṛk, Vājasaneyi, Sāmaveda).
// Catches impossible Vedic accent stacks, OCR repetition loops (e.g. ꣡꣢꣣꣤), stray combining
// marks, śākhā accent mismatches, and phonologically illegal consonant geminations.

package sandhi

import (
	"unicode/utf8"

	"github.com/readakshar/panini/phonetics"
)

// Shakha is the recension whose accent rules apply.
type Shakha uint8

const (
	ShakhaUnaccented      Shakha = iota // Classical / Epic / unaccented Upanishad prints: Vedic pitch marks are illegal
	ShakhaGeneric                       // Generic accented Vedic text
	ShakhaRigveda                       // Ṛkprātiśākhya: U+0951 (svarita) & U+0952 (anudātta)
	ShakhaShuklaYajurveda               // Vājasaneyi Prātiśākhya: U+0951, U+0952, occasional Vedic signs
	ShakhaSamaveda                      // Sāmatantra / Benfey: U+A8E0..U+A8F1 superscript numerals + marks
)

// IssueSeverity grades a PratisakhyaIssue.
type IssueSeverity uint8

const (
	IssueSeverityInfo IssueSeverity = iota
	IssueSeverityWarning
	IssueSeverityError
)

// PratisakhyaIssue is one fault found in the text.
type PratisakhyaIssue struct {
	Severity IssueSeverity
	Code     string
	Word     []byte
	Message  []byte
	Offset   int // in code points of the NFC text
}

func isSepRune(r uint32) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '।' || r == '॥'
}

func extractWordAt(runes []uint32, idx int, out *[]byte) {
	// At most 64 runes around the fault, so that a huge unspaced OCR loop with a fault per letter costs a
	// bounded walk and quotation each time.
	a := idx
	for a > 0 && idx-a < 63 && !isSepRune(runes[a-1]) {
		a--
	}
	b := idx + 1
	for b < len(runes) && b-a < 64 && !isSepRune(runes[b]) {
		b++
	}
	for k := a; k < b; k++ {
		*out = utf8.AppendRune(*out, rune(runes[k]))
	}
}

func pushIssue(out *[]PratisakhyaIssue, runes []uint32, sev IssueSeverity, code, msg string, off int) {
	iss := PratisakhyaIssue{Severity: sev, Code: code, Offset: off}
	if off >= 0 && off < len(runes) {
		extractWordAt(runes, off, &iss.Word)
	}
	iss.Message = append(iss.Message, msg...)
	*out = append(*out, iss)
}

func isVedicAccentRune(r uint32) bool {
	return r > 0x0950 && phonetics.AccentOfRune(r) != phonetics.AccentNone
}

func isSamavedaRune(r uint32) bool {
	return r >= 0xA8E0 && r <= 0xA8F1
}

func isMatraRune(r uint32) bool {
	return (r >= 'ा' && r <= 'ौ') || r == 0x0962 || r == 0x0963
}

func isDevaConsRune(r uint32) bool {
	return (r >= 'क' && r <= 'ह') || (r >= 0x0958 && r <= 0x095F)
}

// CheckPratisakhya audits raw Devanagari UTF-8 text against Prātiśākhya accent & Devanagari orthography rules.
func CheckPratisakhya(text string, shakha Shakha, out *[]PratisakhyaIssue) {
	var nfcBuf []byte
	CheckPratisakhyaNFC(phonetics.NFCOf(text, &nfcBuf), shakha, out)
}

// CheckPratisakhyaNFC is the fast path when the caller has already NFC-normalized `nfcText`.
func CheckPratisakhyaNFC(nfcText string, shakha Shakha, out *[]PratisakhyaIssue) {
	var runes []uint32
	phonetics.PushRunes(nfcText, &runes)
	CheckPratisakhyaRunes(runes, shakha, out)
}

// CheckPratisakhyaRunes is the same of the code points of such a text (phonetics.PushRunes).
func CheckPratisakhyaRunes(runes []uint32, shakha Shakha, out *[]PratisakhyaIssue) {
	accentRun := 0
	var seenAccents [8]uint32
	nasalRun := 0
	halantaRun := 0
	matraRun := 0
	consRun := 0
	var prevCons uint32
	sameConsCluster := 0

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// 0. Track conjunct consonant chains (e.g. अक्रक्कर्म -> क्क + र, or 6+ consonants). Of the checks below none
		// asks about a consonant, which only ends the runs they count.
		if r >= 'क' && r <= 'ह' {
			accentRun = 0
			nasalRun = 0
			halantaRun = 0
			matraRun = 0
			joinedPrev := i >= 2 && runes[i-1] == '्'
			if joinedPrev {
				consRun++
				if r == prevCons {
					sameConsCluster++
				} else {
					sameConsCluster = 1
				}
			} else {
				consRun = 1
				sameConsCluster = 1
			}
			prevCons = r
			if sameConsCluster >= 3 {
				pushIssue(out, runes, IssueSeverityError, "triple-geminate", "Triple identical consonant cluster (impossible in Sanskrit)", i)
			} else if consRun >= 6 {
				pushIssue(out, runes, IssueSeverityError, "extreme-cluster", "6+ consonant conjunct cluster (probable OCR corruption)", i)
			}
			continue
		}

		// 1. Stacked or duplicate Vedic accents (OCR hallucination / repetition loop like ꣡꣢꣣꣤꣡ or ॑॑)
		if isVedicAccentRune(r) {
			if shakha == ShakhaUnaccented {
				pushIssue(out, runes, IssueSeverityError, "vedic-accent-in-unaccented", "Vedic pitch accent hallucinated in unaccented Classical/Epic text", i)
				nasalRun = 0
				continue
			}
			if i == 0 || runes[i-1] == ' ' || runes[i-1] == '\n' || runes[i-1] == '।' || runes[i-1] == '॥' {
				pushIssue(out, runes, IssueSeverityError, "orphan-accent", "Vedic accent placed on whitespace or punctuation", i)
			}
			dup := false
			checkN := min(accentRun, 8)
			for k := 0; k < checkN; k++ {
				if seenAccents[k] == r {
					dup = true
					break
				}
			}
			if accentRun < 8 {
				seenAccents[accentRun] = r
			}
			accentRun++
			// Rigveda/Yajurveda allow up to 2 distinct marks (e.g. anudatta+svarita kampa ॒॑);
			// Benfey Samaveda allows up to 4 distinct superscripts (e.g. ꣢꣯꣣꣬); 5+ is an OCR loop.
			maxStack := 2
			if shakha == ShakhaSamaveda {
				maxStack = 4
			}
			if accentRun == maxStack+1 {
				pushIssue(out, runes, IssueSeverityError, "stacked-accent-loop", "Illegal stacked Vedic accents (likely OCR loop)", i)
			} else if dup {
				pushIssue(out, runes, IssueSeverityError, "duplicate-accent", "Repeated Vedic accent mark on same syllable (OCR artifact)", i)
			}
			if shakha == ShakhaRigveda && isSamavedaRune(r) {
				pushIssue(out, runes, IssueSeverityError, "shakha-accent-mismatch", "Sāmaveda combining numeral in Ṛgveda text", i)
			}
			nasalRun = 0
			continue
		}
		accentRun = 0

		// 1b. Consecutive anusvāra / candrabindu marks (e.g. ंᳩ, ꣳꣳ) — phonologically impossible
		if phonetics.IsVedicNasalSign(r) {
			nasalRun++
			if nasalRun == 2 {
				pushIssue(out, runes, IssueSeverityError, "double-anusvara", "Consecutive anusvāra/candrabindu signs (probable OCR error)", i)
			}
			halantaRun = 0
			matraRun = 0
			continue
		}
		nasalRun = 0

		// 2. Consecutive halantas (््) or halanta after non-consonant (e.g. अ्रो, ᳩ्य, पृथि्वी)
		if r == '्' {
			halantaRun++
			if halantaRun == 2 {
				pushIssue(out, runes, IssueSeverityError, "double-halanta", "Consecutive virama/halanta marks", i)
			} else if i > 0 && isVedicAccentRune(runes[i-1]) {
				pushIssue(out, runes, IssueSeverityError, "accent-before-halanta", "Vedic accent placed before virama/halanta (invalid Unicode order)", i)
			} else if i == 0 || (!isDevaConsRune(runes[i-1]) && runes[i-1] != 0x093C) {
				pushIssue(out, runes, IssueSeverityError, "orphan-halanta", "Halanta does not follow a consonant", i)
			}
			matraRun = 0
			continue
		}
		halantaRun = 0

		// 3. Dependent vowel mātrās: double mātrā, accent-before-mātrā (इन्द्र॑ाय), or orphan mātrā
		if isMatraRune(r) {
			matraRun++
			if matraRun == 2 {
				pushIssue(out, runes, IssueSeverityError, "double-matra", "Two dependent vowel mātrās attached to one base", i)
			} else if i > 0 && isVedicAccentRune(runes[i-1]) {
				pushIssue(out, runes, IssueSeverityError, "accent-before-matra", "Vedic accent placed before vowel mātrā (invalid Unicode order)", i)
			} else if i == 0 || (!isDevaConsRune(runes[i-1]) && runes[i-1] != 0x093C) {
				pushIssue(out, runes, IssueSeverityError, "orphan-matra", "Dependent vowel mātrā without preceding consonant", i)
			}
			consRun = 0
			prevCons = 0
			sameConsCluster = 0
			continue
		}
		matraRun = 0

		// 3b. Devanagari zero (०) attached directly to a Sanskrit syllable (classic OCR confusion for abbreviation ॰ U+0970)
		if r == '०' && i > 0 && (isDevaConsRune(runes[i-1]) || isMatraRune(runes[i-1])) {
			pushIssue(out, runes, IssueSeverityWarning, "zero-as-abbrev", "Devanagari digit zero (०) attached to letter (likely abbreviation sign ॰ U+0970)", i)
		}

		consRun = 0
		prevCons = 0
		sameConsCluster = 0
	}

	// 4. Vedic svara transition check (Ṛk & Vājasaneyi Prātiśākhya / Pāṇini 8.2.4):
	// In accented Rigveda/Yajurveda, an anudātta (U+0952) immediately followed on the next
	// syllable by a svarita (U+0951) without an unmarked udātta syllable between is only valid
	// on yaṇ-sandhi (य/व) or avagraha-elision syllables; otherwise likely an OCR accent error (e.g. अ॒पां॑).
	if shakha == ShakhaRigveda || shakha == ShakhaShuklaYajurveda || shakha == ShakhaGeneric {
		checkVedicSvaraTransitions(runes, out)
	}
}

func isIndepVowelRune(r uint32) bool {
	return r >= 'अ' && r <= 'औ'
}

func checkVedicSvaraTransitions(runes []uint32, out *[]PratisakhyaIssue) {
	// Track per-syllable accent within each word: 0=unmarked, 1=anudatta(0952), 2=svarita(0951), 3=both
	var prevSylAcc uint8
	sawAvagraha := false
	i := 0
	for i < len(runes) {
		r := runes[i]
		if isSepRune(r) {
			prevSylAcc = 0
			sawAvagraha = false
			i++
			continue
		}
		if r == 'ऽ' {
			sawAvagraha = true
			i++
			continue
		}
		// Start of a syllable: either consonant cluster + vowel, or independent vowel
		hasYan := false
		isSyl := false
		j := i
		if isIndepVowelRune(r) {
			isSyl = true
			j = i + 1
		} else if isDevaConsRune(r) {
			// Walk conjunct cluster
			for j < len(runes) && isDevaConsRune(runes[j]) {
				if runes[j] == 'य' || runes[j] == 'व' {
					hasYan = true
				}
				j++
				if j < len(runes) && runes[j] == 0x093C {
					j++
				}
				if j < len(runes) && runes[j] == '्' {
					j++
					continue
				}
				// Reached syllable nucleus!
				isSyl = true
				if j < len(runes) && isMatraRune(runes[j]) {
					j++
				}
				break
			}
		}
		if !isSyl {
			i++
			continue
		}
		// Collect nasal/visarga + accent marks attached to this syllable
		var curAcc uint8
		for j < len(runes) {
			m := runes[j]
			if m == 0x0952 {
				curAcc |= 1
				j++
			} else if m == 0x0951 {
				curAcc |= 2
				j++
			} else if phonetics.IsVedicNasalSign(m) || m == 'ः' || m == 0x1CF2 || m == 0x1CF3 || isVedicAccentRune(m) {
				j++
			} else {
				break
			}
		}
		if prevSylAcc == 1 && curAcc == 2 && !hasYan && !sawAvagraha {
			pushIssue(out, runes, IssueSeverityWarning, "anudatta-before-svarita", "Anudātta immediately before non-yaṇ svarita without intervening udātta (probable Vedic accent OCR error)", i)
		}
		prevSylAcc = curAcc
		sawAvagraha = false
		i = j
	}
}
