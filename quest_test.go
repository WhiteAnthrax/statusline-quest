package main

import (
	"hash/crc32"
	"strings"
	"testing"
)

func setupGame(t *testing.T) {
	t.Helper()
	setupLocalTime()
	t.Setenv("HERO_STATE_DIR", t.TempDir())
	initGlobals()
}

// cycleNo は、秒から周期の番号を出す（planRaw と同じ計算）。
func cycleNo(now int64) int64 {
	return floorDiv64(now+int64(crc32.ChecksumIEEE([]byte(WORLD)))%CYCLE, CYCLE)
}

// play は、周期を 1 つ分進める。
func play(st, adv *Dict, now int64) (*Plan, *Dict) {
	n := cycleNo(now)
	stepBegin(st, adv, WORLD, n, now)
	_, _, _, p := planFor(now, WORLD, adv)
	return p, applyOutcome(st, adv, p, WORLD, n, now)
}

func newGame(xp int) (*Dict, *Dict) {
	st := dictOf("xp", I(xp))
	adv := advOf(st)
	adv.Set("steps", I(0))
	st.Set("adv", adv)
	return st, adv
}

// 長く早回しして、記録が壊れないこと・難しさが狙いの範囲にあることを確かめる。
func TestLongPlay(t *testing.T) {
	setupGame(t)
	st, adv := newGame(0)
	laps, cycles := 0, 9000
	for i := 0; i < cycles; i++ {
		st.Set("xp", add(st.Get("xp"), I(6)))
		p, _ := play(st, adv, 1797622000+int64(i)*CYCLE)
		h := gd(adv, "hero")
		lv := heroLevel(st)
		if hp := gi(h, "hp"); hp < 1 || hp > maxHP(jobOf(gs(h, "job")), lv) {
			t.Fatalf("周期 %d（%s）: HP %d が範囲外", i, p.Kind, hp)
		}
		if gi(adv, "gold") < 0 {
			t.Fatalf("周期 %d: ゴールドが負", i)
		}
		if b, ok := gd(adv, "cyc").Get("beats").(*List); ok && FIGHT_AT+len(b.a) > CYCLE-1 {
			t.Fatalf("周期 %d（%s）: 戦いが %d 手で、周期に収まらない", i, p.Kind, len(b.a))
		}
		_, l := regionOf(journey(adv))
		laps = toIndex(l)
	}
	deaths := gi(adv, "deaths")
	if deaths < 3 || deaths > 150 {
		t.Errorf("%d 周期で %d 回倒れた。難しさが狙いから外れている", cycles, deaths)
	}
	if laps < 1 {
		t.Errorf("%d 周期でも 1 周できない", cycles)
	}
}

// v1.0 の記録は、レベルもゴールドもそのままで初代の騎士に引き継ぐ。
func TestOldStateCarriesOver(t *testing.T) {
	setupGame(t)
	st := jsonLoads(`{"xp":800,"sessions":{},"last_levelup":0,"adv":{"gold":161,"steps":300,"sword":1,"items":{"やくそう":2}}}`).(*Dict)
	before, _, _ := levelOf(I(800))
	adv := advOf(st)
	stepBegin(st, adv, WORLD, cycleNo(1797622000), 1797622000)
	h := gd(adv, "hero")
	if gs(h, "job") != "騎士" || gi(h, "gen") != 1 || heroLevel(st) != before || gi(adv, "gold") != 161 || gi(adv, "sword") != 1 {
		t.Errorf("引き継ぎがおかしい: %s Lv%d", gs(h, "job"), heroLevel(st))
	}
}

