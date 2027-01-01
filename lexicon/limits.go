// Lengths, in SLP1 letters, that the readings of a word go by.

package lexicon

const MaxSegmentBytes = 96 // no word or printed token of words is longer; the lattice of one costs quadratic space

const MinOpenClass = 5 // letters of a noun or verb accepted by analysis alone

const MaxClosedBytes = 10 // longest avyaya or sarvanāma worth a lookup
