package main

// Python の値の写し。記録（state.json・events）と標準入力の JSON は、型を決め打ちせずにこの形で持つ。
//   None → nil、bool → bool、int → int64（収まらなければ *big.Int）、float → float64、
//   str → string（WTF-8。JSON の \ud800 のような片割れのサロゲートもそのまま持つ）、
//   list → *List、dict → *Dict（キーの順を保つ）
// 元の Python 版と、記録を交互に読み書きしても壊れないこと・出力が 1 バイトも違わないことが目的。

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

type V = any

type List struct{ a []V }

type Dict struct {
	keys []string
	m    map[string]V
}

func NewDict() *Dict { return &Dict{m: map[string]V{}} }

func (d *Dict) Has(k string) bool { _, ok := d.m[k]; return ok }

// Get は dict.get(k)（無ければ None）。
func (d *Dict) Get(k string) V { return d.m[k] }

// GetOr は dict.get(k, def)。
func (d *Dict) GetOr(k string, def V) V {
	if v, ok := d.m[k]; ok {
		return v
	}
	return def
}

// Set は d[k] = v（既にあるキーは位置を変えない）。
// Del は del d[k]（無くてもよい）。
func (d *Dict) Del(k string) {
	if _, ok := d.m[k]; !ok {
		return
	}
	delete(d.m, k)
	for i, x := range d.keys {
		if x == k {
			d.keys = append(d.keys[:i:i], d.keys[i+1:]...)
			break
		}
	}
}

func (d *Dict) Set(k string, v V) {
	if _, ok := d.m[k]; !ok {
		d.keys = append(d.keys, k)
	}
	d.m[k] = v
}

// Index は d[k]（無ければ KeyError）。
func (d *Dict) Index(k string) V {
	v, ok := d.m[k]
	if !ok {
		raise("KeyError", strRepr(k))
	}
	return v
}

func (d *Dict) Len() int { return len(d.keys) }

// Copy は {**d}（浅い写し）。
func (d *Dict) Copy() *Dict {
	n := &Dict{keys: append([]string(nil), d.keys...), m: make(map[string]V, len(d.m))}
	for k, v := range d.m {
		n.m[k] = v
	}
	return n
}

func dictOf(kv ...V) *Dict {
	d := NewDict()
	for i := 0; i+1 < len(kv); i += 2 {
		d.Set(kv[i].(string), kv[i+1])
	}
	return d
}

func listOf(vs ...V) *List { return &List{a: append([]V(nil), vs...)} }

// ---------------------------------------------------------------- 例外
// Python の例外は panic(*PyExc) で表し、try/except の範囲で recover する。

type PyExc struct {
	Kind string
	Msg  string
}

func raise(kind, msg string) { panic(&PyExc{Kind: kind, Msg: msg}) }

var excParent = map[string]string{
	"OSError": "Exception", "ValueError": "Exception", "UnicodeError": "ValueError",
	"JSONDecodeError": "ValueError", "TypeError": "Exception", "KeyError": "LookupError",
	"IndexError": "LookupError", "LookupError": "Exception", "AttributeError": "Exception",
	"ZeroDivisionError": "ArithmeticError", "OverflowError": "ArithmeticError",
	"ArithmeticError": "Exception", "RecursionError": "RuntimeError", "RuntimeError": "Exception",
}

func excIs(kind, want string) bool {
	for k := kind; k != ""; k = excParent[k] {
		if k == want {
			return true
		}
	}
	return false
}

// try は f を実行し、kinds のどれかに当たる Python の例外なら拾って返す。それ以外は投げ直す。
func try(f func(), kinds ...string) (caught *PyExc) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*PyExc); ok {
				for _, k := range kinds {
					if excIs(e.Kind, k) {
						caught = e
						return
					}
				}
			}
			panic(r)
		}
	}()
	f()
	return nil
}

// ---------------------------------------------------------------- 型の判定
func isInt(v V) bool {
	switch v.(type) {
	case bool, int64, *big.Int:
		return true
	}
	return false
}

func isFloat(v V) bool { _, ok := v.(float64); return ok }