// 倒れると代替わりし、図鑑と称号は残り、剣と持ち物は墓から受け継げる。
func TestDeathAndInheritance(t *testing.T) {
	setupGame(t)
	st, adv := newGame(totalXP(12))
	now := int64(1797622000)
	ensureHero(st, adv, I64(now))
	adv.Set("sword", I(2))
	adv.Set("gold", I(101))
	advD(adv, "items").Set("ただのいし", I(3))
	advD(adv, "kills").Set("へび", I(5))
	adv.Set("next_job", "侍")
	passOn(st, adv, gd(adv, "hero"), &Plan{Kind: "battle", Ename: "へび"}, 1, now)
	h := gd(adv, "hero")
	if gi(h, "gen") != 2 || gs(h, "job") != "侍" || heroLevel(st) != 4 {
		t.Errorf("2 代目がおかしい: %d 代目 %s Lv%d", gi(h, "gen"), gs(h, "job"), heroLevel(st))
	}
	if gi(adv, "sword") != 0 || gi(adv, "gold") != 50 || gi(advD(adv, "items"), "ただのいし") != 0 {
		t.Error("剣・ゴールド・持ち物が墓に残っていない")
	}
	if !advD(adv, "items").Has("ただのいし") || gi(advD(adv, "kills"), "へび") != 5 || len(advL(adv, "ancestors").a) != 1 {
		t.Error("図鑑・先祖の記録が消えた")
	}
	earned := gi(adv, "earned")
	recoverGrave(adv, gd(adv, "grave"))
	if gi(adv, "sword") != 2 || gi(adv, "gold") != 101 || gi(advD(adv, "items"), "ただのいし") != 3 || gi(adv, "earned") != earned {
		t.Error("形見を正しく受け継げていない")
	}
}

// 主に勝つまで次の地方へ進めず、勝てば進む。
func TestGuardianGate(t *testing.T) {
	setupGame(t)
	st, adv := newGame(totalXP(5))
	adv.Set("steps", I(REGIONS[1].At-1))
	now, won := int64(1797622000), false
	for i := 0; i < 3000 && !won; i++ {
		p, _ := play(st, adv, now+int64(i)*CYCLE)
		won = p.Kind == "guardian" && truthy(gd(gd(adv, "cyc"), "out").Get("win"))
		region, _ := regionOf(journey(adv))
		if (region == 1) != won {
			t.Fatalf("周期 %d: 地方 %d、主に勝った = %v", i, region, won)
		}
	}
	if !won {
		t.Error("主に一度も勝てなかった")
	}
}

// 分かれ道では冒険者が自分で選び、その結果が同じ周期のうちに反映される。
func TestForkIsDecidedByHero(t *testing.T) {
	setupGame(t)
	t.Setenv("HERO_EPISODE", "fork")
	picked := map[int]bool{}
	for i := int64(0); i < 40; i++ {
		st, adv := newGame(0)
		p, _ := play(st, adv, 1797622000+i*CYCLE)
		fork := gd(gd(adv, "cyc"), "fork")
		f, pick := forkOf(gs(fork, "id")), gi(fork, "pick")
		if p.Kind != "fork" || f == nil || gi(adv, "lap_forks") != 1 {
			t.Fatalf("分かれ道にならない: %s", p.Kind)
		}
		ch := f.A
		if pick == 2 {
			ch = f.B
		}
		if gi(adv, "gold") != ch.Gold || gi(adv, "karma") != ch.Karma {
			t.Errorf("%s の %d の結果が反映されない", f.ID, pick)
		}
		picked[pick] = true
	}
	if !picked[1] || !picked[2] {
		t.Error("いつも同じほうを選んでいる")
	}
}

// 旅の選び方で結末が変わる。
func TestEndings(t *testing.T) {
	for _, c := range []struct {
		key                  string
		forks, karma, allies int
	}{{"slay", 20, 2, 2}, {"peace", 20, 14, 8}, {"bonds", 20, 4, 8}, {"slay", 3, 3, 3}} {
		_, adv := newGame(0)
		adv.Set("lap_forks", I(c.forks))
		adv.Set("karma", I(c.karma))
		adv.Set("lap_allies", I(c.allies))
		endStory(adv, dictOf("name", "アルト"), I(0))
		if gi(advD(adv, "endings"), c.key) != 1 {
			t.Errorf("%+v: 期待した結末にならない", c)
		}
	}
}

