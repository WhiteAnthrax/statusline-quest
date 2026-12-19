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
	if most < 200*FIELD_H*4/10 || most > 200*FIELD_H*65/100 || prev != bare {
		t.Errorf("いちばん積もって %d 点、とけた後 %d 点", most, prev)
	}
	if _, d := snowAt(I64(base+SNOW_FULL), HOT_REGION); d != 0 {
		t.Error("火の山に積もっている")
	}
	if f, d := snowAt(I64(base+SNOW_FULL+180*86400), 0); f != 0 || d != 0 {
		t.Error("夏に雪がある")
	}
}
