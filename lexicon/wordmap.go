// A set of SLP1 words with an id each, tuned for misses: one byte of hash per slot, in an array of its own,
// settles an absent word in one cache line of a small table, without touching the ids or the stored text. The slots are
// asked GROUP at a time, so that how far a word lies from its first slot is no branch to be guessed.

package lexicon

import "math/bits"

type WordMap struct {
	Text   []byte
	Starts []uint32 // of word id, plus the end of the last word
	Tags   []byte   // 0 = empty slot, else _tag of the hash; behind the last slot the first GROUP once more
	Ids    []uint32 // of the word in each filled slot; the length is a power of two
	Shapes []uint64 // bit per _shape among the words, once index_shapes has run
}

const Group = 8

const Ones uint64 = 0x0101010101010101

const Highs uint64 = 0x8080808080808080

func quad(w string, i int) uint64 {
	return uint64(w[i]) | (uint64(w[i+1]))<<8 | (uint64(w[i+2]))<<16 | (uint64(w[i+3]))<<24
}

// Eight bytes at a time, the last eight overlapping the ones before; a shorter word is one packed value, of its first
// and last four bytes or of its one to three.
func wordHash(w string, seed byte) uint64 {
	k := uint64(0xFF51AFD7ED558CCD)
	n := len(w)
	h := 0x9E3779B97F4A7C15 ^ (uint64(seed)) ^ ((uint64(n)) << 8)
	if n < 8 {
		var packed uint64
		if n >= 4 {
			packed = quad(w, 0) | quad(w, n-4)<<32
		} else if n > 0 {
			packed = uint64(w[0]) | (uint64(w[n>>1]))<<8 | (uint64(w[n-1]))<<16
		} else {
			packed = 0
		}
		h = (h ^ packed) * k
		h = h ^ (h >> 29)
	} else {
		i := 0
		for i+8 < n {
			h = (h ^ load64(w, i)) * k
			h = h ^ (h >> 29)
			i += 8
		}
		h = h ^ load64(w, n-8)
	}
	h = h * k
	return h ^ (h >> 32)
}

func tag(h uint64) byte {
	return (byte(h >> 56)) | 1
}

// Makes room for `words` entries, so that loading a table of known size does not rehash.
func (m *WordMap) Reserve(words int) {
	cap_ := 64
	for cap_ < words*2 {
		cap_ = cap_ * 2
	}
	if cap_ <= len(m.Ids) {
		return
	}
	m.Tags = m.Tags[:0]
	m.Tags = resize(m.Tags, cap_+Group, 0)
	m.Ids = m.Ids[:0]
	m.Ids = resize(m.Ids, cap_, 0)
	for i := 0; i < m.Len(); i++ {
		// The word's seed is its stored first byte.
		a := int(m.Starts[i])
		m.place(wordHash(string(m.Text[a+1:int(m.Starts[i+1])]), m.Text[a]), i)
	}
}

// Puts word `id` into the first free slot for its hash.
func (m *WordMap) place(h uint64, id int) {
	mask := len(m.Ids) - 1
	at := (int(h)) & mask
	for m.Tags[at] != 0 {
		at = (at + 1) & mask
	}
	m.Tags[at] = tag(h)
	if at < Group {
		m.Tags[len(m.Ids)+at] = tag(h)
	}
	m.Ids[at] = uint32(id)
}

// Id of `w` under `seed` (words with different seeds are different entries), or -1.
func (m *WordMap) FindSeeded(w string, seed byte) int {
	return m.find(w, seed, wordHash(w, seed))
}

// `h`: _word_hash(w, seed).
func (m *WordMap) find(w string, seed byte, h uint64) int {
	if len(m.Ids) == 0 {
		return -1
	}
	mask := len(m.Ids) - 1
	tags := (uint64(tag(h))) * Ones
	at := (int(h)) & mask
	for {
		group := load64b(m.Tags, at)
		// The high bit of each byte that is the tag; one above such a byte may be set for another, which the word
		// itself then rules out.
		x := group ^ tags
		hits := (x - Ones) & (x ^ 0xFFFFFFFFFFFFFFFF) & Highs
		for hits != 0 {
			id := int(m.Ids[(at+((bits.TrailingZeros64(hits))>>3))&mask])
			a := int(m.Starts[id])
			if m.Text[a] == seed && string(m.Text[a+1:int(m.Starts[id+1])]) == w {
				return id
			}
			hits = hits & (hits - 1)
		}
		if (group-Ones)&(group^0xFFFFFFFFFFFFFFFF)&Highs != 0 {
			return -1
		}
		at = (at + Group) & mask
	}
}

