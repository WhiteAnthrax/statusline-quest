package main

import (
	"strings"
	"testing"
)

// playOnce は、周期 n を始めて、終わりの結果を 1 回だけ反映する。
func playOnce(st, adv *Dict, now int64) (*Plan, *Dict) {
	now -= (now + cycleOffset(WORLD)) % CYCLE
	return play(st, adv, now)
}

// 入口で入ると、中では旅が進まず、最後に宝物庫で拾った物を持ち帰って外へ出る。
func TestDungeonRun(t *testing.T) {
	setupGame(t)
	t.Setenv("HERO_EPISODE", "dgate")
	st, adv := newGame(totalXP(30))
	adv.Set("steps", I(REGIONS[3].At+10))
	now := int64(1797622000)
	if p, _ := playOnce(st, adv, now); p.Kind != "dgate" || gd(adv, "dgn") == nil {
		t.Fatalf("入口で 入らなかった（%s）", p.Kind)
	}
	if gi(gd(adv, "dgn"), "id") != 3 {
		t.Errorf("地方と ちがう ダンジョンに 入った: %d", gi(gd(adv, "dgn"), "id"))
	}
	t.Setenv("HERO_EPISODE", "")
	steps := gi(adv, "steps")
	gold := gi(adv, "gold")
	seen := map[string]bool{}
	for i := 1; i < 200 && gd(adv, "dgn") != nil; i++ {
		h := gd(adv, "hero")
		h.Set("hp", I(maxHP(jobOf(gs(h, "job")), heroLevel(st)))) // 最後まで見るため、毎回 元気にする
		p, _ := playOnce(st, adv, now+int64(i)*CYCLE)
		if !dungeonKind(p.Kind) {
			t.Fatalf("%d 周期目: 中なのに %s が起きた", i, p.Kind)
		}
		seen[p.Kind] = true
		if gd(adv, "dgn") != nil && gi(adv, "steps") != steps {
			t.Fatalf("中で 旅が 進んだ: %d → %d", steps, gi(adv, "steps"))
		}
		if gd(adv, "dgn") != nil && gi(adv, "gold") < gold-50 {
			t.Fatalf("中で 拾った物が 先に 渡っている、または 減りすぎている")
		}
	}
	if gd(adv, "dgn") != nil {
		t.Fatal("200 周期たっても 出てこない")
	}
	if !seen["dboss"] || !seen["dtreasure"] {
		t.Errorf("主か 宝物庫に 着かなかった: %v", seen)
	}
	if gi(advD(adv, "dungeons"), "3") != 1 || gi(advD(adv, "items"), DUNGEONS[3].Treasure) != 1 {
		t.Errorf("踏破の記録か 宝が 無い: %v", advD(adv, "dungeons").m)
	}
	if gi(adv, "gold") <= gold {
		t.Errorf("拾った ゴールドを 持ち帰っていない: %d → %d", gold, gi(adv, "gold"))
	}
}

// 倒れても、助けが来れば代替わりせず、怪我をして、ダンジョンで拾った物の半分を落とす。
func TestRescue(t *testing.T) {
	setupGame(t)
	RESCUE_BASE, RESCUE_MAX = 1, 1
	t.Cleanup(func() { RESCUE_BASE, RESCUE_MAX = 0.2, 0.45 })
	t.Setenv("HERO_EPISODE", "dboss")
	st, adv := newGame(totalXP(3))
	adv.Set("steps", I(REGIONS[5].At))
	adv.Set("gold", I(1000))
	ensureHero(st, adv, I(0))
	adv.Set("dgn", dictOf("id", I(5), "room", I(4), "depth", I(4), "gold", I(400), "items", dictOf("ひかるいし", I(4))))
	rescued := false
	for i := 0; i < 20 && !rescued; i++ {
		gd(adv, "hero").Set("hp", I(1))
		gd(adv, "hero").Set("inj", nil)
		playOnce(st, adv, 1797622000+int64(i)*CYCLE)
		rescued = gi(adv, "rescues") > 0
	}
	if !rescued {
		t.Fatal("助けが 来なかった")
	}
	if gi(adv, "deaths") != 0 || gi(gd(adv, "hero"), "gen") != 1 {
		t.Error("助けられたのに 代替わりした")
	}
	if gd(adv, "dgn") != nil || gd(gd(adv, "hero"), "inj") == nil {
		t.Error("ダンジョンから 出ていないか、怪我を していない")
	}
	if g := gi(advD(adv, "items"), "ひかるいし"); g != 2 {
		t.Errorf("拾った物の 半分を 持ち帰るはず: ひかるいし %d", g)
	}
}

