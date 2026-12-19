package main

// むかしのバグレポート・墓碑銘・地方の名物料理。文を足すときは、ここを直す。

import (
	"hash/crc32"
	"strings"
)

// BUG_REPORT は、掘ると中身が読める品。
const BUG_REPORT = "むかしのバグレポート"

// REPORTS は、足すときは必ず末尾へ（記録には番号が残る）。
var REPORTS = []string{
	"再現手順: ふつうに 使う",
	"優先度: 高（三百年前より）",
	"担当者: 旅に 出ました",
	"わしの 水晶玉では 再現せず",
	"直りました。わけは わかりません",
	"仕様です。末代まで 仕様です",
	"重複: 千年前の 報告を 見よ",
	"急ぎ。王が うしろで 見ている",
	"ときどき 起きる。満月とは かぎらない",
	"昨日まで 動いていた。だれも さわっていない",
	"画面の 写し: 粘土板 七枚目に つづく",
	"名前に 絵文字を 使うと、城門が 開かない",
	"影響: 小（ただし 王国は ほろびた）",
	"再起動で 直ったので 閉じます（四十二回目）",
	"うるう年にだけ、ドラゴンが 二匹 出る",
	"記録を 取ると 起きない。記録を 取ったまま 出荷する",
	"期待: 橋が 下りる。実際: 橋が 落ちる",
	"調査中…（筆跡は ここで とぎれている）",
	"かんたんな 修正の はず。三人 もどらず",
	"様子見。様子を 見ていた者も 引退した",
	"「エラーが 出た」とだけ ある。どんな エラーかは ない",
	"宿代が 1ゴールド 合わない。主人が 泣いている",
	"次の 版で 直す。次の 版: 未定",
	"練習用の 魔王と まちがえて、本物を 起こした",
	"直すと となりの村が 沈む。それでも 直しますか",
	"回避策: 左足から 入る",
	"この不具合を たよりに 暮らす村が ある。直すな",
	"犯人の 名は、文字化けして 読めない",
	"報告者も 担当者も 自分。三年 返事を 待っている",
	"真夜中に 直した。朝には 何を したのか わからない",
}

// REGION_DISHES は、その地方でだけ作れる料理（REGIONS と同じ順）。
var REGION_DISHES = [][]string{
	{"草だんご", "はちみつトースト", "野いちごのタルト", "たまごサンド"},
	{"きのこのバターやき", "木の実のリゾット", "どんぐりクッキー", "山菜のてんぷら"},
	{"サソリのからあげ", "サボテンステーキ", "ナツメヤシのあまに", "砂むしポテト"},
	{"あつあつおでん", "かまくらなべ", "雪どけミルクティー", "こおりイチゴ"},
	{"ようがんカレー", "岩やきピザ", "火口のゆでたまご", "げきからラーメン"},
	{"星くずシャーベット", "三日月のクロワッサン", "ほしぞらゼリー", "流れ星のコンペイトウ"},
}

// EPITAPH_FOE は、倒した相手ごとの墓碑銘。色違いの敵は、名前の終わりが同じものを使う。
var EPITAPH_FOE = map[string]string{
	"ぷるぷる":     "やわらかい ものほど、あなどるな",
	"こうもり":     "上を 見よ。つねに",
	"おばけ":      "「おばけなど いない」が 口ぐせだった",
	"きのこ":      "食べられると 思った",
	"へび":       "地図は 正しかった。足もとを 見なかった",
	"ゴブリン":     "財布だけは 守りぬいた",
	"どくバチ":     "花は、とても きれいだった",
	"おおかみ":     "群れの 数を、一匹 数えまちがえた",
	"トレント":     "木に よりかかって 休んだ。木では なかった",
	"サソリ":      "くつの 中を、見るべきだった",
	"ミイラ":      "「古すぎて もう 動かない」と 聞いていた",
	"ゆきだるま":    "かわいいと 思った",
	"こおりのせいれい": "「すこしだけ 休む」と 言った",
	"ひのたま":     "消した つもりの 火だった",
	"ゴーレム":     "押せば 動くと 思った",
	"よろいのぼうれい": "よろいの 中に、だれも いないと 思った",
	"くらやみのめ":   "闇を のぞき、闇にも のぞかれた",
	"きんのぷるぷる":  "まぶしさに、目が くらんだ",
	"ちびドラゴン":   "「ちび」の 名に だまされた",
	"はこおばけ":    "宝箱は、あけるまで 宝箱では ない",
	"バグの魔物":    "「小さな バグだ」と 言っていた",
	"ぷるぷる大王":   "小さいうちに、手を 打つべきだった",
	"ささやきの大樹":  "根の 深さを、見あやまった",
	"さばくの大サソリ": "前だけを 見て、尾を 見なかった",
	"こおりの巨人":   "春まで 待てば よかった",
	"かえんりゅう":   "火の 前に 立ち、一歩も 引かなかった",
	"バグの王":     "あと 一行、とどかなかった",
}

