package main

// Python の json.loads / json.dump（既定の設定）と同じ読み書き。
//   読む: NaN・Infinity・-Infinity を受け付ける。同じキーが 2 度あれば、位置は最初・値は最後。
//         片割れのサロゲート（\ud800）はそのまま持つ。4300 桁を超える整数は ValueError。
//   書く: ensure_ascii（ASCII 以外は \uXXXX）、区切りは ", " と ": "、小数は repr() の形。

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

type jsonErr struct{ msg string }

type jparser struct {
	s string
	i int
}

func (p *jparser) fail(msg string) { panic(&jsonErr{msg}) }

func (p *jparser) ws() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

// jsonLoads は json.loads(s)。失敗は ValueError（JSONDecodeError・UnicodeDecodeError）を投げる。
func jsonLoads(s string) V {
	if !utf8.ValidString(s) {
		raise("UnicodeError", "'utf-8' codec can't decode")
	}
	var out V
	func() {
		defer func() {
			if r := recover(); r != nil {
				if e, ok := r.(*jsonErr); ok {
					raise("JSONDecodeError", e.msg)
				}
				panic(r)
			}
		}()
		if strings.HasPrefix(s, "\xef\xbb\xbf") {
			panic(&jsonErr{"Unexpected UTF-8 BOM (decode using utf-8-sig)"})
		}
		p := &jparser{s: s}
		p.ws()
		out = p.value()
		p.ws()
		if p.i != len(p.s) {
			p.fail("Extra data")
		}
	}()
	return out
}

func (p *jparser) lit(word string, v V) V {
	if strings.HasPrefix(p.s[p.i:], word) {
		p.i += len(word)
		return v
	}
	p.fail("Expecting value")
	return nil
}

func (p *jparser) value() V {
	if p.i >= len(p.s) {
		p.fail("Expecting value")
	}
	switch c := p.s[p.i]; {
	case c == '"':
		p.i++
		return p.str()
	case c == '{':
		p.i++
		return p.object()
	case c == '[':
		p.i++
		return p.array()
	case c == 'n':
		return p.lit("null", nil)
	case c == 't':
		return p.lit("true", true)
	case c == 'f':
		return p.lit("false", false)
	case c == 'N':
		return p.lit("NaN", math.NaN())
	case c == 'I':
		return p.lit("Infinity", math.Inf(1))
	case c == '-' && strings.HasPrefix(p.s[p.i:], "-Infinity"):
		p.i += len("-Infinity")
		return math.Inf(-1)
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	p.fail("Expecting value")
	return nil
}

func isDig(c byte) bool { return c >= '0' && c <= '9' }

func (p *jparser) number() V {
	st := p.i
	if p.s[p.i] == '-' {
		p.i++
		if p.i >= len(p.s) {
			p.fail("Expecting value")
		}
	}
	if p.s[p.i] >= '1' && p.s[p.i] <= '9' {
		for p.i < len(p.s) && isDig(p.s[p.i]) {
			p.i++
		}
	} else if p.s[p.i] == '0' {
		p.i++
	} else {
		p.fail("Expecting value")
	}
	isF := false
	if p.i+1 < len(p.s) && p.s[p.i] == '.' && isDig(p.s[p.i+1]) {
		isF = true
		p.i += 2
		for p.i < len(p.s) && isDig(p.s[p.i]) {
			p.i++
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		es := p.i
		p.i++
		if p.i < len(p.s) && (p.s[p.i] == '-' || p.s[p.i] == '+') {
			p.i++
		}
		ds := p.i
		for p.i < len(p.s) && isDig(p.s[p.i]) {
			p.i++
		}
		if p.i > ds {
			isF = true
		} else {
			p.i = es
		}
	}
	txt := p.s[st:p.i]
	if isF {
		f, err := strconv.ParseFloat(txt, 64)
		if err != nil && !isRangeErr(err) {
			p.fail("bad float")
		}
		return f
	}
	digits := strings.TrimPrefix(txt, "-")
	if len(digits) > 4300 {
		raise("ValueError", "Exceeds the limit (4300 digits) for integer string conversion")
	}
	if len(txt) <= 18 {
		n, _ := strconv.ParseInt(txt, 10, 64)
		return n
	}
	b, _ := new(big.Int).SetString(txt, 10)
	return normBig(b)
}

func hex4(s string) (rune, bool) {
	if len(s) < 4 {
		return 0, false
	}
	var r rune
	for i := 0; i < 4; i++ {
		c := s[i]
		var d byte
		switch {
		case c >= '0' && c <= '9':
			d = c - '0'
		case c >= 'a' && c <= 'f':
			d = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			d = c - 'A' + 10
		default:
			return 0, false
		}
		r = r<<4 | rune(d)
	}
	return r, true
}

func (p *jparser) str() string {
	var b []byte
	start := p.i
	for {
		if p.i >= len(p.s) {
			p.fail("Unterminated string starting at")
		}
		c := p.s[p.i]
		if c == '"' {
			if b == nil {
				s := p.s[start:p.i]
				p.i++
				return s
			}
			b = append(b, p.s[start:p.i]...)
			p.i++
			return string(b)
		}
		if c < 0x20 {
			p.fail("Invalid control character at")
		}
		if c != '\\' {
			p.i++
			continue
		}
		if b == nil {
			b = make([]byte, 0, 64)
		}
		b = append(b, p.s[start:p.i]...)
		p.i++
		if p.i >= len(p.s) {
			p.fail("Unterminated string starting at")
		}
		e := p.s[p.i]
		p.i++
		switch e {
		case '"', '\\', '/':
			b = append(b, e)
		case 'b':
			b = append(b, '\b')
		case 'f':
			b = append(b, '\f')
		case 'n':
			b = append(b, '\n')
		case 'r':
			b = append(b, '\r')
		case 't':
			b = append(b, '\t')
		case 'u':
			r, ok := hex4(p.s[p.i:])
			if !ok {
				p.fail("Invalid \\uXXXX escape")
			}
			p.i += 4
			if r >= 0xD800 && r <= 0xDBFF && strings.HasPrefix(p.s[p.i:], "\\u") {
				if r2, ok := hex4(p.s[p.i+2:]); ok && r2 >= 0xDC00 && r2 <= 0xDFFF {
					r = 0x10000 + (r-0xD800)<<10 + (r2 - 0xDC00)
					p.i += 6
				}
			}
			b = appendRune(b, r)
		default:
			p.fail("Invalid \\escape")
		}
		start = p.i
	}
}

func (p *jparser) object() V {
	d := NewDict()
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return d
	}
	for {
		if p.i >= len(p.s) || p.s[p.i] != '"' {
			p.fail("Expecting property name enclosed in double quotes")
		}
		p.i++
		k := p.str()
		p.ws()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			p.fail("Expecting ':' delimiter")
		}
		p.i++
		p.ws()
		v := p.value()
		d.Set(k, v)
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			return d
		}
		if p.i >= len(p.s) || p.s[p.i] != ',' {
			p.fail("Expecting ',' delimiter")
		}
		p.i++
		p.ws()
	}
}

