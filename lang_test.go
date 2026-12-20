package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func setupEnglish(t *testing.T) {
	t.Helper()
	t.Setenv("HERO_LANG", "en")
	setupGame(t)
	t.Cleanup(func() { ENGLISH = false })
}

func hasJapanese(s string) bool { return strings.IndexFunc(s, isJapanese) >= 0 }

// コードに書かれた日本語の文が、どれも翻訳表にあること。台詞を足したら lang_en.txt にも足す。
func TestEnglishCoversEveryText(t *testing.T) {
	setupEnglish(t)
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range files {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			b, ok := n.(*ast.BasicLit)
			if !ok || b.Kind != token.STRING {
				return true
			}
			s, _ := strconv.Unquote(b.Value)
			s = strings.TrimSpace(s)
			if _, ok := enPart(s); ok || strings.Contains(s, "{") {
				return true
			}
			if s == "万G" { // fmtGold が英語では k にする
				return true
			}
			for _, part := range strings.Split(s, "  ") { // 文の一部として使われるもの
				if !strings.Contains(enText, part) {
					t.Errorf("%s: lang_en.txt に無い: %q", e.Name(), part)
				}
			}
			return true
		})
	}
	for ja, en := range enExact {
		if hasJapanese(en) {
			t.Errorf("英語に日本語が残っている: %q", en)
		}
		if n := dispWidth(en); n > 80 && !strings.Contains(en, ". ") {
			t.Errorf("長すぎる（%d 文字）: %q => %q", n, ja, en)
		}
	}
	for _, r := range REGIONS {
		if s := chapterLine(r.Chapter); dispWidth(s) > 90 {
			t.Errorf("章の書き出しが長い: %q", s)
		}
	}
}

// 英語版で長く遊んでも、画面と冒険の書に日本語が出てこないこと。
func TestEnglishPlay(t *testing.T) {
	setupEnglish(t)
	MODE = "octant"
	st, adv := newGame(0)
	seen := map[string]bool{}
	cycles, _ := strconv.Atoi(os.Getenv("LANG_CYCLES")) // 長く確かめるときに指定する
	cycles = max(cycles, 400)
	for i := 0; i < cycles; i++ {
		// 半分は続けて、半分は 1 日ずつ飛ばして季節の出来事も見る
		now := int64(1797622000) + int64(i)*CYCLE
		if i >= cycles/2 {
			now += int64(i-cycles/2) * 86400
		}
		now -= (now + cycleOffset(WORLD)) % CYCLE
		st.Set("xp", add(st.Get("xp"), I(6)))
		n := cycleNo(now)
		stepBegin(st, adv, WORLD, n, now)
		for _, s := range []int64{2, 4, 7, 10, 12, 14, 15, 17, 18, 20, 21, 22, 23, 24, 25, 27, 29} {
			if _, _, _, p := planFor(now+s, WORLD, adv); int(s) >= p.Stop[1] {
				applyOutcome(st, adv, p, WORLD, n, now+s)
			}
			for _, x := range scene(now+s, WORLD, 240, true, "", st, nil).texts {
				if hasJapanese(x.s) && !seen[x.s] {
					seen[x.s] = true
					t.Errorf("日本語が残っている: %q", x.s)
				}
			}
		}
		if len(seen) > 30 {
			t.Fatal("多すぎるので打ち切り")
		}
	}
	saveAdv(NewDict(), func(a *Dict) bool {
		for _, k := range adv.keys {
			a.Set(k, adv.m[k])
		}
		return true
	})
	for _, l := range strings.Split(tr(bookMain()), "\n") {
		if hasJapanese(l) {
			t.Errorf("冒険の書に日本語が残っている: %q", l)
		}
	}
}

func TestNextJobInEnglish(t *testing.T) {
	setupEnglish(t)
	if msg, ok := nextMain("samurai"); !ok || tr(msg) != "The next heir will be a Samurai." {
		t.Errorf("%v %q", ok, tr(msg))
	}
	if msg, ok := nextMain("cook"); ok || tr(msg) != "Usage: statusline-quest next <Knight|Mage|Thief|Priest|Hunter|Samurai>" {
		t.Errorf("%v %q", ok, tr(msg))
	}
	if job := jobByArg("侍"); job != "侍" {
		t.Errorf("日本語の職業名が使えない: %q", job)
	}
}

// 翻訳表の文の組み立て。
func TestEnglishPhrases(t *testing.T) {
	setupEnglish(t)
	for ja, want := range map[string]string{
		"ゴブリンのこうげき！ 7 のダメージ… 腕の怪我を した！":           "Goblin attacks! 7 damage... arm injury suffered!",
		"「きょうのクエスト: ぷるぷるを 3 体たおす (1/3)」":          "\"Today's quest: defeat 3 x Slime (1/3)\"",
		"12 代目、侍の テオが 旅を 受けついだ！":                  "Theo the Samurai, hero no. 12, takes up the journey!",
		"zZ  " + YELLOW + "「5時間枠に気をつけよう」" + RESET: "zZ  " + YELLOW + "\"Watch the 5-hour limit\"" + RESET,
		"ミナの形見: シルバーソード・120ゴールド・持ち物を 受けついだ":       "Inherited from Mina: Silver Sword, 120 gold, belongings",
		"仲間: こいぬ きずなLv3・ねこ きずなLv2":                "Companions: Puppy (bond Lv3), Cat (bond Lv2)",
		"知らない文": "知らない文",
	} {
		if got := tr(ja); got != want {
			t.Errorf("%q\n  got  %q\n  want %q", ja, got, want)
		}
	}
	ENGLISH = false
	if s := "いい天気だ"; tr(s) != s {
		t.Error("日本語版の文が変わった")
	}
}
