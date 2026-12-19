package main

// 冬の雪。降り始めて、少しずつ積もり、やんで、とける。時刻だけで決まるので、どの窓でも同じ景色になる。

import "hash/crc32"

const (
	SNOW_PERIOD = 7200 // ひと降りの周期（秒）
	SNOW_STOP   = 4800 // 降りやむ
	SNOW_FULL   = 4200 // いちばん積もる
	SNOW_MELT   = 5400 // とけ始める
	SNOW_GONE   = 6900 // とけ終わる
	HOT_REGION  = 4    // ほのおの山道。降っても積もらない
)

// 雪の色: 草の上、草の上の影、道の上、道の上の影
var SNOW_COLORS = map[string][4]int{
	"day":     {189, 153, 188, 251},
	"evening": {182, 146, 181, 145},
	"night":   {103, 67, 102, 59},
}

// CAP_COLORS は、木や屋根に積もった雪。地面の雪より明るくして、形が分かるようにする。
var CAP_COLORS = map[string]int{"day": 231, "evening": 225, "night": 147}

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

// pileSnow は、積もった雪を地面に描く。地面の熱が届きにくい木や屋根が先（scenery）、
// 次に草、地面の熱が残る道は最後に白くなる。
// 積もりきっても地の色を半分ほど残す（全部白くすると、どの地方にいるのか分からなくなる）。
func (f *Field) pileSnow(scroll int64, depth float64) {
	if depth <= 0 {
		return
	}
	c := SNOW_COLORS[f.theme]
	hash := func(a, b int64, k byte) float64 {
		return float64(crc32.ChecksumIEEE([]byte{byte(a), byte(a >> 8), byte(a >> 16), byte(a >> 24), byte(a >> 32), byte(b), k})%1000) / 1000
	}
	for y := 0; y < FIELD_H; y++ {
		snow, shade, late, full := c[0], c[1], 0.1, 0.56
		if y >= PATH_TOP {
			snow, shade, late, full = c[2], c[3], 0.35, 0.42
		}
		cover := (depth - late) / (1 - late) * full
		for x := 0; x < f.w; x++ {
			wx := int64(x) + scroll
			// 大きなかたまりと細かい粒を混ぜて、まだらに広がるようにする
			v := 0.65*hash(floorDiv64(wx, 6), int64(y/3), 1) + 0.35*hash(floorDiv64(wx, 2), int64(y), 2)
			if v >= cover {
				continue
			}
			f.px[y][x] = snow
			if hash(wx, int64(y), 3) < 0.05 {
				f.px[y][x] = shade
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
