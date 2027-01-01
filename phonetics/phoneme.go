// Package phonetics: Sanskrit varṇa inventory, Śivasūtra pratyāhāras, phonological
// features (sthāna/prayatna/savarṇa/guṇa/vṛddhi), and Devanagari/IAST/SLP1 codecs.
package phonetics

// Varna is the ordered Sanskrit phoneme inventory (fits in 6 bits -> 1 bit per varṇa in a uint64 bitset!).
type Varna uint8

const (
	// Vowels (ac): 0..13
	VarnaA Varna = iota
	VarnaAa
	VarnaI
	VarnaIi
	VarnaU
	VarnaUu
	VarnaR
	VarnaRr
	VarnaL
	VarnaLl
	VarnaE
	VarnaAi
	VarnaO
	VarnaAu
	// Ayogavāha / modifiers: 14..17
	VarnaAnusvara
	VarnaVisarga
	VarnaCandrabindu
	VarnaAvagraha
	// Semivowels (yaṇ): 18..21
	VarnaYa
	VarnaVa
	VarnaRa
	VarnaLa
	// Velars (ku): 22..26
	VarnaKa
	VarnaKha
	VarnaGa
	VarnaGha
	VarnaNga
	// Palatals (cu): 27..31
	VarnaCa
	VarnaCha
	VarnaJa
	VarnaJha
	VarnaNya
	// Retroflexes (ṭu): 32..36
	VarnaTa
	VarnaTha
	VarnaDa
	VarnaDha
	VarnaNna
	// Dentals (tu): 37..41
	VarnaTta
	VarnaTtha
	VarnaDda
	VarnaDdha
	VarnaNa
	// Labials (pu): 42..46
	VarnaPa
	VarnaPha
	VarnaBa
	VarnaBha
	VarnaMa
	// Sibilants & aspirate (śal): 47..50
	VarnaSha
	VarnaSsa
	VarnaSa
	VarnaHa
	// Vedic retroflex lateral (ḷa, U+0933)
	VarnaLla
	// Non-phoneme boundary / space / punctuation
	VarnaSpace
	VarnaDanda
	VarnaDoubleDanda
	VarnaUnknown
)

// Accent is the Vedic pitch / svara accent attached to a vowel or syllable.
type Accent uint8

const (
	AccentNone          Accent = iota
	AccentAnudatta             // U+0952 (॒)
	AccentSvarita              // U+0951 (॑)
	AccentSamaveda1            // U+A8E1 (꣡)
	AccentSamaveda2            // U+A8E2 (꣢)
	AccentSamaveda3            // U+A8E3 (꣣)
	AccentSamavedaOther        // U+A8E0..U+A8F1 / U+1CD0..U+1CF9
)

// SeparatorRaw is the raw value of a lossless-mode VarnaUnknown separator: an explicit virama before an
// independent vowel (निर्ऋति, Vedic pada-final r before ṛ) or between a stop and h (क्ह). It is not a
// code point; transliteration writes it as ISO 15919's `:` in Roman and as nothing in Devanagari.
const SeparatorRaw uint32 = 0x110000

// Phoneme is a single decoded Sanskrit phoneme with optional Vedic accent and raw source code point.
type Phoneme struct {
	V      Varna
	Accent Accent
	Raw    uint32
}

// MakePhoneme is the unaccented phoneme v with no source code point.
func MakePhoneme(v Varna) Phoneme {
	return Phoneme{V: v}
}

// VarnaBit is the bit of v in a varṇa set.
func VarnaBit(v Varna) uint64 {
	idx := uint64(v)
	if idx >= 64 {
		return 0
	}
	return uint64(1) << idx
}

func IsVowel(v Varna) bool {
	return v <= VarnaAu
}

func IsShortVowel(v Varna) bool {
	switch v {
	case VarnaA, VarnaI, VarnaU, VarnaR, VarnaL:
		return true
	}
	return false
}

func IsLongVowel(v Varna) bool {
	switch v {
	case VarnaAa, VarnaIi, VarnaUu, VarnaRr, VarnaLl, VarnaE, VarnaAi, VarnaO, VarnaAu:
		return true
	}
	return false
}

func IsConsonant(v Varna) bool {
	return v >= VarnaYa && v <= VarnaLla
}

func IsStop(v Varna) bool {
	return v >= VarnaKa && v <= VarnaMa
}

func IsNasal(v Varna) bool {
	switch v {
	case VarnaNga, VarnaNya, VarnaNna, VarnaNa, VarnaMa:
		return true
	}
	return false
}

func IsSibilant(v Varna) bool {
	switch v {
	case VarnaSha, VarnaSsa, VarnaSa:
		return true
	}
	return false
}

func IsVoiced(v Varna) bool {
	if IsVowel(v) {
		return true
	}
	switch v {
	case VarnaYa, VarnaVa, VarnaRa, VarnaLa, VarnaHa, VarnaLla:
		return true
	case VarnaGa, VarnaGha, VarnaNga, VarnaJa, VarnaJha, VarnaNya, VarnaDa, VarnaDha, VarnaNna, VarnaDda, VarnaDdha, VarnaNa, VarnaBa, VarnaBha, VarnaMa:
		return true
	}
	return false
}

func IsVoiceless(v Varna) bool {
	return IsConsonant(v) && !IsVoiced(v)
}

func IsBoundary(v Varna) bool {
	switch v {
	case VarnaSpace, VarnaDanda, VarnaDoubleDanda:
		return true
	}
	return false
}