// どの出来事の、どの 1 秒を描いても落ちない。
func TestEverySceneDraws(t *testing.T) {
	setupGame(t)
	MODE = "octant"
	kinds := append([]string{"guardian", "fork", "grave", "owl"}, DUNGEON_KINDS...)
	for _, e := range EPISODES {
		kinds = append(kinds, e.Name)
	}
	for _, kind := range kinds {
		for job := 0; job < len(JOBS); job++ {
			t.Setenv("HERO_EPISODE", kind)
			st, adv := newGame(totalXP(8))
			adv.Set("steps", I(REGIONS[job%6].At))
			adv.Set("companion", dictOf("sid", WORLD, "n", I(1)))
			adv.Set("grave", dictOf("gen", I(1), "name", "ミナ", "job", "侍", "gold", I(5)))
			start := floorDiv64(1797622000, CYCLE)*CYCLE - int64(crc32.ChecksumIEEE([]byte(WORLD)))%CYCLE
			newHero(adv, 2, "レン", JOBS[job].Name, I(0), 8, I(0))
			stepBegin(st, adv, WORLD, cycleNo(start), start)
			for s := int64(0); s < CYCLE; s++ {
				_, sec, _, p := planFor(start+s, WORLD, adv)
				if int(sec) == p.Stop[1] {
					advD(adv, "res").Set(WORLD, applyOutcome(st, adv, p, WORLD, cycleNo(start), start+s))
				}
				for _, w := range []int{80, 240} {
					for _, l := range scene(start+s, WORLD, w, true, "", st, nil).render() {
						if strings.Contains(l, "\n") {
							t.Fatal("行が割れた")
						}
					}
				}
			}
		}
	}
}

// 石碑は未読のものから出て、同じ周期のうちに文が変わらない。長さも画面に収まる。
func TestStelesShowUnreadFirst(t *testing.T) {
	setupGame(t)
	t.Setenv("HERO_EPISODE", "stele")
	seen := map[string]bool{}
	for i, r := range REGIONS {
		for _, text := range r.Lore {
			if seen[text] {
				t.Errorf("同じ文がある: %s", text)
			}
			seen[text] = true
			if w := dispWidth(text); w > 60 {
				t.Errorf("長すぎる（%d 桁）: %s", w, text)
			}
		}
		st, adv := newGame(0)
		adv.Set("steps", I(r.At))
		now := int64(1797622000)
		next := func() (*Plan, *Dict) { // 分かれ道は石碑より先に来ることがあるので、飛ばす
			for {
				now += CYCLE
				if p, res := play(st, adv, now); p.Kind != "fork" {
					return p, res
				}
			}
		}
		for k := range r.Lore {
			p, res := next()
			if p.Kind != "stele" || p.Region != i || !truthy(res.Get("new")) || !truthy(gd(adv, "cyc").Get("lore_new")) {
				t.Fatalf("%s の %d 回目が新しい石碑にならない（%s）", r.Name, k+1, p.Kind)
			}
			if _, _, _, q := planFor(now, WORLD, adv); q.LoreI != p.LoreI {
				t.Errorf("%s: 読んだ後に文が変わった", r.Name)
			}
		}
		if p, res := next(); p.Kind != "stele" || truthy(res.Get("new")) || truthy(gd(adv, "cyc").Get("lore_new")) {
			t.Errorf("%s: 読み終えた後の扱いがおかしい", r.Name)
		}
	}
}