// isNumber は isinstance(v, (int, float))（bool を含む）。
func isNumber(v V) bool { return isInt(v) || isFloat(v) }

func isStr(v V) bool { _, ok := v.(string); return ok }

func asDict(v V) (*Dict, bool) { d, ok := v.(*Dict); return d, ok }

func asList(v V) (*List, bool) { l, ok := v.(*List); return l, ok }

// numv は元の num(): int・float（bool を除く）ならそのまま、ほかは None。
func numv(v V) V {
	switch v.(type) {
	case int64, *big.Int, float64:
		return v
	}
	return nil
}

func truthy(v V) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case int64:
		return x != 0
	case *big.Int:
		return x.Sign() != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	case *List:
		return len(x.a) > 0
	case *Dict:
		return len(x.keys) > 0
	}
	return true
}

// or は Python の `a or b`。
func or(a, b V) V {
	if truthy(a) {
		return a
	}
	return b
}

func typeName(v V) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case int64, *big.Int:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case *List:
		return "list"
	case *Dict:
		return "dict"
	}
	return "object"
}

// ---------------------------------------------------------------- 数の計算（Python の意味で）
func I(n int) V { return int64(n) }

func normBig(b *big.Int) V {
	if b.IsInt64() {
		return b.Int64()
	}
	return b
}

func toBig(v V) *big.Int {
	switch x := v.(type) {
	case bool:
		if x {
			return big.NewInt(1)
		}
		return big.NewInt(0)
	case int64:
		return big.NewInt(x)
	case *big.Int:
		return x
	}
	return nil
}

// intOf は bool・int を int64 にする（収まらないときは ok=false）。
func intOf(v V) (int64, bool) {
	switch x := v.(type) {
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case int64:
		return x, true
	}
	return 0, false
}

func intToFloat(v V) float64 {
	switch x := v.(type) {
	case bool:
		if x {
			return 1
		}
		return 0
	case int64:
		return float64(x)
	case *big.Int:
		f, _ := new(big.Float).SetInt(x).Float64()
		if math.IsInf(f, 0) {
			raise("OverflowError", "int too large to convert to float")
		}
		return f
	case float64:
		return x
	}
	panic("intToFloat")
}

func binTypeErr(op string, a, b V) {
	raise("TypeError", "unsupported operand type(s) for "+op+": '"+typeName(a)+"' and '"+typeName(b)+"'")
}

func add(a, b V) V {
	if !isNumber(a) || !isNumber(b) {
		if sa, ok := a.(string); ok {
			if sb, ok := b.(string); ok {
				return sa + sb
			}
		}
		if la, ok := a.(*List); ok {
			if lb, ok := b.(*List); ok {
				return &List{a: append(append([]V(nil), la.a...), lb.a...)}
			}
		}
		binTypeErr("+", a, b)
	}
	if isFloat(a) || isFloat(b) {
		return float64(intToFloat(a) + intToFloat(b))
	}
	x, ok1 := intOf(a)
	y, ok2 := intOf(b)
	if ok1 && ok2 {
		s := x + y
		if (s > x) == (y > 0) {
			return s
		}
	}
	return normBig(new(big.Int).Add(toBig(a), toBig(b)))
}

func sub(a, b V) V {
	if !isNumber(a) || !isNumber(b) {
		binTypeErr("-", a, b)
	}
	if isFloat(a) || isFloat(b) {
		return float64(intToFloat(a) - intToFloat(b))
	}
	x, ok1 := intOf(a)
	y, ok2 := intOf(b)
	if ok1 && ok2 {
		s := x - y
		if (s < x) == (y > 0) {
			return s
		}
	}
	return normBig(new(big.Int).Sub(toBig(a), toBig(b)))
}

func mul(a, b V) V {
	if !isNumber(a) || !isNumber(b) {
		binTypeErr("*", a, b)
	}
	if isFloat(a) || isFloat(b) {
		return float64(intToFloat(a) * intToFloat(b))
	}
	x, ok1 := intOf(a)
	y, ok2 := intOf(b)
	if ok1 && ok2 {
		if x == 0 || y == 0 {
			return int64(0)
		}
		p := x * y
		if p/y == x && !(x == -1 && y == math.MinInt64) && !(y == -1 && x == math.MinInt64) {
			return p
		}
	}
	return normBig(new(big.Int).Mul(toBig(a), toBig(b)))
}

