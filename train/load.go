package train

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Reading the dataset's JSONL files. A row that says another split or book than its file's
// stops the load: training never mixes splits quietly.

// value is a parsed JSON value whose accessors give nothing on a missing member, so a chain
// of them never fails.
type value struct{ v any }

func parseJSON(text string) (value, error) {
	var v any
	err := json.Unmarshal([]byte(text), &v)
	return value{v}, err
}

func (v value) get(key string) value {
	o, _ := v.v.(map[string]any)
	return value{o[key]}
}

func (v value) items() []any {
	a, _ := v.v.([]any)
	return a
}

func (v value) at(i int) value {
	a := v.items()
	if i < 0 || i >= len(a) {
		return value{}
	}
	return value{a[i]}
}

// length is an array's elements or an object's members; 0 for anything else.
func (v value) length() int {
	if o, ok := v.v.(map[string]any); ok {
		return len(o)
	}
	return len(v.items())
}

func (v value) str() string {
	s, _ := v.v.(string)
	return s
}

func (v value) int() int {
	n, _ := v.v.(float64)
	return int(n)
}

func (v value) bool() bool {
	b, _ := v.v.(bool)
	return b
}

// Load reads the dataset below dir without the books of the file exclude, if it is not empty.
func Load(dir, exclude string) (*Dataset, error) {
	d := &Dataset{}
	if len(exclude) > 0 {
		if _, err := d.Bar(exclude); err != nil {
			return nil, err
		}
	}
	for s, split := range Splits {
		if _, err := LoadDir(d, dir+"/track_a_forward_sandhi/"+split, 'A', s, ""); err != nil {
			return nil, err
		}
		if _, err := LoadDir(d, dir+"/track_c_labels", 'C', s, split+"__"); err != nil {
			return nil, err
		}
	}
	if len(d.Exs) == 0 {
		return nil, fmt.Errorf("no examples below %s", dir)
	}
	d.DropShared()
	if _, err := d.VerifySplits(); err != nil {
		return nil, err
	}
	return d, nil
}

// JsonlFiles lists the .jsonl files of dir whose name starts with prefix, sorted.
func JsonlFiles(dir, prefix string) ([]string, error) {
	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		return nil, fmt.Errorf("cannot list %s", dir)
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, prefix) && strings.HasSuffix(n, ".jsonl") {
			out = append(out, n)
		}
	}
	return out, nil
}

// Bar bars the books of a list such as tools/never_mined_cc0.txt: a slug at the head of each
// line, and # before a remark.
func (d *Dataset) Bar(path string) (int, error) {
	buf, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("cannot read %s", path)
	}
	if d.Barred == nil {
		d.Barred = map[uint64]bool{}
	}
	for _, line := range lines(string(buf)) {
		row := trim(line)
		if len(row) == 0 || row[0] == '#' {
			continue
		}
		slug, _, _ := strings.Cut(row, "\t")
		d.Barred[TextHash(slug)] = true
	}
	if len(d.Barred) == 0 {
		return 0, fmt.Errorf("%s lists no book", path)
	}
	return len(d.Barred), nil
}

