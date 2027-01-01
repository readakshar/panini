// Rune-level pre-pass for IAST romanization: folds Vedic anusvāra variants (ꣳ, ꣲ, ᳪं᳭) into ं and
// maps the non-Sanskrit letters some Vedic editions use for ra / na / ḻa (ऱ, ऩ, ऴ) to र / न / ळ.

package phonetics

import "slices"

// PrepassRomanRunes appends the code points of nfcText to out after the folds above.
func PrepassRomanRunes(nfcText string, out *[]uint32) {
	var runes []uint32
	PushRunes(nfcText, &runes)
	*out = slices.Grow(*out, len(runes))

	i := 0
	for i < len(runes) {
		r := runes[i]
		if isVedicNasalVariant(r) {
			*out = append(*out, 'ं')
			i++
			for i < len(runes) && (runes[i] == 'ं' || runes[i] == '\u1CED') {
				i++
			}
			continue
		}
		// Non-Sanskrit letters some Vedic editions use for ra / na / ḻa (ऱ, ऩ, ऴ).
		switch r {
		case '\u0931':
			*out = append(*out, 'र')
		case '\u0929':
			*out = append(*out, 'न')
		case '\u0934':
			*out = append(*out, 'ळ')
		default:
			*out = append(*out, r)
		}
		i++
	}
}
