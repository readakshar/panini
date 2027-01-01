package train

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/readakshar/panini/train/ranker"
)

func weightsOf(d *Dataset, tier int) []float32 {
	p := NoPriors()
	m := BuildMatrix(d, tier, &p)
	c := DefaultChoice()
	return ranker.Train(m, c.Cfg, TrainRows(d, c.Use))
}

func TestARowOfAnotherSplitOrBookStopsTheLoad(t *testing.T) {
	rows := fakeRows(fake{split: Val, track: 'C', n: 3, seed: 1})
	d := &Dataset{}
	if _, err := LoadText(d, rows, 'C', Train, "book1", "fake"); err == nil {
		t.Fatal("another split")
	}
	if _, err := LoadText(d, rows, 'C', Test, "book2", "fake"); err == nil {
		t.Fatal("another book")
	}
}

func TestABookHasOneSplit(t *testing.T) {
	d := &Dataset{}
	for range 2 {
		if _, err := d.Book("gita", Train); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Book("gita", Val); err == nil {
		t.Fatal("two splits")
	}
}

func verify(t *testing.T, d *Dataset) {
	t.Helper()
	if _, err := d.VerifySplits(); err != nil {
		t.Fatal(err)
	}
}

func TestARowMovedOutOfItsBooksSplitIsFound(t *testing.T) {
	d := fakeDataset(t)
	d.DropShared()
	verify(t, d)
	d.Exs[0].Split = Test
	if _, err := d.VerifySplits(); err == nil {
		t.Fatal("not found")
	}
}

func TestTrainingRowsAreOfTrainAlone(t *testing.T) {
	d := fakeDataset(t)
	for _, use := range Recipes() {
		for _, r := range TrainRows(d, use) {
			if int(d.Exs[r.Group].Split) != Train {
				t.Fatal(r.Group)
			}
		}
	}
	if n := len(TrainRows(d, DefaultChoice().Use)); n != 300 {
		t.Fatal(n)
	}
	for i, fold := range FoldsOf(d) {
		if (fold >= 0) != (d.Exs[i].Split == Train) {
			t.Fatal(i, fold)
		}
	}
}

// The held-out labels cannot reach the weights: with every one of them changed, training
// gives the same bits.
func TestHeldOutLabelsDoNotChangeTheWeights(t *testing.T) {
	a := fakeDataset(t)
	b := fakeDataset(t)
	for i := range b.Exs {
		if b.Exs[i].Split != Train {
			b.Exs[i].Gold = 1 - b.Exs[i].Gold
		}
	}
	for _, tier := range []int{TierA0, TierS} {
		if !slices.Equal(weightsOf(a, tier), weightsOf(b, tier)) {
			t.Fatal(tier)
		}
	}
}

func TestATrainingVerseAlsoHeldOutIsDropped(t *testing.T) {
	d := &Dataset{}
	train := `{"id":"x__v0__t00","slug":"a","bucket":"train","verse":"रामेति वनं ॥ १ ॥","surface":"रामेति","gold_parts":["राम","इति"],"gold_idx":0,"candidates":[{"rank":1,"cost":9,"gap":0,"shown_deva":["राम","इति"],"shown_kinds":"np"},{"rank":2,"cost":10,"gap":1,"shown_deva":["रामा","इति"],"shown_kinds":"np"}]}`
	held := strings.ReplaceAll(train, `"slug":"a","bucket":"train","verse":"रामेति वनं ॥ १ ॥"`, `"slug":"b","bucket":"val","verse":"रामेति, वनं । 7.3"`)
	loadText(t, d, train, 'C', Train, "a")
	loadText(t, d, held, 'C', Val, "b")
	if _, err := d.VerifySplits(); err == nil {
		t.Fatal("the held-out verse is not found")
	}
	d.DropShared()
	verify(t, d)
	if d.Dropped != 1 || len(d.Exs) != 1 || int(d.Exs[0].Split) != Val {
		t.Fatal(d.Dropped, len(d.Exs))
	}
}

// Track A's verse has the answer in it. The neighbors a feature sees are the words around.
func TestTheAnswerInATrackAVerseIsNotSeen(t *testing.T) {
	d := &Dataset{}
	row := `{"id":"x__v0__s01","slug":"b","bucket":"train","verse":"स मुक्त एवासि सर्वदा ॥ 1.6 ॥","fused_surface":"मुक्तैव","gold_parts":["मुक्त","एव"],"gold_idx":1,"readings":[{"rank":1,"cost":9,"gap":0,"shown_deva":["मुक्ता","एव"],"shown_kinds":"np"},{"rank":2,"cost":10,"gap":1,"shown_deva":["मुक्त","एव"],"shown_kinds":"np"}]}`
	loadText(t, d, row, 'A', Train, "b")
	e := d.Exs[0]
	x := d.Context(e)
	if x.Surface != "मुक्तैव" || x.Prev != "स" || x.Next != "सर्वदा" {
		t.Fatal(x)
	}
	if x.AtStart || x.AtEnd || !e.Hiatus {
		t.Fatal(x, e.Hiatus)
	}
}

func TestATornLastLineIsCountedAndABadLineIsAnError(t *testing.T) {
	text := fakeRows(fake{split: Train, track: 'C', n: 2, seed: 1})
	d := &Dataset{}
	loadText(t, d, text[:len(text)-40], 'C', Train, "book0")
	if d.Torn != 1 || len(d.Exs) != 1 {
		t.Fatal(d.Torn, len(d.Exs))
	}
	if _, err := LoadText(d, "{\"id\"\n"+text, 'C', Train, "book0", "fake"); err == nil {
		t.Fatal("a bad line passed")
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A book's own counts are in no table its rows read; val and test read the last.
func TestFrequenciesLeaveOutTheBooksOwnFold(t *testing.T) {
	dir := t.TempDir()
	base := dir + "/track_b_verified_verses/train"
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	row := `{"id":"q__v0","slug":"q","bucket":"train","verse":"राम","tokens":[{"surface":"राम","verified":true,"confident":true,"parts":["राम"],"readings":[]}]}`
	text := strings.Repeat(row+"\n", 64)
	write(t, base+"/q.jsonl", text)
	d := fakeDataset(t)
	p, err := BuildPriors(dir, d, 4)
	if err != nil {
		t.Fatal(err)
	}
	h := TextHash("राम")
	for fold := range Folds + 1 {
		want := 6
		if fold == FoldOf("q") {
			want = 0
		}
		if got := PriorAt(p.Table(fold), h); got != want {
			t.Fatal(fold, got, want)
		}
	}
	// The same file under a held-out book's name stops the count.
	write(t, base+"/book1.jsonl", text)
	if _, err := BuildPriors(dir, d, 4); err == nil {
		t.Fatal("a held-out book was counted")
	}
}

// The file of a barred book is opened in no track: here it is no JSON, and would stop the load.
func TestABarredBookIsNotOpened(t *testing.T) {
	base := t.TempDir()
	rows := fakeRows(fake{split: Train, track: 'C', n: 3, seed: 1})
	write(t, base+"/list", "# books\nheld\ttwin of other\n")
	write(t, base+"/train__held.jsonl", "no row\n")
	write(t, base+"/train__book0.jsonl", rows)
	if _, err := LoadDir(&Dataset{}, base, 'C', Train, "train__"); err == nil {
		t.Fatal("the held file loads")
	}
	d := &Dataset{}
	if n, err := d.Bar(base + "/list"); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if n, err := LoadDir(d, base, 'C', Train, "train__"); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if d.Skipped != 1 || len(d.Exs) != 3 {
		t.Fatal(d.Skipped, len(d.Exs))
	}
}
