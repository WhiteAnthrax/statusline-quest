package main

// 戦い・分かれ道・墓の描画と、冒険の書の「冒険者」の部分。

func init() {
	for _, e := range REGION_ENEMIES {
		ENEMIES[e.Name] = e.Art
		ENEMY_TALK[e.Name] = e.Talk
	}
}

// beatAt は、周期の t 秒目に見せる戦いの 1 手。戦いの最中でなければ nil。
func beatAt(cyc *Dict, p *Plan, t int) *Beat {
	if cyc == nil || !fightKind(p.Kind) || t < FIGHT_AT {
		return nil
	}
	l, ok := cyc.Get("beats").(*List)
	if !ok || t-FIGHT_AT >= len(l.a) {
		return nil
	}
	b, ok := l.a[t-FIGHT_AT].(*List)
	if !ok || len(b.a) != 4 {
		return nil
	}
	pose, _ := b.a[0].(string)
	text, _ := b.a[1].(string)
	hp, _ := intOf(b.a[2])
	en, _ := intOf(b.a[3])
	return &Beat{pose, text, int(hp), int(en)}
}

// fightLabel は、戦いの間だけ右端に出す短い表示（自分の HP と敵の残り体力）。
func fightLabel(adv, st *Dict, b *Beat, p *Plan) string {
	lv := heroLevel(st)
	mx := maxHP(jobOf(gs(gd(adv, "hero"), "job")), lv)
	if b.Pose == "d" {
		return "HP0"
	}
	s := "HP" + itoa(min(b.HP, mx)) + "/" + itoa(mx)
	if b.Enemy >= 0 {
		n := (b.Enemy + 19) / 20
		s += tr(" 敵") + repeatStr("■", n) + repeatStr("□", 5-n)
	}
	return s
}

func foeArt(p *Plan) ([2]Sprite, Pal) {
	switch p.Kind {
	case "guardian":
		for _, g := range GUARDIANS {
			if g.Name == p.Ename {
				return g.Art, nil
			}
		}
	case "dragon":
		return [2]Sprite{SDRAGON, SDRAGON_2}, nil
	case "dboss":
		return DUNGEONS[clampInt(p.Region, 0, len(DUNGEONS)-1)].Art, nil
	case "golden":
		return ENEMIES["ぷるぷる"], GOLD_PAL
	}
	if s, ok := SPECIAL_ENEMIES[p.Ename]; ok {
		return s, nil
	}
	art, ok := ENEMIES[p.Base]
	if !ok {
		art = ENEMIES["ぷるぷる"]
	}
	if p.Base == "ぷるぷる" {
		return art, p.Jelly.Pal
	}
	if s, ok := SHINY[p.Base]; ok && p.Ename == s.Name {
		return art, s.Pal
	}
	return art, nil
}