// truediv は a / b。
func truediv(a, b V) V {
	if !isNumber(a) || !isNumber(b) {
		binTypeErr("/", a, b)
	}
	if isFloat(a) || isFloat(b) {
		fb := intToFloat(b)
		fa := intToFloat(a)
		if fb == 0 {
			raise("ZeroDivisionError", "division by zero")
		}
		return float64(fa / fb)
	}
	x, ok1 := intOf(a)
	y, ok2 := intOf(b)
	if ok1 && ok2 && -(1<<53) <= x && x <= 1<<53 && -(1<<53) <= y && y <= 1<<53 {
		if y == 0 {
			raise("ZeroDivisionError", "division by zero")
		}
		return float64(float64(x) / float64(y))
	}
	bb := toBig(b)
	if bb.Sign() == 0 {
		raise("ZeroDivisionError", "division by zero")
	}
	f, _ := new(big.Rat).SetFrac(toBig(a), bb).Float64()
	if math.IsInf(f, 0) {
		raise("OverflowError", "integer division result too large for a float")
	}
	return f
}

// floatDivMod は CPython の _float_div_mod。
func floatDivMod(vx, wx float64) (float64, float64) {
	if wx == 0 {
		raise("ZeroDivisionError", "division by zero")
	}
	mod := math.Mod(vx, wx)
	div := (vx - mod) / wx
	if mod != 0 {
		if (wx < 0) != (mod < 0) {
			mod += wx
			div -= 1.0
		}
	} else {
		mod = math.Copysign(0.0, wx)
	}
	var floordiv float64
	if div != 0 {
		floordiv = math.Floor(div)
		if div-floordiv > 0.5 {
			floordiv += 1.0
		}
	} else {
		floordiv = math.Copysign(0.0, vx/wx)
	}
	return floordiv, mod
}

// floordiv は a // b。
func floordiv(a, b V) V {
	if !isNumber(a) || !isNumber(b) {
		binTypeErr("//", a, b)
	}
	if isFloat(a) || isFloat(b) {
		q, _ := floatDivMod(intToFloat(a), intToFloat(b))
		return q
	}
	x, ok1 := intOf(a)
	y, ok2 := intOf(b)
	if ok1 && ok2 {
		if y == 0 {
			raise("ZeroDivisionError", "integer division or modulo by zero")
		}
		if !(x == math.MinInt64 && y == -1) {
			q := x / y
			if (x%y != 0) && ((x < 0) != (y < 0)) {
				q--
			}
			return q
		}
	}
	bb := toBig(b)
	if bb.Sign() == 0 {
		raise("ZeroDivisionError", "integer division or modulo by zero")
	}
	q, m := new(big.Int).QuoRem(toBig(a), bb, new(big.Int))
	if m.Sign() != 0 && (m.Sign() < 0) != (bb.Sign() < 0) {
		q.Sub(q, big.NewInt(1))
	}
	return normBig(q)
}

// mod は a % b（数のみ）。
func mod(a, b V) V {
	if !isNumber(a) || !isNumber(b) {
		binTypeErr("%", a, b)
	}
	if isFloat(a) || isFloat(b) {
		_, m := floatDivMod(intToFloat(a), intToFloat(b))
		return m
	}
	x, ok1 := intOf(a)
	y, ok2 := intOf(b)
	if ok1 && ok2 {
		if y == 0 {
			raise("ZeroDivisionError", "integer division or modulo by zero")
		}
		if y == -1 {
			return int64(0)
		}
		m := x % y
		if m != 0 && ((m < 0) != (y < 0)) {
			m += y
		}
		return m
	}
	bb := toBig(b)
	if bb.Sign() == 0 {
		raise("ZeroDivisionError", "integer division or modulo by zero")
	}
	m := new(big.Int).Rem(toBig(a), bb)
	if m.Sign() != 0 && (m.Sign() < 0) != (bb.Sign() < 0) {
		m.Add(m, bb)
	}
	return normBig(m)
}

