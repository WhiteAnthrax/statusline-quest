package main

// ダンジョン。旅の途中でまれに入口が見つかり、冒険者が自分で入るかどうかを決める。
// 中では 1 周期に 1 部屋ずつ進み（そのあいだ大陸の旅は進まない）、最深部の主を倒すと宝物庫に着く。
// 中で拾った物は外へ出たときに持ち帰る。たおれて助けられたときは、半分を落としてくる。

const (
	DUNGEON_WAIT   = 300   // 前のダンジョンから、次の入口が見つかるようになるまでの周期（約 2 時間半の作業）
	DUNGEON_FIND   = 0.005 // 待ったあと、1 周期ごとに入口が見つかる確率（平均で約 1 時間40分）
	FAIRY_CHANCE   = 0.5   // 泉に ようせいが いる確率（ダンジョンが まれなので 高め）
	DUNGEON_RESTS  = 2     // 主の前で休める回数
	DUNGEON_DEEP   = 10    // いちばん深いダンジョンの部屋数
	DUNGEON_GOLD_X = 0.03  // 1 部屋進むごとの、敵の強さの上がり方
)

type Dungeon struct {
	Name, Enter                    string
	Boss, Trait, Intro, Attack     string
	Last                           string // 主を倒したときの台詞
	Treasure, Power                string // ここでしか手に入らない宝と、その力
	Wall, WallD, Floor, FloorD, Fg int
	Art                            [2]Sprite
}

// DUNGEONS は REGIONS と同じ順（地方ごとに 1 つ）。
var DUNGEONS = []Dungeon{
	{"古井戸の底", "古い井戸に はしごが かかっている… 下りてみよう", "井戸の大ガエル", "strong",
		"井戸の 底で、大ガエルが のどを ふくらませた！", "の したの むち！", "大ガエルは ぽちゃんと 水に もぐった",
		"しるべの角笛", "逃げるときに 道を 示す", 239, 236, 243, 240, 231, enemyArt(Sprite{
			"............", "............", "..VVVV......", "..VWWV......",
			"..VWkV......", "VVVVVVVVVVVV", "VVVVVVVVVVVV", "VVVVVVVVVVVV",
			"VVRRRRRRRRRR", "VVVVVVVVVVVV", "VVVVYYYYYYYY", "VVVVYYYYYYYY",
			"..VVVVYYYYYY", "..VVVVYYYYYY", "VVVV..VVVVVV", "VVVVVV..VVVV"})},
	{"古木のうろ", "大樹の 根もとに、ぽっかり 穴が あいている… 入ってみよう", "からみ根の主", "curse",
		"根が ほどけて、からみ根の主が 目を さました！", "の からみつく 根！", "根は ほどけて、ただの 木に もどった",
		"ほどけた糸玉", "迷わずに 罠を よける", 58, 52, 94, 58, 231, enemyArt(Sprite{
			"LL........LL", "..LL....LL..", "....LLLLLL..", "..LLLLLLLLLL",
			"LLLLLLLLLLLL", "LLLLRRLLLLLL", "LLLLRRLLLLLL", "LLLLLLLLLLLL",
			"TTLLLLkkkkLL", "TTLLLLkkkkLL", "..LLLLLLLLLL", "LL..LLLLLLLL",
			"LL..LLLLLLLL", "..LLLL..LLLL", "LLLL..LLLL..", "LL..LLLL..LL"})},
	{"砂に沈んだ神殿", "砂の あいだから 神殿の 屋根が のぞいている… 入ってみよう", "千本足の大ムカデ", "poison",
		"柱の かげから、千本の 足の 音が せまってくる！", "の 毒の あご！", "大ムカデは 砂の すきまへ にげていった",
		"みどりの宝珠", "戦いの あと 傷を いやす", 137, 94, 180, 137, 16, enemyArt(Sprite{
			"............", "............", "RR..........", "..RR........",
			"..jjjj......", "jjjjjjjjjjjj", "jjYYjjjjjjjj", "jjjjjjjjjjjj",
			"..jjjjjjjjjj", "jj..jj..jj..", "..jjjjjjjjjj", "jj..jj..jj..",
			"..jjjjjjjjjj", "jj..jj..jj..", "....jjjjjjjj", "..jj..jj..jj"})},
	{"氷の洞窟", "氷の 壁に、青く 光る 洞窟が ある… 入ってみよう", "止まった時の亡霊", "heal",
		"時計の 音が 止まった… 亡霊が こちらを 見ている！", "の こおる 指先！", "亡霊は ふたたび 時を きざみはじめた",
		"とけない氷の鍵", "かぎの かかった 宝箱を 開ける", 24, 17, 110, 67, 231, enemyArt(Sprite{
			"......AAAAAA", "....AAAAAAAA", "..AAAAAAAAAA", "..AAkkAAAAAA",
			"..AAkkAAAAAA", "AAAAAAAAAAAA", "AAAAAAAAkkkk", "AAAAAAAAAAAA",
			"AAAAWWWWWWWW", "AAAAWWkkkkWW", "AAAAWWWWkkWW", "AAAAWWWWWWWW",
			"..AAAAAAAAAA", "..AAAAAAAAAA", "AA..AA..AAAA", "AA..AA..AA.."})},
	{"溶岩の坑道", "古い 坑道が 山の 奥へ のびている… 入ってみよう", "ようがんトカゲの長", "strong",
		"溶岩が わきあがり、トカゲの長が すがたを 見せた！", "の ようがんの 息！", "トカゲの長は 溶岩の 中へ 帰っていった",
		"消えない手順書", "たおれたとき 助けが 来やすい", 52, 235, 239, 52, 231, enemyArt(Sprite{
			"............", "....RRRR....", "..RRRRRRRR..", "..RRYYRRRRRR",
			"..RRkYRRRRRR", "RRRRRRRRRRRR", "RRRRRROOOOOO", "..RRRRRRRRRR",
			"RRRRRROOOOOO", "RRRROOOOOOOO", "RRRROOYYYYYY", "RRRROOYYYYYY",
			"RR..RROOOOOO", "RR..RROOOOOO", "....RRRR..RR", "..RRRR....RR"})},
	{"星の地下迷宮", "丘の 下に、星の 光が もれる 階段が ある… 下りてみよう", "迷宮の番人", "hard",
		"角の ある 番人が、迷宮の 出口を ふさいでいる！", "の 大斧の 一撃！", "番人は 道を あけ、深く 頭を 下げた",
		"星くずのランプ", "宝箱から 多く 見つける", 54, 17, 60, 54, 231, enemyArt(Sprite{
			"WW..........", "WW..........", "..WW..LLLLLL", "....LLLLLLLL",
			"....LLRRLLLL", "....LLLLLLLL", "......LLkkkk", "LLLLLLLLLLLL",
			"LLLLLLLLLLLL", "LLLLSSLLLLLL", "LL..LLLLLLLL", "SS..LLLLLLLL",
			"SS..llllllll", "....LLLL..LL", "....LLLL..LL", "..LLLLLL..LL"})},
}