func drawFight(f *Field, p *Plan, t int, hero Sprite, bubble string, contact, far int, adv, res *Dict) (Sprite, string) {
	art, pal := foeArt(p)
	cyc := gd(adv, "cyc")
	if t < FIGHT_AT {
		cont := truthy(gdGet(cyc, "cont"))
		if t >= 6 || cont {
			x := contact
			if !cont {
				x = come(t, 6, FIGHT_AT, contact, far)
			} else if t < FIGHT_AT-2 {
				hero = HERO_WALK[0]
			}
			f.blit(flip(art[t%2]), x, pal, 0)
			switch {
			case cont:
				bubble = p.Ename + "との 戦いは つづく…！"
			case p.Kind == "guardian":
				bubble = GUARDIANS[p.Region].Intro
			case p.Kind == "dboss":
				bubble = DUNGEONS[clampInt(p.Region, 0, len(DUNGEONS)-1)].Intro
			case p.Kind == "dragon" && t < 11:
				bubble = "なにか大きな影が…"
			default:
				bubble = p.Ename + "があらわれた！" + map[string]string{"rare": "　おそろしい気配…", "hard": "　かたそうだ",
					"fast": "　すばしこそうだ", "poison": "　毒に 気をつけろ", "thief": "　財布に 気をつけろ", "curse": "　目を あわせるな"}[p.Trait]
				if et, ok := ENEMY_TALK[p.Base]; t >= 11 && ok && (p.Kind == "battle" || p.Kind == "dbattle") {
					bubble = p.Ename + et[p.Etalk%len(et)]
				}
			}
		}
		return hero, bubble
	}
	b := beatAt(cyc, p, t)
	if b == nil {
		return hero, bubble
	}
	hero = HERO_WALK[0]
	switch b.Pose {
	case "a":
		hero = SHERO_ATTACK
		f.blit(flip(flash(art[0])), contact, nil, 0)
	case "m":
		hero = SHERO_ATTACK
		f.blit(flip(flash(art[0])), contact, Pal{'W': PAL['O']}, 0)
	case "p", "f":
		f.blit(SPOOF, contact, nil, 0)
	case "r":
		hero = flip(HERO_WALK[t%2])
		f.blit(flip(art[0]), contact+8, pal, 0)
	case "c":
		f.blit(SCHEST_CLOSED, contact, nil, 0)
	case "o":
		f.blit(SCHEST_OPEN, contact, nil, 0)
	case "x":
		f.blit(SMIMIC, contact, nil, 0)
	case "w":
		hero = SHERO_ATTACK
		f.blit(flash(SMIMIC), contact, nil, 0)
	case "d", "h", "g", "e":
		f.blit(flip(art[t%2]), contact, pal, 0)
	case "k":
		hero = SHERO_SLEEP
		f.blit(flip(art[t%2]), contact, pal, 0)
	case "s":
		hero = SHERO_SLEEP
		who, wpal := rescueArt(adv, gs(gd(cyc, "out"), "rescued"))
		f.blit(who, contact, wpal, 0)
	case "n":
		if b.Enemy >= 0 {
			f.blit(flip(art[t%2]), contact, pal, 0)
		}
	}
	return hero, b.Text
}

func drawQuest(f *Field, p *Plan, t int, hero Sprite, bubble string, contact, far int, adv *Dict) (Sprite, string) {
	spr := SSIGN
	if p.Kind == "grave" {
		spr = SGRAVE
	}
	if t < 12 {
		f.blit(spr, come(t, 0, 12, contact, far), nil, 0)
		return hero, bubble
	}
	if t >= p.Stop[1] {
		return hero, bubble
	}
	f.blit(spr, contact, nil, 0)
	hero = HERO_WALK[0]
	if p.Kind == "grave" {
		switch g := gd(adv, "grave"); {
		case t < 14:
			bubble = "これは… 先代の 墓だ"
		case g != nil && t < 17:
			bubble = "『" + itoa(gi(g, "gen")) + " 代目 " + gs(g, "job") + " " + gs(g, "name") + "』"
		case g != nil && t < 24:
			bubble = "『" + epitaphOf(graveOwner(adv, g)) + "』"
		default:
			bubble = "（手を あわせた）"
		}
		return hero, bubble
	}
	fork := gd(gd(adv, "cyc"), "fork")
	fk := forkOf(gs(fork, "id"))
	if fk == nil {
		return hero, bubble
	}
	ch := fk.A
	if gi(fork, "pick") == 2 {
		ch = fk.B
	}
	switch {
	case t < 16:
		bubble = fk.Text
	case t < 20:
		bubble = fk.A.Label + "か、" + fk.B.Label + "か…"
	case t < 23:
		bubble = gs(gd(adv, "hero"), "name") + "は 決めた。「" + ch.Label + "」！"
	default:
		bubble = ch.Result
	}
	return hero, bubble
}

// graveOwner は、墓の主の記録。墓碑銘が刻まれていない古い墓は、先祖の記録から読む。
func graveOwner(adv, g *Dict) *Dict {
	if gs(g, "epitaph") == "" {
		for _, v := range advL(adv, "ancestors").a {
			if a, ok := v.(*Dict); ok && gi(a, "gen") == gi(g, "gen") {
				return a
			}
		}
	}
	return g
}

