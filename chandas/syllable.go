// Package chandas: Piṅgala's Chandaḥśāstra syllable weight (laghu/guru) and meter analyzer.
// Rules:
//   - Short vowel (a, i, u, ṛ, ḷ) is Laghu ('L'), unless followed by:
//     (a) a conjunct consonant cluster (saṃyoga: 2+ consonants before the next vowel), OR
//     (b) anusvāra (ं) or visarga (ः), which makes it Guru ('G').
//   - Long vowel / diphthong (ā, ī, ū, ṝ, ḹ, e, ai, o, au) is always Guru ('G').
package chandas

import "github.com/readakshar/panini/phonetics"

// ScanWeights scans a Sanskrit phoneme stream into an ASCII string of 'L' (laghu) and 'G' (guru).
// Spaces do not break conjuncts across word boundaries (continuous sandhi flow within a pāda),
// whereas dandas ('।' / '॥') terminate a hemistich/verse without creating cross-danda saṃyoga.
func ScanWeights(seq []phonetics.Phoneme, out *[]byte) {
	i := 0
	for i < len(seq) {
		v := seq[i].V
		if !phonetics.IsVowel(v) {
			i++
			continue
		}
		guru := phonetics.IsLongVowel(v)
		if !guru {
			consAfter := 0
			j := i + 1
			for j < len(seq) {
				nxt := seq[j].V
				if nxt == phonetics.VarnaDanda || nxt == phonetics.VarnaDoubleDanda {
					break
				}
				if nxt == phonetics.VarnaSpace || nxt == phonetics.VarnaAvagraha {
					j++
					continue
				}
				if nxt == phonetics.VarnaAnusvara || nxt == phonetics.VarnaVisarga {
					guru = true
					break
				}
				if phonetics.IsConsonant(nxt) {
					// 6.1.73 che ca: prosodically, `छ` (Cha) after a short vowel carries geminate `cch` weight (Guru!)
					if consAfter == 0 && nxt == phonetics.VarnaCha {
						guru = true
						break
					}
					consAfter++
					if consAfter >= 2 {
						guru = true
						break
					}
					j++
					continue
				}
				if phonetics.IsVowel(nxt) {
					break
				}
				j++
			}
		}
		if guru {
			*out = append(*out, 'G')
		} else {
			*out = append(*out, 'L')
		}
		i++
	}
}

// ScanDevanagari is ScanWeights of Devanagari text.
func ScanDevanagari(text string, out *[]byte) {
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagari(text, &seq)
	ScanWeights(seq, out)
}

// ScanDevanagariNFC is the fast path when the caller has already NFC-normalized `nfcText`.
func ScanDevanagariNFC(nfcText string, out *[]byte) {
	var seq []phonetics.Phoneme
	phonetics.DecodeDevanagariNFC(nfcText, &seq)
	ScanWeights(seq, out)
}

// IsPrahreGuru serves "prahre vā": a short vowel before pr or hr may stay laghu (Piṅgala, as the Chandomañjarī 1.16
// cites him). Whether syllable `k` of `seq` is guru by nothing but such a cluster.
func IsPrahreGuru(seq []phonetics.Phoneme, k int) bool {
	i := 0
	left := k
	for i < len(seq) {
		if phonetics.IsVowel(seq[i].V) {
			if left == 0 {
				break
			}
			left--
		}
		i++
	}
	if i == len(seq) || phonetics.IsLongVowel(seq[i].V) {
		return false
	}
	i++
	for i < len(seq) && (seq[i].V == phonetics.VarnaSpace || seq[i].V == phonetics.VarnaAvagraha) {
		i++
	}
	return i+1 < len(seq) && (seq[i].V == phonetics.VarnaPa || seq[i].V == phonetics.VarnaHa) && seq[i+1].V == phonetics.VarnaRa
}