// DUNGEON_FOES は、どのダンジョンにも出る敵。地方の敵にまじって出る。
var DUNGEON_FOES = []RegionEnemy{
	{"スケルトン", nil, "strong", enemyArt(Sprite{
		"........", "....WWWW", "..WWWWWW", "..WWkkWW",
		"..WWkkWW", "....WWWW", "....WWkk", "......WW",
		"WW..WWWW", "..WWkkWW", "....WWWW", "....kkWW",
		"....WWWW", "....WW..", "....WW..", "..WWWW.."}),
		[]string{"は かたかた 骨を 鳴らしている", "は むかしの 冒険者の なれのはてだ", "は 落とした 剣を さがしている"}},
	{"おおぐも", nil, "poison", enemyArt(Sprite{
		"........", "........", "........", "kk....kk",
		"..kk..kk", "....kkkk", "kk..DDDD", "..kkDDDD",
		"....DDRR", "kkkkDDDD", "....DDDD", "..kk..DD",
		"kk....kk", "..kk....", "kk......", "........"}),
		[]string{"は 天井から ぶらさがっている", "は 糸を はりめぐらせている", "の 目が 八つ 光った"}},
	{"どぶねずみ", nil, "thief", enemyArt(Sprite{
		"........", "........", "........", "........",
		"........", "EE......", "EEEE....", "..EEEE..",
		"....EEEE", "..EEEEEE", "EEEEkkEE", "EEEEEEEE",
		"EEEEEEEE", "..EEEEEE", "....EE..", "..EE...."}),
		[]string{"は ちゅうちゅう さわいでいる", "は 財布の においを かいでいる", "は 仲間を 呼びに いった"}},
	{"ガーゴイル", nil, "hard", enemyArt(Sprite{
		"EE......", "EEEE....", "EEEEEE..", "EEEEEEGG",
		"..EEGGGG", "....GGRR", "....GGGG", "EE..GGkk",
		"EEEEGGGG", "EEEEGGGG", "EE..GGGG", "....GGGG",
		"....GG..", "....GGGG", "..GGGG..", "..GG...."}),
		[]string{"は 石像の ふりを している", "は 翼を すこし 動かした", "は 千年 ここを 守っている"}},
}

var DUNGEON_KINDS = []string{"dgate", "dbattle", "dboss", "dchest", "dtrap", "dspring", "dwalk", "drest", "dexit", "dtreasure"}

// dungeonKind は、ダンジョンの中の出来事か（入口は外なので含めない）。
func dungeonKind(k string) bool {
	for _, d := range DUNGEON_KINDS[1:] {
		if d == k {
			return true
		}
	}
	return false
}

func init() {
	EXTRA_EPISODES = append(EXTRA_EPISODES, DUNGEON_KINDS...)
	EXTRA_EPISODES = append(EXTRA_EPISODES, "owl")
	for _, e := range DUNGEON_FOES {
		ENEMIES[e.Name] = e.Art
		ENEMY_TALK[e.Name] = e.Talk
	}
}

