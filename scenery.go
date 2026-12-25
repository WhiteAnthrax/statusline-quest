package main

// 背景の景色。地方ごとにいくつかの「場所」があり、歩くと 10 分ほどで次の場所へ移る。
// 位置は世界の座標（歩いた距離）と地方だけで決まるので、どの窓でも同じ景色になる。

import "hash/crc32"

const (
	PLACE_W  = 1200 // 1 つの場所の長さ（ドット。1 周期で 60 進む）
	PROP_W   = 26   // 大きな物を 1 つ置く区画の幅
	PROP_TOP = 4    // 文字の行にかからない高さ
)

// Prop は景色の物。高さは 8 ドット、幅は 24 ドットまで。B があれば 2 秒ごとに動く。
type Prop struct{ A, B []string }

// Place は、地方の中の 1 つの場所。Props の "" は何も置かない区画。
type Place struct {
	Name  string
	Talk  string
	Props []string
	Deco  string // 地面に散らす小さな点の色
	Dense int    // 点の多さ（%）
}

var PROP_PAL = map[byte]int{'T': 28, 't': 34, 'L': 94, 'l': 58, 'S': 245, 's': 240, 'W': 254, 'w': 231, 'R': 160, 'Y': 220,
	'P': 211, 'B': 32, 'b': 80, 'O': 202, 'o': 214, 'C': 64, 'c': 22, 'I': 117, 'i': 159, 'D': 136, 'd': 179, 'V': 97, 'N': 234, 'n': 237,
	'K': 236, 'G': 229, 'M': 130, 'F': 244}