// きずなの上がり方を変えても、今の Lv は下がらない。
func TestBondMigration(t *testing.T) {
	setupGame(t)
	st := dictOf("xp", I(0), "adv", dictOf("bond", dictOf("puppy", I(411), "slime", I(509))))
	a := advOf(st)
	if bondLv(a, "puppy") != 7 || bondLv(a, "slime") != 8 {
		t.Errorf("Lv が 変わった: %d %d", bondLv(a, "puppy"), bondLv(a, "slime"))
	}
	if gi(advD(a, "bond"), "puppy") != 411*BOND_OLD_SCALE || gi(advOf(st), "bond_v") != BOND_VERSION {
		t.Error("写しかたが おかしい")
	}
}

// 英語版で、ダンジョン・助け・新しい仲間の場面に日本語が残らない。
func TestEnglishDungeon(t *testing.T) {
	setupEnglish(t)
	MODE = "octant"
	RESCUE_BASE, RESCUE_MAX = 1, 1
	t.Cleanup(func() { RESCUE_BASE, RESCUE_MAX = 0.2, 0.45 })
	seen := map[string]bool{}
	kinds := append([]string{"owl", "dragon"}, DUNGEON_KINDS...)
	for _, kind := range kinds {
		for r := range REGIONS {
			t.Setenv("HERO_EPISODE", kind)
			st, adv := newGame(totalXP(4 + 6*r))
			adv.Set("steps", I(REGIONS[r].At+5))
			adv.Set("owl_joined", r%2 == 0)
			adv.Set("drake", r%3 == 0)
			adv.Set("fairy", r%2 == 1)
			adv.Set("companion", dictOf("sid", WORLD, "n", I(1)))
			advD(adv, "kills").Set("ちびドラゴン", I(9))
			for i := int64(0); i < 4; i++ {
				now := int64(1797622000) + (int64(r)*4+i)*CYCLE
				now -= (now + cycleOffset(WORLD)) % CYCLE
				if kind == "dboss" {
					ensureHero(st, adv, I(0)).Set("hp", I(1))
				}
				n := cycleNo(now)
				stepBegin(st, adv, WORLD, n, now)
				done := false
				for s := int64(0); s < CYCLE; s++ {
					if _, sec, _, p := planFor(now+s, WORLD, adv); !done && int(sec) >= p.Stop[1] {
						advD(adv, "res").Set(WORLD, applyOutcome(st, adv, p, WORLD, n, now+s))
						done = true
					}
					for _, x := range scene(now+s, WORLD, 240, true, "", st, nil).texts {
						if hasJapanese(x.s) && !seen[x.s] {
							seen[x.s] = true
							t.Errorf("%s: 日本語が残っている: %q", kind, x.s)
						}
					}
				}
			}
			advD(adv, "dungeons").Set(itoa(r), I(1))
			advD(adv, "items").Set(DUNGEONS[r].Treasure, I(1))
			saveAdv(NewDict(), func(a *Dict) bool {
				for _, k := range adv.keys {
					a.Set(k, adv.m[k])
				}
				return true
			})
			for _, l := range strings.Split(tr(bookMain()), "\n") {
				if hasJapanese(l) && !seen[l] {
					seen[l] = true
					t.Errorf("冒険の書に日本語が残っている: %q", l)
				}
			}
		}
	}
}

// 周期の記録がまだ無い窓（別の会話・始まる前）でも、ダンジョンの場面を描ける。
func TestDungeonSceneWithoutRecord(t *testing.T) {
	setupGame(t)
	MODE = "octant"
	for _, kind := range append([]string{"owl"}, DUNGEON_KINDS...) {
		t.Setenv("HERO_EPISODE", kind)
		st, adv := newGame(totalXP(8))
		if kind != "dgate" && kind != "owl" {
			adv.Set("dgn", dictOf("id", I(2), "room", I(1), "depth", I(3)))
		}
		for s := int64(0); s < CYCLE; s++ {
			for _, sid := range []string{WORLD, "t1"} {
				scene(1797622000+s, sid, 240, true, "", st, nil).render()
			}
		}
	}
}