// divmod は divmod(a, b)。
func divmod(a, b V) (V, V) { return floordiv(a, b), mod(a, b) }

// numCmp は数どうしの比較（-1/0/1）。NaN が絡むと ok=false。int と float は正確に比べる。
func numCmp(a, b V) (int, bool) {
	if isFloat(a) && isFloat(b) {
		x, y := a.(float64), b.(float64)
		if x != x || y != y {
			return 0, false
		}
		switch {
		case x < y:
			return -1, true
		case x > y:
			return 1, true
		}
		return 0, true
	}
	if !isFloat(a) && !isFloat(b) {
		x, ok1 := intOf(a)
		y, ok2 := intOf(b)
		if ok1 && ok2 {
			switch {
			case x < y:
				return -1, true
			case x > y:
				return 1, true
			}
			return 0, true
		}
		return toBig(a).Cmp(toBig(b)), true
	}
	// int と float
	if isFloat(a) {
		c, ok := numCmp(b, a)
		return -c, ok
	}
	f := b.(float64)
	if f != f {
		return 0, false
	}
	if math.IsInf(f, 1) {
		return -1, true
	}
	if math.IsInf(f, -1) {
		return 1, true
	}
	x := new(big.Float).SetInt(toBig(a))
	y := new(big.Float).SetFloat64(f)
	return x.Cmp(y), true
}

// pyCmp は < などで使う順序（数・文字列・リスト）。比べられない型は TypeError。
func pyCmp(a, b V, op string) (int, bool) {
	if isNumber(a) && isNumber(b) {
		return numCmp(a, b)
	}
	if sa, ok := a.(string); ok {
		if sb, ok := b.(string); ok {
			return strings.Compare(sa, sb), true
		}
	}
	if la, ok := a.(*List); ok {
		if lb, ok := b.(*List); ok {
			for i := 0; i < len(la.a) && i < len(lb.a); i++ {
				if !eq(la.a[i], lb.a[i]) {
					return pyCmp(la.a[i], lb.a[i], op)
				}
			}
			switch {
			case len(la.a) < len(lb.a):
				return -1, true
			case len(la.a) > len(lb.a):
				return 1, true
			}
			return 0, true
		}
	}
	raise("TypeError", "'"+op+"' not supported between instances of '"+typeName(a)+"' and '"+typeName(b)+"'")
	return 0, false
}

func lt(a, b V) bool { c, ok := pyCmp(a, b, "<"); return ok && c < 0 }
func le(a, b V) bool { c, ok := pyCmp(a, b, "<="); return ok && c <= 0 }
func gt(a, b V) bool { c, ok := pyCmp(a, b, ">"); return ok && c > 0 }
func ge(a, b V) bool { c, ok := pyCmp(a, b, ">="); return ok && c >= 0 }

// eq は Python の ==。
func eq(a, b V) bool {
	if isNumber(a) && isNumber(b) {
		c, ok := numCmp(a, b)
		return ok && c == 0
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case *List:
		y, ok := b.(*List)
		if !ok || len(x.a) != len(y.a) {
			return false
		}
		for i := range x.a {
			if !eq(x.a[i], y.a[i]) {
				return false
			}
		}
		return true
	case *Dict:
		y, ok := b.(*Dict)
		if !ok || len(x.keys) != len(y.keys) {
			return false
		}
		for _, k := range x.keys {
			w, ok := y.m[k]
			if !ok || !eq(x.m[k], w) {
				return false
			}
		}
		return true
	}
	return false
}

// pyMax2 は max(a, b)（等しいときは前の値）。pyMin2 は min(a, b)。
func pyMax2(a, b V) V {
	if gt(b, a) {
		return b
	}
	return a
}

func pyMin2(a, b V) V {
	if lt(b, a) {
		return b
	}
	return a
}

