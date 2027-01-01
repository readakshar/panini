// Verdicts remembered across a corpus, where words repeat heavily. Each mode ('L' whole verdict, 'V' the same in a Veda, 'w'
// known word, 'f' known form, 'v' verb; from 128 up, printed words under a caller's settings) keeps its own
// answers.

package lexicon

const MemoCap = 1000000

// 1 or 0 for a remembered verdict, -1 for a word not seen in this mode.
func (lx *Lexicon) MemoGet(w string, mode byte) int {
	id := lx.Memo.FindSeeded(w, mode)
	if id < 0 {
		return -1
	} else {
		return int(lx.MemoVerdict[id])
	}
}

// Records the verdict on a word memo_get did not know.
func (lx *Lexicon) MemoPut(w string, mode byte, ok bool) {
	lx.MemoPutCode(w, mode, func() byte {
		if ok {
			return 1
		} else {
			return 0
		}
	}())
}

// As memo_put, for a caller with more than two outcomes.
func (lx *Lexicon) MemoPutCode(w string, mode byte, code byte) {
	if lx.Memo.Len() >= MemoCap {
		lx.Memo.Clear()
		lx.MemoVerdict = lx.MemoVerdict[:0]
	}
	lx.Memo.AddNew(w, mode)
	lx.MemoVerdict = append(lx.MemoVerdict, code)
}

// A word of the tables as it stands or with the other spelling of its nasals (dhvāṃtaṃ of dhvāntaṃ).
func (lx *Lexicon) isListed(w string) bool {
	if lx.Known.Has(w) {
		return true
	}
	var nas []byte
	return swapNasals(w, &nas) && lx.Known.Has(string(nas))
}

// Runs (and memoizes) an analytic whole-word check: mode 'w' = full analysis + sandhi-final
// restoration, 'f' = full analysis only.
func (lx *Lexicon) memoAnalyze(slp1 string, mode byte) bool {
	seen := lx.MemoGet(slp1, mode)
	if seen >= 0 {
		return seen == 1
	}
	// Every ending in -ṃ is listed in -m too, which the restored final is analysed for.
	twice := mode == 'w' && len(slp1) > 2 && slp1[len(slp1)-1] == 'M'
	var ok bool
	if twice {
		ok = lx.isListed(slp1)
	} else {
		ok = lx.isKnownInner(slp1, true, true)
	}
	if !ok && mode == 'w' {
		ok = lx.IsKnownPadaFinal(slp1)
	}
	lx.MemoPut(slp1, mode, ok)
	return ok
}

// The longest printed word worth remembering, in bytes; longer ones do not repeat.
const MaxMemoSurface = 256

// Texts remembered per printed word: what the tokenizer wrote for it.
type TextMemo struct {
	Words WordMap
	Text  []byte
	Ends  []int
}

// Appends the text remembered for `w` to `out`; false for a word not seen under `mode`.
func (m *TextMemo) AppendTo(w string, mode byte, out *[]byte) bool {
	id := m.Words.FindSeeded(w, mode)
	if id < 0 {
		return false
	}
	var a int
	if id > 0 {
		a = m.Ends[id-1]
	} else {
		a = 0
	}
	*out = append(*out, string(m.Text[a:m.Ends[id]])...)
	return true
}

func (m *TextMemo) Clear() {
	m.Words.Clear()
	m.Text = m.Text[:0]
	m.Ends = m.Ends[:0]
}

// Remembers `text` for a word append_to did not know.
func (m *TextMemo) Put(w string, mode byte, text string) {
	if len(w) > MaxMemoSurface {
		return
	}
	if m.Words.Len() >= MemoCap {
		m.Clear()
	}
	m.Words.AddNew(w, mode)
	m.Text = append(m.Text, text...)
	m.Ends = append(m.Ends, len(m.Text))
}

// Memoized is_tinanta_form: the same verbs recur as phrase pieces across a corpus.
func (lx *Lexicon) memoVerb(w string) bool {
	seen := lx.MemoGet(w, 'v')
	if seen >= 0 {
		return seen == 1
	}
	ok := lx.IsTinantaForm(w)
	lx.MemoPut(w, 'v', ok)
	return ok
}

// Forgets everything the lexicon remembers of the words it was asked about: the verdicts (memo), the padaccheda of
// each printed word (padas), the reading of each piece (readings) and the token read and walked last. The tables
// stay loaded, and the memory is kept for what comes next. For a caller that lives long and recycles its state; each
// of these also empties itself at MEMO_CAP entries.
func (lx *Lexicon) ClearCaches() {
	lx.Memo.Clear()
	lx.MemoVerdict = lx.MemoVerdict[:0]
	lx.Padas.Clear()
	lx.Readings.Clear()
	lx.ReadingBits = lx.ReadingBits[:0]
	lx.Token.Text = lx.Token.Text[:0]
	lx.Walk.Token = lx.Walk.Token[:0]
}
