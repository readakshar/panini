package train

import (
	"errors"
	"fmt"
)

// Which books are for training, for choosing and for testing. A book is in one split
// alone, and so is a verse: no text a scorer is measured on was in its training.

const (
	Train = 0
	Val   = 1
	Test  = 2
)

// Splits names the splits. It is not to be changed.
var Splits = [3]string{"train", "val", "test"}

// Book is the index of a book, added if new. A book belongs to one split: an error otherwise.
func (d *Dataset) Book(slug string, split int) (int, error) {
	for i := range d.Books {
		if d.Books[i] == slug {
			if int(d.BookSplit[i]) != split {
				return 0, fmt.Errorf("book %s is in two splits", slug)
			}
			return i, nil
		}
	}
	d.Books = append(d.Books, slug)
	d.BookSplit = append(d.BookSplit, byte(split))
	return len(d.Books) - 1, nil
}

// VerseHash is a hash of a verse's words alone, the same in every edition's punctuation and
// numbering.
func VerseHash(ws []Word) uint64 {
	h := uint64(99)
	for _, w := range ws {
		h = mix(h, TextHash(w.Text))
	}
	return h
}

// HeldVerses is the verses of val and test, whichever book they are quoted in.
func (d *Dataset) HeldVerses() map[uint64]bool {
	held := map[uint64]bool{}
	for _, e := range d.Exs {
		if e.Split != Train {
			held[e.Verse] = true
		}
	}
	return held
}

// DropShared leaves out the training rows whose verse val or test also has.
func (d *Dataset) DropShared() {
	held := d.HeldVerses()
	var kept []Example
	for _, e := range d.Exs {
		if e.Split == Train && held[e.Verse] {
			d.Dropped++
		} else {
			kept = append(kept, e)
		}
	}
	d.Exs = kept
}

// VerifySplits checks the whole dataset just before it is trained on: each example is in its
// book's split, no two books have one name, and no training verse is held out.
func (d *Dataset) VerifySplits() (int, error) {
	seen := map[string]bool{}
	for _, b := range d.Books {
		seen[b] = true
	}
	if len(seen) != len(d.Books) {
		return 0, errors.New("a book is listed twice")
	}
	held := d.HeldVerses()
	for _, e := range d.Exs {
		book := d.Books[e.Book]
		if e.Split != d.BookSplit[e.Book] {
			return 0, fmt.Errorf("a row of %s is in %s, and the book is not", book, Splits[e.Split])
		}
		if e.Split == Train && held[e.Verse] {
			return 0, fmt.Errorf("a training verse of %s is held out", book)
		}
	}
	return len(d.Exs), nil
}

// VerifyFiles checks that none of the training files of another track is of a held-out book.
func (d *Dataset) VerifyFiles(files []string) (int, error) {
	for i, slug := range d.Books {
		for _, name := range files {
			if d.BookSplit[i] != Train && slugOf(name, "") == slug {
				return 0, fmt.Errorf("%s is in track B's train and held out", slug)
			}
		}
	}
	return len(files), nil
}