// pyIntConv は int(x)（x は数）。float は 0 の向きに切り捨てる。
func pyIntConv(v V) V {
	switch x := v.(type) {
	case bool:
		if x {
			return int64(1)
		}
		return int64(0)
	case int64, *big.Int:
		return x
	case float64:
		if math.IsInf(x, 0) {
			raise("OverflowError", "cannot convert float infinity to integer")
		}
		if x != x {
			raise("ValueError", "cannot convert float NaN to integer")
		}
		t := math.Trunc(x)
		if t >= -9.2e18 && t <= 9.2e18 {
			return int64(t)
		}
		b, _ := new(big.Float).SetFloat64(t).Int(nil)
		return normBig(b)
	}
	raise("TypeError", "int() argument must be a string, a bytes-like object or a real number, not '"+typeName(v)+"'")
	return nil
}

// pyRound は round(x)（引数 1 つ）。float は偶数への丸めで int を返す。
func pyRound(v V) V {
	switch x := v.(type) {
	case bool:
		return pyIntConv(x)
	case int64, *big.Int:
		return x
	case float64:
		if math.IsInf(x, 0) {
			raise("OverflowError", "cannot convert float infinity to integer")
		}
		if x != x {
			raise("ValueError", "cannot convert float NaN to integer")
		}
		return pyIntConv(math.RoundToEven(x))
	}
	raise("TypeError", "type "+typeName(v)+" doesn't define __round__ method")
	return nil
}

// toIndex は list[i] の i（bool・int）を int にする。
func toIndex(v V) int {
	if x, ok := intOf(v); ok {
		return int(x)
	}
	if isInt(v) {
		raise("IndexError", "cannot fit 'int' into an index-sized integer")
	}
	raise("TypeError", "list indices must be integers or slices, not "+typeName(v))
	return 0
}

// pySum は sum(xs)（初期値 0）。CPython 3.12 以降と同じく、float は Neumaier の補正つきで足す。
func pySum(xs []V) V {
	var result V = int64(0)
	i := 0
	// 整数の間は整数で足す
	for ; i < len(xs); i++ {
		if !isInt(xs[i]) {
			break
		}
		result = add(result, xs[i])
	}
	if i >= len(xs) {
		return result
	}
	result = add(result, xs[i])
	i++
	f, ok := result.(float64)
	if !ok {
		for ; i < len(xs); i++ {
			result = add(result, xs[i])
		}
		return result
	}
	c := 0.0
	for ; i < len(xs); i++ {
		x := xs[i]
		if xf, ok := x.(float64); ok {
			t := float64(f + xf)
			if math.Abs(f) >= math.Abs(xf) {
				c += float64(float64(f-t) + xf)
			} else {
				c += float64(float64(xf-t) + f)
			}
			f = t
			continue
		}
		if isInt(x) {
			xf := intToFloat(x)
			t := float64(f + xf)
			if math.Abs(f) >= math.Abs(xf) {
				c += float64(float64(f-t) + xf)
			} else {
				c += float64(float64(xf-t) + f)
			}
			f = t
			continue
		}
		// 数でないものは、ここまでを float にして普通に足す（TypeError になる）
		if c != 0 && !math.IsInf(c, 0) && c == c {
			f += c
		}
		var r V = f
		for ; i < len(xs); i++ {
			r = add(r, xs[i])
		}
		return r
	}
	if c != 0 && !math.IsInf(c, 0) && c == c {
		f += c
	}
	return f
}

func isBool(v V) bool { _, ok := v.(bool); return ok }

// ---------------------------------------------------------------- 集合（set）の要素の鍵
var nanSerial int

// hashKey は set・dict の鍵として使うときの同値の印。1 と 1.0 と True は同じ鍵。
func hashKey(v V) string {
	switch x := v.(type) {
	case nil:
		return "N"
	case string:
		return "S" + x
	case bool, int64, *big.Int:
		return "I" + toBig(x).String()
	case float64:
		if x != x {
			nanSerial++
			return "NaN" + strconv.Itoa(nanSerial)
		}
		if !math.IsInf(x, 0) && x == math.Trunc(x) {
			b, _ := new(big.Float).SetFloat64(x).Int(nil)
			return "I" + b.String()
		}
		return "F" + strconv.FormatFloat(x, 'g', -1, 64)
	}
	raise("TypeError", "unhashable type: '"+typeName(v)+"'")
	return ""
}

