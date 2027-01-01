// Pāda-structure meter identification for verses whose exact syllable count is off by a little:
// Vedic pādas are routinely catalectic or need vyūha (tvam -> tuvam), and epic ślokas can be
// hypermetric. The verse's danda-delimited segments are matched against the pāda layout of each
// meter (e.g. Gāyatrī 8+8 | 8, Bṛhatī 8+8 | 12+8), allowing at most one syllable per pāda.

package chandas

import "github.com/readakshar/panini/phonetics"

// StructLayouts are pāda layouts: g = 8 (gāyatra), v = 10 (vairāja), t = 11 (traiṣṭubha), j = 12 (jāgata).
var StructLayouts = [...]string{
	"ggg", "gggg", "tttt", "jjjj", "ggj", "jgg", "gjg", "ggjg", "jgjg", "ggggg", "gggggg", "vvv",
}

// StructNames names the layouts of StructLayouts.
var StructNames = [...]string{
	"Gāyatrī (3×8)", "Anuṣṭubh / Śloka", "Triṣṭubh (4×11)", "Jagatī (4×12)", "Uṣṇih (8+8+12)",
	"Puraüṣṇih (12+8+8)", "Kakubh (8+12+8)", "Bṛhatī (8+8+12+8)", "Satobṛhatī (12+8+12+8)",
	"Paṅkti (5×8)", "Anuṣṭubh / Śloka (6 pādas)", "Virāj (3×10)",
}

func padaLen(c byte) int {
	switch c {
	case 'g':
		return 8
	case 'v':
		return 10
	case 't':
		return 11
	case 'j':
		return 12
	}
	return 0
}

// SegmentLengths counts syllables per danda-delimited segment; segments with no vowel (verse numbers) are dropped.
func SegmentLengths(seq []phonetics.Phoneme, out *[]int) {
	cur := 0
	for i := range seq {
		v := seq[i].V
		if v == phonetics.VarnaDanda || v == phonetics.VarnaDoubleDanda {
			if cur > 0 {
				*out = append(*out, cur)
			}
			cur = 0
		} else if phonetics.IsVowel(v) {
			cur++
		}
	}
	if cur > 0 {
		*out = append(*out, cur)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Best total deviation of segments[si:] against pādas layout[pi:] split into contiguous groups,
// each group's sum within 1 syllable per pāda of its segment; -1 if no admissible grouping.
func fit(segs []int, si int, layout string, pi int) int {
	if si == len(segs) {
		if pi == len(layout) {
			return 0
		}
		return -1
	}
	segsLeft := len(segs) - si
	best := -1
	sum := 0
	for k := pi; k < len(layout) && len(layout)-(k+1) >= segsLeft-1; k++ {
		sum += padaLen(layout[k])
		npadas := k + 1 - pi
		dev := abs(segs[si] - sum)
		if dev <= npadas {
			rest := fit(segs, si+1, layout, k+1)
			if rest >= 0 && (best < 0 || dev+rest < best) {
				best = dev + rest
			}
		}
	}
	return best
}

// ClassifyByStructure classifies by segment structure; returns (name, family, expected, deviation) or ("", ...) if
// none fits. Needs at least two segments so unpunctuated prose is never forced into a meter.
func ClassifyByStructure(segs []int) (string, string, int, int) {
	if len(segs) < 2 {
		return "", "", 0, -1
	}
	bestI := -1
	bestDev := -1
	for i, layout := range StructLayouts {
		dev := fit(segs, 0, layout, 0)
		if dev >= 0 && (bestDev < 0 || dev < bestDev) {
			bestDev = dev
			bestI = i
		}
	}
	if bestI < 0 {
		return "", "", 0, -1
	}
	layout := StructLayouts[bestI]
	expected := 0
	for k := 0; k < len(layout); k++ {
		expected += padaLen(layout[k])
	}
	family := "vedic"
	if bestI == 1 || bestI == 10 {
		family = "classical"
	}
	return StructNames[bestI], family, expected, bestDev
}
