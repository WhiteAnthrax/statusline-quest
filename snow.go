package main

// 冬の雪。降り始めて、少しずつ積もり、やんで、とける。時刻だけで決まるので、どの窓でも同じ景色になる。

const (
	SNOW_PERIOD = 7200 // ひと降りの周期（秒）
	SNOW_STOP   = 4800 // 降りやむ
	SNOW_FULL   = 4200 // いちばん積もる
	SNOW_MELT   = 5400 // とけ始める
	SNOW_GONE   = 6900 // とけ終わる
	HOT_REGION  = 4    // ほのおの山道。降っても積もらない
)

// 雪の色: 草の上、草の上の影、道の上
var SNOW_COLORS = map[string][3]int{
	"day":     {189, 153, 188},
	"evening": {254, 146, 187},
	"night":   {103, 67, 102},
}

// CAP_COLORS は、木や屋根に積もった雪。地面の雪より明るくして、形が分かるようにする。
var CAP_COLORS = map[string]int{"day": 231, "evening": 230, "night": 147}

func isWinter(now V) bool {
	m := int(ltime(now).Month())
	return m == 12 || m <= 2
}

// snowAt は、雪の降る強さと積もり具合（どちらも 0〜1）。
func snowAt(now V, region int) (fall, depth float64) {
	if !isWinter(now) {
		return 0, 0
	}
	sec, _ := intOf(pyIntConv(now))
	s := float64(mod64(sec, SNOW_PERIOD))
	if s < SNOW_STOP {
		// 降り始めと やみぎわは、ちらつく程度
		fall = min(1, 0.25+s/1200, 0.15+(SNOW_STOP-s)/900)
	}
	if region == HOT_REGION {
		return fall, 0
	}
	switch {
	case s < SNOW_FULL:
		depth = s / SNOW_FULL
	case s < SNOW_MELT:
		depth = 1
	case s < SNOW_GONE:
		depth = (SNOW_GONE - s) / (SNOW_GONE - SNOW_MELT)
	}
	return fall, depth
}

// drift は、なめらかに波打つ 0〜1 の値。step ごとの乱数の間をつなぐ。
func drift(wx, step int64, k byte) float64 {
	i := floorDiv64(wx, step)
	at := func(n int64) float64 { return float64(sceneHash(n, k)%1000) / 1000 }
	t := float64(wx-i*step) / float64(step)
	t = t * t * (3 - 2*t)
	return at(i)*(1-t) + at(i+1)*t
}

// pileSnow は、積もった雪を地面に描く。地面の熱が届きにくい木や屋根が先（scenery）、
// 次に草、地面の熱が残る道は最後に白くなる。
// 草の雪は、道の際から上へ、なだらかな吹きだまりになって高くなる。上のほうには積もらせない
// （全体をまだらに白くすると、地方の色も、木の形も、文字も見えにくくなる）。
func (f *Field) pileSnow(scroll int64, depth float64) {
	c := SNOW_COLORS[f.theme]
	grass, path := (depth-0.1)/0.9, (depth-0.35)/0.65
	for x := 0; x < f.w; x++ {
		wx := int64(x) + scroll
		if grass > 0 {
			h := int(grass*(1.8+2.6*drift(wx, 34, 11)+1.2*drift(wx, 9, 12)) + 0.5)
			for i := 1; i <= h; i++ {
				col := c[0]
				if i == 1 && h >= 3 {
					col = c[1] // 吹きだまりの すその影
				}
				f.px[PATH_TOP-i][x] = col
			}
		}
		for y := PATH_TOP; path > 0 && y < FIELD_H; y++ {
			most := 0.3
			if y == PATH_TOP {
				most = 0.5 // 道ばたは 踏まれにくい
			}
			if drift(wx, 12, byte(20+y)) < path*most {
				f.px[y][x] = c[2]
			}
		}
	}
}

// snowfall は、降っている雪。
func snowfall(f *Field, now V, fall float64) {
	it, _ := intOf(pyIntConv(now))
	for i := 0; i < int(float64(f.w/5)*fall); i++ {
		x := mod64(int64(i*53+7)+mod64(floorDiv64(it+int64(i), 2), 2), int64(f.w))
		y := mod64(it+int64(i*5), PATH_TOP)
		f.px[y][x] = 231
	}
}

// snowTalk は、雪の様子への独り言。
func snowTalk(now V, region int) string {
	fall, depth := snowAt(now, region)
	switch {
	case fall > 0 && region == HOT_REGION:
		return "雪が 地面に つく前に とけていく"
	case fall > 0 && depth >= 0.9:
		return "だいぶ つもったな。足あとが ついてくる"
	case fall > 0 && depth >= 0.45:
		return "雪が つもってきた"
	case fall > 0:
		return "雪だ！ つもるかな"
	case depth >= 0.5:
		return "雪が やんだ。しずかだな"
	case depth > 0:
		return "雪が とけてきた。ぬかるみに 気をつけよう"
	}
	return ""
}
