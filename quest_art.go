package main

// 冒険者の職業・新しい敵・地方の主の絵。左右対称の絵は左半分だけを書き、mirror で広げる。
// 1 文字の升は横 2 × 縦 4 ドットで 2 色までなので、色の境目は 2 列・4 行の区切りに寄せると潰れにくい。

func mirror(half Sprite) Sprite {
	out := make(Sprite, len(half))
	for i, row := range half {
		b := []byte(row)
		for j := len(row) - 1; j >= 0; j-- {
			b = append(b, row[j])
		}
		out[i] = string(b)
	}
	return out
}

// sway は、歩いて見えるように 1 升（2 ドット）横へずらした 2 枚目の絵を作る。
func sway(s Sprite) [2]Sprite {
	out := make(Sprite, len(s))
	for i, row := range s {
		out[i] = row[2:] + ".."
	}
	return [2]Sprite{s, out}
}

func enemyArt(half Sprite) [2]Sprite { return sway(mirror(half)) }

// 地方ごとの敵。値の Region は、その敵が出る地方の番号。
type RegionEnemy struct {
	Name   string
	Region []int
	Trait  string
	Art    [2]Sprite
	Talk   []string
}

var REGION_ENEMIES = []RegionEnemy{
	{"ゴブリン", []int{0, 1}, "thief", enemyArt(Sprite{
		"........", "........", "........", "........",
		"....VVVV", "VV..VVVV", "VVVVVVVV", "..VVVVVV",
		"..VVkkVV", "..VVkkVV", "..VVVVVV", "..VVVVVV",
		"..VVLLLL", "..VVLLLL", "....LLLL", "....LL.."}),
		[]string{"は 財布を じっと見ている", "は けけけと わらった", "は こん棒を ふりまわしている"}},
	{"どくバチ", []int{0, 2}, "poison", enemyArt(Sprite{
		"........", "........", "....kk..", "....kk..",
		"WWWW..YY", "WWWWYYYY", "WWWWYYkk", "..WWYYkk",
		"....kkkk", "....kkkk", "....YYYY", "....YYYY",
		"....kkkk", "....kkkk", "......YY", "......kk"}),
		[]string{"は ぶんぶん うなっている", "は 針を 光らせた", "は 花の みつを なめている"}},
	{"おおかみ", []int{1, 3}, "fast", enemyArt(Sprite{
		"..EE....", "..EEE...", "..EEEEEE", "..EEEEEE",
		"..EEYYEE", "..EEYYEE", "..EEEEEE", "..EEEEEE",
		"....WWWW", "....WWWW", "....WWkk", "....WWkk",
		"....EEEE", "..EEEEEE", "..EE..EE", "..EE..EE"}),
		[]string{"は 低く うなっている", "は まわりを 回っている", "は 遠ぼえを した"}},
	{"トレント", []int{1}, "hard", enemyArt(Sprite{
		"....TTTT", "..TTTTTT", "TTTTTTTT", "TTTTTTTT",
		"TTTTTTTT", "TTTTTTTT", "..TTTTTT", "....TTTT",
		"..LLLLLL", "..LLYYLL", "..LLYYLL", "..LLLLLL",
		"..LLLLkk", "..LLLLkk", "..LLLLLL", "LLLL..LL"}),
		[]string{"は えだを ゆらしている", "は 古い呪文を ささやいた", "は ただの木の ふりをしている"}},
	{"サソリ", []int{2}, "poison", enemyArt(Sprite{
		"......RR", "......RR", "......jj", "......jj",
		"jjjj..jj", "jjjj..jj", "jj....jj", "jj....jj",
		"jjjjjjjj", "..jjjjjj", "..jjkkjj", "..jjkkjj",
		"jjjjjjjj", "....jjjj", "..jjjjjj", "..jj...."}),
		[]string{"は 尾を もちあげた", "は はさみを 鳴らしている", "は 砂に もぐりかけた"}},
	{"ミイラ", []int{2}, "strong", enemyArt(Sprite{
		"....EEEE", "....WWWW", "....EEEE", "....WWWW",
		"....RRWW", "....RRWW", "....WWWW", "....EEEE",
		"WWWWWWWW", "EEEEEEEE", "WW..WWWW", "....EEEE",
		"....WWWW", "....EEEE", "....WW..", "....EE.."}),
		[]string{"は ほうたいを ひきずっている", "は うめき声を あげた", "は 古い テストを 守っている"}},
	{"ゆきだるま", []int{3}, "normal", enemyArt(Sprite{
		"....kkkk", "....kkkk", "..kkkkkk", "..kkkkkk",
		"..WWkkWW", "..WWkkWW", "..WWWWOO", "..WWWWOO",
		"..WWWWWW", "WWWWWWWW", "WWWWWWkk", "WWWWWWkk",
		"WWWWWWWW", "WWWWWWWW", "WWWWWWWW", "..WWWWWW"}),
		[]string{"は にこにこ している", "は 雪玉を まるめている", "は とけないように 気をつけている"}},
	{"こおりのせいれい", []int{3, 5}, "heal", enemyArt(Sprite{
		"......AA", "......AA", "....AAAA", "....AAAA",
		"..AAWWAA", "..AAWWAA", "..AAWWAA", "..AAAAAA",
		"AAAAAAAA", "AAAAAAAA", "..AAAAAA", "..UUAAAA",
		"....UUUU", "....UUUU", "......UU", "......UU"}),
		[]string{"は きらきら 光っている", "は 息を こおらせた", "は 変わらぬ歌を うたっている"}},
	{"ひのたま", []int{4}, "strong", enemyArt(Sprite{
		"......RR", "....RR..", "....RRRR", "..RRRRRR",
		"..RROOOO", "RRRROOOO", "RRROOOOO", "RROOOOOO",
		"RROOkkOO", "RROOkkOO", "RROOOOOO", "RROOOOOO",
		"..RROOYY", "..RROOYY", "....RRRR", "......RR"}),
		[]string{"は ぱちぱち はぜている", "は ふくらんできた", "は あたりを こがしている"}},
	{"ゴーレム", []int{4, 2}, "hard", enemyArt(Sprite{
		"....EEEE", "....EEEE", "....EEYY", "....EEYY",
		"....EEEE", "EEEEEEEE", "EEEEEEEE", "EEEEEEEE",
		"EEEEllll", "EEEEllll", "EE..EEEE", "EE..EEEE",
		"EE..EEEE", "EE..EEEE", "....EE..", "..EEEE.."}),
		[]string{"は ごごご と 立ちあがった", "は 命令を 待っている", "は 岩の こぶしを かまえた"}},
	{"よろいのぼうれい", []int{5}, "hard", enemyArt(Sprite{
		"......RR", "......RR", "....GGGG", "....GGGG",
		"..GGkkkk", "..GGkRkk", "..GGkkkk", "..GGkkkk",
		"....GGGG", "GGGGGGGG", "GGGGDDDD", "GG..DDDD",
		"GG..GGGG", "....GGGG", "....DDDD", "....DD.."}),
		[]string{"は むかしの 勇者の 鎧だ…", "は だまって 剣を ぬいた", "の 中は からっぽだ"}},
	{"くらやみのめ", []int{5, 4}, "curse", enemyArt(Sprite{
		"........", "........", "....DDDD", "..DDDDDD",
		"DDDDWWWW", "DDDDWWWW", "DDWWWWRR", "DDWWWWRR",
		"DDWWWWkk", "DDWWWWkk", "DDDDWWWW", "DDDDWWWW",
		"..DDDDDD", "....DDDD", "..DD..DD", "..DD..DD"}),
		[]string{"が じっと 見つめている", "が まばたきを した", "は すべてを 見すかしている"}},
	// v1.6.0 から
	{"いたずらうさぎ", []int{0}, "fast", enemyArt(Sprite{
		"..WW....", "..WW....", "..WWWW..", "..WWPP..",
		"..WWPP..", "..WWWWWW", "WWWWWWWW", "WWWWkkWW",
		"WWWWWWWW", "..WWWWPP", "....WWWW", "..WWWWWW",
		"WWWWWWWW", "WWWWWWWW", "..WWWWWW", "WWWW..WW"}),
		[]string{"は 耳を ぴくぴく させている", "は にんじんを かじっている", "は 足を ふみならした"}},
	{"かかしへい", []int{0}, "hard", enemyArt(Sprite{
		"....YYYY", "..YYYYYY", "YYYYYYYY", "..LLLLLL",
		"..LLkkLL", "..LLLLLL", "....LLkk", "......LL",
		"LLLLLLLL", "RRRRRRRR", "..RRRRRR", "....RRRR",
		"......LL", "......LL", "......LL", "....LLLL"}),
		[]string{"は 畑を 守っている つもりだ", "は 風に ゆれている", "は からすを 追いはらった"}},
	{"もりのくま", []int{1}, "strong", enemyArt(Sprite{
		"..LL....", "LLLL....", "LLLLLLLL", "..LLLLLL",
		"..LLkkLL", "..LLLLLL", "....LLll", "....LLkk",
		"LLLLLLLL", "LLLLLLLL", "LLLLllll", "LLLLllll",
		"LLLLLLLL", "..LLLLLL", "..LLLL..", "LLLLLL.."}),
		[]string{"は はちみつの においを かいでいる", "は 立ちあがって ほえた", "は 木で 背中を かいている"}},
	{"いばらのつる", []int{1, 2}, "poison", enemyArt(Sprite{
		"......TT", "....TTTT", "..TT..TT", "TTTTRRTT",
		"..TTRRTT", "....TTTT", "..VV..TT", "VVVV..TT",
		"..VVTTTT", "....TTVV", "..TTTTVV", "TTTT..TT",
		"TT....TT", "TTTT..TT", "..TTTTTT", "....TTTT"}),
		[]string{"は とげを のばしている", "は 足に からみつこうと している", "は 花を ひとつ さかせた"}},
	{"ハゲタカ", []int{2}, "fast", enemyArt(Sprite{
		"........", "........", "......WW", "....WWWW",
		"....WWkk", "......RR", "LL..LLLL", "LLLLLLLL",
		"LLLLLLLL", "..LLLLLL", "LL..LLLL", "....LLLL",
		"....LLWW", "......LL", "......RR", "....RR.."}),
		[]string{"は 頭の 上を 回っている", "は こちらが たおれるのを 待っている", "は 羽を ひろげた"}},
	{"サボテンもどき", []int{2}, "hard", enemyArt(Sprite{
		"......CC", "......CC", "..CC..CC", "..CC..CC",
		"..CCCCCC", "....CCCC", "....CCkk", "....CCCC",
		"CC..CCCC", "CCCCCCRR", "..CCCCCC", "....CCCC",
		"....YYYY", "....LLLL", "..LLLLLL", "..LLLLLL"}),
		[]string{"は サボテンの ふりを している", "は とげを 逆立てた", "は 水を ためこんでいる"}},
	{"イエティ", []int{3}, "strong", enemyArt(Sprite{
		"....WWWW", "..WWWWWW", "..WWAAAA", "..WWAkAA",
		"..WWAAAA", "WWWWWWkk", "WWWWWWWW", "WWWWWWWW",
		"WWWWWWWW", "AAWWWWWW", "AAWWWWWW", "WWWWWWWW",
		"..WWWWWW", "..WWWW..", "..WWWW..", "WWWWWW.."}),
		[]string{"は 胸を たたいている", "の 足あとは とても 大きい", "は 雪の 中から あらわれた"}},
	{"ペンギンへい", []int{3}, "normal", enemyArt(Sprite{
		"........", "........", "....kkkk", "..kkkkkk",
		"..kkWWkk", "..kkkkWW", "..kkkkOO", "kkkkWWWW",
		"kk..WWWW", "kk..WWWW", "kkkkWWWW", "..kkWWWW",
		"..kkWWWW", "..kkkkWW", "....OOOO", "..OOOO.."}),
		[]string{"は 列を つくって 行進している", "は 氷の 上を すべってきた", "は 敬礼した"}},
	{"ほのおトカゲ", []int{4}, "fast", enemyArt(Sprite{
		"........", "........", "........", "....RRRR",
		"..RRRRRR", "..RRYkRR", "RRRRRRRR", "OO..RRRR",
		"....RRRR", "RRRRRRRR", "RROOOOOO", "RROOOOOO",
		"..RRRRRR", "RRRR..RR", "RR....RR", "RRRR..RR"}),
		[]string{"は 舌を ちろちろ 出している", "は 岩の 上で ひなたぼっこ している", "の しっぽが 燃えている"}},
	{"はいのまじゅつし", []int{4, 5}, "curse", enemyArt(Sprite{
		"......DD", "....DDDD", "..DDDDDD", "DDDDDDDD",
		"..DDEEEE", "..DDRREE", "..DDEEEE", "....EEEE",
		"DDDDDDDD", "DDDDDDDD", "..DDDDDD", "..DDDDDD",
		"..DDDDDD", "DDDDDDDD", "DDDDDDDD", "DDDD..DD"}),
		[]string{"は 灰の 呪文を となえている", "は 杖を ふりあげた", "は ぶつぶつ つぶやいている"}},
	{"ながれぼしのこ", []int{5}, "heal", enemyArt(Sprite{
		"........", "......YY", "......YY", "....YYYY",
		"YYYYYYYY", "..YYYYYY", "....YYkk", "....YYYY",
		"..YYYYYY", "..YYYYYY", "..YY..YY", "YY....YY",
		"........", "....GG..", "..GG....", "GG......"}),
		[]string{"は きらきら またたいている", "は 空へ 帰りたそうだ", "は 願いを 聞きたがっている"}},
	{"やみのきし", []int{5}, "strong", enemyArt(Sprite{
		"......kk", "....kkkk", "..kkkkkk", "..kkRRkk",
		"..kkkkkk", "....kkkk", "DDDDDDDD", "DDkkDDDD",
		"DDkkDDDD", "DDkkDDDD", "GG..DDDD", "....kkkk",
		"....kkkk", "....kk..", "....kk..", "..kkkk.."}),
		[]string{"は 黒い 剣を かまえた", "は だまって こちらを 見ている", "は バグの王に 仕えている"}},
}

