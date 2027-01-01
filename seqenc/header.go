// The JSON of a checkpoint header, read as the Fox build's json package reads it: members stay in order and keys may
// repeat (encoding/json's maps lose both), any depth of nesting parses, and an error says where.

package seqenc

import (
	"bytes"
	"fmt"
	"strconv"
	"unicode/utf8"
)

// member is one key and value of a JSON object, in the object's order.
type member struct {
	key string
	val any
}

type object []member

func (o object) get(key string) (any, bool) {
	for _, m := range o {
		if m.key == key {
			return m.val, true
		}
	}
	return nil, false
}

type parser struct {
	t   []byte
	pos int
}

// open is a container whose values are still being read.
type open struct {
	isObject bool
	obj      object
	arr      []any
	key      string // of the value being read
}

// fail is an error at the parser's position: "line 3, column 7: expected , or ]".
func (p *parser) fail(what string) error {
	before := p.t[:min(max(p.pos, 0), len(p.t))]
	line := bytes.Count(before, []byte("\n")) + 1
	col := len(before) - bytes.LastIndexByte(before, '\n')
	return fmt.Errorf("line %d, column %d: %s", line, col, what)
}

// next is the byte at the position after space, or 0 at the end.
func (p *parser) next() byte {
	for p.pos < len(p.t) {
		switch c := p.t[p.pos]; c {
		case ' ', '\n', '\r', '\t':
			p.pos++
		default:
			return c
		}
	}
	return 0
}

func (p *parser) step() {
	if p.pos < len(p.t) {
		p.pos++
	}
}

// parseOrdered reads the document in text, which must hold one value and space around it.
func parseOrdered(text []byte) (any, error) {
	p := &parser{t: text}
	var stack []open
	var v any
outer:
	for {
		// One value: a scalar into v, or a container opened (continue outer for its first value) or, if empty, closed
		// into v.
		var err error
		switch c := p.next(); {
		case c == '"':
			v, err = p.str()
		case c == '{':
			p.step()
			if p.next() == '}' {
				p.step()
				v = object{}
				break
			}
			key, err := p.key()
			if err != nil {
				return nil, err
			}
			stack = append(stack, open{isObject: true, obj: object{}, key: key})
			continue outer
		case c == '[':
			p.step()
			if p.next() == ']' {
				p.step()
				v = []any{}
				break
			}
			stack = append(stack, open{arr: []any{}})
			continue outer
		case c == '-' || (c >= '0' && c <= '9'):
			v, err = p.number()
		case c == 't':
			v, err = p.word("true", true)
		case c == 'f':
			v, err = p.word("false", false)
		case c == 'n':
			v, err = p.word("null", nil)
		case c == 0:
			return nil, p.fail("expected a value, found the end")
		default:
			return nil, p.fail("expected a value")
		}
		if err != nil {
			return nil, err
		}
		// The value ends: it joins the innermost open container, which then goes on or closes (and is a value itself),
		// and so on out.
		for {
			if len(stack) == 0 {
				p.next()
				if p.pos != len(p.t) {
					return nil, p.fail("text after the value")
				}
				return v, nil
			}
			top := &stack[len(stack)-1]
			if top.isObject {
				top.obj = append(top.obj, member{top.key, v})
			} else {
				top.arr = append(top.arr, v)
			}
			d := p.next()
			if d == ',' {
				p.step()
				if top.isObject {
					if top.key, err = p.key(); err != nil {
						return nil, err
					}
				}
				continue outer
			}
			if !top.isObject {
				if d != ']' {
					return nil, p.fail("expected , or ]")
				}
				v = top.arr
			} else {
				if d != '}' {
					return nil, p.fail("expected , or }")
				}
				v = top.obj
			}
			p.step()
			stack = stack[:len(stack)-1]
		}
	}
}

// key reads a key and its colon.
func (p *parser) key() (string, error) {
	if p.next() != '"' {
		return "", p.fail("expected a key in quotes")
	}
	k, err := p.str()
	if err != nil {
		return "", err
	}
	if p.next() != ':' {
		return "", p.fail("expected : after the key")
	}
	p.step()
	return k, nil
}