// pySet は set(xs) の鍵の集まり。
func pySet(xs []V) map[string]bool {
	s := make(map[string]bool, len(xs))
	for _, x := range xs {
		s[hashKey(x)] = true
	}
	return s
}

// inList は `x in list`（== で比べる）。
func inList(x V, l *List) bool {
	for _, e := range l.a {
		if eq(e, x) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- 文字列（符号位置の単位）
// WTF-8 を符号位置に分ける（ED A0..BF xx のサロゲートも 1 つの符号位置として読む）。
func runesOf(s string) []rune {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c < 0x80 {
			out = append(out, rune(c))
			i++
			continue
		}
		if c == 0xED && i+2 < len(s) && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2]&0xC0 == 0x80 {
			out = append(out, rune(0xD000|rune(s[i+1]&0x3F)<<6|rune(s[i+2]&0x3F)))
			i += 3
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		out = append(out, r)
		i += n
	}
	return out
}

func appendRune(b []byte, r rune) []byte {
	if r >= 0xD800 && r <= 0xDFFF {
		return append(b, 0xED, byte(0x80|(r>>6)&0x3F), byte(0x80|r&0x3F))
	}
	return utf8.AppendRune(b, r)
}

func strOfRunes(rs []rune) string {
	b := make([]byte, 0, len(rs)*3)
	for _, r := range rs {
		b = appendRune(b, r)
	}
	return string(b)
}

// runeLen は len(s)。
func runeLen(s string) int {
	n := 0
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c < 0x80:
			i++
		case c < 0xE0:
			i += 2
		case c < 0xF0:
			i += 3
		default:
			i += 4
		}
		n++
	}
	return n
}

// sliceRunes は s[:n]。
func sliceRunes(s string, n int) string {
	rs := runesOf(s)
	if n < 0 {
		n += len(rs)
		if n < 0 {
			n = 0
		}
	}
	if n >= len(rs) {
		return s
	}
	return strOfRunes(rs[:n])
}

func hasSurrogate(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == 0xED && s[i+1] >= 0xA0 && s[i+1] <= 0xBF {
			return true
		}
	}
	return false
}

// fsdecode は環境変数・ホスト名など OS から来たバイト列を、Python の surrogateescape で読んだ形にする。
func fsdecode(raw string) string {
	if utf8.ValidString(raw) {
		return raw
	}
	b := make([]byte, 0, len(raw)+8)
	for i := 0; i < len(raw); {
		r, n := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && n == 1 {
			b = appendRune(b, 0xDC00+rune(raw[i]))
			i++
			continue
		}
		b = append(b, raw[i:i+n]...)
		i += n
	}
	return string(b)
}

// fsencode は Python が str のパスを OS に渡すときの変換。ok=false は UnicodeEncodeError、nul=true は埋め込みの NUL（ValueError）。
func fsencode(s string) (out string, ok bool, nul bool) {
	if strings.IndexByte(s, 0) >= 0 {
		return "", true, true
	}
	if !hasSurrogate(s) {
		return s, true, false
	}
	b := make([]byte, 0, len(s))
	for _, r := range runesOf(s) {
		if r >= 0xD800 && r <= 0xDFFF {
			if r >= 0xDC80 && r <= 0xDCFF {
				b = append(b, byte(r-0xDC00))
				continue
			}
			return "", false, false
		}
		b = utf8.AppendRune(b, r)
	}
	return string(b), true, false
}

func inRanges(r rune, rs [][2]rune) bool {
	lo, hi := 0, len(rs)
	for lo < hi {
		m := (lo + hi) / 2
		if r < rs[m][0] {
			hi = m
		} else if r > rs[m][1] {
			lo = m + 1
		} else {
			return true
		}
	}
	return false
}

// charWidth は 2 if unicodedata.east_asian_width(ch) in "WF" else 1。
func charWidth(r rune) int {
	if r < 0x1100 {
		return 1
	}
	if inRanges(r, wideRanges) {
		return 2
	}
	return 1
}

func isSpace(r rune) bool {
	for _, s := range spaceRunes {
		if s == r {
			return true
		}
	}
	return false
}