// 中の様子の絵。
var (
	SDOOR = Sprite{
		"................", "................", "....EEEEEEEE....", "..EEEEEEEEEEEE..",
		"..EEkkkkkkkkEE..", "EEEkkkkkkkkkkEEE", "EEkkkkkkkkkkkkEE", "EEkkkkkkkkkkkkEE",
		"EEkkkkkkkkkkkkEE", "EEkkkkkkkkkkkkEE", "EEkkkkkkkkkkkkEE", "EEkkkkkkkkkkkkEE",
		"EEkkkkkkkkkkkkEE", "EEkkkkkkkkkkkkEE", "EEkkkkkkkkkkkkEE", "EEEEEEEEEEEEEEEE"}
	SSPRING = Sprite{
		"................", "................", "................", "................",
		"................", "................", "................", "................",
		"......AAAA......", "....AAUUUUAA....", "..EEEEEEEEEEEE..", "..EUUUUUUUUUUE..",
		"..EUUAUUUUAUUE..", "..EEEEEEEEEEEE..", "....EEEEEEEE....", "....EEEEEEEE...."}
	STRAP = Sprite{
		"................", "................", "................", "................",
		"................", "................", "................", "................",
		"................", "................", "..E...E...E...E.", "..E...E...E...E.",
		".EEE.EEE.EEE.EEE", ".EEE.EEE.EEE.EEE", "EEEEEEEEEEEEEEEE", "kkkkkkkkkkkkkkkk"}
	SHOARD = Sprite{
		"................", "................", "................", "................",
		"................", "................", "......YYYY......", "....YYKKYYYY....",
		"...YYYYYYKKYY...", "..YYKKYYYYYYYY..", ".YYYYYYKKYYYKKY.", "YYYYYYYYYYYYYYYY",
		"KKYYYYKKYYYYYYKK", "YYYYYYYYYYYYYYYY", "LLLLLLLLLLLLLLLL", "LLLLLLLLLLLLLLLL"}
	SOWL = Sprite{
		"................", "................", "................", "................",
		"................", "................", "........CC..CC..", "........CCCCCC..",
		"........CYkYCC..", "........CCCCCC..", "......CCCCCCCC..", "......CCWWCCCC..",
		"......CCWWCCCC..", "........CCCC....", "........Y..Y....", "................"}
	SOWL_2 = Sprite{
		"................", "................", "................", "................",
		"................", "........CC..CC..", "........CCCCCC..", "........CYkYCC..",
		"........CCCCCC..", "....CCCCCCCCCC..", "......CCWWCCCC..", "......CCWWCCCC..",
		"........CCCC....", "........Y..Y....", "................", "................"}
	SFAIRY = Sprite{
		"................", "................", "................", "................",
		"................", "................", "....WW..........", "..WWWWWW..MM....",
		"....WWWWMMMMMM..", "......WWMMSSMM..", "......WWMMSSMM..", "....WWWW..MM....",
		"..WWWW....MM....", "........MM..MM..", "................", "................"}
	SFAIRY_2 = Sprite{
		"................", "................", "................", "................",
		"................", "..WWWW..........", "....WWWW..MM....", "......WWMMMMMM..",
		"......WWMMSSMM..", "....WWWWMMSSMM..", "..WWWW....MM....", "..........MM....",
		"........MM..MM..", "................", "................", "................"}
)

// ダンジョンの景色の物（scenery.go の PROPS に足す）。
func init() {
	PROPS["torch"] = Prop{
		A: []string{"", "...oo...", "..oOOo..", "...OO...", "..EEEE..", "...ll...", "...ll...", "...ll..."},
		B: []string{"", "..o.....", "...oOo..", "..oOO...", "..EEEE..", "...ll...", "...ll...", "...ll..."}}
	PROPS["chain"] = Prop{A: []string{"s.......", "ss......", ".s......", "ss......", "s.......", "ss......", ".s......", "ss......"}}
	PROPS["web"] = Prop{A: []string{"WWWWWWWW", "W.W..W..", "WW..W...", "W.WW....", "W..W....", "WW......", "W.......", "........"}}
	PROPS["crystal"] = Prop{A: []string{"", "", "....I...", "...IiI..", "..IiIIi.", "..IIiII.", ".VIIIIV.", "VVVVVVVV"}}
	PROP_PAL['E'] = 245
}