// EPITAPH_JOB は、職業ごとの墓碑銘。
var EPITAPH_JOB = map[string]string{
	"騎士":   "たての 傷は、すべて 前の 側に ある",
	"魔法使い": "さいごの 呪文は、だれにも 聞きとれなかった",
	"盗賊":   "この墓の 中身は、もう 空かも しれない",
	"僧侶":   "人の 傷ばかり、なおしていた",
	"狩人":   "さいごの 矢は、まだ 空を とんでいる",
	"侍":    "刀は 折れても、礼は くずさなかった",
}

func epitaphFoe(name string) string {
	if s, ok := EPITAPH_FOE[name]; ok {
		return s
	}
	for _, k := range ENEMY_KEYS {
		if strings.HasSuffix(name, k) {
			return EPITAPH_FOE[k]
		}
	}
	return ""
}

// epitaphOf は、先祖 a の墓碑銘。刻まれたものが無ければ（古い記録）、その人の旅から決める。
func epitaphOf(a *Dict) string {
	if a == nil {
		return ""
	}
	if s := gs(a, "epitaph"); s != "" {
		return s
	}
	var c []string
	if s := epitaphFoe(gs(a, "cause")); s != "" {
		c = append(c, s, s, s) // 倒れた相手の一文が、いちばん出やすい
	}
	if s := EPITAPH_JOB[gs(a, "job")]; s != "" {
		c = append(c, s)
	}
	kills, cycles := gi(a, "kills"), gi(a, "cycles")
	switch {
	case cycles < 60:
		c = append(c, "「すぐ もどる」と 言って 出た")
	case cycles >= 600:
		c = append(c, "くつの 底が、旅の 長さを 知っている")
	default:
		c = append(c, "まだ 途中の 地図を、あとの 者へ のこす")
	}
	if kills >= 100 {
		c = append(c, itoa(kills)+" の 魔物が、その名を 忘れない")
	}
	if gi(a, "lv") >= 20 {
		c = append(c, "つよかった。やさしさは、もっと つよかった")
	}
	if gi(a, "gen") >= 10 {
		c = append(c, "旅は 長い。一人では 終わらぬほどに")
	}
	seed := crc32.ChecksumIEEE([]byte(itoa(gi(a, "gen")) + gs(a, "name") + gs(a, "job") + itoa(cycles)))
	return c[int(seed%uint32(len(c)))]
}

// pickText は、料理とバグレポートの中身を周期の始めに決めて cyc に残す。
func pickText(adv, cyc *Dict, p *Plan, n int64) {
	rng := NewPyRandomV(add(mul(I64(n), I(43)), I(17)))
	switch {
	case p.Kind == "cook":
		if local := REGION_DISHES[p.Region]; rng.Random() < 0.65 {
			p.Dish = local[rng.ChoiceIdx(len(local))]
		}
		cyc.Set("dish", p.Dish)
	case p.Kind == "dig" && p.Find.Name == BUG_REPORT:
		var unread []int
		for i := range REPORTS {
			if !inList(itoa(i), advL(adv, "reports")) {
				unread = append(unread, i)
			}
		}
		i := rng.ChoiceIdx(len(REPORTS))
		if len(unread) > 0 {
			i = unread[rng.ChoiceIdx(len(unread))]
		}
		cyc.Set("report", I(i))
		p.Stop[1] = 28
	}
}

// reportOf は、この周期に掘り出したバグレポートの番号と中身。
func reportOf(adv *Dict) (int, string) {
	c := gd(adv, "cyc")
	if c == nil || c.Get("report") == nil {
		return -1, ""
	}
	i := clampInt(gi(c, "report"), 0, len(REPORTS)-1)
	return i, REPORTS[i]
}

// reportBook は、冒険の書の「むかしのバグレポート」の部分。
func reportBook(adv *Dict, C, D, R string) []string {
	out := []string{""}
	cnt := 0
	for i, s := range REPORTS {
		if inList(itoa(i), advL(adv, "reports")) {
			out = append(out, "  「"+s+"」")
			cnt++
		}
	}
	out[0] = C + BUG_REPORT + " " + itoa(cnt) + "/" + itoa(len(REPORTS)) + R
	if cnt == 0 {
		out = append(out, "  "+D+"（穴を掘ると、たまに 見つかる）"+R)
	}
	return out
}