// バグレポート・料理・墓碑銘・願いごと。
func TestNewTexts(t *testing.T) {
	setupGame(t)
	check := func(s string) {
		if w := dispWidth(s); s == "" || w > 58 {
			t.Errorf("長さがおかしい（%d 桁）: %q", w, s)
		}
	}
	for _, l := range append([][]string{REPORTS, WISHES, DISHES}, REGION_DISHES...) {
		seen := map[string]bool{}
		for _, s := range l {
			check(s)
			if seen[s] {
				t.Errorf("同じ文がある: %s", s)
			}
			seen[s] = true
		}
	}
	if len(REGION_DISHES) != len(REGIONS) {
		t.Fatal("地方と料理の数が合わない")
	}
	foes, _, _ := zukanWant()
	for k := range foes {
		check(epitaphFoe(k))
	}
	for _, j := range JOBS {
		check(EPITAPH_JOB[j.Name])
	}

	// 未読のバグレポートから出て、全部集まる
	t.Setenv("HERO_EPISODE", "dig")
	st, adv := newGame(0)
	found := 0
	for i := int64(0); i < 1500 && found < len(REPORTS); i++ {
		p, _ := play(st, adv, 1797622000+i*CYCLE)
		if p.Kind == "dig" && p.Find.Name == BUG_REPORT {
			found++
			if n := len(advL(adv, "reports").a); n != found {
				t.Fatalf("%d 通目なのに、記録は %d 通", found, n)
			}
		}
	}
	if found != len(REPORTS) {
		t.Errorf("%d 通しか出ない", found)
	}

	// 料理は、地方のものも、いつものも出る。記録と表示が同じになる
	t.Setenv("HERO_EPISODE", "cook")
	for r := range REGIONS {
		st, adv := newGame(0)
		local := 0
		for i := int64(0); i < 60; i++ {
			adv.Set("steps", I(REGIONS[r].At))
			before := advD(adv, "dishes").Copy()
			p, _ := play(st, adv, 1797622000+i*CYCLE)
			if p.Kind != "cook" {
				continue
			}
			if gi(advD(adv, "dishes"), p.Dish) != gi(before, p.Dish)+1 {
				t.Fatalf("%s が記録されない", p.Dish)
			}
			for _, d := range REGION_DISHES[r] {
				if d == p.Dish {
					local++
				}
			}
		}
		if local < 20 || local > 55 {
			t.Errorf("%s: 名物料理が %d 回", REGIONS[r].Name, local)
		}
	}

	// 墓碑銘は、代替わりのときに刻まれ、墓と冒険の書で同じになる
	st, adv = newGame(0)
	t.Setenv("HERO_EPISODE", "")
	play(st, adv, 1797622000)
	passOn(st, adv, gd(adv, "hero"), &Plan{Kind: "battle", Ename: "あかいこうもり"}, cycleNo(1797622000), 1797622000)
	a := advL(adv, "ancestors").a[0].(*Dict)
	if e := gs(a, "epitaph"); e == "" || e != epitaphOf(graveOwner(adv, gd(adv, "grave"))) {
		t.Errorf("墓碑銘が合わない: %q", e)
	}
	// 刻まれていない古い記録でも読める
	old := dictOf("gen", I(1), "name", "アルト", "job", "騎士", "lv", I(6), "cause", "へび", "kills", I(28), "cycles", I(173))
	if e := epitaphOf(old); e == "" || e != epitaphOf(old) {
		t.Error("古い記録の墓碑銘が読めない")
	}
}

// ゴールドは持ち物にならず、所持金にまとまる。前の版で持ち物に入った分も、読み込むと所持金へ移る。
func TestGoldIsNotAnItem(t *testing.T) {
	setupGame(t)
	t.Setenv("HERO_EPISODE", "xmas")
	st, adv := newGame(0)
	got := false
	for k := 0; k < 200 && !got; k++ {
		before, earned := gi(adv, "gold"), gi(adv, "earned")
		p, _ := play(st, adv, 1797622000+int64(k)*CYCLE)
		if p.Kind != "xmas" {
			continue
		}
		if g, ok := goldItem(p.Item); ok {
			got = true
			if gi(adv, "gold") != before+g || gi(adv, "earned") != earned+g {
				t.Errorf("贈り物の %s が所持金に入らない: %d → %d", p.Item, before, gi(adv, "gold"))
			}
		}
	}
	if !got {
		t.Fatal("ゴールドの贈り物が出なかった")
	}
	if advD(adv, "items").Has("20ゴールド") {
		t.Error("持ち物に 20ゴールド がある")
	}

	old := dictOf("xp", I(0), "adv", dictOf("gold", I(100), "earned", I(500),
		"items", dictOf("20ゴールド", I(10), "やくそう", I(2)),
		"grave", dictOf("gold", I(30), "items", dictOf("20ゴールド", I(2), "ひかるいし", I(1)))))
	a := advOf(old)
	if gi(a, "gold") != 300 || gi(a, "earned") != 700 || advD(a, "items").Has("20ゴールド") || gi(advD(a, "items"), "やくそう") != 2 {
		t.Errorf("持ち物のゴールドがまとまらない: gold=%d earned=%d items=%v", gi(a, "gold"), gi(a, "earned"), advD(a, "items").keys)
	}
	gr := gd(a, "grave")
	if gi(gr, "gold") != 70 || gd(gr, "items").Has("20ゴールド") || gi(gd(gr, "items"), "ひかるいし") != 1 {
		t.Errorf("墓の持ち物のゴールドがまとまらない: %d", gi(gr, "gold"))
	}
	if a2 := advOf(old); gi(a2, "gold") != 300 {
		t.Errorf("読み込むたびに増える: %d", gi(a2, "gold"))
	}
}