var PROPS = map[string]Prop{
	"tree": {A: []string{
		"...TTTT...", "..TTtTTT..", ".TTTTTTtT.", "TTtTTTTTTT", "TTTTTtTTTT", ".TTTTTTTT.", "....LL....", "....LL...."}},
	"bigtree": {A: []string{
		"...TTTTTTTT...", ".TTTTtTTTTTTT.", "TTTTTTTTTtTTTT", "TTtTTTTTTTTTTT", ".TTTTLLTTtTTT.", ".....LLLL.....", ".....LLLL.....", "....LLLLLL...."}},
	"pine": {A: []string{
		"....TT....", "...TTTT...", "..TTTTTT..", "...TTTT...", "..TTtTTT..", ".TTTTTTTT.", "TTTTTTtTTT", "....LL...."}},
	"bush":  {A: []string{"", "", "", "", "..tttt....", ".ttTttttt.", "ttttttTttt", "tTtttttttt"}},
	"stump": {A: []string{"", "", "", "", ".dddddd.", "LdDDDDdL", "LLLLLLLL", "LLlLLlLL"}},
	"log":   {A: []string{"", "", "", "", "", ".LLLLLLLLLLdd.", "LLlLLLLlLLddDd", ".LLLLLLLLLLdd."}},
	"shroom": {A: []string{
		"", "", "..PPPP......", ".PPWPPP.....", "PPPPPWPP.PP.", "...WW...PPPP", "...WW....WW.", "...WW....WW."}},
	"windmill": {
		A: []string{"......ww......", "......ww......", "..wwwwwwwwww..", "......wwMM....", "......wwMM....", ".....dddd.....", ".....dLLd.....", ".....dLLd....."},
		B: []string{"..ww......ww..", "....ww..ww....", "......ww......", "....wwMMww....", "..ww.MMMM.ww..", ".....dddd.....", ".....dLLd.....", ".....dLLd....."}},
	"fence": {A: []string{"", "", "", "", "LL....LL....LL", "LLLLLLLLLLLLLL", "LL....LL....LL", "LLLLLLLLLLLLLL"}},
	"hay":   {A: []string{"", "", "", "..dddddd..", ".ddDddddd.", "dddddDdddd", "dDdddddddd", "ddddDddddd"}},
	"sheep": {
		A: []string{"", "", "", "..wwwwww..", ".wwwwwwKK.", ".wwwwwwKK.", "..wwwwww..", "..KK..KK.."},
		B: []string{"", "", "", "..wwwwww..", ".wwwwwwww.", ".wwwwwwKK.", "..wwwwwKK.", "..KK..KK.."}},
	"pond": {
		A: []string{"", "", "", "....BBBBBBBB....", "..BBBBbbbBBBBB..", "BBBBBBBBBBBBBBBB", "..BBbbBBBBBBBB..", "....BBBBBBBB...."},
		B: []string{"", "", "", "....BBBBBBBB....", "..BBBBBBBBBBBB..", "BBBbbBBBBBBBBBBB", "..BBBBBBBbbbBB..", "....BBBBBBBB...."}},
	"cactus": {A: []string{
		"....CC....", "....CC....", "CC..CC....", "CC..CC..CC", "CCCCCC..CC", "....CCCCCC", "....CC....", "....CC...."}},
	"pillar":  {A: []string{"SSSSSSSS", ".SSSSSS.", "..SsSS..", "..SsSS..", "..SsSS..", "..SsSS..", ".SSSSSS.", "SSSSSSSS"}},
	"broken":  {A: []string{"", "", "", "..S.....", "..SsS...", "..SsSS..", ".SSSSSS.", "SSSSSSSS"}},
	"pyramid": {A: []string{"", "..........dd..........", "........ddddDD........", "......ddddddDDDD......", "....ddddddddDDDDDD....", "...dddddddddDDDDDDD...", "..ddddddddddDDDDDDDD..", "ddddddddddddDDDDDDDDDD"}},
	"palm": {A: []string{
		"..TTT..TTT..", ".TTTTTTTTTT.", "TT..TTLL..TT", "T....LL....T", ".....LL.....", "....LL......", "....LL......", "....LL......"}},
	"bones": {A: []string{"", "", "", "", "..W.W.W.WW..", ".WW.W.W.WWW.", ".W..W.W.WKW.", ".W..W.W.WWW."}},
	"icicle": {A: []string{
		"....i.....", "...iI.....", "...iI..i..", "i..iII.iI.", "iI.iII.iI.", "iIiiIIiiII", "iIiIIIiIII", "IIIIIIIIII"}},
	"igloo":   {A: []string{"", "", ".....wwwwww.....", "...wwwwFwwwww...", "..wFwwwwwwwFww..", ".wwwwwKKKKwwwww.", ".wFwwwKKKKwwFww.", ".wwwwwKKKKwwwww."}},
	"icepond": {A: []string{"", "", "", "....iiiiiiii....", "..iiiiIIiiiiii..", "iiiIIiiiiiiiIiii", "..iiiiiiiIIiii..", "....iiiiiiii...."}},
	"rock":    {A: []string{"", "", "...SSSS...", "..SSSSSs..", ".SSSSSsss.", ".SSSSSsss.", "SSSSSSssss", "SSSSSsssss"}},
	"deadtree": {A: []string{
		"L.....L...", ".L.L.L....", "..LL.L..L.", "...LLL.L..", "....LLL...", "....LL....", "....LL....", "...LLLL..."}},
	"lava": {
		A: []string{"", "", "", "....OOOOOOOO....", "..OOOOoooOOOOO..", "OOooOOOOOOOOOOOO", "..OOOOOOOooOOO..", "....OOOOOOOO...."},
		B: []string{"", "", "", "....OOOOOOOO....", "..OOooOOOOOOOO..", "OOOOOOOOoooOOOOO", "..OOoOOOOOOOOO..", "....OOOOOOOO...."}},
	"volcano": {
		A: []string{"........FF............", "..........FF..........", "........OOoO..........", ".......ssOoss.........", "......ssssOsss........", "....ssssssOsssss......", "..ssssssssssssssss....", "ssssssssssssssssssss.."},
		B: []string{"............FF........", ".........FF...........", "........oOOO..........", ".......ssoOss.........", "......sssOssss........", "....sssssOssssss......", "..ssssssssOsssssss....", "ssssssssssssssssssss.."}},
	"henge": {A: []string{"", "SSSSSSSSSSSSSS", "SSSSSSSSSSSsss", "..SSs....SSs..", "..SSs....SSs..", "..SSs....SSs..", "..SSs....SSs..", "..SSs....SSs.."}},
	"tower": {A: []string{"S.SS.S....", "SSSSSS....", ".SKKS.....", ".SSsS.....", ".SSSSS....", ".SsSSSS...", ".SSSsSS.S.", "SSSSSSSSSS"}},
	"castle": {
		A: []string{"....N..........N....", "...NNN...NN...NNN...", "...NYN..NNNN..NNN...", "...NNN.NNNNNN.NYN...", "n.nNNNnNNYNNNnNNNn.n", "nnnNNNNNNNNNNNNNNnnn", "nnnNYNNNNKKNNNNNNnnn", "nnnNNNNNNKKNNNNNNnnn"},
		B: []string{"....N..........N....", "...NNN...NN...NNN...", "...NNN..NNNN..NYN...", "...NNN.NNYNNN.NNN...", "n.nNYNnNNNNNNnNNNn.n", "nnnNNNNNNNNNNNNNNnnn", "nnnNNNNNNKKNNNNYNnnn", "nnnNNNNNNKKNNNNNNnnn"}},
	"starfall": {
		A: []string{"", "", "....GG....", "...GYYG...", "..GYYYYG..", ".sSGYYGSs.", "ssSSSSSSss", "ssssssssss"},
		B: []string{"", "", "", "....YY....", "...YYYY...", ".sSSYYSSs.", "ssSSSSSSss", "ssssssssss"}},
}

