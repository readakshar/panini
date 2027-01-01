// The attested noun-stem table at run time: corpus stems (compound members and declension heads),
// their frequency rank, and a prefix filter that settles most misses without hashing. Kept apart from
// the core stems, whose two-way scorer takes any table stem as a free-standing piece.

package lexicon

func bits6(c byte) int {
	return int(c & 63)
}

// Declension changes at most the last two letters of a stem, so a stem this long keeps its first four.
const LongStem = 6

// The first four letters, folded to a bit of stem_head.
func head4(w string) int {
	v := ((bits6(w[0])*64+bits6(w[1]))*64+bits6(w[2]))*64 + bits6(w[3])
	return (v ^ (v >> 9)) & 0x3FFFF
}

func addMember(lx *Lexicon, stem string) {
	lx.Samasa.Add(stem)
	if len(stem) >= LongStem {
		bit := head4(stem)
		lx.StemHead[bit>>6] = lx.StemHead[bit>>6] | ((uint64(1)) << (uint64(bit & 63)))
		return
	}
	at := bits6(stem[0])*4096 + bits6(stem[1])*64
	// The third letter of a declined form differs from the stem's only when the stem is a two-letter
	// head + final (ap-as: apobhiḥ); admit every third letter there.
	wide := len(stem) <= 4
	for c := 0; c < 64; c++ {
		if wide || c == bits6(stem[2]) {
			bit := at + c
			lx.StemPrefix[bit>>6] = lx.StemPrefix[bit>>6] | ((uint64(1)) << (uint64(bit & 63)))
		}
	}
}

func addRows(lx *Lexicon, rows []string) {
	for i := 0; i < len(rows); i++ {
		row := rows[i]
		a := 0
		for k := 0; k < len(row)+1; k++ {
			if k == len(row) || row[k] == ' ' {
				addMember(lx, row[a:k])
				a = k + 1
			}
		}
	}
}

func LoadNounStems(lx *Lexicon, strict bool) {
	lx.StemPrefix = resize(lx.StemPrefix, 4096, 0)
	lx.StemHead = resize(lx.StemHead, 4096, 0)
	addRows(lx, CorpusStems[:])
	for i := 0; i < len(NStems); i++ {
		addMember(lx, NStems[i])
	}
	for i := 0; i < len(ExtraMembers); i++ {
		addMember(lx, ExtraMembers[i])
	}
	addRows(lx, KavyaMembers[:])
	addRows(lx, MetreStems[:])
	addRows(lx, KoshaMembers[:])
	addRows(lx, KoshaShort[:])
	LoadNames(lx, strict)
	lx.OcrAt = lx.Samasa.Len()
	addRows(lx, OcrStems[:])
	lx.MemberCount = lx.Samasa.Len()
	addRows(lx, ObliqueStems[:])
}

// False only when no table stem, and no form of one, begins like `w`.
func (lx *Lexicon) mayStartStem(w string) bool {
	if len(w) < 3 {
		return false
	}
	bit := bits6(w[0])*4096 + bits6(w[1])*64 + bits6(w[2])
	if (lx.StemPrefix[bit>>6]>>(uint64(bit&63)))&1 == 1 {
		return true
	}
	if len(w) < 4 {
		return false
	}
	long := head4(w)
	return (lx.StemHead[long>>6]>>(uint64(long&63)))&1 == 1
}

// Place of a stem in the table, which lists the most frequent first; -1 if absent.
func (lx *Lexicon) StemRank(slp1 string) int {
	if !lx.mayStartStem(slp1) || !lx.Samasa.HasShape(len(slp1), slp1[0], slp1[len(slp1)-1]) {
		return -1
	}
	return lx.Samasa.Find(slp1)
}

func (lx *Lexicon) IsCorpusStem(slp1 string) bool {
	return lx.StemRank(slp1) >= 0
}

// A corpus stem that also stands inside compounds, unlike the oblique bases at the end of the table.
func (lx *Lexicon) IsMemberStem(slp1 string) bool {
	r := lx.StemRank(slp1)
	return r >= 0 && r < lx.MemberCount
}

// `w` is a corpus stem or a form of one, long enough (5+ letters) to stand as one half of a word.
func (lx *Lexicon) IsCorpusHalf(w string, scratch *[]byte) bool {
	return len(w) >= MinOpenClass && lx.AttestedRank(w, scratch) >= 0
}