func (p *jparser) array() V {
	l := &List{}
	p.ws()
	if p.i < len(p.s) && p.s[p.i] == ']' {
		p.i++
		return l
	}
	for {
		l.a = append(l.a, p.value())
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			return l
		}
		if p.i >= len(p.s) || p.s[p.i] != ',' {
			p.fail("Expecting ',' delimiter")
		}
		p.i++
		p.ws()
	}
}

// ---------------------------------------------------------------- 書く
func jsonDumps(v V) string {
	var b []byte
	b = jsonAppend(b, v)
	return string(b)
}

func jsonAppendStr(b []byte, s string) []byte {
	b = append(b, '"')
	for _, r := range runesOf(s) {
		switch {
		case r == '"':
			b = append(b, '\\', '"')
		case r == '\\':
			b = append(b, '\\', '\\')
		case r == '\n':
			b = append(b, '\\', 'n')
		case r == '\r':
			b = append(b, '\\', 'r')
		case r == '\t':
			b = append(b, '\\', 't')
		case r == '\b':
			b = append(b, '\\', 'b')
		case r == '\f':
			b = append(b, '\\', 'f')
		case r >= ' ' && r <= '~':
			b = append(b, byte(r))
		case r >= 0x10000:
			r -= 0x10000
			b = appendU(b, 0xD800|(r>>10)&0x3FF)
			b = appendU(b, 0xDC00|r&0x3FF)
		default:
			b = appendU(b, r)
		}
	}
	return append(b, '"')
}

func appendU(b []byte, r rune) []byte {
	return append(b, '\\', 'u', hexd[(r>>12)&15], hexd[(r>>8)&15], hexd[(r>>4)&15], hexd[r&15])
}

func jsonAppend(b []byte, v V) []byte {
	switch x := v.(type) {
	case nil:
		return append(b, "null"...)
	case bool:
		if x {
			return append(b, "true"...)
		}
		return append(b, "false"...)
	case int64, *big.Int:
		return append(b, intStr(x)...)
	case float64:
		switch {
		case x != x:
			return append(b, "NaN"...)
		case math.IsInf(x, 1):
			return append(b, "Infinity"...)
		case math.IsInf(x, -1):
			return append(b, "-Infinity"...)
		}
		return append(b, floatRepr(x)...)
	case string:
		return jsonAppendStr(b, x)
	case *List:
		if len(x.a) == 0 {
			return append(b, "[]"...)
		}
		b = append(b, '[')
		for i, e := range x.a {
			if i > 0 {
				b = append(b, ", "...)
			}
			b = jsonAppend(b, e)
		}
		return append(b, ']')
	case *Dict:
		if len(x.keys) == 0 {
			return append(b, "{}"...)
		}
		b = append(b, '{')
		for i, k := range x.keys {
			if i > 0 {
				b = append(b, ", "...)
			}
			b = jsonAppendStr(b, k)
			b = append(b, ": "...)
			b = jsonAppend(b, x.m[k])
		}
		return append(b, '}')
	}
	raise("TypeError", "Object is not JSON serializable")
	return b
}
