package neural

import (
	"testing"
)

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBlake2b8PythonVectors(t *testing.T) {
	eq(t, Blake2b8(""), 0xb4b2797457a0a6e4)
	eq(t, Blake2b8("yan"), 0x3a22f60dac79d4e8)
	eq(t, Blake2b8("savarna-dirgha"), 0xe5edfdba7b4af435)
	eq(t, Blake2b8("visarga"), 0x6286e2e282a6f6eb)
	eq(t, Blake2b8("अष्टाध्यायी"), 0x1ce9e3232196969f)
	eq(t, Blake2b8("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"), 0xfc4f7c44afa0708e)
	eq(t, Blake2b8("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"), 0x0224e1e874e31c90)
	eq(t, Blake2b8("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"), 0xa3a5eed8b914de18)
	eq(t, Blake2b8("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"), 0x976524b021ad5013)
}

func TestEncodingOffsetsAccentsAndWindow(t *testing.T) {
	v := EncodeVerse("अ॒ग्निमी॑ळे ॥", "auto")
	eq(t, string(v.SLP), "agnimILe ||")
	eq(t, v.Acc[0], 1)
	eq(t, v.Acc[5], 2)
	eq(t, v.Offsets[0].CPEnd, 2)
	a, b := v.Span(0, 33)
	eq(t, [2]int{a, b}, [2]int{0, 8})
	eq(t, WindowStart(900, 700, 720), 388)
	eq(t, WindowStart(900, 300, 320), 54)
	digits := EncodeVerse("²⁰①⑩\u001c", "auto")
	eq(t, string(digits.SLP), "   ? ")
}

func TestIASTAdapterPreservesSourceRanges(t *testing.T) {
	v := EncodeVerse("dharma kṣetre", "iast")
	eq(t, string(v.SLP), "Darma kzetre")
	eq(t, v.Offsets[0].Begin, 0)
	eq(t, v.Offsets[0].End, 2)
	nfd := EncodeVerse("ra\u0304ma\u1e25", "iast")
	eq(t, string(nfd.SLP), "rAmaH")
	eq(t, nfd.Offsets[1].CPBegin, 1)
	eq(t, nfd.Offsets[1].CPEnd, 3)
}
