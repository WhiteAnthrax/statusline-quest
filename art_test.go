package main

import "testing"

// 絵の行数と幅がそろっていること、色の文字がすべて定義されていることを確かめる。
func TestArtIsWellFormed(t *testing.T) {
	check := func(name string, s Sprite, width int) {
		t.Helper()
		if len(s) != FIELD_H {
			t.Errorf("%s: %d 行（期待 %d）", name, len(s), FIELD_H)
		}
		for y, row := range s {
			if len(row) != width {
				t.Errorf("%s %d 行目: 幅 %d（期待 %d）", name, y, len(row), width)
			}
			for _, c := range []byte(row) {
				if _, ok := PAL[c]; c != '.' && !ok {
					t.Errorf("%s %d 行目: 色 %q が無い", name, y, c)
				}
			}
		}
	}
	for _, e := range REGION_ENEMIES {
		check(e.Name, e.Art[0], 16)
		check(e.Name, e.Art[1], 16)
	}
	for _, g := range GUARDIANS {
		check(g.Name, g.Art[0], 24)
		check(g.Name, g.Art[1], 24)
	}
	for _, d := range DUNGEONS {
		check(d.Boss, d.Art[0], 24)
		check(d.Boss, d.Art[1], 24)
	}
	for _, e := range DUNGEON_FOES {
		check(e.Name, e.Art[0], 16)
		check(e.Name, e.Art[1], 16)
	}
	for name, s := range map[string]Sprite{"入口": SDOOR, "泉": SSPRING, "罠": STRAP, "宝の山": SHOARD,
		"ふくろう": SOWL, "ふくろう2": SOWL_2, "ようせい": SFAIRY, "ようせい2": SFAIRY_2} {
		check(name, s, 16)
	}
	for name, p := range PROPS {
		w := len(p.A[len(p.A)-1])
		if len(p.A) != 8 || w > 24 {
			t.Errorf("景色 %s: %d 行・幅 %d", name, len(p.A), w)
		}
	}
	if len(TITLES) != len(TITLE_NAMES) {
		t.Errorf("称号の条件 %d と名前 %d の数が合わない", len(TITLES), len(TITLE_NAMES))
	}
	check("墓", SGRAVE, 16)
	check("道標", SSIGN, 16)
	for job := range JOB_LOOK {
		for _, s := range []Sprite{HERO_WALK[0], HERO_WALK[1], SHERO_ATTACK} {
			check(job, dressUp(s, job), 16)
		}
	}
}
