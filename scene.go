package main

// 草原の描画（Field）・場面（scene）・出来事の絵（draw_episode）。元の同名の関数の写し。

import (
	"hash/crc32"
	"math"
	"strconv"
	"strings"
)

func mathFloor(x float64) float64 { return math.Floor(x) }

// THEME は描く前に scene が入れる（景色の名前, 時刻, 地方の番号）。
var (
	themeName     = "day"
	themeNow    V = I(0)
	themeRegion   = 0
)

var palBase [128]int

func init() {
	for i := range palBase {
		palBase[i] = -1
	}
	for k, v := range PAL {
		palBase[k] = v
	}
}

func flip(spr Sprite) Sprite {
	out := make(Sprite, len(spr))
	for i, row := range spr {
		b := []byte(row)
		for l, r := 0, len(b)-1; l < r; l, r = l+1, r-1 {
			b[l], b[r] = b[r], b[l]
		}
		out[i] = string(b)
	}
	return out
}

func flash(spr Sprite) Sprite {
	out := make(Sprite, len(spr))
	for i, row := range spr {
		b := []byte(row)
		for j, c := range b {
			if c != '.' && c != 'k' {
				b[j] = 'W'
			}
		}
		out[i] = string(b)
	}
	return out
}

type textItem struct {
	x int
	s string
}

type Field struct {
	w               int
	theme           string
	fg, grass, path int
	px              [][]int
	texts           []textItem
	tscale          int
	mask            [][]bool
}

func NewField(wcells int, scroll int64) *Field {
	f := &Field{w: wcells, theme: themeName}
	c := regionPalette(f.theme, themeRegion)
	grass, grassD, path, pathD := c[0], c[1], c[2], c[3]
	f.fg = c[4]
	f.grass, f.path = grass, path
	night := f.theme == "night"
	nowi, _ := intOf(pyIntConv(themeNow))
	f.px = make([][]int, FIELD_H)
	f.mask = make([][]bool, FIELD_H)
	buf := make([]byte, 0, 32)
	for y := 0; y < FIELD_H; y++ {
		row := make([]int, f.w)
		f.mask[y] = make([]bool, f.w)
		for x := 0; x < f.w; x++ {
			row[x] = grass
			buf = strconv.AppendInt(buf[:0], int64(x)+scroll, 10)
			buf = append(buf, ',')
			buf = strconv.AppendInt(buf, int64(y), 10)
			h := crc32.ChecksumIEEE(buf) % 100
			switch {
			case y >= PATH_TOP:
				if h < 6 {
					row[x] = pathD
				} else {
					row[x] = path
				}
			case y == PATH_TOP-1:
				if h < 40 {
					row[x] = grassD
				} else {
					row[x] = grass
				}
			default:
				if h < 3 && night {
					if mod64(int64(x*7+y*3)+nowi, 4) == 0 {
						row[x] = 190
					}
				} else if h < 2 {
					row[x] = 230
				} else if h < 3 {
					row[x] = 227
				} else if h < 12 {
					row[x] = grassD
				}
			}
		}
		f.px[y] = row
	}
	if MODE == "octant" {
		f.tscale = 2
	} else {
		f.tscale = 1
	}
	return f
}

func mod64(a, b int64) int64 {
	m := a % b
	if m != 0 && (m < 0) != (b < 0) {
		m += b
	}
	return m
}

func modInt(a, b int) int { return int(mod64(int64(a), int64(b))) }

func (f *Field) blit(spr Sprite, x0 int, pal Pal, dy int) {
	p := palBase
	for k, v := range pal {
		p[k] = v
	}
	for y, row := range spr {
		yy := y + dy
		if !(0 <= yy && yy < FIELD_H) {
			continue
		}
		for i := 0; i < len(row); i++ {
			ch := row[i]
			x := x0 + i
			if ch != '.' && 0 <= x && x < f.w {
				f.px[yy][x] = p[ch]
				f.mask[yy][x] = true
			}
		}
	}
}