// DPLACES は DUNGEONS と同じ順。
var DPLACES = [][]Place{
	{
		{"しめった 石の 通路", "水の しずくが 落ちる 音がする", []string{"torch", "", "chain", "", "web"}, "s", 6},
		{"井戸の底の 広間", "上を 見ると、小さく 空が 見える", []string{"torch", "rock", "", "bones", ""}, "b", 5},
	},
	{
		{"根の 回廊", "天井から 根が たれさがっている", []string{"torch", "deadtree", "", "shroom", ""}, "T", 8},
		{"うろの 奥", "木の においが こもっている", []string{"shroom", "torch", "stump", "", ""}, "P", 6},
	},
	{
		{"柱の 地下道", "足音が よく ひびく", []string{"pillar", "torch", "", "broken", ""}, "D", 6},
		{"罠の 回廊", "床の 模様が あやしい…", []string{"torch", "bones", "", "pillar", ""}, "d", 5},
	},
	{
		{"氷の 回廊", "息が 白く こおる", []string{"icicle", "crystal", "", "icicle", ""}, "i", 8},
		{"こおった 滝", "滝が 流れた 形のまま こおっている", []string{"crystal", "", "icicle", "torch", ""}, "I", 6},
	},
	{
		{"古い 坑道", "トロッコの 線路が 奥へ つづいている", []string{"torch", "rock", "", "chain", ""}, "o", 6},
		{"溶岩だまり", "熱気で 目が かすむ", []string{"lava", "", "rock", "torch", ""}, "O", 5},
	},
	{
		{"星の 迷宮", "壁に 星座が 描かれている", []string{"crystal", "torch", "", "web", ""}, "Y", 8},
		{"鏡の間", "自分の すがたが いくつも うつる", []string{"crystal", "", "pillar", "crystal", ""}, "G", 6},
	},
}

// themeDungeon は、いま描いている場面がダンジョンの中なら、そのダンジョンの番号（外なら -1）。
var themeDungeon = -1

// dungeonField は、NewField の地面と空のかわりに、石の壁と床を描く。
func (f *Field) dungeonField(d Dungeon, scroll int64) {
	f.grass, f.path, f.fg = d.Wall, d.Floor, d.Fg
	for y := 0; y < FIELD_H; y++ {
		for x := 0; x < f.w; x++ {
			wx := int64(x) + scroll
			h := sceneHash(wx*31+int64(y), 9) % 100
			c := d.Wall
			switch {
			case y >= PATH_TOP:
				c = d.Floor
				if h < 8 {
					c = d.FloorD
				}
			case y%4 == 3, mod64(wx+int64(y/4%2*6), 12) == 0:
				c = d.WallD // 石の 目地
			case h < 4:
				c = d.WallD
			}
			f.px[y][x] = c
		}
	}
}

// ---------------------------------------------------------------- 入口
// dungeonFound は、この周期に入口が見つかるか。
func dungeonFound(adv *Dict, rng *PyRandom, forced string) bool {
	if forced == "dgate" {
		return true
	}
	if forced != "" {
		return false
	}
	addInt(adv, "dgn_wait", 1)
	return gi(adv, "dgn_wait") >= DUNGEON_WAIT && rng.Random() < DUNGEON_FIND
}

// dungeonDepth は、ダンジョンの部屋の数（主の部屋を除く）。浅いものが多く、ときどき深い。
func dungeonDepth(rng *PyRandom) int {
	return []int{2, 3, 3, 4, 4, 5, 5, 6, 7, 8, DUNGEON_DEEP}[rng.ChoiceIdx(11)]
}

// ---------------------------------------------------------------- 中の 1 部屋
// dungeonRoom は、ダンジョンの中で、この周期に何が起きるかを決める。
func dungeonRoom(st, adv, h *Dict, lv int, p *Plan, rng *PyRandom, cyc *Dict, forced string) {
	dg := gd(adv, "dgn")
	id := clampInt(gi(dg, "id"), 0, len(DUNGEONS)-1)
	room, depth := gi(dg, "room"), gi(dg, "depth")
	p.Region, p.Room = id, room
	hp := hpPct(h, lv)
	herbs := gi(advD(adv, "items"), "やくそう")
	info := NewDict()
	kind := ""
	switch {
	case room > depth:
		kind = "dtreasure"
	case room == depth && hp < 45 && gi(dg, "rest") < DUNGEON_RESTS:
		kind = "drest"
	case room == depth:
		kind = "dboss"
	case hp < 30 && herbs == 0:
		kind = "dexit"
	default:
		r := rng.Random()
		switch {
		case r < 0.45:
			kind = "dbattle"
		case r < 0.65:
			kind = "dchest"
		case r < 0.78:
			kind = "dtrap"
		case r < 0.88:
			kind = "dspring"
		default:
			kind = "dwalk"
		}
	}
	if dungeonKind(forced) {
		kind = forced
	}
	p.Kind = kind
	switch kind {
	case "dbattle":
		pool := append(enemiesIn(p.Region), DUNGEON_FOES...)
		e := pool[rng.ChoiceIdx(len(pool))]
		p.Ename, p.Base, p.Trait = e.Name, e.Name, e.Trait
	case "dboss":
		d := DUNGEONS[id]
		p.Ename, p.Base, p.Trait = d.Boss, d.Boss, d.Trait
		cyc.Set("cont", gi(dg, "bmax") > 0)
	case "dchest":
		chestOf(adv, h, p, rng, info)
	case "dtrap":
		trapOf(adv, h, lv, rng, info)
	case "dspring":
		// ようせいの抽選は、部屋を決めた乱数とは別の乱数で（続けて引くと、当たりにくい組み合わせになる）
		cn, _ := intOf(cyc.Get("n"))
		fr := NewPyRandomV(add(mul(I64(cn), I(7307)), I(41)))
		info.Set("fairy", !hasPet(adv, "fairy") && fr.Random() < FAIRY_CHANCE)
	case "dwalk":
		pl := DPLACES[id][rng.ChoiceIdx(len(DPLACES[id]))]
		info.Set("text", pl.Talk)
		if rng.Random() < 0.4 {
			info.Set("gold", I(rng.Randint(3, 10+3*id)))
		}
	}
	cyc.Set("room", I(room))
	cyc.Set("dg", info)
	p.Stop = dungeonStop(kind)
}

