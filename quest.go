package main

// 冒険者の一生のルール。HP・MP・怪我・職業・戦い・地方の主・代替わり・分かれ道。
//
// 進み方: 30 秒の周期の始めに stepBegin が出来事と戦いの結末まで決めて adv["cyc"] に記録し、
// 画面は記録された場面（beats）を 1 秒ずつ見せるだけ。終わりに stepEnd が結果を反映する。
// 先に記録するので、途中でレベルが上がっても、窓がいくつあっても、同じ戦いに見える。

import (
	"hash/crc32"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- 小さな道具
func gi(d *Dict, k string) int {
	if d == nil {
		return 0
	}
	if x, ok := intOf(or(d.Get(k), I(0))); ok {
		return int(x)
	}
	return 0
}

func gs(d *Dict, k string) string {
	if d == nil {
		return ""
	}
	s, _ := d.Get(k).(string)
	return s
}

func gd(d *Dict, k string) *Dict {
	if d == nil {
		return nil
	}
	x, _ := d.Get(k).(*Dict)
	return x
}

func clampInt(x, lo, hi int) int { return max(lo, min(hi, x)) }

func addInt(d *Dict, k string, by int) { d.Set(k, I(max(0, gi(d, k)+by))) }

// cycleOffset は、周期の区切りのずれ（planRaw と同じ計算）。
func cycleOffset(sid string) int64 { return int64(crc32.ChecksumIEEE([]byte(sid))) % CYCLE }

func capItems(adv *Dict) {
	items := advD(adv, "items")
	for k, n := range CARRY {
		if gi(items, k) > n {
			items.Set(k, I(n))
		}
	}
}

// goldItem は、「20ゴールド」のような品物の額。品物ではなく、所持金に足すもの。
func goldItem(name string) (int, bool) {
	num, ok := strings.CutSuffix(name, "ゴールド")
	if !ok {
		return 0, false
	}
	g, err := strconv.Atoi(num)
	return g, err == nil && g > 0
}

// gainItem は、品物を持ち物に足す。ゴールドなら所持金に足す。
func gainItem(adv *Dict, name string, n int) {
	if g, ok := goldItem(name); ok {
		addGold(adv, g*n)
		return
	}
	addInt(advD(adv, "items"), name, n)
}

// foldGoldItems は、持ち物に品物として入ってしまったゴールドを所持金へまとめる
// （v1.5.0 までは、クリスマスの贈り物の「20ゴールド」が持ち物に入っていた）。
func foldGoldItems(adv *Dict) {
	fold := func(items *Dict, add func(int)) {
		for _, k := range append([]string(nil), items.keys...) {
			if g, ok := goldItem(k); ok {
				add(g * gi(items, k))
				items.Del(k)
			}
		}
	}
	fold(advD(adv, "items"), func(g int) { addGold(adv, g) })
	if gr := gd(adv, "grave"); gr != nil {
		if it := gd(gr, "items"); it != nil {
			fold(it, func(g int) { gr.Set("gold", I(gi(gr, "gold")+g)) })
		}
	}
}

func addGold(adv *Dict, g int) {
	addInt(adv, "gold", g)
	if g > 0 {
		addInt(adv, "earned", g)
	}
}

// ---------------------------------------------------------------- 職業
type Job struct {
	Name                          string
	HP, MP, Atk, Def, Crit, Evade float64 // Def は受けるダメージの倍率
	Skill, About                  string
}

var JOBS = []Job{
	{"騎士", 1.15, 0.8, 1.0, 0.9, 0.10, 0.08, "まもりの かまえ", "HPが高く、かまえると 次の攻撃を 半分にする"},
	{"魔法使い", 1.0, 2.0, 1.0, 0.93, 0.08, 0.08, "ほのおの まほう", "MPが高く、かたい敵にも 魔法が よく効く"},
	{"盗賊", 1.05, 1.1, 1.05, 0.95, 0.16, 0.18, "ふいうち", "すばやく 逃げ上手。かぎが無くても 宝箱を 開ける"},
	{"僧侶", 1.0, 1.5, 0.9, 0.95, 0.06, 0.08, "いやしの いのり", "自分の傷を 癒やし、怪我の 治りも 早い"},
	{"狩人", 1.0, 1.1, 1.05, 0.95, 0.10, 0.10, "ねらいうち", "いつも 先に攻撃する。釣りと 料理が とくい"},
	{"侍", 1.05, 1.0, 1.1, 0.95, 0.22, 0.10, "いあいぎり", "会心が出やすい。当たれば 大きい 必殺技"},
}

func jobOf(name string) Job {
	for _, j := range JOBS {
		if j.Name == name {
			return j
		}
	}
	return JOBS[0]
}

var HERO_NAMES = []string{"アルト", "ミナ", "レン", "ソラ", "カイ", "ユズ", "ノア", "リク", "ハル", "ツバキ", "ロイ", "エマ", "ジン", "スズ", "テオ", "ルカ", "アオイ", "フウ", "クロ", "マオ", "シオン", "ヒナタ", "ガロ", "イオ"}

type Injury struct{ Name, Effect string }

var INJURIES = map[string]Injury{
	"arm":  {"腕の怪我", "攻撃が 弱くなる"},
	"leg":  {"足の怪我", "よけにくく 逃げにくい"},
	"head": {"頭の怪我", "技を 出しにくい"},
}
var INJURY_KEYS = []string{"arm", "leg", "head"}

const (
	INJURY_CYCLES  = 24 // 怪我が治るまでの周期（約 12 分の作業）
	GRAVE_WAIT     = 15 // 代替わりから、先代の墓が見つかるようになるまでの周期
	BLESSED        = 80 // 代替わりの後、先代の加護（受けるダメージが減る）が続く周期（約 40 分の作業）
	FORGE_MAX      = 10
	GUARD_MAX      = 5
	ANCESTORS_KEEP = 50
)

// 難しさ。倒れる間隔は、この 5 つでほぼ決まる（quest_test.go の早回しテストで合わせた値）。
var (
	FOE_HP       = 3.0  // ふつうの敵の体力が、同じレベルの冒険者の一撃の何回分か
	FOE_ATK      = 0.16 // ふつうの敵の一撃が、同じレベルの冒険者の HP に占める割合
	GUARDIAN_ATK = 2.0  // 主の一撃（ふつうの敵の何倍か）
	DRAGON_ATK   = 1.9  // ドラゴンの一撃（同上）
	GUARDIAN_HP  = 5.0  // 主の体力（ふつうの敵の何倍か）
)

// CARRY は、持ち歩ける数の上限。薬をため込めると、倒れなくなってしまう。
var CARRY = map[string]int{"やくそう": 4, "せいすい": 2, "でんせつのたまご": 1}

// REGION_LV は、その地方の敵の強さの目安。
var REGION_LV = []int{1, 4, 8, 13, 18, 24}

func totalXP(lv int) int { return 25 * lv * (lv - 1) / 2 }

func heroXP(st *Dict) V {
	base := I(0)
	if h := gd(gd(st, "adv"), "hero"); h != nil && isInt(h.Get("xp0")) {
		base = h.Get("xp0")
	}
	return pyMax2(I(0), sub(xpOf(st), base))
}

func heroLevel(st *Dict) int { lv, _, _ := levelOf(heroXP(st)); return lv }

func maxHP(job Job, lv int) int { return int((16 + 4*float64(lv)) * job.HP) }
func maxMP(job Job, lv int) int { return int((6 + 1.5*float64(lv)) * job.MP) }

func newHero(adv *Dict, gen int, name, job string, xp0 V, lv int, now V) *Dict {
	j := jobOf(job)
	h := dictOf("gen", I(gen), "name", name, "job", j.Name, "xp0", xp0, "lv", I(lv),
		"hp", I(maxHP(j, lv)), "mp", I(maxMP(j, lv)), "inj", nil, "poison", I(0),
		"kills", I(0), "cycles", I(0), "born", now)
	adv.Set("hero", h)
	return h
}

// ensureHero は、冒険者がまだいない記録（v1.0 までの記録・初期化の直後）に初代を置く。レベルはそのまま引き継ぐ。
func ensureHero(st, adv *Dict, now V) *Dict {
	if h := gd(adv, "hero"); h != nil {
		return h
	}
	lv, _, _ := levelOf(xpOf(st))
	return newHero(adv, 1, HERO_NAMES[0], "騎士", I(0), lv, now)
}

// ---------------------------------------------------------------- 仲間のきずな
var PET_NAME = map[string]string{"puppy": "こいぬ", "cat": "ねこ", "slime": "ぷるぷる"}

// bondLv は、一緒に歩いた周期の数から 1〜10 のきずなを出す。
func bondLv(adv *Dict, who string) int {
	b, lv := gi(gd(adv, "bond"), who), 1
	for lv < 10 && b >= BOND_STEP*lv*lv {
		lv++
	}
	return lv
}

func hasPet(adv *Dict, who string) bool {
	for _, p := range partyOf(adv) {
		if p == who {
			return true
		}
	}
	return false
}

var BOND_TALK = map[string][]string{
	"puppy": {"こいぬが 騎士の まねをして 胸をはった", "こいぬは もう 一人前の 番犬だ", "こいぬ「わふっ！」（まかせて、らしい）"},
	"cat":   {"ねこが めずらしく 膝に のってきた", "ねこが 夜道を 先に 見てきてくれた", "ねこ「にゃあ」（おみやげが ある、らしい）"},
	"slime": {"ぷるぷるが 盾の 形に なった", "ぷるぷるが すこし 大きくなった", "ぷるぷる「ぷるんっ！」（まもる、らしい）"},
}

// ---------------------------------------------------------------- 分かれ道
type Choice struct {
	Label, Result string
	Karma, Gold   int
	HP            int // 最大 HP に対する %
	Item          string
	Ally          bool
}

type Fork struct {
	ID, Text string
	A, B     Choice
}

var FORKS = []Fork{
	{"slime", "傷ついた ぷるぷるが 道に たおれている",
		Choice{"手当てする", "ぷるぷるは 何度も ふりかえって 帰っていった", 1, 0, 0, "", true},
		Choice{"とどめをさす", "20ゴールドを 手に入れた。すこし 胸が いたむ", -1, 20, 0, "", false}},
	{"bridge", "古いつり橋と、遠まわりの道がある",
		Choice{"つり橋を 走る", "橋は 落ちたが 宝を 見つけた！ でも すりむいた", 0, 60, -20, "", false},
		Choice{"遠まわりする", "のんびり 歩いて 元気が 出た", 0, 0, 25, "", false}},
	{"thief", "つかまった 盗賊が 助けを もとめている",
		Choice{"縄を といてやる", "「この恩は 忘れねえ」 盗賊は 闇に 消えた", 1, 0, 0, "", true},
		Choice{"番兵に わたす", "ほうびに 50ゴールドを もらった", 0, 50, 0, "", false}},
	{"spring", "ふしぎな 泉が わいている。光が ゆれている",
		Choice{"水を 飲む", "力が みなぎってきた！", 0, 0, 100, "", false},
		Choice{"びんに くむ", "せいすいを 手に入れた", 0, 0, 0, "せいすい", false}},
	{"child", "迷子の 子どもが 泣いている",
		Choice{"村まで 送る", "村の人たちが「いつか 力になる」と 約束した", 1, 0, 0, "", true},
		Choice{"道を 教える", "子どもは 元気に かけていった", 0, 0, 0, "やくそう", false}},
	{"shrine", "くずれた ほこらに 金貨が そなえてある",
		Choice{"ほこらを なおす", "やさしい風が ふいた…", 1, 0, 30, "", false},
		Choice{"金貨を もらう", "80ゴールドを 手に入れた。背中が ぞくっとした", -1, 80, -10, "", false}},
	{"knight", "さびた鎧の 騎士が 決闘を 申しこんできた",
		Choice{"受けて立つ", "よい勝負だった！「また 会おう、友よ」", 0, 0, -25, "", true},
		Choice{"ことわる", "騎士は うなずき、ひかるいしを くれた", 0, 0, 0, "ひかるいし", false}},
	{"bug", "ちいさな バグが 岩の かげで ふるえている",
		Choice{"逃がしてやる", "バグは「王さまは さびしいんだ」と つぶやいた", 2, 0, 0, "", false},
		Choice{"ふみつぶす", "バグは 消えた。30ゴールドが 残った", -1, 30, 0, "", false}},
}

func forkOf(id string) *Fork {
	for i := range FORKS {
		if FORKS[i].ID == id {
			return &FORKS[i]
		}
	}
	return nil
}

// ---------------------------------------------------------------- 地方の主
// atGate は、次の 1 歩で地方を出るところ（主に勝つまで進めない）かどうか。
func atGate(adv *Dict) (int, bool) {
	steps := journey(adv)
	region, _ := regionOf(steps)
	next := LAP
	if region+1 < len(REGIONS) {
		next = REGIONS[region+1].At
	}
	r, _ := intOf(mod(steps, I(LAP)))
	return region, int(r)+1 >= next
}

// ---------------------------------------------------------------- 戦い
type Beat struct {
	Pose  string // 絵の種類（scene.go の drawFight を参照）
	Text  string
	HP    int
	Enemy int // 敵の残り体力（%）。-1 は表示しない
}

type Foe struct {
	Name, Base, Trait, Attack string
	HP, Max                   int
	Atk                       float64
	Big                       bool // 主・ドラゴン。逃げられにくく、長く戦う
}

type Fight struct {
	st, adv, hero *Dict
	rng           *PyRandom
	job           Job
	lv            int
	hp, max       int
	mp            int
	foe           Foe
	beats         []Beat
	used, gain    *Dict
	gold          int
	inj           string
	poison        int
	win, fled     bool
	dead, guard   bool
	prayed        bool   // 癒やしの祈りは 1 度の戦いで 1 回だけ
	rescued       string // たおれたときに助けに来た者
}

func (x *Fight) item(name string) int { return gi(gd(x.adv, "items"), name) - gi(x.used, name) }
func (x *Fight) roll(p float64) bool  { return x.rng.Random() < p }

// cost は技に使う MP。レベルとともに増える（増えないと、MP が余って技を使い放題になる）。
func (x *Fight) cost() int { return 3 + x.lv/3 }

func (x *Fight) hurt(kind string) bool {
	return gs(gd(x.hero, "inj"), "kind") == kind || x.inj == kind
}

func (x *Fight) say(pose, text string) {
	e := -1
	if x.foe.HP > 0 && x.foe.Max > 0 {
		e = max(1, x.foe.HP*100/x.foe.Max)
	}
	x.beats = append(x.beats, Beat{pose, text, max(0, x.hp), e})
}

func (x *Fight) heal(pct int) int {
	n := min(x.max-x.hp, max(1, x.max*pct/100))
	x.hp += n
	return n
}

func (x *Fight) strike(mult float64, pierce bool) int {
	sword, forge := gi(x.adv, "sword"), gi(x.adv, "forge")
	d := (6 + 1.6*float64(x.lv)) * x.job.Atk * (1 + 0.06*float64(sword) + 0.025*float64(forge)) * mult
	d *= 0.85 + 0.3*x.rng.Random()
	if x.hurt("arm") {
		d *= 0.75
	}
	if x.foe.Trait == "hard" && !pierce {
		d *= 0.6
	}
	n := max(1, int(d+0.5))
	x.foe.HP = max(0, x.foe.HP-n)
	return n
}

func (x *Fight) heroTurn() {
	low := x.hp*100 < x.max*35
	if low {
		if x.item("やくそう") > 0 {
			addInt(x.used, "やくそう", 1)
			x.say("g", "やくそうを つかった！ HPが "+itoa(x.heal(45))+" 回復")
			return
		}
		if x.job.Name == "僧侶" && x.mp >= 2*x.cost() && !x.prayed {
			x.mp -= 2 * x.cost()
			x.prayed = true
			x.say("g", "いやしの いのり！ HPが "+itoa(x.heal(30))+" 回復")
			return
		}
		run := 0.5
		if x.foe.Big {
			run = 0.35
		}
		if x.job.Name == "盗賊" {
			run += 0.25
		}
		if x.item("ぎんのコンパス") > 0 {
			run += 0.15
		}
		if x.hurt("leg") {
			run -= 0.2
		}
		if x.roll(0.75) {
			if x.roll(run) {
				x.fled = true
				x.say("r", "いのちだいじに！ うまく 逃げきった")
			} else {
				x.say("n", "逃げようとしたが まわりこまれた！")
			}
			return
		}
	}
	name := x.foe.Name
	if x.foe.Trait == "fast" && x.roll(0.15) {
		x.say("n", name+"は ひらりと かわした！")
		return
	}
	skill := 0.45
	if x.hurt("head") {
		skill = 0.15
	}
	if x.mp >= x.cost() && x.roll(skill) {
		x.mp -= x.cost()
		switch x.job.Name {
		case "騎士":
			x.guard = true
			x.say("a", "まもりの かまえで 切りこむ！ "+itoa(x.strike(0.9, false))+" のダメージ")
		case "魔法使い":
			x.say("m", "ほのおの まほう！ "+name+"に "+itoa(x.strike(2.0, true))+" のダメージ")
		case "盗賊":
			d, g := x.strike(1.3, false), x.rng.Randint(3, 8+x.lv)
			x.gold += g
			x.say("a", "ふいうち！ "+itoa(d)+" のダメージ ＋"+itoa(g)+"ゴールド")
		case "僧侶":
			x.say("m", "せいなる ひかり！ "+name+"に "+itoa(x.strike(1.6, true))+" のダメージ")
		case "狩人":
			x.say("a", "ねらいうち！ "+name+"に "+itoa(x.strike(1.7, true))+" のダメージ")
		default:
			if x.roll(0.2) {
				x.say("n", "いあいぎり… 空を 切った！")
			} else {
				x.say("a", "いあいぎり！ "+name+"に "+itoa(x.strike(2.2, false))+" のダメージ")
			}
		}
		return
	}
	if x.roll(0.05) {
		x.say("n", "攻撃は はずれた！")
		return
	}
	if hasPet(x.adv, "puppy") && x.roll(0.08+0.02*float64(bondLv(x.adv, "puppy"))) {
		d := x.strike(1.4+0.05*float64(bondLv(x.adv, "puppy")), false)
		x.say("a", "こいぬと 息を あわせて 攻撃！ "+itoa(d)+" のダメージ")
		return
	}
	if hasPet(x.adv, "drake") && x.roll(0.04+0.01*float64(bondLv(x.adv, "drake"))) {
		d := x.strike(1.3+0.05*float64(bondLv(x.adv, "drake")), true)
		x.say("m", "ちびドラゴンが 火を ふいた！ "+itoa(d)+" のダメージ")
		return
	}
	if x.roll(x.job.Crit) {
		x.say("a", "クリティカル！ "+name+"に "+itoa(x.strike(2, false))+" のダメージ")
		return
	}
	d := x.strike(1, false)
	if x.foe.Trait == "hard" {
		x.say("a", "かきん！ かたい… "+itoa(d)+" のダメージ")
	} else {
		x.say("a", "やあっ！ "+name+"に "+itoa(d)+" のダメージ")
	}
}

func (x *Fight) foeTurn() {
	name, trait := x.foe.Name, x.foe.Trait
	switch {
	case trait == "flee" && x.roll(0.45), trait == "fast" && x.roll(0.12):
		x.fled = true
		x.say("f", name+"は すばやく にげだした！")
		return
	case trait == "heal" && x.foe.HP < x.foe.Max && x.roll(0.3):
		x.foe.HP = min(x.foe.Max, x.foe.HP+x.foe.Max/5)
		x.say("e", name+"は 傷を なおした")
		return
	case trait == "thief" && gi(x.adv, "gold")+x.gold > 0 && x.roll(0.3):
		g := min(gi(x.adv, "gold")+x.gold, x.rng.Randint(3, 12))
		x.gold -= g
		x.say("e", name+"に "+itoa(g)+"ゴールド ぬすまれた！")
		return
	case trait == "curse" && x.mp > 0 && x.roll(0.35):
		x.mp = max(0, x.mp-3)
		x.say("h", name+"の のろいの まなざし！ MPを 吸われた")
		return
	}
	evade := x.job.Evade
	if x.hurt("leg") {
		evade /= 2
	}
	if hasPet(x.adv, "owl") {
		evade += 0.02 + 0.004*float64(bondLv(x.adv, "owl"))
	}
	if x.item("しるべの角笛") > 0 && x.hp*100 < x.max*35 {
		evade += 0.05
	}
	if x.roll(evade) {
		x.say("e", name+"の こうげき！ ひらりと かわした")
		return
	}
	if hasPet(x.adv, "slime") && x.roll(0.05+0.015*float64(bondLv(x.adv, "slime"))) {
		x.say("e", "ぷるぷるが 盾になって まもってくれた！")
		return
	}
	d := x.foe.Atk * x.job.Def * (1 - 0.03*float64(gi(x.adv, "guard"))) * (0.75 + 0.5*x.rng.Random())
	if trait == "strong" {
		d *= 1.35
	}
	if gi(x.hero, "gen") > 1 && gi(x.hero, "cycles") <= BLESSED {
		d *= 0.6 // 先代の加護
	}
	if x.guard {
		d, x.guard = d/2, false
	}
	n := max(1, int(d+0.5))
	x.hp -= n
	text := name + "のこうげき！ " + itoa(n) + " のダメージ"
	if x.foe.Attack != "" && x.roll(0.5) {
		text = name + x.foe.Attack + " " + itoa(n) + " のダメージ"
	}
	if x.hp <= 0 {
		if x.item("でんせつのたまご") > 0 {
			addInt(x.used, "でんせつのたまご", 1)
			x.hp = x.max / 2
			x.say("h", text)
			x.say("g", "でんせつのたまごが 光り… 息を ふきかえした！")
			return
		}
		x.dead = true
		x.say("h", text)
		return
	}
	switch {
	case trait == "poison" && x.poison == 0 && x.roll(0.35):
		x.poison = 6
		text += "… 毒を うけた！"
	case n*100 >= x.max*16 && x.inj == "" && gd(x.hero, "inj") == nil && x.roll(0.22):
		x.inj = INJURY_KEYS[x.rng.ChoiceIdx(len(INJURY_KEYS))]
		text += "… " + INJURIES[x.inj].Name + "を した！"
	}
	x.say("h", text)
}

// run は limit 手まで交互に戦う。
func (x *Fight) run(limit int) {
	heroFirst := x.job.Name == "狩人" || x.roll(0.65)
	for turn := 0; len(x.beats) < limit && x.foe.HP > 0 && !x.dead && !x.fled; turn++ {
		if (turn%2 == 0) == heroFirst {
			x.heroTurn()
		} else {
			x.foeTurn()
		}
	}
	x.win = x.foe.HP <= 0
}

// makeFoe は敵の強さを決める。冒険者のレベルに合わせて変わる（作業量は人によって違うため）。
func makeFoe(p *Plan, lv, region, lap int) Foe {
	rl := REGION_LV[region] + 24*lap
	e := float64(lv)
	edge := 1 + 0.03*float64(clampInt(rl-lv, -2, 4)) + 0.04*float64(region) // 地方に見合わないレベルだと、最大 12% 不利・6% 有利になる
	hp, atk := (6+1.6*e)*FOE_HP*edge, (16+4*e)*FOE_ATK*edge
	foe := Foe{Name: p.Ename, Base: p.Base, Trait: p.Trait}
	switch p.Kind {
	case "golden":
		hp, atk, foe.Trait = hp*0.8, atk*0.4, "flee"
	case "dragon":
		hp, atk, foe.Attack, foe.Big = hp*2.3, atk*DRAGON_ATK, "は ほのおを はいた！", true
	case "guardian":
		g := GUARDIANS[region]
		hp, atk, foe.Attack, foe.Big = hp*GUARDIAN_HP, atk*GUARDIAN_ATK, g.Attack, true
		if region == len(GUARDIANS)-1 {
			hp *= 1.3
		}
	case "dbattle":
		k := 1.12 + DUNGEON_GOLD_X*float64(p.Room)
		hp, atk = hp*k, atk*k
	case "dboss":
		d := DUNGEONS[clampInt(region, 0, len(DUNGEONS)-1)]
		hp, atk, foe.Attack, foe.Big = hp*GUARDIAN_HP*0.6, atk*GUARDIAN_ATK*0.75, d.Attack, true
	default:
		if p.Trait == "rare" {
			hp, atk = hp*1.6, atk*1.5
		}
		if p.Shiny && p.Ename != p.Base {
			hp, atk = hp*1.3, atk*1.2
		}
	}
	foe.Max, foe.HP, foe.Atk = int(hp), int(hp), atk
	return foe
}

func fightKind(kind string) bool {
	switch kind {
	case "battle", "golden", "halloween", "dragon", "guardian", "dbattle", "dboss":
		return true
	}
	return false
}

const FIGHT_AT = 14 // 戦いの始まる秒。ここから 1 手 1 秒で、周期の終わり（29 秒）までに収める

func simulate(st, adv, hero *Dict, p *Plan, n int64, lap int) *Fight {
	lv := heroLevel(st)
	job := jobOf(gs(hero, "job"))
	x := &Fight{st: st, adv: adv, hero: hero, rng: NewPyRandomV(add(mul(I64(n), I(104729)), I(17))),
		job: job, lv: lv, hp: gi(hero, "hp"), max: maxHP(job, lv), mp: gi(hero, "mp"),
		foe: makeFoe(p, lv, p.Region, lap), used: NewDict(), gain: NewDict()}
	limit := 8
	if p.Kind == "dragon" {
		limit = 11
	}
	if p.Kind == "guardian" {
		limit = 12
		if g := gd(adv, "gate"); g != nil && gi(g, "max") > 0 {
			// 続きから。前の傷は、敵の体力の割合で引き継ぐ
			x.foe.HP = max(1, x.foe.Max*gi(g, "hp")/gi(g, "max"))
		} else if a := min(5, gi(adv, "allies")); a > 0 {
			x.foe.HP -= x.foe.Max * 6 * a / 100
			x.say("g", "助けた者たちが かけつけた！（"+itoa(a)+" 人）")
		}
	}
	if p.Kind == "dboss" {
		limit = 12
		if dg := gd(adv, "dgn"); dg != nil && gi(dg, "bmax") > 0 {
			x.foe.HP = max(1, x.foe.Max*gi(dg, "bhp")/gi(dg, "bmax"))
		}
	}
	x.run(limit)
	if x.dead {
		if who := x.rescuer(p); who != "" {
			x.dead, x.fled, x.rescued = false, true, who
			x.hp = max(1, x.max*20/100)
			x.say("k", gs(hero, "name")+"は たおれた…")
			x.say("s", RESCUERS[who])
			x.say("s", "一命を とりとめた！")
			return x
		}
	}
	switch {
	case x.dead:
		x.say("d", gs(hero, "name")+"は 力つきた…")
		x.say("d", gs(hero, "name")+"は 力つきた…")
	case x.win:
		x.reward(p)
	case x.fled:
	case p.Kind == "guardian" || p.Kind == "dboss":
		x.say("e", x.foe.Name+"は まだ 立っている… 戦いは つづく")
	default:
		x.fled = true
		x.say("f", "にらみあいの すえ "+x.foe.Name+"は 去っていった")
	}
	return x
}

func (x *Fight) reward(p *Plan) {
	g := p.Exp
	text := p.Ename + "を たおした！ "
	switch {
	case p.Kind == "golden":
		g = 100
	case p.Kind == "dragon":
		g = 300
	case p.Kind == "guardian":
		g = 200 * (p.Region + 1)
		addInt(x.gain, "やくそう", 2)
		addInt(x.gain, "ほしのかけら", 3)
		if p.Region == len(GUARDIANS)-1 {
			g = 3000
		} else {
			x.say("p", GUARDIANS[p.Region].Last)
		}
	case p.Kind == "dboss":
		g = 150 * (p.Region + 1)
		addInt(x.gain, "やくそう", 1)
		addInt(x.gain, "ほしのかけら", 2)
		x.say("p", DUNGEONS[p.Region].Last)
	case p.Kind == "dbattle":
		g = g*2 + 4*p.Region
	case p.Kind == "halloween":
		g *= 2
		addInt(x.gain, "おかし", 1)
	case p.Base == "ぷるぷる":
		g *= p.Jelly.Mult
	case p.Trait != "normal":
		g = g * 3 / 2
	}
	if x.job.Name == "盗賊" {
		g = g * 5 / 4
	}
	x.gold += g
	x.say("p", text+itoa(g)+"ゴールド")
	if p.Kind != "battle" {
		return
	}
	chest := p.Chest || (x.item("ふしぎなちず") > 0 && x.roll(0.15))
	if !chest {
		return
	}
	x.say("c", "たからばこだ！")
	switch {
	case p.Mimic:
		x.hp = max(1, x.hp-max(1, x.max*8/100))
		x.say("x", "はこおばけだった！ がぶっ！")
		x.say("w", "えいっ！ はこおばけを たおした！")
		x.gain.Set("はこおばけ", I(1))
		x.give(p.Item, "n", "はこおばけは "+p.Item+"を おとしていった")
	case x.roll(0.3) && x.job.Name != "盗賊":
		if x.item("ふしぎなかぎ") > 0 {
			addInt(x.used, "ふしぎなかぎ", 1)
			addInt(x.gain, "ひかるいし", 1)
			g := 40 + 10*p.Region
			x.gold += g
			x.say("o", "ふしぎなかぎで 開いた！ ひかるいし ＋"+itoa(g)+"ゴールド")
		} else {
			x.say("c", "かぎが かかっている… ふしぎなかぎが あれば")
		}
	default:
		x.give(p.Item, "o", p.Item+"を てにいれた！")
	}
}

func (x *Fight) give(item, pose, text string) {
	if g, ok := goldItem(item); ok {
		x.gold += g
	} else {
		addInt(x.gain, item, 1)
	}
	x.say(pose, text)
}

// ---------------------------------------------------------------- 周期の始め
func useItem(adv *Dict, name string) bool {
	items := advD(adv, "items")
	if gi(items, name) <= 0 {
		return false
	}
	addInt(items, name, -1)
	return true
}

func healHero(h *Dict, lv, hpPct, mpPct int) {
	j := jobOf(gs(h, "job"))
	mh, mm := maxHP(j, lv), maxMP(j, lv)
	h.Set("hp", I(clampInt(gi(h, "hp")+mh*hpPct/100, 1, mh)))
	h.Set("mp", I(clampInt(gi(h, "mp")+mm*mpPct/100, 0, mm)))
}

func hpPct(h *Dict, lv int) int { return gi(h, "hp") * 100 / maxHP(jobOf(gs(h, "job")), lv) }

// stepBegin は、周期 n の出来事を決めて adv["cyc"] に記録する。もう決まっていれば false。
func stepBegin(st, adv *Dict, sid string, n, now int64) bool {
	if c := gd(adv, "cyc"); c != nil && eq(c.Get("n"), I64(n)) {
		return false
	}
	nowV := I64(now)
	st.Set("adv", adv)
	h := ensureHero(st, adv, nowV)
	lv := heroLevel(st)
	rng := NewPyRandomV(add(mul(I64(n), I(6151)), I(3)))
	pre := ""

	// 前の周期から空いた時間は、焚き火で休んでいた
	if prev := gd(adv, "cyc"); prev != nil {
		if last, ok := intOf(prev.Get("n")); ok && n-last > 1 {
			k := int(min(n-last-1, 12))
			healHero(h, lv, 8*k, 8*k)
			if k >= 3 && hpPct(h, lv) >= 90 {
				pre = "よく 休んだ。さあ 出発だ"
			}
		}
	}
	if lv > gi(h, "lv") {
		healHero(h, lv, 100, 100)
	}
	h.Set("lv", I(lv))
	healHero(h, lv, 1, 2)
	addInt(h, "cycles", 1)
	if inj := gd(h, "inj"); inj != nil {
		by := 1
		if gs(h, "job") == "僧侶" {
			by = 2
		}
		addInt(inj, "left", -by)
		if gi(inj, "left") == 0 {
			h.Set("inj", nil)
			pre = INJURIES[gs(inj, "kind")].Name + "が 治った！"
		}
	}
	if gi(h, "poison") > 0 {
		if useItem(adv, "せいすい") {
			h.Set("poison", I(0))
			healHero(h, lv, 0, 30)
			pre = "せいすいで 毒を きよめた"
		} else {
			healHero(h, lv, -4, 0)
			addInt(h, "poison", -1)
			pre = "毒で くらくらする…"
		}
	}
	if hpPct(h, lv) < 50 {
		for _, food := range []string{"あまいパン", "チョコレート", "おかし"} {
			if useItem(adv, food) {
				healHero(h, lv, 25, 0)
				pre = food + "を 食べて 元気が 出た"
				break
			}
		}
	}
	if hpPct(h, lv) < 35 && useItem(adv, "やくそう") {
		healHero(h, lv, 45, 0)
		pre = "やくそうで 傷の 手当てを した"
	}

	p := planBase(now, sid, adv)
	region, gate := atGate(adv)
	_, lapV := regionOf(journey(adv))
	lap := toIndex(lapV)
	forced, _ := envLookup("HERO_EPISODE")
	guardianOn := gd(adv, "gate") != nil
	if gate {
		addInt(adv, "ready", 1)
	}
	hp := hpPct(h, lv)
	prepared := hp >= 85 && gd(h, "inj") == nil && gi(h, "poison") == 0 && gi(adv, "ready") >= 6 &&
		(lv >= REGION_LV[region]+24*lap-1 || gi(adv, "ready") >= 60)
	cyc := dictOf("n", I64(n))
	if dungeonKind(forced) && gd(adv, "dgn") == nil {
		adv.Set("dgn", dictOf("id", I(region), "room", I(0), "depth", I(4), "gold", I(0), "items", NewDict()))
		if forced == "dboss" || forced == "dtreasure" {
			gd(adv, "dgn").Set("room", I(4+map[string]int{"dboss": 0, "dtreasure": 1}[forced]))
		}
	}
	switch {
	case gd(adv, "dgn") != nil:
		dungeonRoom(st, adv, h, lv, p, rng, cyc, forced)
		if pre == "" && p.Kind != "dexit" && p.Kind != "dtreasure" {
			pre = DUNGEONS[p.Region].Name + " " + itoa(p.Room+1) + " 部屋目"
		}
	case forced == "guardian" || (gate && (prepared || (guardianOn && hp >= 30))):
		p.Kind, p.Ename, p.Base, p.Trait = "guardian", GUARDIANS[region].Name, GUARDIANS[region].Name, "normal"
		if region == 2 {
			p.Trait = "poison"
		}
		cyc.Set("cont", guardianOn)
	case !gate && (forced == "fork" || rng.Random() < 0.025):
		i := rng.ChoiceIdx(len(FORKS))
		if FORKS[i].ID == gs(adv, "last_fork") {
			i = (i + 1) % len(FORKS)
		}
		adv.Set("last_fork", FORKS[i].ID)
		p.Kind, p.Stop = "fork", [2]int{12, 28}
		cyc.Set("fork", dictOf("id", FORKS[i].ID, "pick", I(heroPick(h, rng))))
	case gd(adv, "grave") != nil && (forced == "grave" || (gi(h, "cycles") > GRAVE_WAIT && rng.Random() < 0.12)):
		p.Kind, p.Stop = "grave", [2]int{12, 26}
	case !gate && (forced == "" || forced == "dgate") && dungeonFound(adv, rng, forced):
		p.Kind, p.Stop = "dgate", dungeonStop("dgate")
		ready := hp >= 60 && gd(h, "inj") == nil && gi(h, "poison") == 0
		cyc.Set("dg", dictOf("enter", ready || forced == "dgate", "depth", I(dungeonDepth(rng))))
	}
	if gate && p.Kind != "guardian" && pre == "" && n%3 == 0 {
		pre = "この先に " + GUARDIANS[region].Name + "の 気配が… 支度を しよう"
	}
	if p.Kind == "stele" {
		j := pickLore(adv, p.Region, n)
		cyc.Set("lore", I(j))
		cyc.Set("lore_new", !inList(itoa(p.Region)+"-"+itoa(j), advL(adv, "lore")))
	}
	pickText(adv, cyc, p, n)
	cyc.Set("kind", p.Kind)
	cyc.Set("pre", pre)
	cyc.Set("ename", p.Ename)
	cyc.Set("base", p.Base)
	cyc.Set("trait", p.Trait)
	cyc.Set("region", I(p.Region))
	cyc.Set("room", I(p.Room))
	if fightKind(p.Kind) {
		x := simulate(st, adv, h, p, n, lap)
		beats := &List{}
		for _, b := range x.beats {
			beats.a = append(beats.a, listOf(b.Pose, b.Text, I(b.HP), I(b.Enemy)))
		}
		p.Stop = [2]int{FIGHT_AT, min(CYCLE-1, FIGHT_AT+len(x.beats))}
		cyc.Set("beats", beats)
		cyc.Set("out", dictOf("hp", I(max(0, x.hp)), "mp", I(x.mp), "inj", x.inj, "poison", I(x.poison),
			"gold", I(x.gold), "used", x.used, "gain", x.gain, "win", x.win, "fled", x.fled, "dead", x.dead,
			"foe_hp", I(x.foe.HP), "foe_max", I(x.foe.Max), "rescued", x.rescued))
	}
	cyc.Set("stop", listOf(I(p.Stop[0]), I(p.Stop[1])))
	adv.Set("cyc", cyc)
	return true
}

// heroPick は、分かれ道で冒険者がどちらを選ぶか。職業の気質が出る（1 はたいてい、なさけ深い道）。
func heroPick(h *Dict, rng *PyRandom) int {
	first := 0.5
	switch gs(h, "job") {
	case "騎士", "僧侶":
		first = 0.8
	case "盗賊":
		first = 0.3
	}
	if rng.Random() < first {
		return 1
	}
	return 2
}

// pickLore は、その地方の石碑から 1 つ選ぶ。まだ読んでいないものを先に出す。
func pickLore(adv *Dict, region int, n int64) int {
	all := len(REGIONS[region].Lore)
	var unread []int
	for j := 0; j < all; j++ {
		if !inList(itoa(region)+"-"+itoa(j), advL(adv, "lore")) {
			unread = append(unread, j)
		}
	}
	rng := NewPyRandomV(add(mul(I64(n), I(41)), I(13)))
	if len(unread) > 0 {
		return unread[rng.ChoiceIdx(len(unread))]
	}
	return rng.ChoiceIdx(all)
}

// overlay は、記録された周期の中身を段取りへ写す。
func overlay(p *Plan, adv *Dict, n int64) *Dict {
	c := gd(adv, "cyc")
	if c == nil || !eq(c.Get("n"), I64(n)) {
		return nil
	}
	p.Kind, p.Ename, p.Base, p.Trait = gs(c, "kind"), gs(c, "ename"), gs(c, "base"), gs(c, "trait")
	p.Region = clampInt(gi(c, "region"), 0, len(REGIONS)-1)
	if d := gs(c, "dish"); d != "" {
		p.Dish = d
	}
	p.Room = gi(c, "room")
	if c.Get("lore") != nil {
		p.LoreI = clampInt(gi(c, "lore"), 0, len(REGIONS[p.Region].Lore)-1)
	}
	if s, ok := c.Get("stop").(*List); ok && len(s.a) == 2 {
		a, _ := intOf(s.a[0])
		b, _ := intOf(s.a[1])
		p.Stop = [2]int{int(a), int(b)}
	}
	return c
}

// ---------------------------------------------------------------- 周期の終わり
// finishCycle は、戦い・宿・分かれ道などの結果を冒険者に反映する。steps を進めてよければ true。
func finishCycle(st, adv *Dict, p *Plan, res *Dict, n, now int64) bool {
	h := ensureHero(st, adv, I64(now))
	lv := heroLevel(st)
	c := gd(adv, "cyc")
	if c != nil && !eq(c.Get("n"), I64(n)) {
		c = nil
	}
	var notes []string
	note := func(s string) { notes = append(notes, s) }
	_, gate := atGate(adv)
	advance := !gate
	items := advD(adv, "items")
	dg := gd(adv, "dgn")
	inside := dg != nil && dungeonKind(p.Kind)
	if inside {
		advance = false // ダンジョンの中では、大陸の旅は進まない
	}
	gainGold := func(g int) { addGold(adv, g) }
	takeItem := func(k string, n int) { addInt(items, k, n) }
	if inside {
		gainGold = func(g int) { lootGold(adv, dg, g) }
		takeItem = func(k string, n int) { lootItem(dg, k, n) }
	}
	switch p.Kind {
	case "cook":
		healHero(h, lv, 35, 35)
		if gs(h, "job") == "狩人" {
			healHero(h, lv, 20, 0)
		}
		note("おなか いっぱい！ HPとMPが 回復した")
	case "rain":
		healHero(h, lv, 12, 12)
	case "bard":
		healHero(h, lv, 0, 40)
	case "traveler":
		healHero(h, lv, 0, 100)
		note("魔法使いの おまじないで MPが 満ちた")
	case "town":
		cost := 8 + 2*lv
		if (hpPct(h, lv) < 80 || gd(h, "inj") != nil) && gi(adv, "gold") >= cost {
			addGold(adv, -cost)
			healHero(h, lv, 100, 100)
			h.Set("inj", nil)
			h.Set("poison", I(0))
			note("宿屋で ぐっすり… 傷も 怪我も 治った（" + itoa(cost) + "ゴールド）")
		} else {
			healHero(h, lv, 20, 20)
		}
		if gi(items, "ほしのかけら") >= 3 && gi(adv, "forge") < FORGE_MAX {
			addInt(items, "ほしのかけら", -3)
			addInt(adv, "forge", 1)
			note("かじ屋が ほしのかけらで 剣を きたえた！ ＋" + itoa(gi(adv, "forge")))
		}
		if gi(items, "ひかるいし") >= 3 && gi(adv, "guard") < GUARD_MAX {
			addInt(items, "ひかるいし", -3)
			addInt(adv, "guard", 1)
			note("ひかるいしで 鎧が 強くなった！ ＋" + itoa(gi(adv, "guard")))
		}
	case "fishing":
		if gs(h, "job") == "狩人" {
			healHero(h, lv, 15, 0)
		}
	case "fork":
		if f := forkOf(gs(gd(c, "fork"), "id")); f != nil {
			ch := f.A
			if gi(gd(c, "fork"), "pick") == 2 {
				ch = f.B
			}
			adv.Set("karma", I(gi(adv, "karma")+ch.Karma))
			addGold(adv, ch.Gold)
			healHero(h, lv, ch.HP, 0)
			if ch.Item != "" {
				addInt(items, ch.Item, 1)
			}
			if ch.Ally {
				addInt(adv, "allies", 1)
				addInt(adv, "lap_allies", 1)
			}
		}
		addInt(adv, "forks", 1)
		addInt(adv, "lap_forks", 1)
	case "grave":
		if g := gd(adv, "grave"); g != nil {
			note(recoverGrave(adv, g))
			adv.Set("grave", nil)
		}
	}
	if o := gd(c, "out"); o != nil && fightKind(p.Kind) {
		h.Set("hp", I(gi(o, "hp")))
		h.Set("mp", I(gi(o, "mp")))
		if k := gs(o, "inj"); k != "" {
			h.Set("inj", dictOf("kind", k, "left", I(INJURY_CYCLES)))
		}
		if gi(o, "poison") > 0 {
			h.Set("poison", I(gi(o, "poison")))
		}
		gainGold(gi(o, "gold"))
		if u := gd(o, "used"); u != nil {
			for _, k := range u.keys {
				addInt(items, k, -gi(u, k))
			}
		}
		if g := gd(o, "gain"); g != nil {
			for _, k := range g.keys {
				if k == "はこおばけ" {
					incKey(advD(adv, "kills"), k, I(1))
				} else {
					takeItem(k, gi(g, k))
				}
			}
		}
		if truthy(o.Get("win")) {
			incKey(advD(adv, "kills"), p.Ename, I(1))
			addInt(h, "kills", 1)
		}
		if p.Kind == "guardian" {
			switch {
			case truthy(o.Get("win")):
				advance = true
				adv.Set("gate", nil)
				adv.Set("ready", I(0))
				adv.Set("allies", I(0))
				if p.Region == len(GUARDIANS)-1 {
					note(endStory(adv, h, I64(now)))
				}
			case truthy(o.Get("fled")):
				// 逃げのびると、主も傷を半分ほど癒やす
				hp, mx := gi(o, "foe_hp"), gi(o, "foe_max")
				adv.Set("gate", dictOf("hp", I(hp+(mx-hp)/2), "max", I(mx)))
				adv.Set("ready", I(0))
			default:
				adv.Set("gate", dictOf("hp", I(gi(o, "foe_hp")), "max", I(gi(o, "foe_max"))))
			}
			if truthy(o.Get("fled")) && hpPct(h, lv) < 30 {
				healHero(h, lv, 1, 0)
			}
		}
		if who := gs(o, "rescued"); who != "" {
			note(RESCUERS[who])
			rescuedAfter(adv, h, p, who, n, note)
			inside = false
		}
		if truthy(o.Get("win")) && hasPet(adv, "fairy") {
			healHero(h, lv, 2+bondLv(adv, "fairy")/2, 0)
		}
		if truthy(o.Get("win")) && gi(items, "みどりの宝珠") > 0 {
			healHero(h, lv, 5, 0)
		}
		if truthy(o.Get("dead")) {
			res.Set("dead", true)
			passOn(st, adv, h, p, n, now)
			res.Set("note", "")
			return false
		}
	}
	if inside {
		dungeonFinish(adv, h, lv, p, c, res, note)
	}
	if p.Kind == "dgate" && truthy(gdGet(gd(c, "dg"), "enter")) {
		adv.Set("dgn", dictOf("id", I(p.Region), "room", I(0), "depth", I(gi(gd(c, "dg"), "depth")), "gold", I(0), "items", NewDict()))
		adv.Set("dgn_wait", I(0))
	}
	capItems(adv)
	// 仲間のきずなは、一緒に歩いた分だけ深まる
	bond := advD(adv, "bond")
	rng := NewPyRandomV(add(mul(I64(n), I(8191)), I(5)))
	for _, who := range partyOf(adv) {
		before := bondLv(adv, who)
		addInt(bond, who, 1)
		if after := bondLv(adv, who); after > before {
			note(PET_NAME[who] + "との きずなが Lv" + itoa(after) + " に なった！")
		}
	}
	if hasPet(adv, "cat") && rng.Random() < 0.02+0.008*float64(bondLv(adv, "cat")) {
		it := []string{"やくそう", "ほしのかけら", "ひかるいし", "ふしぎなかぎ"}[rng.ChoiceIdx(4)]
		addInt(items, it, 1)
		note("ねこが " + it + "を くわえて きた！")
	}
	if len(notes) > 0 {
		res.Set("note", notes[len(notes)-1])
		if len(notes) > 1 {
			res.Set("note2", notes[0])
		}
	}
	return advance
}

// endStory は、バグの王との結末を決める。旅の途中の選び方で 3 通りに分かれる。
func endStory(adv, h *Dict, now V) string {
	key, text := "slay", "バグの王を うちたおした！ 大陸に 朝が 来る"
	n := gi(adv, "lap_forks")
	switch {
	case n >= 8 && gi(adv, "karma")*100 >= n*32:
		key, text = "peace", "剣を おさめ、王の手を とった。バグの王は はじめて 笑った"
	case n >= 8 && gi(adv, "lap_allies")*100 >= n*27:
		key, text = "bonds", "助けた みんなの 力で、バグの王を 封印した！"
	}
	incKey(advD(adv, "endings"), key, I(1))
	adv.Set("last_ending", dictOf("t", now, "key", key, "name", gs(h, "name")))
	for _, k := range []string{"karma", "lap_allies", "lap_forks"} {
		adv.Set(k, I(0))
	}
	return text
}

var ENDINGS = []struct{ Key, Name, Hint string }{
	{"slay", "討伐の結末", "力で 王を たおす"},
	{"peace", "和解の結末", "なさけ深く 旅をする"},
	{"bonds", "きずなの結末", "たくさんの者を 助ける"},
}

// ---------------------------------------------------------------- 代替わり
func passOn(st, adv, h *Dict, p *Plan, n, now int64) {
	lv := heroLevel(st)
	gen, name, job := gi(h, "gen"), gs(h, "name"), gs(h, "job")
	region, lap := regionOf(journey(adv))
	l := advL(adv, "ancestors")
	late := dictOf("gen", I(gen), "name", name, "job", job, "lv", I(lv), "region", I(region), "lap", lap,
		"cause", p.Ename, "kills", I(gi(h, "kills")), "cycles", I(gi(h, "cycles")), "t", I64(now))
	late.Set("epitaph", epitaphOf(late))
	l.a = append(l.a, late)
	if len(l.a) > ANCESTORS_KEEP {
		l.a = l.a[len(l.a)-ANCESTORS_KEEP:]
	}
	addInt(adv, "deaths", 1)

	// 剣と持ち物は墓に残る。ゴールドは半分を次の代へ送る
	items := advD(adv, "items")
	left := NewDict()
	for _, k := range items.keys {
		if gi(items, k) > 0 {
			left.Set(k, I(gi(items, k)))
		}
		items.Set(k, I(0)) // キーは残す（図鑑に載ったことは消えない）
	}
	gold := gi(adv, "gold")
	adv.Set("grave", dictOf("gen", I(gen), "name", name, "job", job, "sword", I(gi(adv, "sword")),
		"forge", I(gi(adv, "forge")), "guard", I(gi(adv, "guard")), "gold", I(gold-gold/2), "items", left,
		"epitaph", gs(late, "epitaph")))
	adv.Set("gold", I(gold/2))
	for _, k := range []string{"sword", "forge", "guard", "ready"} {
		adv.Set(k, I(0))
	}

	// 主に敗れたら、地方の中を 30 分ほど手前から歩き直す
	if p.Kind == "guardian" {
		steps := toIndex(journey(adv))
		start := toIndex(lap)*LAP + REGIONS[region].At
		adv.Set("steps", I(max(start, steps-60)))
	}
	adv.Set("gate", nil)
	adv.Set("dgn", nil) // ダンジョンで拾った物は、もどらない
	adv.Set("dgn_wait", I(0))

	rng := NewPyRandomV(add(mul(I64(n), I(12289)), I(gen)))
	next := gs(adv, "next_job")
	if next == "" {
		for next == "" || next == job {
			next = JOBS[rng.ChoiceIdx(len(JOBS))].Name
		}
	}
	adv.Set("next_job", "")
	newName := name
	for newName == name {
		newName = HERO_NAMES[rng.ChoiceIdx(len(HERO_NAMES))]
	}
	// 先代の教え: 3 分の 1 のレベルから始まる
	startLv := max(1, lv/3)
	newHero(adv, gen+1, newName, next, sub(xpOf(st), I(totalXP(startLv))), startLv, I64(now))
	addInt(items, "やくそう", 3)
	adv.Set("last_death", dictOf("t", I64(now), "gen", I(gen), "name", name, "job", job, "lv", I(lv), "cause", p.Ename))
	adv.Set("last_birth", dictOf("t", I64((n+1)*CYCLE-cycleOffset(WORLD)), "n", I64(n+1)))
}

func recoverGrave(adv, g *Dict) string {
	found := []string{}
	if s := gi(g, "sword"); s > gi(adv, "sword") {
		adv.Set("sword", I(s))
		found = append(found, SWORDS[s].Name)
	}
	for _, k := range []string{"forge", "guard"} {
		if gi(g, k) > gi(adv, k) {
			adv.Set(k, I(gi(g, k)))
		}
	}
	// 先代がすでに稼いだ分なので、earned には足さない
	adv.Set("gold", I(gi(adv, "gold")+gi(g, "gold")))
	if gi(g, "gold") > 0 {
		found = append(found, itoa(gi(g, "gold"))+"ゴールド")
	}
	if it := gd(g, "items"); it != nil && it.Len() > 0 {
		for _, k := range it.keys {
			addInt(advD(adv, "items"), k, gi(it, k))
		}
		found = append(found, "持ち物")
	}
	if len(found) == 0 {
		return gs(g, "name") + "の こころざしを 受けついだ"
	}
	return gs(g, "name") + "の形見: " + strings.Join(found, "・") + "を 受けついだ"
}

// ---------------------------------------------------------------- コマンド
// nextMain は `statusline-quest next <職業>`。次の代の職業を決めておく。
func nextMain(arg string) (string, bool) {
	names := []string{}
	job := jobByArg(arg)
	for _, j := range JOBS {
		names = append(names, tr(j.Name))
		if j.Name == job {
			ok := false
			saveAdv(NewDict(), func(adv *Dict) bool { adv.Set("next_job", job); ok = true; return true })
			if !ok {
				return "記録を 書けませんでした。", false
			}
			return "次の代は「" + job + "」に なります。", true
		}
	}
	return "使い方: statusline-quest next <" + strings.Join(names, "|") + ">", false
}