// stripSGR は re.sub(r"\x1b\[[0-9;]*m", "", s)。
func stripSGR(s string) string {
	if strings.IndexByte(s, 0x1b) < 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == ';') {
				j++
			}
			if j < len(s) && s[j] == 'm' {
				i = j + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func (f *Field) putText(x0 int, s string, limit *int) {
	s = stripSGR(s)
	if limit != nil {
		var out []rune
		wsum := 0
		for _, ch := range runesOf(s) {
			wd := charWidth(ch)
			if wsum+wd > *limit {
				break
			}
			out = append(out, ch)
			wsum += wd
		}
		s = strOfRunes(out)
	}
	if x0 < 0 {
		x0 = 0
	}
	f.texts = append(f.texts, textItem{x0, s})
}

func dispWidth(s string) int {
	n := 0
	for _, r := range runesOf(s) {
		n += charWidth(r)
	}
	return n
}

type cellText struct {
	ch rune
	wd int
}

func (f *Field) textCells(cols int, scale int) map[int]cellText {
	tc := map[int]cellText{}
	for _, t := range f.texts {
		pos := t.x / scale
		for _, ch := range runesOf(t.s) {
			wd := charWidth(ch)
			if pos+wd > cols {
				break
			}
			tc[pos] = cellText{ch, wd}
			pos += wd
		}
	}
	return tc
}

func (f *Field) render() []string {
	if f.tscale == 2 {
		return f.renderOctant()
	}
	var lines []string
	for ly := 0; ly < FIELD_H/2; ly++ {
		var out []byte
		curT, curB, has := 0, 0, false
		x := 0
		var tc map[int]cellText
		if ly == 0 {
			tc = f.textCells(f.w, 1)
		}
		for x < f.w {
			if c, ok := tc[x]; ok {
				bg := f.px[0][x]
				out = append(out, "\x1b[1;38;5;"...)
				out = strconv.AppendInt(out, int64(f.fg), 10)
				out = append(out, ";48;5;"...)
				out = strconv.AppendInt(out, int64(bg), 10)
				out = append(out, 'm')
				out = appendRune(out, c.ch)
				has = false
				x += c.wd
				continue
			}
			top, bot := f.px[ly*2][x], f.px[ly*2+1][x]
			if !has || top != curT || bot != curB {
				out = append(out, "\x1b[0;38;5;"...)
				out = strconv.AppendInt(out, int64(top), 10)
				out = append(out, ";48;5;"...)
				out = strconv.AppendInt(out, int64(bot), 10)
				out = append(out, 'm')
				curT, curB, has = top, bot, true
			}
			out = append(out, "▀"...)
			x++
		}
		out = append(out, "\x1b[0m"...)
		lines = append(lines, string(out))
	}
	return lines
}

var octantRunes []rune

func (f *Field) renderOctant() []string {
	if octantRunes == nil {
		octantRunes = []rune(octantChars)
	}
	cols := f.w / 2
	var lines []string
	bg2 := [2]int{f.grass, f.path}
	var px8 [8]int
	for ly := 0; ly < FIELD_H/4; ly++ {
		var tc map[int]cellText
		if ly == 0 {
			tc = f.textCells(cols, 2)
		}
		var out []byte
		curF, curB, has := 0, 0, false
		cx := 0
		for cx < cols {
			if c, ok := tc[cx]; ok {
				out = append(out, "\x1b[1;38;5;"...)
				out = strconv.AppendInt(out, int64(f.fg), 10)
				out = append(out, ";48;5;"...)
				out = strconv.AppendInt(out, int64(f.grass), 10)
				out = append(out, 'm')
				out = appendRune(out, c.ch)
				has = false
				cx += c.wd
				continue
			}
			anyMask := false
			k := 0
			for r := 0; r < 4; r++ {
				for c := 0; c < 2; c++ {
					y, x := ly*4+r, cx*2+c
					px8[k] = f.px[y][x]
					if f.mask[y][x] {
						anyMask = true
					}
					k++
				}
			}
			if anyMask {
				// 絵のある升では、背景の模様（草の濃淡・花・小石）を地の色にそろえる
				k = 0
				for r := 0; r < 4; r++ {
					for c := 0; c < 2; c++ {
						y, x := ly*4+r, cx*2+c
						if !f.mask[y][x] {
							if y < PATH_TOP {
								px8[k] = f.grass
							} else {
								px8[k] = f.path
							}
						}
						k++
					}
				}
			}
			fg, bg, bits := twoColors(px8, bg2)
			if !has || fg != curF || bg != curB {
				out = append(out, "\x1b[0;38;5;"...)
				out = strconv.AppendInt(out, int64(fg), 10)
				out = append(out, ";48;5;"...)
				out = strconv.AppendInt(out, int64(bg), 10)
				out = append(out, 'm')
				curF, curB, has = fg, bg, true
			}
			out = appendRune(out, octantRunes[bits])
			cx++
		}
		out = append(out, "\x1b[0m"...)
		lines = append(lines, string(out))
	}
	return lines
}

var xtermBase = [16][3]int{{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0}, {0, 0, 238}, {205, 0, 205},
	{0, 205, 205}, {229, 229, 229}, {127, 127, 127}, {255, 0, 0}, {0, 255, 0},
	{255, 255, 0}, {92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255}}

func xtermRGB(n int) [3]int {
	if n < 16 {
		return xtermBase[n]
	}
	if n < 232 {
		n -= 16
		v := [6]int{0, 95, 135, 175, 215, 255}
		return [3]int{v[n/36], v[n/6%6], v[n%6]}
	}
	g := 8 + (n-232)*10
	return [3]int{g, g, g}
}

func weightOf(c int, bg [2]int) float64 {
	if c == 16 {
		return K_WEIGHT
	}
	if c == PAL['R'] || c == PAL['K'] || c == PAL['A'] || c == PAL['Y'] || c == PAL['G'] {
		return 2.5
	}
	if c == bg[0] || c == bg[1] {
		return 0.6
	}
	return 1.0
}

func dist(a, b [3]int) int {
	s := 0
	for i := 0; i < 3; i++ {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

// twoColors は two_colors(px8, bg) → (前景, 背景, 前景のビット)。
func twoColors(px8 [8]int, bg [2]int) (int, int, int) {
	var cs []int
	for _, c := range px8 {
		dup := false
		for _, e := range cs {
			if e == c {
				dup = true
				break
			}
		}
		if !dup {
			cs = append(cs, c)
		}
	}
	if len(cs) == 1 {
		return cs[0], cs[0], 0
	}
	rgb := map[int][3]int{}
	for _, c := range cs {
		rgb[c] = xtermRGB(c)
	}
	d := func(a, b int) int { return dist(rgb[a], rgb[b]) }
	var bestErr float64
	bestA, bestB, has := 0, 0, false
	terms := make([]V, 8)
	for i := 0; i < len(cs); i++ {
		for j := i + 1; j < len(cs); j++ {
			a, b := cs[i], cs[j]
			for k, c := range px8 {
				m := d(c, a)
				if db := d(c, b); db < m {
					m = db
				}
				terms[k] = float64(weightOf(c, bg) * float64(m))
			}
			err := pySum(terms).(float64)
			if !has || err < bestErr {
				bestErr, bestA, bestB, has = err, a, b, true
			}
		}
	}
	a, b := bestA, bestB
	var near [8]bool
	na := 0
	for k, c := range px8 {
		near[k] = d(c, a) <= d(c, b)
		if near[k] {
			na++
		}
	}
	if na > 4 || (na == 4 && (a == bg[0] || a == bg[1])) {
		a, b = b, a
		for k := range near {
			near[k] = !near[k]
		}
	}
	bits := 0
	for k, v := range near {
		if v {
			bits |= 1 << uint(k)
		}
	}
	return a, b, bits
}

// ---------------------------------------------------------------- 天気・季節
func rain(f *Field, now V) {
	it, _ := intOf(pyIntConv(now))
	for i := 0; i < f.w/2; i++ {
		x := mod64(int64(i*29+3)-it, int64(f.w))
		y := mod64(it*3+int64(i*7), PATH_TOP)
		f.px[y][x] = 159
	}
}

func seasonal(f *Field, now V) {
	mon := int(ltime(now).Month())
	var color, drift int
	switch {
	case mon == 12 || mon == 1 || mon == 2:
		color, drift = 255, 0
	case mon == 4:
		color, drift = 218, 1
	default:
		return
	}
	it, _ := intOf(pyIntConv(now))
	for i := 0; i < f.w/6; i++ {
		x := mod64(int64(i*53+7)-int64(drift)*it, int64(f.w))
		y := mod64(it+int64(i*5), PATH_TOP)
		f.px[y][x] = color
	}
}

func hourTalk(now V) string {
	lt := ltime(now)
	h := lt.Hour()
	mon, day, wd := int(lt.Month()), lt.Day(), pyWday(lt)
	switch {
	case mon == 1 && day <= 3:
		return "あけましておめでとう！"
	case mon == 12 && (day == 24 || day == 25):
		return "メリークリスマス！"
	case wd == 0 && h < 12:
		return "月曜日、がんばろう"
	case wd == 4 && h >= 15:
		return "あしたは週末だ！"
	case 5 <= h && h < 10:
		return "おはよう！ 今日もいい冒険を"
	case 11 <= h && h < 14:
		return "そろそろお昼ごはんかな"
	case 17 <= h && h < 20:
		return "日が暮れてきた"
	case h >= 22 || h < 4:
		return "夜ふかしは ほどほどに…"
	}
	return ""
}

// ---------------------------------------------------------------- 吹き出し・仲間
func putBubble(f *Field, tx int, bubble string, lvLabel string, wcells int) {
	room := floorDiv(wcells-tx, f.tscale) - 1
	lab := runeLen(lvLabel) + 2
	if bubble != "" && dispWidth(bubble) > room-lab {
		f.putText(tx, bubble, &room)
		return
	}
	f.putText(wcells-(runeLen(lvLabel)+1)*f.tscale, lvLabel, nil)
	if bubble != "" {
		lim := room - lab
		f.putText(tx, bubble, &lim)
	}
}

func floorDiv(a, b int) int { return int(floorDiv64(int64(a), int64(b))) }

func drawFollower(f *Field, adv *Dict, who string, moving bool, t int, x int) {
	step := moving && t%2 == 0
	switch who {
	case "puppy":
		if step {
			f.blit(SPUPPY_2, x, nil, 0)
		} else {
			f.blit(SPUPPY, x, nil, 0)
		}
	case "cat":
		if step {
			f.blit(SCAT_2, x, nil, 0)
		} else {
			f.blit(SCAT, x, nil, 0)
		}
	case "slime":
		var pal Pal
		for _, j := range JELLIES {
			if eq(adv.Get("slime"), j.Name) {
				pal = j.Pal
				break
			}
		}
		if step {
			f.blit(SJELLY_2, x, pal, 0)
		} else {
			f.blit(SJELLY, x, pal, 0)
		}
	}
}

// come は t0 秒に右端の外（far+16）を出て、t1 秒に contact へ着く位置（偶数）。
func come(t, t0, t1, contact, far int) int {
	q := float64(float64((far+16-contact)*(t1-t)) / float64(t1-t0))
	x := int(math.RoundToEven(float64(float64(contact) + q)))
	return x - modInt(x, 2)
}

func visitorX(kind string, t, contact, far int) (int, bool) {
	v, ok := VISIT[kind]
	if !ok {
		return 0, false
	}
	if !(v[0] <= t && t < v[1]) {
		return 0, false
	}
	c := contact
	if kind == "dragon" {
		c += 8
	}
	return come(t, v[0], v[1], c, far), true
}

// ---------------------------------------------------------------- 場面
func scene(now int64, sid string, wcells int, working bool, warn string, st *Dict, rec *Dict) *Field {
	if st == nil {
		st = NewDict()
	}
	nowV := I64(now)
	adv := advOf(st)
	region, _ := regionOf(journey(adv))
	themeName, themeNow, themeRegion = themeOf(nowV), nowV, region
	party := partyOf(adv)
	keep := floorDiv(wcells-64, 16)
	if keep < 0 {
		keep = 0
	}
	if len(party) > keep {
		party = party[:keep]
	}
	comp := len(party) > 0
	hx := 2
	if comp {
		hx = 16 * len(party)
	}
	tx := hx + 18
	lv, lvLabel, hpal, lvup := levelView(st, nowV)
	if !working {
		f := NewField(wcells, 0)
		seasonal(f, nowV)
		for i, who := range party {
			drawFollower(f, adv, who, false, 0, hx-16*(i+1))
		}
		f.blit(SHERO_SLEEP, hx, hpal, 0)
		ws := ""
		if warn != "" {
			ws = "  " + warn
		}
		if rec != nil && eq(rec.Get("ev"), "stop") && lt(sub(nowV, rec.Index("t")), I(8)) {
			putBubble(f, hx+4, "ひと区切り！ おつかれさま"+ws, lvLabel, wcells)
			return f
		}
		if rec != nil && eq(rec.Get("ev"), "error") && lt(sub(nowV, rec.Index("t")), I(60)) {
			putBubble(f, hx+4, "うっ…エラーで止まってしまった", lvLabel, wcells)
			return f
		}
		f.blit(SCAMPFIRE, hx+16, nil, 0)
		putBubble(f, hx+4, "zZ"+ws, lvLabel, wcells)
		return f
	}

	n, t64, rng, p := planFor(now, sid, adv)
	t := int(t64)
	res := NewDict()
	if rd, ok := advD(adv, "res").Get(sid).(*Dict); ok && eq(rd.Get("n"), n) {
		res = rd
	}
	var ev V
	var age V = 1e9
	if rec != nil {
		ev = rec.Get("ev")
		age = sub(nowV, rec.Index("t"))
	}
	// 歩きながらの独り言（時間帯・直前の道具・いつもの台詞）
	talk := choiceS(rng, CHATTER)
	if ht := hourTalk(nowV); ht != "" && rng.Random() < 0.3 {
		talk = ht
	}
	var toolV V = ""
	if rec != nil {
		toolV = or(rec.Get("tool"), "")
	}
	tool, isS := toolV.(string)
	if !isS {
		raise("AttributeError", "'"+typeName(toolV)+"' object has no attribute 'startswith'")
	}
	tt := ""
	if strings.HasPrefix(tool, "mcp__") {
		tt = "ふしぎな道具を使った"
	} else {
		tt = TOOL_TALK[tool]
	}
	if tt != "" && lt(age, I(60)) && rng.Random() < 0.5 {
		talk = tt
	}
	if rng.Random() < 0.4 {
		sts := statusTalk(adv, nowV)
		talk = choiceS(rng, sts)
	}
	if p.Rtalk < 0.25 {
		rt := REGIONS[region].Talk
		talk = rt[mod64(n, int64(len(rt)))]
	}
	if len(party) > 0 && p.Ptalk < 0.2 {
		who := party[mod64(n, int64(len(party)))]
		pt := PARTY_TALK[who]
		talk = pt[mod64(floorDiv64(n, 3), int64(len(pt)))]
	}
	chatAt := rng.Randint(2, 8)
	ambients := []string{"butterfly", "birds", "", ""}
	ambient := ambients[rng.ChoiceIdx(4)]

	contact := hx + 16
	far := wcells - 16
	s0, s1 := p.Stop[0], p.Stop[1]
	walked := t
	if t >= s0 {
		if t < s1 {
			walked = s0
		} else {
			walked = s0 + t - s1
		}
	}
	f := NewField(wcells, (n*CYCLE+int64(walked))*2)
	seasonal(f, nowV)

	hero := HERO_WALK[t%2]
	bubble := ""
	if t < 12 && chatAt <= t && t < chatAt+3 {
		bubble = "「" + talk + "」"
	}
	if p.Kind == "rain" && 12 <= t && t < 22 {
		rain(f, nowV)
	}
	vx, hasVX := visitorX(p.Kind, t, contact, far)
	clear := func(x0, w int) bool {
		return x0 >= contact+24 && (!hasVX || x0+w <= vx-2 || x0 >= vx+28)
	}
	if t < 12 && ambient == "butterfly" {
		bx := far - 4*t
		bx -= modInt(bx, 2)
		if clear(bx, 10) {
			f.blit(BUTTERFLY[t%2], bx, nil, 4)
		}
	} else if t < 12 && ambient == "birds" {
		bx := far - 6*t
		bx -= modInt(bx, 2)
		if clear(bx, 20) {
			f.blit(BIRDS[t%2], bx, nil, 4)
			f.blit(BIRDS[(t+1)%2], bx+10, nil, 4)
		}
	}
	var boss *Dict
	if rec != nil {
		if bd, ok := rec.Get("boss").(*Dict); ok && isInt(bd.Get("hp")) && lt(sub(nowV, bd.GetOr("t", I(0))), I(BOSS_STALE)) {
			boss = bd
		}
	}
	var down V = I(0)
	if rec != nil && isNumber(rec.Get("boss_down")) {
		down = rec.Get("boss_down")
	}
	bossBubble := ""
	hasBossBubble := false
	dd := sub(nowV, down)
	if boss != nil || (le(I(0), dd) && lt(dd, I(BOSS_DOWN_SHOW))) {
		f = NewField(wcells, (n*CYCLE)*2)
		seasonal(f, nowV)
		hero, bubble = HERO_WALK[0], ""
		hasBossBubble = true
		if boss != nil {
			hpV := pyMax2(I(0), pyMin2(I(BOSS_HP), boss.Index("hp")))
			hp := toIndex(hpV)
			bar := repeatStr("■", hp) + repeatStr("□", BOSS_HP-hp)
			last, bage := boss.Get("last"), sub(nowV, boss.GetOr("t", I(0)))
			if eq(last, "ok") && lt(bage, I(3)) {
				hero = SHERO_ATTACK
				f.blit(flip(flash(SBUG_BOSS)), contact, nil, 0)
				bossBubble = "やあっ！ バグの魔物に ダメージ！ HP" + bar
			} else {
				bx := contact
				if eq(last, "appear") && le(I(0), bage) && lt(bage, I(4)) {
					bi, _ := intOf(pyIntConv(bage))
					bx = come(int(bi), 0, 4, contact, far)
				}
				if t%2 != 0 {
					f.blit(flip(SBUG_BOSS), bx, nil, 0)
				} else {
					f.blit(flip(SBUG_BOSS_2), bx, nil, 0)
				}
				switch {
				case eq(last, "appear") && lt(bage, I(8)):
					bossBubble = "バグの魔物があらわれた！ 失敗が続いている… HP" + bar
				case eq(last, "fail") && lt(bage, I(4)):
					bossBubble = "バグの魔物の はんげき！ 力をつけた… HP" + bar
				default:
					bossBubble = "バグの魔物 HP" + bar + "  成功するたびに 攻撃！"
				}
			}
		} else {
			if lt(sub(nowV, down), I(2)) {
				f.blit(SPOOF, contact, nil, 0)
			}
			bossBubble = "バグの魔物をたおした！ 200ゴールド"
		}
	} else {
		hero, bubble = drawEpisode(f, p, t, hero, bubble, contact, far, s1, nowV, adv, res)
	}
	if p.Kind == "battle" && 18 <= t && t < 22 && t%2 == 1 {
		if p.Trait == "strong" {
			hpal = mergePal(hpal, Pal{'B': PAL['R'], 'b': PAL['h'], 'S': 210})
		} else if p.Trait == "poison" {
			hpal = mergePal(hpal, Pal{'S': 183})
		}
	}
	if comp {
		for i, who := range party {
			drawFollower(f, adv, who, t < s0 || t >= s1, t+i, hx-16*(i+1))
		}
		if (p.Kind == "battle" || p.Kind == "golden" || p.Kind == "halloween") && t == 21 && bossBubble == "" {
			bubble = FOLLOW_TALK[party[mod64(n, int64(len(party)))]]
		}
	}
	if p.Kind == "battle" && truthy(res.Get("slime_join")) && s1 <= t && t < s1+4 && bossBubble == "" {
		bubble = p.Ename + "が おきあがって なかまになった！"
	}
	if (p.Kind == "traveler" || p.Kind == "merchant" || p.Kind == "xmas" || p.Kind == "town") && 9 <= t && t <= 24 {
		tx = contact + 18
	}
	if p.Kind == "dragon" && 12 <= t && t < 29 {
		tx = contact + 26
	}
	_ = hasBossBubble

	dy := 0
	switch {
	case eq(ev, "perm"):
		// 許可待ち: 出来事をやめて、こちらを振り返って待つ
		f = NewField(wcells, (n*CYCLE+int64(walked))*2)
		seasonal(f, nowV)
		hero = flip(HERO_WALK[0])
		bubble = "許可を待っています！"
	case eq(ev, "fail") && lt(age, I(4)):
		hpal = mergePal(hpal, Pal{'B': PAL['R'], 'b': PAL['h'], 'S': 210})
		bubble = "いてっ！"
		if tv := rec.Get("tool"); truthy(tv) {
			bubble += " " + pstr(tv) + "が失敗した"
		}
	case eq(ev, "ok") && lt(age, I(2)):
		f.blit(SEXCLAIM, hx+14, nil, 0)
	case eq(ev, "start") && lt(age, I(4)):
		bubble = "よし、行くぞ！"
	}
	f.blit(hero, hx, hpal, dy)
	if bossBubble != "" && !eq(ev, "perm") {
		bubble = bossBubble
	}
	lq, ltl := adv.Get("last_quest"), adv.Get("last_title")
	if lqd, ok := lq.(*Dict); ok {
		if a := sub(nowV, lqd.GetOr("t", I(0))); le(I(0), a) && lt(a, I(8)) {
			bubble = "クエスト達成！「" + pstr(lqd.GetOr("text", "")) + "」 100ゴールド"
		}
	}
	if ltd, ok := ltl.(*Dict); ok {
		if a := sub(nowV, ltd.GetOr("t", I(0))); le(I(0), a) && lt(a, I(8)) {
			bubble = "称号『" + pstr(ltd.GetOr("name", "")) + "』を手に入れた！"
		}
	}
	if lr, ok := adv.Get("last_region").(*Dict); ok && isInt(lr.Get("i")) && ge(lr.Get("i"), I(0)) && lt(lr.Get("i"), I(len(REGIONS))) {
		li := toIndex(lr.Get("i"))
		ageR := sub(nowV, lr.GetOr("t", I(0)))
		if le(I(0), ageR) && lt(ageR, I(6)) {
			if li == 0 && ge(lr.GetOr("lap", I(0)), I(1)) {
				bubble = "バグの王を ねむらせた！ " + pstr(add(lr.Index("lap"), I(1))) + " 周目の旅が はじまる"
			} else {
				bubble = "第" + strconv.Itoa(li+1) + "章 " + REGIONS[li].Name + "に たどりついた！"
			}
		} else if le(I(6), ageR) && lt(ageR, I(14)) {
			bubble = sliceRunes(REGIONS[li].Chapter, 40)
		}
	}
	if lvup {
		f.blit(SSPARKLE, hx, nil, 0)
		bubble = "レベルアップ！ Lv" + strconv.Itoa(lv) + " になった！"
	}
	if warn != "" && bubble == "" {
		bubble = warn
	}
	putBubble(f, tx, bubble, lvLabel, wcells)
	return f
}

func mergePal(a, b Pal) Pal {
	out := Pal{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }

// drawEpisode は draw_episode(...) → (hero, bubble)。
func drawEpisode(f *Field, p *Plan, t int, hero Sprite, bubble string, contact, far, s1 int, now V, adv *Dict, res *Dict) (Sprite, string) {
	kind := p.Kind
	switch kind {
	case "battle", "golden", "halloween":
		ename := p.Ename
		espr, ok := ENEMIES[p.Base]
		if !ok {
			espr, ok = SPECIAL_ENEMIES[ename]
			if !ok {
				espr = ENEMIES["ぷるぷる"]
			}
		}
		_, inShiny := SHINY[p.Base]
		shiny := kind == "battle" && p.Shiny && inShiny
		var epal Pal
		if kind == "golden" {
			epal = GOLD_PAL
		} else if shiny {
			epal = SHINY[p.Base].Pal
		}
		trait := p.Trait
		if p.Base == "ぷるぷる" && kind == "battle" {
			epal = p.Jelly.Pal
		}
		fled := (kind == "golden" || trait == "fast") && p.Flee
		switch {
		case 8 <= t && t < 18:
			ex := come(t, 8, 18, contact, far)
			f.blit(flip(espr[t%2]), ex, epal, 0)
			bubble = ""
			if shiny {
				bubble = "めずらしい "
			}
			bubble += ename + "があらわれた！"
			if kind == "golden" {
				bubble += "　まぶしい！"
			}
			bubble += map[string]string{"rare": "　おそろしい気配…", "hard": "　かたそうだ", "fast": "　すばしこそうだ"}[trait]
			if et, ok := ENEMY_TALK[p.Base]; t >= 15 && ok && kind == "battle" {
				bubble = ename + et[p.Etalk%len(et)]
			}
		case 18 <= t && t < 22:
			if fled && t >= 20 {
				hero = HERO_WALK[0]
				if t == 20 {
					f.blit(SPOOF, contact, nil, 0)
				}
				if trait == "fast" {
					bubble = ename + "は すばやく にげだした！"
				} else {
					bubble = ename + "はにげだした…"
				}
			} else {
				attack := t%2 == 0
				if attack {
					hero = SHERO_ATTACK
				} else {
					hero = HERO_WALK[0]
				}
				magic := attack && p.Style == "magic"
				var hit Sprite
				if attack {
					hit = flash(espr[0])
				} else {
					hit = espr[t%2]
				}
				var hp Pal
				if magic {
					hp = Pal{'W': PAL['O']}
				} else if !attack {
					hp = epal
				}
				f.blit(flip(hit), contact, hp, 0)
				switch {
				case !attack:
					switch trait {
					case "strong":
						bubble = ename + "の たいあたり！ " + itoa(p.Dmg) + " のダメージ！ いたい！"
					case "poison":
						bubble = ename + "の どくのいき！ 顔色がわるくなった…"
					case "heal":
						bubble = ename + "は 傷をなおした"
					default:
						if p.EnemyHit {
							bubble = ename + "のこうげき！ " + itoa(p.Dmg/2) + " のダメージをうけた"
						} else {
							bubble = ename + "のこうげき！ ひらりとかわした"
						}
					}
				case trait == "hard" && t < 20:
					bubble = "かきん！ " + ename + "に 1 のダメージ…"
				case trait == "hard":
					bubble = "会心のひとふり！ かたい" + ename + "を わった！"
				case magic:
					bubble = "ほのおのまほう！ " + ename + "に " + itoa(p.Dmg*2) + " のダメージ"
				case p.Style == "critical" && t == 20:
					bubble = "クリティカル！ " + ename + "に " + itoa(p.Dmg*3) + " のダメージ"
				default:
					bubble = "やあっ！ " + ename + "に " + itoa(p.Dmg) + " のダメージ"
				}
			}
		case 22 <= t && t < 24 && !fled:
			if t == 22 {
				f.blit(SPOOF, contact, nil, 0)
			}
			var gold int
			switch {
			case kind == "golden":
				gold = 100
			case p.Base == "ぷるぷる":
				gold = p.Exp * p.Jelly.Mult
			case kind == "halloween":
				gold = p.Exp * 2
			default:
				gold = p.Exp
			}
			bubble = ename + "をたおした！ " + itoa(gold) + "ゴールド"
			if kind == "golden" {
				bubble += " 大もうけだ！"
			}
			if kind == "halloween" {
				bubble = "トリック・オア・トリート！ おかしを もらった"
			}
		case p.Chest && p.Mimic && 24 <= t && t < 29:
			hero = HERO_WALK[0]
			switch {
			case t == 24:
				f.blit(SCHEST_CLOSED, contact, nil, 0)
				bubble = "たからばこだ！"
			case t < 27:
				f.blit(SMIMIC, contact, nil, 0)
				if t == 25 {
					bubble = "はこおばけだった！"
				} else {
					bubble = "はこおばけが かみついてきた！"
				}
			case t == 27:
				hero = SHERO_ATTACK
				f.blit(flash(SMIMIC), contact, nil, 0)
				bubble = "えいっ！ はこおばけをたおした！"
			default:
				bubble = "はこおばけは " + p.Item + "を おとしていった"
			}
		case p.Chest && 24 <= t && t < 27:
			hero = HERO_WALK[0]
			if t == 24 {
				f.blit(SCHEST_CLOSED, contact, nil, 0)
				bubble = "たからばこだ！"
			} else {
				f.blit(SCHEST_OPEN, contact, nil, 0)
				bubble = p.Item + "をてにいれた！"
			}
		}
	case "fishing":
		b := p.Bite
		if t < 12 {
			f.blit(SPOND, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < s1 {
			f.blit(SPOND, contact, nil, 0)
			hero = HERO_WALK[0]
			switch {
			case t < 14:
				bubble = "池だ。ひとやすみして つりをしよう"
			case t < b:
				f.blit(SBOBBER_UP, contact, nil, 0)
				bubble = repeatStr("…", 1+t%3)
			case t == b:
				f.blit(SBOBBER_DOWN, contact, nil, 0)
				bubble = "！ かかった！"
			default:
				c := p.Catch
				if !c.HasColor {
					f.blit(SBOOT, contact, nil, 0)
					bubble = "ながぐつだ…　はずれ"
				} else {
					f.blit(SFISH, contact, Pal{'F': c.Color}, 0)
					bubble = c.Name + "をつりあげた！"
					if c.Name == "きんのコイ" {
						bubble += " 大当たり！"
					}
				}
			}
		}
	case "dragon":
		dx := contact + 8
		switch {
		case 8 <= t && t < 18:
			ex := come(t, 8, 18, dx, far)
			if t%2 != 0 {
				f.blit(flip(SDRAGON), ex, nil, 0)
			} else {
				f.blit(flip(SDRAGON_2), ex, nil, 0)
			}
			if t >= 14 {
				bubble = "ちびドラゴンがあらわれた！ つよそうだ…"
			} else {
				bubble = "なにか大きな影が…"
			}
		case 18 <= t && t < 26:
			switch (t - 18) % 4 {
			case 0:
				hero = SHERO_ATTACK
				f.blit(flip(flash(SDRAGON)), dx, nil, 0)
				bubble = "やあっ！ ちびドラゴンに " + itoa(p.Dmg) + " のダメージ"
			case 1:
				hero = HERO_WALK[0]
				f.blit(flip(SDRAGON_2), dx, nil, 0)
				f.blit(flip(SFLAME), contact, nil, 0)
				bubble = "ちびドラゴンは ほのおをはいた！"
			case 2:
				hero = SHERO_ATTACK
				f.blit(flip(flash(SDRAGON)), dx, Pal{'W': PAL['O']}, 0)
				bubble = "ほのおのまほう！ " + itoa(p.Dmg*2) + " のダメージ"
			default:
				hero = HERO_WALK[0]
				f.blit(flip(SDRAGON), dx, nil, 0)
				bubble = "ちびドラゴンは こちらをにらんでいる…"
			}
		case 26 <= t && t < 29:
			hero = HERO_WALK[0]
			if t == 26 {
				f.blit(SPOOF, dx, nil, 0)
			}
			if t < 28 {
				bubble = "ちびドラゴンをたおした！ 300ゴールド"
			} else {
				bubble = "すごい！ 伝説になれるかも"
			}
		}
	case "merchant":
		switch {
		case 6 <= t && t < 14:
			f.blit(flip(SMERCHANT), come(t, 6, 14, contact, far), nil, 0)
			bubble = "だれか来る…"
		case 14 <= t && t < 24:
			hero = HERO_WALK[0]
			f.blit(flip(SMERCHANT), contact, nil, 0)
			item, price, sword := merchantOffer(adv, p)
			switch {
			case t < 17:
				bubble = "たびの しょうにんに であった"
			case t < 20:
				bubble = "「" + item + "はいかが？ " + itoa(price) + "ゴールドだよ」"
				if sword {
					bubble += " 「よく切れるよ」"
				}
			case lt(adv.Get("gold"), I(price)):
				bubble = "おかねがたりない…（" + pstr(adv.Get("gold")) + "ゴールド） またこんど！"
			case sword:
				bubble = item + "を手に入れた！ 剣が光っている…"
			default:
				bubble = item + "をかった！ 「まいどあり！」"
			}
		case t == 24:
			hero = HERO_WALK[0]
			f.blit(SMERCHANT, contact, nil, 0)
			bubble = "「よい旅を！」"
		case t > 24:
			f.blit(SMERCHANT, contact+2*(t-24), nil, 0)
		}
	case "puppy":
		pp := SPUPPY_2
		if t%2 != 0 {
			pp = SPUPPY
		}
		switch {
		case 6 <= t && t < 14:
			f.blit(flip(pp), come(t, 6, 14, contact, far), nil, 0)
			bubble = "こいぬが かけよってきた！"
		case 14 <= t && t < 20:
			hero = HERO_WALK[0]
			f.blit(flip(pp), contact, nil, 0)
			bubble = []string{"ワン！ ワンワン！", "なでなで…", "しっぽを ふっている", "ワン！"}[(t-14)%4]
		case t >= 20:
			f.blit(pp, contact, nil, 0)
			if truthy(res.Get("joined")) {
				if t < 25 {
					bubble = "こいぬが なかまになった！"
				} else {
					bubble = "これからは ずっと一緒だ"
				}
			} else {
				left := sub(I(PUPPY_JOIN), adv.Get("puppy"))
				if t < 27 {
					bubble = "こいぬが ついてくる♪"
				} else {
					bubble = "こいぬは おうちへ かえっていった"
					if gt(left, I(0)) {
						bubble += "（あと " + pstr(left) + " 回会えば…？）"
					}
				}
			}
		}
	case "dig":
		fd := p.Find
		switch {
		case t < 12:
			f.blit(SDIG_MARK, come(t, 0, 12, contact, far), nil, 0)
		case 12 <= t && t < 14:
			hero = HERO_WALK[0]
			f.blit(SDIG_MARK, contact, nil, 0)
			bubble = "あやしい場所がある… 掘ってみよう"
		case 14 <= t && t < 18:
			if t%2 == 0 {
				hero = SHERO_ATTACK
			} else {
				hero = HERO_WALK[0]
			}
			f.blit(SHOLE, contact, nil, 0)
			bubble = "ざくざく…"
		case 18 <= t && t < 22:
			hero = HERO_WALK[0]
			f.blit(SHOLE, contact, nil, 0)
			f.blit(SFOUND, contact, Pal{'F': fd.Color}, 0)
			bubble = fd.Name + "を ほりあてた！"
		}
	case "cook":
		if t < 12 {
			f.blit(SCAMPFIRE, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < 22 {
			hero = HERO_WALK[0]
			f.blit(SCAMPFIRE, contact, nil, 0)
			switch {
			case t < 14:
				bubble = "ひとやすみして 料理しよう"
			case t < 18:
				f.blit(SMEAT, contact, nil, 0)
				bubble = "じゅうじゅう…" + repeatStr("♪", t%2)
			default:
				bubble = p.Dish + "ができた！ おいしい！"
			}
		}
	case "rain":
		if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			switch {
			case t < 14:
				bubble = "にわか雨だ！"
			case t < 22:
				bubble = "雨宿りしよう…"
			default:
				bubble = "雨があがった！"
			}
		}
	case "star":
		if 12 <= t && t < 20 {
			hero = HERO_WALK[0]
			if 13 <= t && t < 16 {
				sx := far - 16*(t-13)
				f.blit(SSTAR_STREAK, sx-modInt(sx, 2), nil, 4)
			}
			if t < 16 {
				bubble = "あっ、流れ星だ！"
			} else {
				bubble = "「" + p.Wish + "」"
			}
		}
	case "xmas":
		if t < 12 {
			f.blit(STREE, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			f.blit(STREE, contact, nil, 0)
			switch {
			case t < 16:
				bubble = "クリスマスツリーだ！"
			case t < 20:
				bubble = "メリークリスマス！"
			default:
				bubble = p.Item + "を プレゼントにもらった！"
			}
		}
	case "cat":
		joinedNow := truthy(res.Get("joined")) || (!truthy(adv.Get("cat_joined")) && ge(add(adv.Get("cat"), I(1)), I(CAT_JOIN)))
		switch {
		case t < 12:
			f.blit(flip(SCAT), come(t, 0, 12, contact, far), nil, 0)
		case 12 <= t && t < 22:
			hero = HERO_WALK[0]
			if t%3 != 0 {
				f.blit(flip(SCAT), contact, nil, 0)
			} else {
				f.blit(flip(SCAT_2), contact, nil, 0)
			}
			switch {
			case t < 14:
				bubble = "ねこが ひなたぼっこしている"
			case t < 18:
				bubble = []string{"にゃー", "なでなで…", "ごろごろ…", "にゃ？"}[(t-14)%4]
			case joinedNow:
				bubble = "ねこが なかまになった！"
			default:
				left := sub(sub(I(CAT_JOIN), adv.Get("cat")), I(1))
				bubble = "ねこは どこかへ いってしまった"
				if gt(left, I(0)) {
					bubble += "（あと " + pstr(left) + " 回会えば…？）"
				}
			}
		case t >= 22 && joinedNow:
			if t%2 != 0 {
				f.blit(SCAT, contact, nil, 0)
			} else {
				f.blit(SCAT_2, contact, nil, 0)
			}
		}
	case "newyear":
		if t < 12 {
			f.blit(SKADOMATSU, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			f.blit(SKADOMATSU, contact, nil, 0)
			switch {
			case t < 15:
				bubble = "門松だ"
			case t < 19:
				bubble = "あけましておめでとう！"
			default:
				bubble = "お年玉を もらった！（1 日 1 回 50ゴールド）"
			}
		}
	case "valentine":
		if 12 <= t && t < 22 {
			hero = HERO_WALK[0]
			hx2 := far - 8*(t-12)
			if contact > hx2 {
				hx2 = contact
			}
			f.blit(SHEART, hx2-modInt(hx2, 2), nil, 0)
			if t < 16 {
				bubble = "ハートが とんできた…？"
			} else {
				bubble = "チョコレートを もらった！ うれしい"
			}
		}
	case "tanabata":
		if t < 12 {
			f.blit(STANZAKU, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			f.blit(STANZAKU, contact, nil, 0)
			switch {
			case t < 15:
				bubble = "ささかざりだ"
			case t < 18:
				bubble = "たんざくに ねがいごとを…"
			default:
				bubble = "「" + p.Wish + "」"
			}
		}
	case "fireworks":
		if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			colors := []int{226, 213, 196, 51, 118}
			slots := floorDiv(far-contact-4, 12)
			if slots < 3 {
				slots = 3
			}
			base := p.Bursts[(t-12)%10]
			for i := 0; i < 3; i++ {
				bx := contact + 4 + 12*modInt(base+i*floorDiv(slots, 3), slots)
				dy := 0
				if (t+i)%2 != 0 {
					dy = 4
				}
				f.blit(SBURST, bx, Pal{'F': colors[(t+i)%len(colors)]}, dy)
			}
			switch {
			case t < 15:
				bubble = "花火だ！"
			case t%4 < 2:
				bubble = "たまやー！"
			default:
				bubble = "かぎやー！"
			}
		}
	case "town":
		if t < 12 {
			f.blit(SHOUSE, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			f.blit(SHOUSE, contact, nil, 0)
			switch {
			case t < 14:
				bubble = "むらに ついた"
			case p.Inn:
				switch {
				case t < 17:
					bubble = "やどやに とまった…"
				case t < 21:
					bubble = "zZ… ぐっすり"
				default:
					bubble = "げんき いっぱいだ！"
				}
			default:
				bubble = "むらびと「" + p.Rumor + "」"
			}
		}
	case "stele":
		if t < 12 {
			f.blit(SSTELE, come(t, 0, 12, contact, far), nil, 0)
		} else if 12 <= t && t < 24 {
			hero = HERO_WALK[0]
			f.blit(SSTELE, contact, nil, 0)
			lore := REGIONS[p.Region].Lore[p.LoreI]
			switch {
			case t < 15:
				bubble = "古い石碑が ある…"
			case t < 22:
				bubble = lore
			case truthy(res.Get("new")):
				bubble = "新しい言い伝えを 書きとめた"
			default:
				bubble = "前にも 読んだ言い伝えだ"
			}
		}
	case "bard":
		switch {
		case 6 <= t && t < 14:
			f.blit(flip(SWIZARD), come(t, 6, 14, contact, far), BARD_PAL, 0)
			bubble = "どこからか 歌が聞こえる…"
		case 14 <= t && t < 24:
			hero = HERO_WALK[0]
			f.blit(flip(SWIZARD), contact, BARD_PAL, 0)
			if t < 16 {
				bubble = "吟遊詩人「あなたの旅を 歌にしましょう」"
			} else {
				names := map[string]string{"puppy": "こいぬ", "cat": "ねこ", "slime": "ぷるぷる"}
				var ps []string
				for _, w := range partyOf(adv) {
					ps = append(ps, names[w])
				}
				party := strings.Join(ps, "・")
				if party == "" {
					party = "ひとり"
				}
				reg := p.Region
				left := "目の前"
				if reg < 4 {
					left = "まだ遠い"
				} else if reg < 5 {
					left = "すぐそこ"
				}
				fields := map[string]string{
					"region": REGIONS[reg].Name,
					"kills":  pstr(pySum(dictValues(advD(adv, "kills")))) + " 体",
					"sword":  SWORDS[toIndex(adv.Get("sword"))].Name,
					"left":   left, "party": party, "gold": pstr(adv.Get("gold")),
					"lore": itoa(len(pySet(advL(adv, "lore").a))) + " こ 読んだ",
				}
				bubble = formatSong(SONGS[p.Song], fields)
			}
		case t == 24:
			hero = HERO_WALK[0]
			f.blit(SWIZARD, contact, BARD_PAL, 0)
			bubble = "吟遊詩人「また どこかで」"
		case t > 24:
			f.blit(SWIZARD, contact+2*(t-24), BARD_PAL, 0)
		}
	case "traveler":
		switch {
		case 6 <= t && t < 14:
			f.blit(flip(SWIZARD), come(t, 6, 14, contact, far), nil, 0)
			bubble = "だれか来る…"
		case 14 <= t && t < 24:
			hero = HERO_WALK[0]
			f.blit(flip(SWIZARD), contact, nil, 0)
			if t < 16 {
				bubble = "たびの まほうつかいに であった"
			} else {
				bubble = "「" + p.Tip + "」"
			}
		case t == 24:
			hero = HERO_WALK[0]
			f.blit(SWIZARD, contact, nil, 0)
			bubble = "「では、よい旅を」"
		case t > 24:
			f.blit(SWIZARD, contact+2*(t-24), nil, 0)
		}
	}
	return hero, bubble
}

// formatSong は str.format(**fields)（{name} だけを使う）。
func formatSong(tmpl string, fields map[string]string) string {
	var b strings.Builder
	for i := 0; i < len(tmpl); {
		if tmpl[i] == '{' {
			j := strings.IndexByte(tmpl[i:], '}')
			if j > 0 {
				b.WriteString(fields[tmpl[i+1:i+j]])
				i += j + 1
				continue
			}
		}
		b.WriteByte(tmpl[i])
		i++
	}
	return b.String()
}
