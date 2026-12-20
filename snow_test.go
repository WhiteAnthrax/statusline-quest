package main

import "testing"

// 雪は少しずつ積もってとける。急に増えたり、冬以外に残ったりしない。
func TestSnowPilesUpGradually(t *testing.T) {
	setupGame(t)
	base := int64(1797622000) // 12 月
	base -= base % SNOW_PERIOD
	snowDay := SNOW_COLORS["day"]
	white := func(now int64) int {
		themeName, themeNow, themeRegion = "day", I64(now), 0
		n := 0
		for _, row := range NewField(200, 0).px {
			for _, c := range row {
				for _, s := range snowDay {
					if c == s {
						n++
						break
					}
				}
			}
		}
		return n
	}
	prev, most := white(base), 0
	bare := prev // 背景の物にも白いものが少しある
	if bare > 20 {
		t.Errorf("降り始めに もう %d 点 積もっている", prev)
	}
	for s := int64(30); s <= SNOW_PERIOD; s += 30 {
		n := white(base + s)
		if d := n - prev; d > 160 || d < -160 {
			t.Errorf("%d 秒: 30 秒で %d 点も変わった", s, d)
		}
		if s <= SNOW_FULL && n < prev-8 {
			t.Errorf("%d 秒: 降っているのに減った", s)
		}
		most, prev = max(most, n), n
	}
	if most < 200*FIELD_H*15/100 || most > 200*FIELD_H*45/100 || prev != bare {
		t.Errorf("いちばん積もって %d 点、とけた後 %d 点", most, prev)
	}
	if _, d := snowAt(I64(base+SNOW_FULL), HOT_REGION); d != 0 {
		t.Error("火の山に積もっている")
	}
	if f, d := snowAt(I64(base+SNOW_FULL+180*86400), 0); f != 0 || d != 0 {
		t.Error("夏に雪がある")
	}
}

// いちばん積もっても、文字や木のある上のほうは地方の色のまま残る。
func TestSnowKeepsUpperFieldClear(t *testing.T) {
	setupGame(t)
	base := int64(1797622000)
	base -= base % SNOW_PERIOD
	for theme, c := range SNOW_COLORS {
		themeName, themeNow, themeRegion = theme, I64(base+SNOW_FULL), 1
		for scroll := int64(0); scroll < 4000; scroll += 200 {
			f := &Field{w: 200, theme: theme, px: make([][]int, FIELD_H)}
			for y := range f.px {
				f.px[y] = make([]int, f.w)
			}
			f.pileSnow(scroll, 1)
			bank := 0
			for y, row := range f.px {
				for x, v := range row {
					if v != 0 && y < PATH_TOP/2 {
						t.Fatalf("%s: 上のほう (%d, %d) に積もっている", theme, x, y)
					}
					if y == PATH_TOP-1 && (v == c[0] || v == c[1]) {
						bank++
					}
				}
			}
			if bank != f.w {
				t.Fatalf("%s: 道の際の雪が %d / %d", theme, bank, f.w)
			}
		}
	}
}
