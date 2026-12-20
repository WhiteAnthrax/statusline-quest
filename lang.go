package main

// 英語版（HERO_LANG=en）。ゲームの中身と記録は日本語のままにして、画面に出す直前に lang_en.txt で置き換える。
// こうしておくと、記録をそのまま引き継げて、いつでも言葉を切り替えられる。

import (
	_ "embed"
	"sort"
	"strconv"
	"strings"
)

//go:embed lang_en.txt
var enText string

// enPhrase は、{} のある文。Lit は {} で区切った日本語の部分。
type enPhrase struct {
	Lit []string
	En  string
}

type enResult struct {
	s  string
	ok bool
}

var (
	ENGLISH   bool
	enExact   map[string]string
	enPhrases []enPhrase
	enMemo    = map[string]enResult{} // 一度調べた文
)

func setLang(lang string) {
	ENGLISH = strings.HasPrefix(strings.ToLower(lang), "en")
	if ENGLISH {
		loadEnglish()
	}
}

func loadEnglish() {
	if enExact != nil {
		return
	}
	enExact = make(map[string]string, 1000)
	for _, line := range strings.Split(enText, "\n") {
		ja, en, ok := strings.Cut(line, " => ")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(ja, "{}") {
			enPhrases = append(enPhrases, enPhrase{strings.Split(ja, "{}"), en})
		} else {
			enExact[ja] = en
		}
	}
	// 決まった部分の長い文から試す
	size := func(p enPhrase) (n int) {
		for _, l := range p.Lit {
			n += len(l)
		}
		return n
	}
	sort.SliceStable(enPhrases, func(i, j int) bool { return size(enPhrases[i]) > size(enPhrases[j]) })
}

// isJapanese は、かな・漢字・全角の記号。
func isJapanese(r rune) bool {
	return r >= 0x3000 && r <= 0x30FF || r >= 0x4E00 && r <= 0x9FFF || r >= 0xFF00 && r <= 0xFFEF
}

// enPart は、ひとつながりの文を英語にする。日本語が残るときは ok = false。
func enPart(s string) (string, bool) {
	if strings.IndexFunc(s, isJapanese) < 0 {
		return s, true
	}
	core := strings.Trim(s, " ")
	if len(core) != len(s) {
		i := strings.Index(s, core)
		en, ok := enPart(core)
		return s[:i] + en + s[i+len(core):], ok
	}
	if en, ok := enExact[s]; ok {
		return en, true
	}
	if r, ok := enMemo[s]; ok {
		return r.s, r.ok
	}
	r := enResult{s, false}
	if strings.IndexAny(s, "\n\x1b") < 0 { // 行や色の切り替わりは またがない
		if parts := strings.Split(s, "・"); len(parts) > 1 { // 並べて書いたもの
			done := true
			for i := range parts {
				var ok bool
				parts[i], ok = enPart(parts[i])
				done = done && ok
			}
			if done {
				r = enResult{strings.Join(parts, ", "), true}
				enMemo[s] = r
				return r.s, r.ok
			}
		}
		for _, p := range enPhrases {
			if args, ok := p.match(s); ok {
				r = enResult{fillSlots(p.En, args), true}
				break
			}
		}
	}
	enMemo[s] = r
	return r.s, r.ok
}

func (p enPhrase) match(s string) ([]string, bool) {
	if !strings.HasPrefix(s, p.Lit[0]) || !strings.HasSuffix(s, p.Lit[len(p.Lit)-1]) {
		return nil, false
	}
	return matchSlots(s[len(p.Lit[0]):], p.Lit[1:])
}

// matchSlots は、{} に入る部分を、どれも英語にできるように切り分ける。
func matchSlots(s string, lit []string) ([]string, bool) {
	if len(lit) == 1 {
		if len(s) <= len(lit[0]) || !strings.HasSuffix(s, lit[0]) {
			return nil, false
		}
		en, ok := enPart(s[:len(s)-len(lit[0])])
		return []string{en}, ok
	}
	for from := 1; from < len(s); {
		i := strings.Index(s[from:], lit[0])
		if i < 0 {
			return nil, false
		}
		i += from
		if rest, ok := matchSlots(s[i+len(lit[0]):], lit[1:]); ok {
			if en, ok := enPart(s[:i]); ok {
				return append([]string{en}, rest...), true
			}
		}
		from = i + 1
	}
	return nil, false
}

// fillSlots は、{} に順番に、{1} {2} には番号のとおりに入れる。
func fillSlots(tmpl string, args []string) string {
	var pairs []string
	for i, a := range args {
		tmpl = strings.Replace(tmpl, "{}", "{"+strconv.Itoa(i+1)+"}", 1)
		pairs = append(pairs, "{"+strconv.Itoa(i+1)+"}", a)
	}
	return strings.NewReplacer(pairs...).Replace(tmpl)
}

// tr は、画面に出す文を今の言葉にする。翻訳表に無い部分は日本語のまま残す。
func tr(s string) string {
	if !ENGLISH {
		return s
	}
	if en, ok := enPart(s); ok {
		return en
	}
	// 行・色の切り替え・2 つ以上の空白で区切り、部分ごとに直す
	var b strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] != '\n' && s[j] != 0x1b && !strings.HasPrefix(s[j:], "  ") {
			j++
		}
		en, _ := enPart(s[i:j])
		b.WriteString(en)
		i = j
		switch {
		case i == len(s):
		case s[i] == 0x1b:
			end := strings.IndexByte(s[i:], 'm')
			if end < 0 {
				end = len(s) - i - 1
			}
			b.WriteString(s[i : i+end+1])
			i += end + 1
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

// chapterLine は、地方に着いたときに吹き出しへ出す、章の物語の書き出し。
func chapterLine(chapter string) string {
	if !ENGLISH {
		return sliceRunes(chapter, 40)
	}
	en := tr(chapter)
	if i := strings.Index(en, ". "); i >= 0 {
		en = en[:i+1]
	}
	return en
}

// jobByArg は、コマンドで渡された職業の名前（日本語か英語）を、記録に使う名前にする。
func jobByArg(arg string) string {
	loadEnglish()
	for _, j := range JOBS {
		if arg == j.Name || strings.EqualFold(arg, enExact[j.Name]) {
			return j.Name
		}
	}
	return ""
}