func dungeonStop(kind string) [2]int {
	switch kind {
	case "dgate", "dchest", "dtrap", "dspring", "dexit":
		return [2]int{12, 22}
	case "drest":
		return [2]int{12, 24}
	case "dtreasure":
		return [2]int{12, 26}
	case "dwalk":
		return [2]int{12, 16}
	}
	return [2]int{FIGHT_AT, FIGHT_AT}
}

var DCHEST_ITEMS = []string{"やくそう", "やくそう", "ひかるいし", "ほしのかけら", "ふしぎなかぎ", "せいすい", "あまいパン"}

// chestOf は、宝箱の中身を決める。かぎの かかった箱は、ふしぎなかぎ か 盗賊の 腕で 開く。
func chestOf(adv, h *Dict, p *Plan, rng *PyRandom, info *Dict) {
	region := p.Region
	gold := rng.Randint(20, 40) + 12*region + 4*p.Room
	if gi(advD(adv, "items"), "星くずのランプ") > 0 {
		gold = gold * 3 / 2
	}
	r := rng.Random()
	switch {
	case r < 0.15:
		info.Set("what", "mimic")
		info.Set("dmg", I(rng.Randint(8, 14)))
	case r < 0.4:
		key := gi(advD(adv, "items"), "とけない氷の鍵") > 0
		switch {
		case key || gs(h, "job") == "盗賊":
			info.Set("what", "locked_open")
			info.Set("gold", I(gold*2))
			info.Set("item", "ほしのかけら")
		case gi(advD(adv, "items"), "ふしぎなかぎ") > 0:
			info.Set("what", "locked_key")
			info.Set("gold", I(gold*2))
			info.Set("item", "ほしのかけら")
		default:
			info.Set("what", "locked")
		}
	case r < 0.5:
		info.Set("what", "empty")
	default:
		info.Set("what", "open")
		info.Set("gold", I(gold))
		info.Set("item", choiceS(rng, DCHEST_ITEMS))
	}
	if hasPet(adv, "owl") && rng.Random() < 0.15+0.02*float64(bondLv(adv, "owl")) {
		info.Set("owl", I(gold)) // ふくろうが かくし棚を 見つけた
	}
}

var TRAPS = []struct{ Name, Hit, Dodge string }{
	{"落とし穴", "落とし穴に 落ちた！", "落とし穴を ひょいと とびこえた"},
	{"矢の罠", "壁から 矢が とんできた！", "とんできた 矢を かわした"},
	{"落石", "天井の 石が 落ちてきた！", "落ちてくる 石を よけた"},
	{"毒の霧", "毒の 霧が ふきだした！", "息を とめて 霧を ぬけた"},
}

// trapOf は、罠に かかるかどうかと、そのいたでを決める。
func trapOf(adv, h *Dict, lv int, rng *PyRandom, info *Dict) {
	i := rng.ChoiceIdx(len(TRAPS))
	dodge := 0.3
	if gs(h, "job") == "盗賊" {
		dodge = 0.65
	}
	if gi(advD(adv, "items"), "ほどけた糸玉") > 0 {
		dodge += 0.15
	}
	owl := hasPet(adv, "owl") && rng.Random() < 0.2+0.03*float64(bondLv(adv, "owl"))
	info.Set("trap", I(i))
	switch {
	case owl:
		info.Set("owl", true)
	case rng.Random() < dodge:
		info.Set("dodge", true)
	default:
		mx := maxHP(jobOf(gs(h, "job")), lv)
		info.Set("dmg", I(max(1, mx*rng.Randint(10, 20)/100)))
		if i == 3 {
			info.Set("poison", true)
		} else if gd(h, "inj") == nil && rng.Random() < 0.15 {
			info.Set("inj", []string{"leg", "arm", "head"}[min(i, 2)])
		}
	}
}

// ---------------------------------------------------------------- 結果
// lootGold・lootItem は、ダンジョンで拾った物をいったん預かる（外へ出たときに渡す）。
func lootGold(adv, dg *Dict, g int) {
	if g < 0 {
		take := min(-g, gi(dg, "gold"))
		addInt(dg, "gold", -take)
		addGold(adv, g+take)
		return
	}
	addInt(dg, "gold", g)
}

func lootItem(dg *Dict, k string, n int) {
	if gd(dg, "items") == nil {
		dg.Set("items", NewDict())
	}
	if g, ok := goldItem(k); ok {
		addInt(dg, "gold", g*n)
		return
	}
	addInt(gd(dg, "items"), k, n)
}