// pyStrip は str.strip()。
func pyStrip(s string) string {
	rs := runesOf(s)
	i, j := 0, len(rs)
	for i < j && isSpace(rs[i]) {
		i++
	}
	for j > i && isSpace(rs[j-1]) {
		j--
	}
	return strOfRunes(rs[i:j])
}

func decimalValue(r rune) int {
	for _, d := range decimalRanges {
		if r >= d[0] && r <= d[1] {
			return int(r - d[2])
		}
	}
	return -1
}

// pyIsDigit は str.isdigit()。
func pyIsDigit(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range runesOf(s) {
		if !inRanges(r, digitRanges) {
			return false
		}
	}
	return true
}

// numText は int()・float() の前処理（前後の空白を除き、Unicode の数字を ASCII に直す）。
func numText(s string) string {
	rs := runesOf(pyStrip(s))
	b := make([]byte, 0, len(rs))
	for _, r := range rs {
		if r < 0x80 {
			b = append(b, byte(r))
			continue
		}
		if d := decimalValue(r); d >= 0 {
			b = append(b, byte('0'+d))
			continue
		}
		if isSpace(r) {
			b = append(b, ' ')
			continue
		}
		b = append(b, '?')
	}
	return string(b)
}

// pyIntStr は int(s)（10 進）。読めなければ ValueError。
func pyIntStr(s string) V {
	t := numText(s)
	body := t
	if body != "" && (body[0] == '+' || body[0] == '-') {
		body = body[1:]
	}
	ok := body != "" && body[0] != '_' && body[len(body)-1] != '_' && !strings.Contains(body, "__")
	digits := strings.ReplaceAll(body, "_", "")
	for i := 0; ok && i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			ok = false
		}
	}
	if !ok || digits == "" {
		raise("ValueError", "invalid literal for int() with base 10: "+strRepr(s))
	}
	if len(digits) > 4300 {
		raise("ValueError", "Exceeds the limit (4300 digits) for integer string conversion")
	}
	b, _ := new(big.Int).SetString(digits, 10)
	if t[0] == '-' {
		b.Neg(b)
	}
	return normBig(b)
}

// pyFloatStr は float(s)。読めなければ ValueError。
func pyFloatStr(s string) float64 {
	t := numText(s)
	low := strings.ToLower(t)
	sign := 1.0
	body := low
	if body != "" && (body[0] == '+' || body[0] == '-') {
		if body[0] == '-' {
			sign = -1
		}
		body = body[1:]
	}
	switch body {
	case "inf", "infinity":
		return sign * math.Inf(1)
	case "nan":
		return math.Copysign(math.NaN(), sign)
	}
	// 数字・小数点・指数だけ。_ は数字と数字の間だけ
	valid := body != ""
	for i := 0; valid && i < len(body); i++ {
		c := body[i]
		switch {
		case c >= '0' && c <= '9', c == '.', c == 'e', c == '+', c == '-':
		case c == '_':
			if i == 0 || i == len(body)-1 || !(body[i-1] >= '0' && body[i-1] <= '9') || !(body[i+1] >= '0' && body[i+1] <= '9') {
				valid = false
			}
		default:
			valid = false
		}
	}
	if valid {
		clean := strings.ReplaceAll(body, "_", "")
		// 形: digits [. digits] [e [+-] digits]、または . digits
		if !floatShape(clean) {
			valid = false
		} else if f, err := strconv.ParseFloat(clean, 64); err == nil || isRangeErr(err) {
			return sign * f
		}
	}
	raise("ValueError", "could not convert string to float: "+strRepr(s))
	return 0
}

func isRangeErr(err error) bool {
	ne, ok := err.(*strconv.NumError)
	return ok && ne.Err == strconv.ErrRange
}

func floatShape(s string) bool {
	i, n := 0, len(s)
	d1 := 0
	for i < n && s[i] >= '0' && s[i] <= '9' {
		i++
		d1++
	}
	d2 := 0
	if i < n && s[i] == '.' {
		i++
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
			d2++
		}
	}
	if d1+d2 == 0 {
		return false
	}
	if i < n && s[i] == 'e' {
		i++
		if i < n && (s[i] == '+' || s[i] == '-') {
			i++
		}
		d3 := 0
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
			d3++
		}
		if d3 == 0 {
			return false
		}
	}
	return i == n
}