func (m *WordMap) AddSeeded(w string, seed byte) int {
	h := wordHash(w, seed)
	old := m.find(w, seed, h)
	if old >= 0 {
		return old
	} else {
		return m.add(w, seed, h)
	}
}

// Adds a word the caller has looked up and not found.
func (m *WordMap) AddNew(w string, seed byte) int {
	return m.add(w, seed, wordHash(w, seed))
}

func (m *WordMap) add(w string, seed byte, h uint64) int {
	if len(m.Starts) == 0 {
		m.Starts = append(m.Starts, 0)
	}
	if len(m.Starts)*2 > len(m.Ids) {
		m.Reserve(len(m.Starts) * 2)
	}
	id := len(m.Starts) - 1
	m.Text = append(m.Text, seed)
	m.Text = append(m.Text, w...)
	m.Starts = append(m.Starts, uint32(len(m.Text)))
	m.place(h, id)
	return id
}

func (m *WordMap) Find(w string) int {
	return m.FindSeeded(w, 0)
}

// Length, first and last letter of a word: most fragments that sandhi or an ending leaves have none that a
// table of whole words does, and need no hash.
func shape(len_ int, first byte, last byte) int {
	return (len_*64+bits6(first))*64 + bits6(last)
}

// Whether some word of the table, once index_shapes has run, has this length, first and last letter.
func (m *WordMap) HasShape(len_ int, first byte, last byte) bool {
	if (len_+1)*64 > len(m.Shapes) {
		return false
	}
	bit := shape(len_, first, last)
	return (m.Shapes[bit>>6]>>(uint64(bit&63)))&1 == 1
}

// Lets has() rule words out by shape. For a table that is complete.
func (m *WordMap) IndexShapes() {
	for i := 0; i < m.Len(); i++ {
		w := m.Word(i)
		bit := shape(len(w), w[0], w[len(w)-1])
		if (len(w)+1)*64 > len(m.Shapes) {
			m.Shapes = resize(m.Shapes, (len(w)+1)*64, 0)
		}
		m.Shapes[bit>>6] = m.Shapes[bit>>6] | ((uint64(1)) << (uint64(bit & 63)))
	}
}

func (m *WordMap) Has(w string) bool {
	return m.FindListed(w) >= 0
}

// Id of `w`, or -1: find, which asks the shapes first where the table has them.
func (m *WordMap) FindListed(w string) int {
	if len(w) == 0 {
		return -1
	}
	if len(m.Shapes) > 0 && !m.HasShape(len(w), w[0], w[len(w)-1]) {
		return -1
	}
	return m.FindSeeded(w, 0)
}

func (m *WordMap) Add(w string) {
	m.AddSeeded(w, 0)
}

func (m *WordMap) Word(id int) string {
	return string(m.Text[int(m.Starts[id])+1 : int(m.Starts[id+1])])
}

func (m *WordMap) Len() int {
	if len(m.Starts) == 0 {
		return 0
	} else {
		return len(m.Starts) - 1
	}
}

// A set of word ids, a bit each.
func markID(set *[]uint64, id int) {
	if len(*set) <= id>>6 {
		*set = resize(*set, (id>>6)+1, 0)
	}
	(*set)[id>>6] = (*set)[id>>6] | ((uint64(1)) << (uint64(id & 63)))
}

func isMarked(set *[]uint64, id int) bool {
	return id>>6 < len(*set) && ((*set)[id>>6]>>(uint64(id&63)))&1 == 1
}

func (m *WordMap) Clear() {
	m.Text = m.Text[:0]
	m.Starts = m.Starts[:0]
	m.Tags = m.Tags[:0]
	m.Ids = m.Ids[:0]
}