// dungeonLeave は、ダンジョンを出る。拾った物のうち keep %を持ち帰り、その中身を文にして返す。
func dungeonLeave(adv *Dict, keep int) string {
	dg := gd(adv, "dgn")
	adv.Set("dgn", nil)
	adv.Set("dgn_wait", I(0))
	if dg == nil {
		return ""
	}
	var got []string
	if g := gi(dg, "gold") * keep / 100; g > 0 {
		addGold(adv, g)
		got = append(got, itoa(g)+"ゴールド")
	}
	if it := gd(dg, "items"); it != nil {
		for _, k := range it.keys {
			if n := gi(it, k) * keep / 100; n > 0 {
				addInt(advD(adv, "items"), k, n)
				got = append(got, k+"×"+itoa(n))
			}
		}
	}
	if len(got) == 0 {
		return ""
	}
	return joinDot(got)
}

func joinDot(xs []string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += "・"
		}
		s += x
	}
	return s
}

// dungeonFinish は、ダンジョンの中の 1 部屋の結果を反映する（戦いの結果は finishCycle が先に反映している）。
func dungeonFinish(adv, h *Dict, lv int, p *Plan, c *Dict, res *Dict, note func(string)) {
	dg := gd(adv, "dgn")
	if dg == nil {
		return
	}
	info := gd(c, "dg")
	o := gd(c, "out")
	next := func() { addInt(dg, "room", 1) }
	switch p.Kind {
	case "dbattle":
		next()
	case "dboss":
		switch {
		case truthy(gdGet(o, "win")):
			dg.Set("bmax", I(0))
			next()
		case truthy(gdGet(o, "fled")):
			hp, mx := gi(o, "foe_hp"), gi(o, "foe_max")
			dg.Set("bhp", I(hp+(mx-hp)/2))
			dg.Set("bmax", I(mx))
		default:
			dg.Set("bhp", I(gi(o, "foe_hp")))
			dg.Set("bmax", I(gi(o, "foe_max")))
		}
	case "dchest":
		switch gs(info, "what") {
		case "mimic":
			healHero(h, lv, -gi(info, "dmg"), 0)
			incKey(advD(adv, "kills"), "はこおばけ", I(1))
			lootGold(adv, dg, 15+5*p.Region)
		case "locked_key":
			addInt(advD(adv, "items"), "ふしぎなかぎ", -1)
			fallthrough
		case "open", "locked_open":
			lootGold(adv, dg, gi(info, "gold"))
			lootItem(dg, gs(info, "item"), 1)
		}
		if g := gi(info, "owl"); g > 0 {
			lootGold(adv, dg, g)
		}
		next()
	case "dtrap":
		if d := gi(info, "dmg"); d > 0 {
			h.Set("hp", I(max(1, gi(h, "hp")-d)))
		}
		if truthy(gdGet(info, "poison")) {
			h.Set("poison", I(6))
		}
		if k := gs(info, "inj"); k != "" {
			h.Set("inj", dictOf("kind", k, "left", I(INJURY_CYCLES)))
		}
		next()
	case "dspring":
		healHero(h, lv, 40, 40)
		h.Set("poison", I(0))
		if truthy(gdGet(info, "fairy")) && !hasPet(adv, "fairy") {
			adv.Set("fairy", true)
			res.Set("joined", true)
		}
		next()
	case "dwalk":
		lootGold(adv, dg, gi(info, "gold"))
		next()
	case "drest":
		healHero(h, lv, 30, 30)
		addInt(dg, "rest", 1)
	case "dexit":
		if s := dungeonLeave(adv, 100); s != "" {
			note("持ち帰った: " + s)
		}
	case "dtreasure":
		id := clampInt(gi(dg, "id"), 0, len(DUNGEONS)-1)
		d := DUNGEONS[id]
		items := advD(adv, "items")
		if !items.Has(d.Treasure) {
			lootItem(dg, d.Treasure, 1)
			res.Set("treasure", d.Treasure)
		} else {
			lootGold(adv, dg, 150*(id+1))
			lootItem(dg, "ほしのかけら", 2)
			lootItem(dg, "ひかるいし", 2)
		}
		incKey(advD(adv, "dungeons"), itoa(id), I(1))
		if s := dungeonLeave(adv, 100); s != "" {
			note("持ち帰った: " + s)
		}
	}
}

// ---------------------------------------------------------------- 助け
// RESCUERS は、たおれたときに助けに来る者。仲間は、いれば候補になる。
var RESCUERS = map[string]string{
	"puppy":    "こいぬが 村まで 助けを 呼びに 走った！",
	"cat":      "ねこが 旅の 僧侶を つれてきた！",
	"slime":    "ぷるぷるが 体で つつんで まもってくれた！",
	"owl":      "ふくろうが 鳴いて 敵を まどわせた！",
	"drake":    "ちびドラゴンが 炎で 敵を おいはらった！",
	"fairy":    "ようせいが 光の 粉を ふりかけてくれた！",
	"monk":     "旅の 僧侶が 通りかかり、いのってくれた！",
	"merchant": "商人が 荷車に のせて 運んでくれた！",
	"villager": "村の 人たちが 運んでくれた！",
	"ally":     "前に 助けた 者が、恩を 返しに 来てくれた！",
	"ancestor": "先代の 声が した…「まだ 来るな」",
	"party":    "通りがかった 冒険者たちが 外まで 運んでくれた！",
}