// ---------------------------------------------------------------- str() と repr()
// floatRepr は repr(float)。
func floatRepr(f float64) string {
	if f != f {
		return "nan"
	}
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // -d.ddde±XX
	neg := false
	if e[0] == '-' {
		neg = true
		e = e[1:]
	}
	ep := strings.IndexByte(e, 'e')
	mant, exps := e[:ep], e[ep+1:]
	exp, _ := strconv.Atoi(exps)
	digits := strings.Replace(mant, ".", "", 1)
	decpt := exp + 1
	var out string
	if decpt <= -4 || decpt > 16 {
		out = digits[:1]
		if len(digits) > 1 {
			out += "." + digits[1:]
		}
		x := decpt - 1
		sign := "+"
		if x < 0 {
			sign = "-"
			x = -x
		}
		xs := strconv.Itoa(x)
		if len(xs) < 2 {
			xs = "0" + xs
		}
		out += "e" + sign + xs
	} else if decpt <= 0 {
		out = "0." + strings.Repeat("0", -decpt) + digits
	} else if decpt >= len(digits) {
		out = digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	} else {
		out = digits[:decpt] + "." + digits[decpt:]
	}
	if neg {
		out = "-" + out
	}
	return out
}

func intStr(v V) string {
	switch x := v.(type) {
	case int64:
		return strconv.FormatInt(x, 10)
	case *big.Int:
		return x.String()
	}
	return ""
}

// pstr は str(v)（f-string の {v} と同じ）。
func pstr(v V) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int64, *big.Int:
		return intStr(x)
	case float64:
		return floatRepr(x)
	}
	return repr(v)
}

func repr(v V) string {
	switch x := v.(type) {
	case string:
		return strRepr(x)
	case *List:
		var b strings.Builder
		b.WriteByte('[')
		for i, e := range x.a {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(repr(e))
		}
		b.WriteByte(']')
		return b.String()
	case *Dict:
		var b strings.Builder
		b.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strRepr(k))
			b.WriteString(": ")
			b.WriteString(repr(x.m[k]))
		}
		b.WriteByte('}')
		return b.String()
	}
	return pstr(v)
}

const hexd = "0123456789abcdef"

// strRepr は repr(str)。
func strRepr(s string) string {
	q := byte('\'')
	if strings.IndexByte(s, '\'') >= 0 && strings.IndexByte(s, '"') < 0 {
		q = '"'
	}
	b := []byte{q}
	for _, r := range runesOf(s) {
		switch {
		case r == rune(q) || r == '\\':
			b = append(b, '\\', byte(r))
		case r == '\t':
			b = append(b, '\\', 't')
		case r == '\n':
			b = append(b, '\\', 'n')
		case r == '\r':
			b = append(b, '\\', 'r')
		case r < ' ' || r == 0x7f:
			b = append(b, '\\', 'x', hexd[r>>4], hexd[r&15])
		case r < 0x7f:
			b = append(b, byte(r))
		case inRanges(r, unprintRanges):
			switch {
			case r <= 0xff:
				b = append(b, '\\', 'x', hexd[r>>4], hexd[r&15])
			case r <= 0xffff:
				b = append(b, '\\', 'u')
				for sh := 12; sh >= 0; sh -= 4 {
					b = append(b, hexd[(r>>uint(sh))&15])
				}
			default:
				b = append(b, '\\', 'U')
				for sh := 28; sh >= 0; sh -= 4 {
					b = append(b, hexd[(r>>uint(sh))&15])
				}
			}
		default:
			b = appendRune(b, r)
		}
	}
	b = append(b, q)
	return string(b)
}

// clean は元の clean(s): str(s) から制御文字（" " 未満と DEL）を除く。
func clean(v V) string {
	s := pstr(v)
	ok := true
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] == 0x7f {
			ok = false
			break
		}
	}
	if ok {
		return s
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] == 0x7f {
			continue
		}
		b = append(b, s[i])
	}
	return string(b)
}
