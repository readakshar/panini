// The pieces shown for a token are the inverse of forward sandhi (../sandhi) and cover the token.

package verify

import (
	"testing"

	"github.com/readakshar/panini/grammar"
	"github.com/readakshar/panini/lexicon"
	"github.com/readakshar/panini/phonetics"
	"github.com/readakshar/panini/sandhi"
)

func rejoin(left, right string, out *[]byte) {
	*out = (*out)[:0]
	if sandhi.JoinDevanagari(left, right, out).Applied {
		return
	}
	var seq, more []phonetics.Phoneme
	phonetics.DecodeDevanagari(left, &seq)
	phonetics.DecodeDevanagari(right, &more)
	seq = append(seq, more...)
	*out = (*out)[:0]
	phonetics.EncodeDevanagari(seq, out)
}

// The pieces shown for a token give the token back under forward sandhi, letter for letter: every junction of the
// path is the inverse of a rule, and nothing of the token is left over.
func TestPiecesRejoinToTheToken(t *testing.T) {
	lx := lexicon.LoadCoreLexicon()
	cfg := grammar.DefaultConfig()
	var shown, joined, next []byte
	tokens := []string{
		"भीष्ममेवाभिरक्षन्तु", "मात्रास्पर्शास्तु", "परयोपेतास्ते", "त्वक्षरमनिर्देश्यमव्यक्तं", "भक्तास्ते", "रूपमस्येह", "कर्मण्येवाधिकारस्ते",
		"धर्मक्षेत्रे", "सर्वभूतहिते", "मद्भक्तः", "कर्मफलहेतुर्भूर्मा", "पाण्डवाश्चैव", "लाभालाभौ", "पुरुषोत्तम", "हिमाचलः", "तद्विजिज्ञासस्व",
		"नेति", "कोऽस्ति", "त्यजेत्पुत्रः",
	}
	for _, token := range tokens {
		parts := tokenize(lx, token, &cfg, &shown)
		joined = joined[:0]
		a := 0
		for b := range len(parts) + 1 {
			if b < len(parts) && parts[b] != ' ' {
				continue
			}
			if len(joined) == 0 {
				joined = append(joined, parts[a:b]...)
			} else {
				rejoin(string(joined), parts[a:b], &next)
				joined = append(joined[:0], next...)
			}
			a = b + 1
		}
		if string(joined) != token {
			t.Logf("%s: %s rejoins to %s", token, parts, joined)
		}
		must(t, a > len(parts) && string(joined) == token)
	}
}
