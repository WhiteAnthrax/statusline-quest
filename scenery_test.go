package main

import "testing"

func TestSceneryShapes(t *testing.T) {
	setupGame(t)
	if len(PLACES) != len(REGIONS) {
		t.Fatal("地方と場所の数が合わない")
	}
	used := map[string]bool{"": true}
	for _, l := range append(append([][]Place(nil), PLACES...), DPLACES...) {
		for _, pl := range l {
			for _, p := range pl.Props {
				if _, ok := PROPS[p]; !ok && p != "" {
					t.Errorf("%s: %q という絵は無い", pl.Name, p)
				}
				used[p] = true
			}
			if pl.Deco == "" || dispWidth(pl.Talk) > 56 {
				t.Errorf("%s: 点の色か台詞がおかしい", pl.Name)
			}
		}
	}
	for name, p := range PROPS {
		if !used[name] {
			t.Errorf("%s は どこにも出ない", name)
		}
		w := len(p.A[len(p.A)-1])
		for _, art := range [][]string{p.A, p.B} {
			if art != nil && len(art) != 8 {
				t.Errorf("%s: 高さが %d", name, len(art))
			}
			for _, row := range art {
				if (row != "" && len(row) != w) || w > 24 || w%2 != 0 {
					t.Errorf("%s: 幅が %d と %d", name, w, len(row))
				}
				for i := range row {
					if _, ok := PROP_PAL[row[i]]; !ok && row[i] != '.' {
						t.Errorf("%s: 色 %q が無い", name, row[i])
					}
				}
			}
		}
	}
}

// 立ち止まる長さがどうであれ、景色は後戻りせず、周期の変わり目でも飛ばない。
func TestScrollIsContinuous(t *testing.T) {
	for s0 := 6; s0 <= 18; s0++ {
		for s1 := s0; s1 <= CYCLE; s1++ {
			prev := scrollAt(100, 0, [2]int{s0, s1})
			if prev != 100*2*CYCLE {
				t.Fatal("周期の始まりの位置がずれている")
			}
			for x := 1; x <= CYCLE; x++ {
				walked := x
				if x >= s0 {
					walked = s0 + max(0, x-s1)
				}
				at := scrollAt(100, walked, [2]int{s0, s1})
				if d := at - prev; d < 0 || d > 12 {
					t.Fatalf("停止 %d-%d の %d 秒: 1 秒で %d 動いた", s0, s1, x, d)
				}
				prev = at
			}
			if prev != 101*2*CYCLE {
				t.Fatalf("停止 %d-%d: 次の周期の始まりと %d ずれる", s0, s1, 101*2*CYCLE-prev)
			}
		}
	}
}