// 地方の終わりで待つ主（最後はバグの王）。絵は 24 ドット幅。
type Guardian struct {
	Name, Intro, Attack, Last string
	Art                       [2]Sprite
}

var GUARDIANS = []Guardian{
	{"ぷるぷる大王", "草原が ゆれている… ぷるぷる大王が あらわれた！", "の のしかかり！", "大王は ちいさな ぷるぷるに もどった", enemyArt(Sprite{
		"........KK..", "....KK..KK..", "....KKKKKKKK", "....KKKKKKKK",
		"......UUUUUU", "....UUUUUUUU", "..UUUUUUUUUU", "..UUUUUUUUUU",
		"UUUUUUWWkkUU", "UUUUUUWWkkUU", "UUUUUUkkkkUU", "UUUUUUkkkkUU",
		"UUUUUUUUUUkk", "UUUUUUUUUUkk", "UUUUUUUUUUUU", "..bbbbbbbbbb"})},
	{"ささやきの大樹", "森の おくで 大樹が 目を ひらいた…！", "の 根が おそいかかる！", "大樹は しずかに 眠りに ついた", enemyArt(Sprite{
		"....TTTTTTTT", "..TTTTTTTTTT", "TTTTTTTTTTTT", "TTTTTTTTTTTT",
		"TTTTRRTTTTTT", "TTTTRRTTTTTT", "TTTTTTTTTTTT", "..TTTTTTTTTT",
		"....LLYYYYLL", "....LLYYYYLL", "LL..LLLLLLLL", "LL..LLLLLLLL",
		"LLLLLLLLkkkk", "..LLLLLLkkkk", "..LLLLLLLLLL", "LLLLLL..LLLL"})},
	{"さばくの大サソリ", "砂が さけた！ 大サソリが あらわれた！", "の 毒の尾！", "大サソリは 砂の 下へ 沈んでいった", enemyArt(Sprite{
		"........RRRR", "........RRRR", "........HHHH", "HHHH....HHHH",
		"HHHHHH....HH", "HHHHHH....HH", "HH..HH....HH", "HH........HH",
		"HHHH..HHHHHH", "HHHHHHHHHHHH", "....HHYYHHHH", "....HHYYHHHH",
		"HHHHHHHHHHkk", "HHHHHHHHHHkk", "..HHHHHHHHHH", "HHHH..HHHH.."})},
	{"こおりの巨人", "吹雪の むこうから 巨人が 歩いてくる…！", "の こおりの こぶし！", "巨人は 雪に もどっていった", enemyArt(Sprite{
		"......AA..AA", "......AAAAAA", "......AAAAAA", "......AAAAAA",
		"......AARRAA", "......AARRAA", "......AAAAAA", "......AAWWWW",
		"AAAAAAAAAAAA", "AAAAAAAAAAAA", "AAAAAAUUUUUU", "AAAA..UUUUUU",
		"AAAA..AAAAAA", "AAAA..AAAAAA", "......AAAA..", "....AAAAAA.."})},
	{"かえんりゅう", "火口から りゅうが まいあがった！", "は 灼熱の ほのおを はいた！", "りゅうは 火口へ 帰っていった", enemyArt(Sprite{
		"RR......RR..", "RRRR....RRRR", "RRRRRR..RRRR", "RRRRRR..RRRR",
		"RRRRRRRRYYkk", "RRRRRRRRYYkk", "RRRRRRRRRRRR", "RRRRRRRRRRRR",
		"RR..RRRRRRkk", "RR..RRRRWWRR", "....RRYYYYYY", "....RRYYYYYY",
		"....RRYYYYYY", "....RRYYYYYY", "....RRRRRR..", "..RRRRRR...."})},
	{"バグの王", "ついに… バグの王が 玉座から 立ちあがった！", "の 例外の あらし！", "", enemyArt(Sprite{
		"..kk..KK..KK", "..kk..KKKKKK", "....kkKKKKKK", "....kkKKKKKK",
		"......DDDDDD", "....DDDDDDDD", "....DDRRRRDD", "....DDRRRRDD",
		"kkkkDDDDDDDD", "..kkDDWWkkWW", "HHHHDDDDDDDD", "HHHHDDDDDDDD",
		"HHDDDDDDDDDD", "HHDDDDKKKKKK", "HHDDDDDDDDDD", "HHkkkk..kkkk"})},
}