// PLACES は REGIONS と同じ順。
var PLACES = [][]Place{
	{
		{"花ばたけ", "花の いい においがする", []string{"bush", "", "", "tree", ""}, "PYWP", 22},
		{"風車の丘", "風車が 回っている。いい風だ", []string{"windmill", "", "hay", "fence", ""}, "Y", 4},
		{"ひつじの牧場", "ひつじを 数えたら 眠くなってきた", []string{"fence", "sheep", "sheep", "hay", "fence", ""}, "W", 4},
		{"池のほとり", "池に 空が うつっている", []string{"pond", "", "bush", "tree", ""}, "bW", 5},
	},
	{
		{"深い木立", "木が 高くて 空が 見えない", []string{"tree", "bigtree", "pine", "tree", "bush"}, "T", 10},
		{"きのこの谷", "きのこだらけだ。食べられるのかな", []string{"shroom", "shroom", "bush", "stump", "tree"}, "PW", 8},
		{"切り株の広場", "だれが 切ったんだろう", []string{"stump", "log", "", "stump", "tree"}, "L", 6},
		{"森の泉", "水の音が する。ひと休みしたいな", []string{"pond", "bigtree", "bush", "tree"}, "bt", 8},
	},
	{
		{"サボテンの原", "サボテンに さわらないように…", []string{"cactus", "", "bones", "cactus", ""}, "D", 8},
		{"砂の神殿", "柱に だれかの 名前が 彫ってある", []string{"pillar", "broken", "pillar", "", "broken"}, "S", 6},
		{"ピラミッド", "大きな 三角だ… だれの お墓だろう", []string{"pyramid", "", "", "bones"}, "D", 6},
		{"オアシス", "オアシスだ！ 水筒を いっぱいにしよう", []string{"palm", "pond", "palm", "bush"}, "t", 8},
	},
	{
		{"もみの木の道", "もみの木が 雪を かぶっている", []string{"pine", "pine", "", "bush", "pine"}, "W", 6},
		{"こおりの柱", "つららに 自分の 顔が うつった", []string{"icicle", "", "icicle", "rock"}, "i", 8},
		{"かまくらの村", "かまくらから いい においがする", []string{"igloo", "", "pine", "igloo", ""}, "W", 6},
		{"こおった湖", "すべらないように そーっと…", []string{"icepond", "icepond", "", "pine"}, "i", 8},
	},
	{
		{"岩だらけの道", "岩の かげに 何か いそうだ", []string{"rock", "rock", "", "deadtree", "rock"}, "s", 8},
		{"ようがんの川", "足もとに 気をつけろ。ようがんだ", []string{"lava", "rock", "lava", "", "lava"}, "o", 5},
		{"かれ木の谷", "木が みんな 燃えつきている", []string{"deadtree", "deadtree", "", "rock", "deadtree"}, "K", 8},
		{"けむりの火口", "山が 煙を はいている…", []string{"volcano", "", "rock", "lava"}, "F", 6},
	},
	{
		{"石の輪", "だれが 並べた 石なんだろう", []string{"henge", "", "rock", "henge", ""}, "G", 8},
		{"星の落ちた野原", "落ちた星が まだ 光っている", []string{"starfall", "", "starfall", "bush", ""}, "GY", 12},
		{"ほろびた砦", "むかし ここで 戦いが あったらしい", []string{"tower", "broken", "", "tower", "deadtree"}, "s", 6},
		{"城の見える丘", "あれが バグの王の 城か…", []string{"castle", "", "deadtree", ""}, "V", 6},
	},
}

func sceneHash(a int64, k byte) uint32 {
	return crc32.ChecksumIEEE([]byte{byte(a), byte(a >> 8), byte(a >> 16), byte(a >> 24), byte(a >> 32), byte(a >> 40), k, 'q'})
}

