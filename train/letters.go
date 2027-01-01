package train

// The letters of a Devanagari word as the reranker's features see them: its sound shape and its
// hash, neither of which its accents change. export.go embeds this file as it does features.go.

// Shape is the sound shape of a word: syllables, and the classes of its first and last sounds;
// and its TextHash.
type Shape struct {
	Syl     int
	Letters int
	First   int
	Last    int
	Hash    uint64
}

func mix(h, v uint64) uint64 {
	x := (h ^ v) * 0x9E3779B97F4A7C15
	return x ^ (x >> 29)
}

func runeLen(s string, i int) int {
	b := s[i]
	n := 4
	if b < 0x80 {
		n = 1
	} else if b < 0xE0 {
		n = 2
	} else if b < 0xF0 {
		n = 3
	}
	return min(n, len(s)-i)
}

// runeAt is the code point of a three-byte letter at i, and the byte there otherwise.
func runeAt(s string, i int) int {
	if runeLen(s, i) == 3 && s[i] >= 0xE0 {
		return (int(s[i])&15)<<12 | (int(s[i+1])&63)<<6 | int(s[i+2])&63
	}
	return int(s[i])
}

// Vedic accents and joiners, which change no analysis.
func isAccent(r int) bool {
	return r >= 0x951 && r <= 0x954 || r >= 0x1CD0 && r <= 0x1CFF || r == 0x200C || r == 0x200D ||
		r >= 0xA8E0 && r <= 0xA8FF
}

func isCons(r int) bool {
	return r >= 0x915 && r <= 0x939 || r >= 0x958 && r <= 0x95F
}

// A vowel letter or sign's class: 1 a, 2 aa, 3 i, 4 ii, 5 u, 6 uu, 7 r, 8 e, 9 ai, 10 o,
// 11 au; 0 for anything else.
func vowel(r int) int {
	if r >= 0x905 && r <= 0x90A {
		return r - 0x904
	}
	if r >= 0x93E && r <= 0x942 {
		return r - 0x93C
	}
	switch r {
	case 0x90B, 0x960, 0x943, 0x944:
		return 7
	case 0x90F, 0x947:
		return 8
	case 0x910, 0x948:
		return 9
	case 0x913, 0x94B:
		return 10
	case 0x914, 0x94C:
		return 11
	}
	return 0
}

func firstClass(r int) int {
	if vowel(r) > 0 {
		return vowel(r)
	}
	if r >= 0x915 && r <= 0x92E {
		return 12 + (r-0x915)/5
	}
	if r >= 0x92F && r <= 0x935 {
		return 17
	} else if r >= 0x936 && r <= 0x938 {
		return 18
	} else if r == 0x939 {
		return 19
	}
	return 20
}

// The class of a word's end: a vowel's, 12 anusvara, 13 visarga, 14 avagraha, 20.. a bare
// consonant's, 15 for anything else. before is the letter before the last.
func lastClass(r, before int) int {
	v := 1
	if !isCons(r) {
		v = vowel(r)
	}
	if v > 0 {
		return v
	}
	if r == 0x94D {
		switch before {
		case 0x92E:
			return 21
		case 0x924:
			return 22
		case 0x928:
			return 23
		case 0x926:
			return 24
		case 0x930:
			return 25
		case 0x938:
			return 26
		case 0x915:
			return 27
		}
		return 20
	}
	switch r {
	case 0x901, 0x902:
		return 12
	case 0x903:
		return 13
	case 0x93D:
		return 14
	}
	return 15
}

func shape(s string) Shape {
	sh := Shape{Hash: NoText}
	last, before := 0, 0
	for i := 0; i < len(s); {
		r := runeAt(s, i)
		i += runeLen(s, i)
		if isAccent(r) {
			continue
		}
		sh.Hash = mix(sh.Hash, uint64(r))
		if last == 0 {
			sh.First = firstClass(r)
		}
		if isCons(r) || r >= 0x904 && r <= 0x914 || r == 0x960 {
			sh.Syl++
			sh.Letters++
		} else if r == 0x94D {
			sh.Syl--
		}
		before = last
		last = r
	}
	if last != 0 {
		sh.Last = lastClass(last, before)
	}
	return sh
}

// NoText is the hash of no text.
const NoText uint64 = 0xcbf29ce484222325

// TextHash is a hash of the text without its accents.
func TextHash(s string) uint64 {
	h := NoText
	for i := 0; i < len(s); {
		r := runeAt(s, i)
		i += runeLen(s, i)
		if !isAccent(r) {
			h = mix(h, uint64(r))
		}
	}
	return h
}

// The last n letters and signs of s.
func tail(s string, n int) string {
	i, left := len(s), n
	for i > 0 && left > 0 {
		i--
		if s[i]&0xC0 != 0x80 {
			left--
		}
	}
	return s[i:]
}

func head(s string, n int) string {
	i, left := 0, n
	for i < len(s) && left > 0 {
		i += runeLen(s, i)
		left--
	}
	return s[:i]
}