// RESCUE_FEE は、お礼を わたす相手。
var RESCUE_FEE = map[string]bool{"monk": true, "merchant": true, "villager": true, "party": true}

// rescuer は、たおれたときに助けが来るか。来るなら、その者のキー。
func (x *Fight) rescuer(p *Plan) string {
	adv := x.adv
	party := partyOf(adv)
	chance := RESCUE_BASE + 0.03*float64(len(party)) + 0.03*float64(min(3, gi(adv, "allies")))
	if hasPet(adv, "fairy") {
		chance += 0.05
	}
	if gi(advD(adv, "items"), "消えない手順書") > 0 {
		chance += 0.05
	}
	if p.Kind == "guardian" && p.Region == len(GUARDIANS)-1 {
		chance /= 2 // バグの王は 甘くない
	}
	if !x.roll(min(chance, RESCUE_MAX)) {
		return ""
	}
	cands := append([]string(nil), party...)
	if gi(adv, "allies") > 0 {
		cands = append(cands, "ally")
	}
	if gi(x.hero, "gen") > 1 {
		cands = append(cands, "ancestor")
	}
	if dungeonKind(p.Kind) {
		cands = append(cands, "party")
	} else {
		cands = append(cands, "monk", "merchant", "villager")
	}
	return cands[x.rng.ChoiceIdx(len(cands))]
}

// RESCUE_BASE は、たおれたときに助けが来る もとの確率。
var RESCUE_BASE, RESCUE_MAX = 0.2, 0.45

// rescuedAfter は、助けられた周期の終わりに、怪我・お礼・ダンジョンからの退出を反映する。
func rescuedAfter(adv, h *Dict, p *Plan, who string, n int64, note func(string)) {
	addInt(adv, "rescues", 1)
	rng := NewPyRandomV(add(mul(I64(n), I(7741)), I(29)))
	if gd(h, "inj") == nil {
		h.Set("inj", dictOf("kind", INJURY_KEYS[rng.ChoiceIdx(len(INJURY_KEYS))], "left", I(INJURY_CYCLES)))
	}
	if gd(adv, "dgn") != nil {
		lost := dungeonLeave(adv, 50)
		if lost != "" {
			note("ダンジョンで 拾った物の 半分を 落としてきた")
		} else {
			note("なんとか ダンジョンの 外に 出た")
		}
	}
	if RESCUE_FEE[who] {
		if fee := gi(adv, "gold") * 15 / 100; fee > 0 {
			addGold(adv, -fee)
			note("お礼に " + itoa(fee) + "ゴールドを わたした")
		}
	}
}

// rescueArt は、助けに来た者の絵（右から来て、左を向く）。
func rescueArt(adv *Dict, who string) (Sprite, Pal) {
	switch who {
	case "puppy":
		return flip(SPUPPY), nil
	case "cat":
		return flip(SCAT), nil
	case "slime":
		return SJELLY, jellyPal(adv)
	case "owl":
		return flip(SOWL), nil
	case "drake":
		return flip(SDRAGON), DRAKE_PAL
	case "fairy":
		return flip(SFAIRY), nil
	case "merchant", "villager":
		return flip(SMERCHANT), nil
	case "ancestor":
		return SGHOST, nil
	case "party":
		return flip(HERO_WALK[0]), Pal{'B': 28, 'b': 22}
	}
	return flip(SWIZARD), BARD_PAL
}

func jellyPal(adv *Dict) Pal {
	for _, j := range JELLIES {
		if eq(adv.Get("slime"), j.Name) {
			return j.Pal
		}
	}
	return nil
}