var SGRAVE = mirror(Sprite{
	"........", "........", "........", "........",
	"......EE", "......EE", "....EEEE", "....EEEE",
	"....EEEE", "....EElE", "....EElE", "....EEEE",
	"....EEEE", "....EEEE", "..TTEEEE", "..TTTTTT"})

var SSIGN = Sprite{
	"................", "................", "......LL........", "......LL........",
	"..LLLLLLLLLLLL..", "..LLLLLLLLLLLLLL", "..LLLLLLLLLLLLLL", "..LLLLLLLLLLLL..",
	"......LL........", "LLLLLLLLLLLL....", "LLLLLLLLLLLL....", "......LL........",
	"......LL........", "......LL........", "......LL........", "......LL........"}

// 職業の頭の形（上から 4 行を差し替える）と色。騎士は今までの姿のまま。
type JobLook struct {
	Head []string
	B, b int
}

var JOB_LOOK = map[string]JobLook{
	"魔法使い": {[]string{"......BB........", ".....BBBB.......", "....BBBBBB......", "..BBBBBBBBBB...."}, 98, 60},
	"盗賊":   {[]string{"................", "................", "....BBBBBB......", "...BBBBBBBB....."}, 240, 237},
	"僧侶":   {[]string{"......KK........", "......KK........", "....BBBBBB......", "...BBBKKBBB....."}, 255, 250},
	"狩人":   {[]string{"...RR...........", "...RR...........", "....BBBBBB......", "..BBBBBBBBBB...."}, 172, 130},
	"侍":    {[]string{"....kk..........", "....kkk.........", "....kkkkkk......", "...kkkkkkkk....."}, 131, 88},
}

func dressUp(spr Sprite, job string) Sprite {
	look, ok := JOB_LOOK[job]
	if !ok || len(spr) < 4 {
		return spr
	}
	out := append(Sprite(nil), spr...)
	for i, row := range look.Head {
		r := []byte(row)
		for j := len(row); j < len(spr[i]); j++ {
			r = append(r, '.')
		}
		// 剣（G）は元の絵のまま残す
		for j := 0; j < len(spr[i]) && j < len(r); j++ {
			if spr[i][j] == 'G' {
				r[j] = 'G'
			}
		}
		out[i] = string(r)
	}
	return out
}