// lines gives each line without its \n or \r\n; a final \n starts no empty line.
func lines(s string) []string {
	var out []string
	for line := range strings.Lines(s) {
		out = append(out, strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
	}
	return out
}

func trim(s string) string { return strings.Trim(s, " \t\n\r") }

// slugOf is the book of a file name: what is between the prefix and ".jsonl".
func slugOf(name, prefix string) string { return name[len(prefix) : len(name)-6] }

// Files is JsonlFiles without those of a barred book: every file that the trainer opens is of
// this list.
func (d *Dataset) Files(dir, prefix string) ([]string, error) {
	all, err := JsonlFiles(dir, prefix)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, name := range all {
		if d.Barred[TextHash(slugOf(name, prefix))] {
			d.Skipped++
		} else {
			out = append(out, name)
		}
	}
	return out, nil
}

func LoadDir(d *Dataset, dir string, track byte, split int, prefix string) (int, error) {
	files, err := d.Files(dir, prefix)
	if err != nil {
		return 0, err
	}
	for _, name := range files {
		path := dir + "/" + name
		buf, err := os.ReadFile(path)
		if err != nil {
			return 0, fmt.Errorf("cannot read %s", path)
		}
		if _, err := LoadText(d, string(buf), track, split, slugOf(name, prefix), path); err != nil {
			return 0, err
		}
	}
	return len(files), nil
}

// LoadText reads the rows of one file's text, and gives the number of its lines.
func LoadText(d *Dataset, text string, track byte, split int, slug, path string) (int, error) {
	book, err := d.Book(slug, split)
	if err != nil {
		return 0, err
	}
	at, lineNo := 0, 0
	for at < len(text) {
		line, _, ended := strings.Cut(text[at:], "\n")
		at += len(line) + 1
		lineNo++
		if len(trim(line)) == 0 {
			continue
		}
		row, err := parseJSON(line)
		if err != nil {
			if ended {
				return 0, fmt.Errorf("%s:%d: %w", path, lineNo, err)
			}
			d.Torn++ // the harvester is writing this line now
			continue
		}
		if err := d.row(row, track, split, book, slug); err != nil {
			return 0, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
	}
	return lineNo, nil
}

func (d *Dataset) row(v value, track byte, split, book int, slug string) error {
	if v.get("bucket").str() != Splits[split] || v.get("slug").str() != slug {
		return fmt.Errorf("a row of %s/%s in the file of %s/%s", v.get("bucket").str(), v.get("slug").str(), Splits[split], slug)
	}
	key, surface := "candidates", "surface"
	if track == 'A' {
		key, surface = "readings", "fused_surface"
	}
	readings := v.get(key)
	gold := v.get("gold_idx").int()
	if readings.length() < 2 {
		d.Single++
		return nil
	}
	if track == 'C' && gold < 0 {
		d.Unlabeled++
		return nil
	}
	if gold < 0 || gold >= readings.length() {
		return fmt.Errorf("gold_idx %d of %d readings", gold, readings.length())
	}
	parts := v.get("gold_parts")
	cand0 := len(d.Cands)
	rank := 0 // from 1 and rising: a repeated reading leaves a gap
	for k := range readings.length() {
		r := readings.at(k)
		shown := r.get("shown_deva")
		kinds := r.get("shown_kinds").str()
		if shown.length() == 0 || len(kinds) != shown.length() || r.get("rank").int() <= rank || k == 0 && r.get("rank").int() != 1 {
			return fmt.Errorf("reading %d is malformed", k+1)
		}
		rank = r.get("rank").int()
		piece0 := len(d.Pieces)
		for i := range shown.length() {
			text := d.Keep(shown.at(i).str())
			d.Pieces = append(d.Pieces, Piece{Text: text, Kind: kinds[i]})
			if k == gold && parts.at(i).str() != shown.at(i).str() {
				return errors.New("gold_parts is not the gold reading")
			}
		}
		d.Cands = append(d.Cands, Cand{
			Cost:   int32(r.get("cost").int()),
			Gap:    int32(r.get("gap").int()),
			Piece0: int32(piece0),
			Pieces: int32(shown.length()),
		})
	}
	e := Example{
		Track: track,
		Split: byte(split),
		Book:  int32(book),
		Cand0: int32(cand0),
		Cands: int32(readings.length()),
		Gold:  int32(gold),
	}
	e.Surface = d.Keep(v.get(surface).str())
	place(d, &e, v)
	d.Mark(&e)
	d.Exs = append(d.Exs, e)
	return nil
}

// How well words a and b hold the pair p, q: 2 if they are the pair, 1 if a ends in p and b
// begins with q (a pair was made of the pieces at a word boundary, not always whole words),
// their last sounds aside, which sandhi with the rest of b may have changed.
func fits(a, b, p, q string) int {
	if a == p && b == q {
		return 2
	}
	stem := q[:max(len(q)-3, min(len(q), 3))] // a Devanagari letter is 3 bytes
	if strings.HasSuffix(a, p) && strings.HasPrefix(b, stem) {
		return 1
	}
	return 0
}

// strToInt parses a decimal integer; 0 unless all of s is digits (with an optional '-') and
// the number fits.
func strToInt(s string) int {
	digits := strings.TrimPrefix(s, "-")
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// place finds the neighbors of the token in its verse. A track C token stands there as it is.
// A track A token was made by fusing two words the verse has side by side: the neighbors are
// those of the pair, as they would be had the verse been written fused. The pair itself is
// the answer, and no feature ever sees it.
func place(d *Dataset, e *Example, v value) {
	var ws []Word
	var ends []bool
	Words(v.get("verse").str(), &ws, &ends)
	e.Verse = VerseHash(ws)
	if e.Track == 'C' && e.Split != Train {
		e.Text = d.Keep(v.get("verse").str())
	}
	id := v.get("id").str()
	said := strToInt(id[strings.LastIndexByte(id, '_')+2:])
	parts := v.get("gold_parts")
	width := 1
	if e.Track == 'A' {
		width = 2
	}
	at, most := -1, 0
	for i := range max(len(ws)-width+1, 0) {
		fit := 0
		if e.Track == 'A' {
			fit = fits(ws[i].Text, ws[i+1].Text, parts.at(0).str(), parts.at(1).str())
		} else if ws[i].Text == v.get("surface").str() {
			fit = 2
		}
		if fit > most || fit > 0 && fit == most && abs(i-said) < abs(at-said) {
			most = fit
			at = i
		}
	}
	if at < 0 {
		d.Unplaced++
		return
	}
	e.AtStart = ws[at].AfterDanda
	e.AtEnd = ends[at+width-1]
	if at > 0 {
		e.Prev = d.Keep(ws[at-1].Text)
	}
	if at+width < len(ws) {
		e.Next = d.Keep(ws[at+width].Text)
	}
}

// abs wraps as Fox's does.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
