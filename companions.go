package main

// 仲間。こいぬ・ねこ・ぷるぷるに加えて、ふくろう（夜にだけ会える）・ちびドラゴン（何度も戦ううちに なつく）・
// ようせい（ダンジョンの泉にいる）がいる。どの仲間も、出会いを重ねたうえで、最後は運しだいで加わる。

const (
	OWL_JOIN       = 12   // ふくろうに会う回数
	JOIN_CHANCE    = 0.25 // 会う回数が足りたあと、1 回ごとに仲間になる確率
	DRAKE_KILLS    = 5    // ちびドラゴンを何度たおすと、なつくようになるか
	DRAKE_CHANCE   = 0.15 // そのあと、勝つたびに仲間になる確率
	SLIME_CHANCE   = 0.015
	BOND_STEP      = 40 // きずな Lv n には 40×n×n 周期かかる（Lv10 で約 27 時間の作業）
	BOND_VERSION   = 2  // v1.5.0 までは 10×n×n だった
	BOND_OLD_SCALE = 4
)

var DRAKE_PAL = Pal{'R': 167, 'Y': 223}

func init() {
	PET_NAME["owl"], PET_NAME["drake"], PET_NAME["fairy"] = "ふくろう", "ちびドラゴン", "ようせい"
	BOND_TALK["owl"] = []string{"ふくろうが 肩の上で 首を かしげた", "ふくろうが 夜道を 見はってくれている", "ふくろう「ほう」（わかっている、らしい）"}
	BOND_TALK["drake"] = []string{"ちびドラゴンが 小さな 火で 焚き火を つけた", "ちびドラゴンの 翼が すこし 大きくなった", "ちびドラゴン「きゅるる！」（えっへん、らしい）"}
	BOND_TALK["fairy"] = []string{"ようせいが 髪に 花を さしてくれた", "ようせいの 光で 夜道が 明るい", "ようせい「ふふっ」（だいじょうぶ、らしい）"}
	PARTY_TALK["owl"] = []string{"ふくろう「ほう… ほう…」", "ふくろうが 遠くを じっと 見ている", "ふくろうは 昼間は ねむそうだ"}
	PARTY_TALK["drake"] = []string{"ちびドラゴン「きゅっ！」", "ちびドラゴンが 火の粉を ふいた", "ちびドラゴンが ぱたぱた 飛んでいる"}
	PARTY_TALK["fairy"] = []string{"ようせいが くるくる 回っている", "ようせい「こっちよ！」", "ようせいの 羽が きらきら 光る"}
}

// joinRoll は、会う回数が足りたあと、この出会いで仲間になるか（同じ周期なら、何度呼んでも同じ答え）。
func joinRoll(n int64, who string) bool {
	salt := map[string]int{"puppy": 3, "cat": 5, "owl": 7}[who]
	return NewPyRandomV(add(mul(I64(n), I(9001)), I(salt))).Random() < JOIN_CHANCE
}

// willJoin は、周期 n の出会いで who が仲間になるか（met は、この出会いを数える前の回数）。
func willJoin(n int64, who string, met, need int) bool {
	return met+1 >= need && joinRoll(n, who)
}

// migrateBond は、v1.5.0 までの きずなを、新しい上がり方へ写す（今の Lv は下がらない）。
func migrateBond(a *Dict) {
	if gi(a, "bond_v") >= BOND_VERSION {
		return
	}
	b := advD(a, "bond")
	for _, k := range b.keys {
		b.Set(k, I(gi(b, k)*BOND_OLD_SCALE))
	}
	a.Set("bond_v", I(BOND_VERSION))
}

// drawPet は、新しい仲間の絵を描く。描いたら true。
func drawPet(f *Field, who string, step bool, x int) bool {
	switch who {
	case "owl":
		if step {
			f.blit(SOWL_2, x, nil, 0)
		} else {
			f.blit(SOWL, x, nil, 0)
		}
	case "drake":
		if step {
			f.blit(SDRAGON_2, x, DRAKE_PAL, 0)
		} else {
			f.blit(SDRAGON, x, DRAKE_PAL, 0)
		}
	case "fairy":
		if step {
			f.blit(SFAIRY_2, x, nil, 0)
		} else {
			f.blit(SFAIRY, x, nil, 0)
		}
	default:
		return false
	}
	return true
}

// drawOwl は、夜に ふくろうと出会う場面。
func drawOwl(f *Field, p *Plan, t int, hero Sprite, bubble string, contact, far int, adv, res *Dict, n int64) (Sprite, string) {
	s0, s1 := p.Stop[0], p.Stop[1]
	switch {
	case t < s0:
		f.blit(flip(SOWL_2), come(t, 0, s0, contact, far), nil, 0)
		if t >= 6 {
			bubble = "ほう… ほう…"
		}
	case t < s1:
		hero = HERO_WALK[0]
		f.blit(flip(SOWL), contact, nil, 0)
		joined := truthy(res.Get("joined")) || (!truthy(adv.Get("owl_joined")) && willJoin(n, "owl", gi(adv, "owl"), OWL_JOIN))
		switch {
		case t < s0+4:
			bubble = "木の枝に ふくろうが いる"
		case joined:
			bubble = "ふくろうが 肩に とまった！ なかまになった！"
		case gi(adv, "owl")+1 >= OWL_JOIN:
			bubble = "ふくろうは こちらを じっと 見ている… もうすこしだ"
		default:
			bubble = "ふくろうは しばらく 見ていたが、夜空へ 飛んでいった"
		}
	}
	return hero, bubble
}