func (p *parser) word(w string, v any) (any, error) {
	if bytes.HasPrefix(p.t[p.pos:], []byte(w)) {
		p.pos += len(w)
		return v, nil
	}
	return nil, p.fail("expected a value")
}

func (p *parser) hex4() int {
	if len(p.t)-p.pos < 4 {
		return -1
	}
	v, err := strconv.ParseUint(string(p.t[p.pos:p.pos+4]), 16, 32)
	if err != nil {
		return -1
	}
	p.pos += 4
	return int(v)
}

// str reads a string, from its opening quote. Bytes that are not UTF-8 stay as they are.
func (p *parser) str() (string, error) {
	t := p.t
	start := p.pos + 1
	// Find the closing quote, stepping over escapes.
	end := start
	for end < len(t) && t[end] != '"' {
		ch := t[end]
		if ch == '\\' && end+1 >= len(t) {
			end = len(t)
			break
		}
		if ch != '\\' && ch < 0x20 {
			p.pos = end
			return "", p.fail("a control character in a string (write it as an escape)")
		}
		if ch == '\\' {
			end += 2
		} else {
			end++
		}
	}
	if end >= len(t) {
		p.pos = len(t)
		return "", p.fail("this string is not closed")
	}
	var out []byte
	for pos := start; pos < end; {
		c := t[pos]
		if c != '\\' {
			out = append(out, c)
			pos++
			continue
		}
		x := t[pos+1]
		pos += 2
		switch x {
		case 'n':
			out = append(out, '\n')
		case 't':
			out = append(out, '\t')
		case 'r':
			out = append(out, '\r')
		case 'b':
			out = append(out, 8)
		case 'f':
			out = append(out, 12)
		case '"', '\\', '/':
			out = append(out, x)
		case 'u':
			p.pos = pos
			cp := p.hex4()
			if cp < 0 {
				p.pos = pos - 2
				return "", p.fail(`\u takes four hex digits`)
			}
			pos = p.pos
			// A surrogate pair.
			if cp >= 0xD800 && cp < 0xDC00 && pos < end-1 && t[pos] == '\\' && t[pos+1] == 'u' {
				save := pos
				p.pos = pos + 2
				if lo := p.hex4(); lo >= 0xDC00 && lo < 0xE000 {
					cp = 0x10000 + (cp-0xD800)*1024 + (lo - 0xDC00)
					pos = p.pos
				} else {
					pos = save
				}
			}
			if utf8.ValidRune(rune(cp)) {
				out = utf8.AppendRune(out, rune(cp))
			} else { // a lone surrogate, which Fox writes as its three bytes
				out = append(out, byte(0xE0|cp>>12), byte(0x80|(cp>>6)&0x3F), byte(0x80|cp&0x3F))
			}
		default:
			p.pos = pos - 2
			return "", p.fail(`unknown escape (JSON's are \" \\ \/ \b \f \n \r \t \uXXXX)`)
		}
	}
	p.pos = end + 1
	return string(out), nil
}

// number reads -?(0|[1-9][0-9]*)(.[0-9]+)?([eE][+-]?[0-9]+)?.
func (p *parser) number() (float64, error) {
	t, start := p.t, p.pos
	i := start
	digits := func() bool {
		from := i
		for i < len(t) && t[i] >= '0' && t[i] <= '9' {
			i++
		}
		return i > from
	}
	if t[i] == '-' {
		i++
	}
	if i < len(t) && t[i] == '0' {
		i++
	} else if !digits() {
		return 0, p.fail("this number is malformed")
	}
	if i < len(t) && t[i] == '.' {
		i++
		if !digits() {
			return 0, p.fail("this number is malformed")
		}
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		i++
		if i < len(t) && (t[i] == '+' || t[i] == '-') {
			i++
		}
		if !digits() {
			return 0, p.fail("this number is malformed")
		}
	}
	p.pos = i
	v, _ := strconv.ParseFloat(string(t[start:i]), 64) // out of range gives the infinity or zero wanted
	return v, nil
}