// placeAt は、世界の座標 wx にある場所。
func placeAt(region int, wx int64) *Place {
	l := PLACES[clampInt(region, 0, len(PLACES)-1)]
	if themeDungeon >= 0 {
		l = DPLACES[themeDungeon]
	}
	return &l[mod64(floorDiv64(wx, PLACE_W), int64(len(l)))]
}

// scrollAt は、周期 n で walked 秒だけ歩いたときの世界の座標。
// 立ち止まる長さによらず 1 周期で必ず 60 進むので、周期の変わり目で景色が飛ばない。
func scrollAt(n int64, walked int, stop [2]int) int64 {
	walk := max(1, CYCLE-max(0, min(stop[1], CYCLE)-stop[0]))
	return n*2*CYCLE + 2*int64((CYCLE*min(walked, walk)+walk/2)/walk)
}

// sceneColor は、物の色を地の色へ少し寄せ、時間帯の明るさにそろえる（前の絵より目立たせない）。
func (f *Field) sceneColor(ch byte, depth float64) int {
	if ch == 'B' && depth > 0.6 {
		ch = 'I' // 池が凍る
	} else if ch == 'b' && depth > 0.6 {
		ch = 'i'
	}
	if c, ok := f.sceneCols[ch]; ok {
		return c
	}
	c, g := xtermRGB(PROP_PAL[ch]), xtermRGB(f.grass)
	mul, keep := [3]float64{1, 1, 1}, 0.72
	glow := ch == 'O' || ch == 'o' || ch == 'Y' || ch == 'G'
	switch f.theme {
	case "evening":
		mul = [3]float64{0.95, 0.88, 0.75}
	case "night":
		mul, keep = [3]float64{0.5, 0.52, 0.66}, 0.8
	}
	if glow {
		mul, keep = [3]float64{1, 1, 1}, 0.85
	}
	var rgb [3]int
	for i := range rgb {
		rgb[i] = int(float64(c[i])*mul[i]*keep + float64(g[i])*(1-keep))
	}
	best, bd := 16, 1<<30
	for n := 16; n < 256; n++ {
		if d := dist(xtermRGB(n), rgb); d < bd {
			best, bd = n, d
		}
	}
	if f.sceneCols == nil {
		f.sceneCols = map[byte]int{}
	}
	f.sceneCols[ch] = best
	return best
}

// scenery は、背景の物を描く。前の絵は、あとから上に重なる。
func (f *Field) scenery(region int, scroll int64, depth float64) {
	tick, _ := intOf(pyIntConv(themeNow))
	// 小さな点（花や小石）
	for s := floorDiv64(scroll, 6); s*6 < scroll+int64(f.w); s++ {
		pl := placeAt(region, s*6)
		h := sceneHash(s, 1)
		if int(h%100) >= pl.Dense || (depth > 0.3 && float64(h>>8%100)/100 < depth) {
			continue
		}
		c := f.sceneColor(pl.Deco[int(h>>16)%len(pl.Deco)], depth)
		y, x := PROP_TOP+int(h>>20)%7, int(s*6-scroll)+int(h>>24)%2*2
		for i := 0; i < 2; i++ {
			if 0 <= x+i && x+i < f.w {
				f.px[y][x+i] = c
			}
		}
	}
	snow := CAP_COLORS[f.theme]
	for s := floorDiv64(scroll, PROP_W) - 1; s*PROP_W < scroll+int64(f.w); s++ {
		pl := placeAt(region, s*PROP_W)
		h := sceneHash(s, 2)
		name := pl.Props[int(h%uint32(len(pl.Props)))]
		if name == "" {
			continue
		}
		p := PROPS[name]
		art := p.A
		if p.B != nil && mod64(floorDiv64(tick, 2)+s, 2) == 1 {
			art = p.B
		}
		w := len(p.A[len(p.A)-1])
		x0 := int(s*PROP_W-scroll) + int(h>>12)%((PROP_W-w)/2+1)*2
		for i := 0; i < w; i++ {
			x := x0 + i
			if x < 0 || x >= f.w {
				continue
			}
			top := 0 // 上から何ドット目か
			for y, row := range art {
				if i >= len(row) || row[i] == '.' {
					continue
				}
				c := f.sceneColor(row[i], depth)
				if row[i] != 'F' { // 煙には積もらない
					v := float64(sceneHash(s*PROP_W+int64(i), 3)%100) / 100
					if (top == 0 && v < depth*2.5) || (top == 1 && v < depth*2-0.8) {
						c = snow
					}
					top++
				}
				f.px[PROP_TOP+y][x] = c
			}
		}
	}
}