// ---------------------------------------------------------------- 描画
// drawDungeon は、ダンジョンの入口と、中の戦い以外の出来事を描く。
func drawDungeon(f *Field, p *Plan, t int, hero Sprite, bubble string, contact, far int, adv, res *Dict) (Sprite, string) {
	cyc := gd(adv, "cyc")
	info := gd(cyc, "dg")
	d := DUNGEONS[clampInt(p.Region, 0, len(DUNGEONS)-1)]
	s0, s1 := p.Stop[0], p.Stop[1]
	at := func(spr Sprite, pal Pal) {
		if t < s0 {
			f.blit(spr, come(t, 0, s0, contact, far), pal, 0)
		} else if t < s1 {
			f.blit(spr, contact, pal, 0)
		}
	}
	stay := s0 <= t && t < s1
	if stay {
		hero = HERO_WALK[0]
	}
	switch p.Kind {
	case "dgate":
		at(SDOOR, nil)
		switch {
		case t < s0:
		case t < s0+4:
			bubble = d.Name + "を 見つけた！"
		case info == nil:
		case truthy(gdGet(info, "enter")):
			bubble = d.Enter
		default:
			bubble = "…いまは やめておこう。傷を なおしてからだ"
		}
	case "dchest":
		what := gs(info, "what")
		switch {
		case t < s0:
			at(SCHEST_CLOSED, nil)
		case t < s0+3:
			at(SCHEST_CLOSED, nil)
			bubble = "宝箱だ！"
		case what == "mimic":
			at(SMIMIC, nil)
			bubble = "はこおばけだった！ がぶっ！ …なんとか おいはらった"
		case what == "locked":
			at(SCHEST_CLOSED, nil)
			bubble = "かぎが かかっている… ふしぎなかぎが あれば"
		case what == "empty":
			at(SCHEST_OPEN, nil)
			bubble = "からっぽだ… だれかが 先に 来たらしい"
		case gi(info, "owl") > 0 && t >= s0+7:
			at(SCHEST_OPEN, nil)
			bubble = "ふくろうが かくし棚を 見つけた！ ＋" + itoa(gi(info, "owl")) + "ゴールド"
		default:
			at(SCHEST_OPEN, nil)
			bubble = gs(info, "item") + "と " + itoa(gi(info, "gold")) + "ゴールドを 見つけた！"
			if what == "locked_key" && t < s0+6 {
				bubble = "ふしぎなかぎで 開いた！"
			} else if what == "locked_open" && t < s0+6 {
				bubble = "かぎを 開けた！"
			}
		}
	case "dtrap":
		tr := TRAPS[clampInt(gi(info, "trap"), 0, len(TRAPS)-1)]
		switch {
		case t < s0:
		case truthy(gdGet(info, "owl")):
			bubble = "ふくろうが 鳴いた… " + tr.Name + "だ！ あぶなかった"
		case truthy(gdGet(info, "dodge")):
			bubble = tr.Dodge
		default:
			f.blit(STRAP, contact, nil, 0)
			hero = SHERO_SLEEP
			bubble = tr.Hit + " " + itoa(gi(info, "dmg")) + " のダメージ"
			if t >= s0+5 {
				hero = HERO_WALK[0]
				switch {
				case truthy(gdGet(info, "poison")):
					bubble = "毒を うけた…"
				case gs(info, "inj") != "":
					bubble = INJURIES[gs(info, "inj")].Name + "を した…"
				default:
					bubble = "いたた… 気を つけて 進もう"
				}
			}
		}
	case "dspring":
		at(SSPRING, nil)
		switch {
		case t < s0:
		case truthy(gdGet(info, "fairy")) && t >= s0+4:
			f.blit(flip(SFAIRY), contact+8, nil, 0)
			bubble = "泉から ようせいが 出てきた！ なかまになった！"
		case t >= s0:
			bubble = "ふしぎな 泉だ。HPと MPが 回復した"
		}
	case "dwalk":
		if s := gs(info, "text"); s != "" && t >= 4 && t < 12 {
			bubble = s
		}
		if g := gi(info, "gold"); g > 0 && stay {
			bubble = "足もとに " + itoa(g) + "ゴールド 落ちていた"
		}
	case "drest":
		at(SCAMPFIRE, nil)
		if stay {
			bubble = "この先に 主が いる… ひと休みして 支度を しよう"
		}
	case "dexit":
		if stay {
			hero = flip(HERO_WALK[t%2])
			bubble = "これ以上は あぶない… 引きかえそう"
		}
	case "dtreasure":
		at(SHOARD, nil)
		switch {
		case t < s0:
			bubble = "奥に 光が 見える…"
		case t < s0+5:
			bubble = "宝物庫だ！"
		case gs(res, "treasure") != "" && t < s0+10:
			bubble = gs(res, "treasure") + "を 手に入れた！"
		default:
			bubble = d.Name + "を 踏破した！"
		}
	}
	return hero, bubble
}

// ---------------------------------------------------------------- 冒険の書
func dungeonBook(adv *Dict, C, D, R string) []string {
	cl := advD(adv, "dungeons")
	done := 0
	var cells []string
	for i, d := range DUNGEONS {
		if n := gi(cl, itoa(i)); n > 0 {
			done++
			cells = append(cells, d.Name+"×"+itoa(n))
		} else {
			cells = append(cells, D+"？？？"+R)
		}
	}
	out := []string{C + "ダンジョン " + itoa(done) + "/" + itoa(len(DUNGEONS)) + R, "  " + joinSpace(cells)}
	var tr []string
	for _, d := range DUNGEONS {
		if gi(advD(adv, "items"), d.Treasure) > 0 {
			tr = append(tr, d.Treasure+"（"+d.Power+"）")
		}
	}
	if len(tr) > 0 {
		out = append(out, "  宝: "+joinSpace(tr))
	}
	if dg := gd(adv, "dgn"); dg != nil {
		d := DUNGEONS[clampInt(gi(dg, "id"), 0, len(DUNGEONS)-1)]
		out = append(out, "  いまは "+d.Name+"の "+itoa(gi(dg, "room")+1)+" 部屋目を 探検中")
	}
	if n := gi(adv, "rescues"); n > 0 {
		out = append(out, "  たおれて 助けられたこと: "+itoa(n)+" 回")
	}
	return out
}

func joinSpace(xs []string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += "  "
		}
		s += x
	}
	return s
}