// ---------------------------------------------------------------- 冒険の書
func heroLine(st, adv *Dict, lv int) string {
	h := gd(adv, "hero")
	if h == nil {
		return "冒険者: まだ 旅に 出ていない"
	}
	j := jobOf(gs(h, "job"))
	s := itoa(gi(h, "gen")) + " 代目 " + j.Name + "の " + gs(h, "name") +
		"  HP " + itoa(min(gi(h, "hp"), maxHP(j, lv))) + "/" + itoa(maxHP(j, lv)) +
		"  MP " + itoa(min(gi(h, "mp"), maxMP(j, lv))) + "/" + itoa(maxMP(j, lv))
	if inj := gd(h, "inj"); inj != nil {
		s += "  " + INJURIES[gs(inj, "kind")].Name + "（" + INJURIES[gs(inj, "kind")].Effect + "）"
	}
	if gi(h, "poison") > 0 {
		s += "  毒"
	}
	return s + "\n  必殺技「" + j.Skill + "」 " + j.About
}

func gearLine(adv *Dict) string {
	return "剣の きたえ ＋" + itoa(gi(adv, "forge")) + "/" + itoa(FORGE_MAX) + "（ほしのかけら 3 つで 村のかじ屋が きたえる）" +
		"  鎧 ＋" + itoa(gi(adv, "guard")) + "/" + itoa(GUARD_MAX) + "（ひかるいし 3 つ）"
}

func questBook(adv *Dict, region int, C, G, D, R string) []string {
	var out []string
	line := "  この地方の主: " + GUARDIANS[region].Name
	if g := gd(adv, "gate"); g != nil && gi(g, "max") > 0 {
		line += "（戦いの とちゅう。残り体力 " + itoa(gi(g, "hp")*100/gi(g, "max")) + "%）"
	} else if _, at := atGate(adv); at {
		line += "（すぐ そこに いる。支度が できたら 挑む）"
	}
	out = append(out, line)
	if n := gi(adv, "allies"); n > 0 {
		out = append(out, "  助けた者たち: "+itoa(n)+" 人（主との戦いに かけつける）")
	}
	out = append(out, C+"結末"+R)
	for _, e := range ENDINGS {
		if n := gi(advD(adv, "endings"), e.Key); n > 0 {
			out = append(out, "  "+G+e.Name+R+" ×"+itoa(n))
		} else {
			out = append(out, "  "+D+"？？？ （"+e.Hint+"）"+R)
		}
	}
	if l := advL(adv, "ancestors"); len(l.a) > 0 {
		out = append(out, C+"先祖たち"+R+"  これまでに "+itoa(gi(adv, "deaths"))+" 人")
		for i := len(l.a) - 1; i >= 0 && i >= len(l.a)-8; i-- {
			a, ok := l.a[i].(*Dict)
			if !ok {
				continue
			}
			out = append(out, "  "+itoa(gi(a, "gen"))+" 代目 "+gs(a, "job")+"の "+gs(a, "name")+" Lv"+itoa(gi(a, "lv"))+
				"  "+REGIONS[clampInt(gi(a, "region"), 0, len(REGIONS)-1)].Name+"で "+gs(a, "cause")+"に たおれた"+
				"  "+D+"（"+itoa(gi(a, "kills"))+" 体たおし、"+itoa(gi(a, "cycles")/2)+" 分 旅をした）"+R,
				"      『"+epitaphOf(a)+"』")
		}
		if g := gd(adv, "grave"); g != nil {
			out = append(out, "  "+D+gs(g, "name")+"の 形見が どこかの 墓に 残っている"+R)
		}
	}
	if j := gs(adv, "next_job"); j != "" {
		out = append(out, "  次の代は "+j+" に なる")
	}
	return out
}
