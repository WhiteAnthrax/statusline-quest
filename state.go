package main

// レベルと経験値・冒険の記録（state.json）。元の update_xp・adv_of・apply_outcome・record_cycle などの写し。

import (
	"hash/crc32"
	"os"
	"sort"
	"strconv"
	"syscall"
	"time"
)

type Pal map[byte]int
type Sprite []string

type Region struct {
	Name    string
	At      int
	Day     []int
	Night   []int
	Boost   string
	Chapter string
	Talk    []string
	Lore    []string
}

type Catch struct {
	Name     string
	Color    int
	HasColor bool
	W        int
}

type Find struct {
	Name  string
	Color int
	W     int
}

type Shiny struct {
	Name string
	Pal  Pal
}

type Jelly struct {
	Name  string
	Pal   Pal
	Trait string
	W     int
	Mult  int
}

type ShopItem struct {
	Name  string
	Price int
}

type Sword struct {
	Name  string
	Price int
	Color int
}

type Tier struct {
	Lv, B, Sb int
	S         string
}

type Weighted struct {
	Name string
	W    int
}

type hookKind struct {
	kind string
	busy V
}

type LoreEntry struct {
	I, J int
	Text string
}

var (
	MODE        string
	K_WEIGHT    float64
	STATE_DIR   string
	EVENTS_DIR  string
	LORE        []LoreEntry
	JELLY_NAMES map[string]bool
)

// initGlobals は元のモジュールの読み込み時に決まる値（環境変数から）。
func initGlobals() {
	setLang(envStr("HERO_LANG"))
	MODE = envStr("HERO_MODE")
	if MODE == "" {
		MODE = "half"
	}
	kw := envStr("HERO_KW")
	if kw == "" {
		K_WEIGHT = 2.0
	} else {
		K_WEIGHT = pyFloatStr(kw)
	}
	STATE_DIR = envStr("HERO_STATE_DIR")
	if STATE_DIR == "" {
		STATE_DIR = expandUser("~/.claude/statusline-quest")
	}
	EVENTS_DIR = pjoin(STATE_DIR, "events")
	for i, r := range REGIONS {
		for j, t := range r.Lore {
			LORE = append(LORE, LoreEntry{i, j, t})
		}
	}
	JELLY_NAMES = map[string]bool{}
	for _, j := range JELLIES {
		JELLY_NAMES[j.Name] = true
	}
}

// envStr は os.environ.get(name) or ""（surrogateescape で読む）。
func envStr(name string) string { return fsdecode(os.Getenv(name)) }

func envLookup(name string) (string, bool) {
	v, ok := os.LookupEnv(name)
	return fsdecode(v), ok
}

// expandUser は os.path.expanduser（"~" で始まる場合）。
func expandUser(p string) string {
	if p == "" || p[0] != '~' {
		return p
	}
	i := 1
	for i < len(p) && p[i] != '/' {
		i++
	}
	if i != 1 {
		return p // ~user は使わない
	}
	home, ok := envLookup("HOME")
	if !ok {
		h, err := os.UserHomeDir()
		if err != nil || h == "" {
			return p
		}
		home = h
	}
	for len(home) > 0 && home[len(home)-1] == '/' {
		home = home[:len(home)-1]
	}
	r := home + p[i:]
	if r == "" {
		return "/"
	}
	return r
}

// pjoin は os.path.join(a, b)（正規化しない）。
func pjoin(a, b string) string {
	if len(b) > 0 && b[0] == '/' {
		return b
	}
	if a == "" || a[len(a)-1] == '/' {
		return a + b
	}
	return a + "/" + b
}

func psplit(p string) (string, string) {
	i := len(p)
	for i > 0 && p[i-1] != '/' {
		i--
	}
	head, tail := p[:i], p[i:]
	allSlash := true
	for j := 0; j < len(head); j++ {
		if head[j] != '/' {
			allSlash = false
		}
	}
	if head != "" && !allSlash {
		for len(head) > 0 && head[len(head)-1] == '/' {
			head = head[:len(head)-1]
		}
	}
	return head, tail
}

func pathExists(p string) bool { _, err := os.Stat(p); return err == nil }

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// makedirs は os.makedirs(name, mode, exist_ok=True)（途中のフォルダは 0o777、最後だけ mode）。
func makedirs(name string, mode os.FileMode) error {
	head, tail := psplit(name)
	if tail == "" {
		head, tail = psplit(head)
	}
	if head != "" && tail != "" && !pathExists(head) {
		if err := makedirs(head, 0o777); err != nil && !os.IsExist(err) {
			return err
		}
		if tail == "." {
			return nil
		}
	}
	if err := os.Mkdir(name, mode); err != nil {
		if !isDir(name) {
			return err
		}
	}
	return nil
}

// withLock は open(lock, "a") ＋ flock(LOCK_EX) の中で f を動かす。開けなければ error。
func withLock(lockPath string, f func()) error {
	fh, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o666)
	if err != nil {
		return err
	}
	defer fh.Close()
	for {
		err = syscall.Flock(int(fh.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		return err
	}
	f()
	return nil
}

// writeReplace は open(tmp, "w") に json.dump して os.replace(tmp, path)。
func writeReplace(tmp, path string, v V) error {
	data := jsonDumps(v)
	fh, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	_, werr := fh.WriteString(data)
	cerr := fh.Close()
	if werr != nil {
		return werr
	}
	if cerr != nil {
		return cerr
	}
	return os.Rename(tmp, path)
}

// osErr は OSError の失敗を例外として投げる（try(..., "OSError") で拾う）。
func osErr(err error) {
	if err != nil {
		raise("OSError", err.Error())
	}
}

// readState は _read_state(path)。
func readState(path string) *Dict {
	var out *Dict
	try(func() {
		b, err := os.ReadFile(path)
		osErr(err)
		v := jsonLoads(string(b))
		if d, ok := v.(*Dict); ok {
			out = d
		}
	}, "OSError", "ValueError")
	if out == nil {
		return NewDict()
	}
	return out
}

func sidOK(v V) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	// ^[A-Za-z0-9_-]{1,80}$（Python の $ は末尾の改行 1 つの前でも合う）
	if len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	if len(s) < 1 || len(s) > 80 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// getp は元の get(d, *path)。
func getp(d V, path ...string) V {
	for _, k := range path {
		dd, ok := d.(*Dict)
		if !ok {
			return nil
		}
		d = dd.Get(k)
	}
	return d
}

// dget は d.get(k) だが、d が dict でなければ AttributeError（Python で .get を呼んだのと同じ）。
func dget(d V, k string) V {
	dd, ok := d.(*Dict)
	if !ok {
		raise("AttributeError", "'"+typeName(d)+"' object has no attribute 'get'")
	}
	return dd.Get(k)
}

func dgetOr(d V, k string, def V) V {
	dd, ok := d.(*Dict)
	if !ok {
		raise("AttributeError", "'"+typeName(d)+"' object has no attribute 'get'")
	}
	return dd.GetOr(k, def)
}

// ---------------------------------------------------------------- 時刻
// ltime は time.localtime(v)（v は int か float。float は切り捨て）。
func ltime(v V) time.Time {
	var sec int64
	switch x := v.(type) {
	case float64:
		if x != x {
			raise("ValueError", "Invalid value NaN (not a number)")
		}
		f := mathFloor(x)
		if f < -9.2e18 || f > 9.2e18 {
			raise("OverflowError", "timestamp out of range for platform time_t")
		}
		sec = int64(f)
	default:
		i, ok := intOf(v)
		if !ok {
			if isInt(v) {
				raise("OverflowError", "timestamp out of range for platform time_t")
			}
			raise("TypeError", "'"+typeName(v)+"' object cannot be interpreted as an integer")
		}
		sec = i
	}
	t := pyLocaltime(sec)
	if y := int64(t.Year()) - 1900; y > 2147483647 || y < -2147483648 {
		raise("OSError", "Value too large for defined data type")
	}
	return t
}

func todayStr(now V) string {
	t := ltime(now)
	y := t.Year()
	ys := strconv.Itoa(y)
	return ys + "-" + pad2(int(t.Month())) + "-" + pad2(t.Day())
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// ---------------------------------------------------------------- 地方
// regionOf は region_of(steps) → （地方の番号, 周の数）。
func regionOf(steps V) (int, V) {
	if fixed := envStr("HERO_REGION"); fixed != "" && pyIsDigit(fixed) {
		if v := pyIntStr(fixed); lt(v, I(len(REGIONS))) {
			i, _ := intOf(v)
			return int(i), I(0)
		}
	}
	lap, r := divmod(pyMax2(I(0), steps), I(LAP))
	idx := -1
	for i, reg := range REGIONS {
		if ge(r, I(reg.At)) {
			idx = i
		}
	}
	if idx < 0 {
		raise("ValueError", "max() iterable argument is empty")
	}
	return idx, lap
}

func regionPalette(theme string, idx int) [5]int {
	base := THEMES[theme]
	reg := REGIONS[0]
	if idx >= 0 && idx < len(REGIONS) {
		reg = REGIONS[idx]
	}
	if reg.Day == nil {
		return base
	}
	c := reg.Day
	if theme == "night" {
		c = reg.Night
	}
	return [5]int{c[0], c[1], c[2], c[3], base[4]}
}

func themeOf(now V) string {
	th := envStr("HERO_THEME")
	if _, ok := THEMES[th]; ok {
		return th
	}
	h := ltime(now).Hour()
	if 6 <= h && h < 16 {
		return "day"
	}
	if h < 19 {
		return "evening"
	}
	return "night"
}

// ---------------------------------------------------------------- レベル
// levelOf は level_of(xp) → (lv, into, need)。
func levelOf(xp V) (int, V, int) {
	lv := 1
	var needTotal V = I(0)
	for ge(xp, add(needTotal, I(25*lv))) {
		needTotal = add(needTotal, I(25*lv))
		lv++
	}
	return lv, sub(xp, needTotal), 25 * lv
}

func xpOf(st *Dict) V {
	if x := st.Get("xp"); isInt(x) {
		return x
	}
	return I(0)
}

// updateXP は update_xp(data, now)。
func updateXP(data *Dict, now V) *Dict {
	path := pjoin(STATE_DIR, "state.json")
	st := readState(path)
	sid := data.Get("session_id")
	lines := add(or(numv(getp(data, "cost", "total_lines_added")), I(0)), or(numv(getp(data, "cost", "total_lines_removed")), I(0)))
	api := or(numv(getp(data, "cost", "total_api_duration_ms")), I(0))
	if !sidOK(sid) {
		return st
	}
	sids := sid.(string)
	cur := dget(or(st.Get("sessions"), NewDict()), sids)
	// 記録済みの最大値を超えていなければ書かない（同じ会話を開いた古い窓の、小さい累計もここで抜ける）
	if c, ok := cur.(*Dict); ok && le(lines, c.Get("lines")) && le(api, c.Get("api")) && lt(sub(now, c.GetOr("seen", I(0))), I(3600)) {
		return st
	}
	try(func() {
		osErr(makedirs(STATE_DIR, 0o700))
		osErr(withLock(pjoin(STATE_DIR, "lock"), func() {
			st = readState(path)
			sessions, ok := st.Get("sessions").(*Dict)
			if !ok {
				sessions = NewDict()
			}
			xp := xpOf(st)
			oldLv := heroLevel(st)
			cur := sessions.Get(sids)
			var gain V = I(0)
			// 会話ごとに累計の最大値を覚え、超えた分だけを足す。同じ会話を 2 つの窓で開くと（claude --continue など）、
			// 窓ごとに違う累計が交互に届く。小さい値で上書きすると、差の分が毎秒くり返し加算されてしまう。
			// /clear では会話の ID が変わるので、起点の取り直しは要らない。
			maxLines, maxAPI := lines, api
			if c, ok := cur.(*Dict); ok {
				ol, oa := c.GetOr("lines", I(0)), c.GetOr("api", I(0))
				if ge(lines, ol) {
					gain = add(gain, pyIntConv(sub(lines, ol)))
				} else if lt(lines, ol) {
					maxLines = ol
				}
				if ge(api, oa) {
					gain = add(gain, pyIntConv(sub(floordiv(api, I(API_MS_PER_XP)), floordiv(oa, I(API_MS_PER_XP)))))
				} else if lt(api, oa) {
					maxAPI = oa
				}
			}
			sessions.Set(sids, dictOf("lines", maxLines, "api", maxAPI, "seen", now))
			kept := NewDict()
			for _, k := range sessions.keys {
				v := sessions.m[k]
				if vd, ok := v.(*Dict); ok && lt(sub(now, vd.GetOr("seen", I(0))), I(KEEP_SESSION_SECS)) {
					kept.Set(k, v)
				}
			}
			xp = add(xp, pyMax2(I(0), gain))
			ll := st.GetOr("last_levelup", I(0))
			st = st.Copy()
			st.Set("xp", xp)
			st.Set("sessions", kept)
			st.Set("last_levelup", ll)
			if heroLevel(st) > oldLv {
				st.Set("last_levelup", now)
			}
			tmp := pjoin(STATE_DIR, ".state."+strconv.Itoa(os.Getpid())+".tmp")
			osErr(writeReplace(tmp, path, st))
		}))
	}, "OSError")
	return st
}

func fmtGold(g V) string {
	if ge(g, I(10000)) {
		if ENGLISH {
			return strconv.FormatFloat(truediv(g, I(1000)).(float64), 'f', 1, 64) + "kG"
		}
		return strconv.FormatFloat(truediv(g, I(10000)).(float64), 'f', 1, 64) + "万G"
	}
	return pstr(g) + "G"
}

// levelView は level_view(st, now, wcells) → (lv, label, pal, lvup)。
func levelView(st *Dict, now V) (int, string, Pal, bool) {
	lv, into, need := levelOf(heroXP(st))
	fillV := floordiv(mul(into, I(6)), I(need))
	fill := toIndex(fillV)
	adv := advOf(st)
	hero := gd(adv, "hero")
	job := gs(hero, "job")
	vitals := ""
	if hero != nil {
		j := jobOf(job)
		hp, hpMax, mp, mpMax := gi(hero, "hp"), maxHP(j, lv), gi(hero, "mp"), maxMP(j, lv)
		vitals = tr(job) + " HP" + itoa(min(hp, hpMax)) + "/" + itoa(hpMax) + " MP" + itoa(min(mp, mpMax)) + "/" + itoa(mpMax)
		if gi(hero, "poison") > 0 {
			vitals += tr(" 毒")
		}
		if inj := gd(hero, "inj"); inj != nil {
			vitals += " " + tr(INJURIES[gs(inj, "kind")].Name)
		}
		vitals += " "
	}
	label := vitals + fmtGold(adv.Get("gold")) + " Lv" + strconv.Itoa(lv) + " " + repeatStr("█", fill) + repeatStr("░", 6-fill)
	var tier Tier
	for _, t := range TIERS {
		if lv >= t.Lv {
			tier = t
			break
		}
	}
	pal := Pal{'B': tier.B, 'b': tier.Sb, 'G': SWORDS[toIndex(adv.Get("sword"))].Color}
	if look, ok := JOB_LOOK[job]; ok {
		pal['B'], pal['b'] = look.B, look.b
	}
	lvup := lt(sub(now, or(st.Get("last_levelup"), I(0))), I(LEVELUP_SHOW))
	return lv, label, pal, lvup
}

// repeatStr は s * n（n ≤ 0 は空）。
func repeatStr(s string, n int) string {
	if n <= 0 {
		return ""
	}
	b := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		b = append(b, s...)
	}
	return string(b)
}

// ---------------------------------------------------------------- 冒険の記録
var advDefaults = []struct {
	k string
	v func() V
}{
	{"gold", func() V { return I(0) }}, {"earned", func() V { return I(0) }},
	{"kills", func() V { return NewDict() }}, {"fish", func() V { return NewDict() }},
	{"items", func() V { return NewDict() }}, {"dishes", func() V { return NewDict() }},
	{"tips", func() V { return &List{} }}, {"wishes", func() V { return I(0) }},
	{"rains", func() V { return I(0) }}, {"digs", func() V { return I(0) }},
	{"puppy", func() V { return I(0) }}, {"companion", func() V { return nil }},
	{"sword", func() V { return I(0) }}, {"titles", func() V { return &List{} }},
	{"last_title", func() V { return nil }}, {"quest", func() V { return nil }},
	{"last_quest", func() V { return nil }}, {"days", func() V { return &List{} }},
	{"res", func() V { return NewDict() }}, {"boss_done", func() V { return NewDict() }},
	{"towns", func() V { return I(0) }}, {"cat", func() V { return I(0) }},
	{"cat_joined", func() V { return false }}, {"slime", func() V { return "" }},
	{"events", func() V { return &List{} }}, {"otoshidama", func() V { return "" }},
	{"fireworks", func() V { return I(0) }}, {"steps", func() V { return I(-1) }},
	{"lore", func() V { return &List{} }}, {"reports", func() V { return &List{} }}, {"last_region", func() V { return nil }},
	// 冒険者の一生（quest.go）
	{"hero", func() V { return nil }}, {"cyc", func() V { return nil }},
	{"ancestors", func() V { return &List{} }}, {"deaths", func() V { return I(0) }},
	{"grave", func() V { return nil }}, {"next_job", func() V { return "" }},
	{"last_death", func() V { return nil }}, {"last_birth", func() V { return nil }},
	{"forge", func() V { return I(0) }}, {"guard", func() V { return I(0) }},
	{"bond", func() V { return NewDict() }}, {"gate", func() V { return nil }},
	{"ready", func() V { return I(0) }},
	{"last_fork", func() V { return "" }}, {"forks", func() V { return I(0) }},
	{"karma", func() V { return I(0) }}, {"allies", func() V { return I(0) }},
	{"lap_allies", func() V { return I(0) }}, {"lap_forks", func() V { return I(0) }},
	{"endings", func() V { return NewDict() }}, {"last_ending", func() V { return nil }},
	// ダンジョンと新しい仲間（dungeon.go・companions.go）
	{"dgn", func() V { return nil }}, {"dgn_wait", func() V { return I(0) }},
	{"dungeons", func() V { return NewDict() }}, {"rescues", func() V { return I(0) }},
	{"owl", func() V { return I(0) }}, {"owl_joined", func() V { return false }},
	{"drake", func() V { return false }}, {"fairy", func() V { return false }},
}

// sameType は isinstance(cur, type(v))。
func sameType(cur, v V) bool {
	switch v.(type) {
	case int64:
		return isInt(cur)
	case bool:
		return isBool(cur)
	case string:
		return isStr(cur)
	case *List:
		_, ok := cur.(*List)
		return ok
	case *Dict:
		_, ok := cur.(*Dict)
		return ok
	}
	return false
}

// advOf は adv_of(st)。st["adv"] が dict なら、その場で足りないキー・型の違う値を直す。
func advOf(st *Dict) *Dict {
	a, ok := st.Get("adv").(*Dict)
	if !ok {
		a = NewDict()
	}
	for _, d := range advDefaults {
		v := d.v()
		cur, has := a.m[d.k]
		if !has {
			a.Set(d.k, v)
			continue
		}
		if v == nil {
			if !(cur == nil || isDictV(cur)) {
				a.Set(d.k, v)
			}
		} else if !sameType(cur, v) {
			a.Set(d.k, v)
		}
	}
	if !isInt(a.Get("gold")) {
		a.Set("gold", I(0))
	}
	foldGoldItems(a)
	migrateBond(a)
	sw := a.Get("sword")
	if !(isInt(sw) && ge(sw, I(0)) && lt(sw, I(len(SWORDS)))) {
		a.Set("sword", I(0))
	}
	return a
}

func isDictV(v V) bool { _, ok := v.(*Dict); return ok }

func advD(a *Dict, k string) *Dict { return a.Get(k).(*Dict) }
func advL(a *Dict, k string) *List { return a.Get(k).(*List) }

func dictValues(d *Dict) []V {
	out := make([]V, len(d.keys))
	for i, k := range d.keys {
		out[i] = d.m[k]
	}
	return out
}

// journey は作業した周期の数。
func journey(adv *Dict) V {
	if ge(adv.Get("steps"), I(0)) {
		return adv.Get("steps")
	}
	s := pySum(dictValues(advD(adv, "kills")))
	s = add(s, pySum(dictValues(advD(adv, "fish"))))
	for _, k := range []string{"digs", "towns", "rains", "wishes", "puppy", "cat"} {
		s = add(s, adv.Get(k))
	}
	s = add(s, pySum(dictValues(advD(adv, "dishes"))))
	return add(s, I(len(advL(adv, "tips").a)))
}

func merchantOffer(adv *Dict, p *Plan) (string, int, bool) {
	nxt := add(adv.Get("sword"), I(1))
	if lt(nxt, I(len(SWORDS))) {
		sw := SWORDS[toIndex(nxt)]
		if ge(adv.Get("gold"), I(sw.Price)) {
			return sw.Name, sw.Price, true
		}
	}
	if gi(advD(adv, "items"), "やくそう") < 3 {
		return "やくそう", 8, false
	}
	return p.Shop.Name, p.Shop.Price, false
}

func sortedEnemies() []string {
	ks := append([]string(nil), ENEMY_KEYS...)
	sort.Strings(ks)
	return ks
}

// dailyQuest は daily_quest(now) → (日付, 種類, 敵, 数, 文)。
func dailyQuest(now V) (string, string, string, int, string) {
	d := todayStr(now)
	r := NewPyRandomStr(d)
	kinds := []string{"kill", "kill", "fish", "dig", "cook"}
	kind := kinds[r.ChoiceIdx(len(kinds))]
	if kind == "kill" {
		es := sortedEnemies()
		e := es[r.ChoiceIdx(len(es))]
		k := r.Randint(3, 6)
		return d, kind, e, k, e + "を " + strconv.Itoa(k) + " 体たおす"
	}
	k := r.Randint(2, 4)
	ks := strconv.Itoa(k)
	text := map[string]string{"fish": "魚を " + ks + " ひき釣る", "dig": ks + " 回 穴を掘る", "cook": ks + " 回 料理する"}[kind]
	return d, kind, "", k, text
}

func streak(adv *Dict, now V) int {
	days := pySet(advL(adv, "days").a)
	n := 0
	t := now
	for days[hashKey(todayStr(t))] {
		n++
		t = sub(t, I(86400))
	}
	return n
}

func zukanWant() (map[string]bool, map[string]bool, map[string]bool) {
	want := map[string]bool{}
	for _, k := range ENEMY_KEYS {
		want[k] = true
	}
	for _, e := range REGION_ENEMIES {
		want[e.Name] = true
	}
	for _, g := range GUARDIANS {
		want[g.Name] = true
	}
	for _, e := range DUNGEON_FOES {
		want[e.Name] = true
	}
	for _, d := range DUNGEONS {
		want[d.Boss] = true
	}
	for _, k := range []string{"きんのぷるぷる", "ちびドラゴン", "はこおばけ", "バグの魔物"} {
		want[k] = true
	}
	for _, s := range SHINY {
		want[s.Name] = true
	}
	for k := range JELLY_NAMES {
		want[k] = true
	}
	wf := map[string]bool{}
	for _, c := range CATCHES {
		wf[c.Name] = true
	}
	wi := map[string]bool{}
	for _, f := range DIG_FINDS {
		wi[f.Name] = true
	}
	return want, wf, wi
}

func zukan(adv *Dict) (int, int) {
	want, wf, wi := zukanWant()
	got := 0
	for k := range want {
		if advD(adv, "kills").Has(k) {
			got++
		}
	}
	for k := range wf {
		if advD(adv, "fish").Has(k) {
			got++
		}
	}
	for k := range wi {
		if advD(adv, "items").Has(k) {
			got++
		}
	}
	return got, len(want) + len(wf) + len(wi)
}

func partyOf(adv *Dict) []string {
	var out []string
	if truthy(adv.Get("companion")) {
		out = append(out, "puppy")
	}
	if truthy(adv.Get("cat_joined")) {
		out = append(out, "cat")
	}
	if truthy(adv.Get("slime")) {
		out = append(out, "slime")
	}
	if truthy(adv.Get("owl_joined")) {
		out = append(out, "owl")
	}
	for _, k := range []string{"drake", "fairy"} {
		if truthy(adv.Get(k)) {
			out = append(out, k)
		}
	}
	return out
}

func dgetN(d *Dict, k string) V { return d.GetOr(k, I(0)) }

var TITLES = []func(a *Dict, s int) bool{
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "kills"))), I(1)) },
	func(a *Dict, s int) bool {
		var xs []V
		k := advD(a, "kills")
		for _, n := range k.keys {
			if JELLY_NAMES[n] {
				xs = append(xs, k.m[n])
			}
		}
		return ge(pySum(xs), I(100))
	},
	func(a *Dict, s int) bool {
		for n := range JELLY_NAMES {
			if !advD(a, "kills").Has(n) {
				return false
			}
		}
		return true
	},
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "kills"))), I(100)) },
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "kills"))), I(1000)) },
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "kills"))), I(5000)) },
	func(a *Dict, s int) bool { return ge(dgetN(advD(a, "kills"), "ちびドラゴン"), I(1)) },
	func(a *Dict, s int) bool { return ge(dgetN(advD(a, "kills"), "きんのぷるぷる"), I(10)) },
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "fish"))), I(10)) },
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "fish"))), I(100)) },
	func(a *Dict, s int) bool { return ge(dgetN(advD(a, "fish"), "きんのコイ"), I(1)) },
	func(a *Dict, s int) bool { return ge(a.Get("digs"), I(50)) },
	func(a *Dict, s int) bool { return ge(pySum(dictValues(advD(a, "dishes"))), I(30)) },
	func(a *Dict, s int) bool { return ge(a.Get("wishes"), I(10)) },
	func(a *Dict, s int) bool { return len(advL(a, "tips").a) >= len(TIPS) },
	func(a *Dict, s int) bool { return truthy(a.Get("companion")) },
	func(a *Dict, s int) bool { return ge(a.Get("earned"), I(50000)) },
	func(a *Dict, s int) bool { return eq(a.Get("sword"), I(len(SWORDS)-1)) },
	func(a *Dict, s int) bool { return s >= 3 },
	func(a *Dict, s int) bool { return s >= 7 },
	func(a *Dict, s int) bool { return s >= 30 },
	func(a *Dict, s int) bool { return ge(a.Get("towns"), I(20)) },
	func(a *Dict, s int) bool { return truthy(a.Get("cat_joined")) },
	func(a *Dict, s int) bool { return truthy(a.Get("slime")) },
	func(a *Dict, s int) bool { return len(partyOf(a)) >= 3 },
	func(a *Dict, s int) bool { return len(advL(a, "events").a) >= 3 },
	func(a *Dict, s int) bool { return ge(dgetN(advD(a, "kills"), "バグの魔物"), I(1)) },
	func(a *Dict, s int) bool { return ge(dgetN(advD(a, "kills"), "バグの魔物"), I(10)) },
	func(a *Dict, s int) bool { g, t := zukan(a); return g == t },
	func(a *Dict, s int) bool { return len(pySet(advL(a, "lore").a)) >= len(LORE) },
	func(a *Dict, s int) bool { _, lap := regionOf(journey(a)); return ge(lap, I(1)) },
	func(a *Dict, s int) bool { return gi(advD(a, "kills"), GUARDIANS[0].Name) >= 1 },
	func(a *Dict, s int) bool { return gi(a, "deaths") >= 1 },
	func(a *Dict, s int) bool { return gi(a, "deaths") >= 10 },
	func(a *Dict, s int) bool { return gi(a, "forks") >= 20 },
	func(a *Dict, s int) bool { return gi(a, "forge") >= FORGE_MAX },
	func(a *Dict, s int) bool {
		for _, w := range []string{"puppy", "cat", "slime"} {
			if hasPet(a, w) && bondLv(a, w) >= 10 {
				return true
			}
		}
		return false
	},
	func(a *Dict, s int) bool { return gi(advD(a, "endings"), "slay") >= 1 },
	func(a *Dict, s int) bool { return gi(advD(a, "endings"), "peace") >= 1 },
	func(a *Dict, s int) bool { return gi(advD(a, "endings"), "bonds") >= 1 },
	// v1.6.0 から
	func(a *Dict, s int) bool { return advD(a, "dungeons").Len() >= 1 },
	func(a *Dict, s int) bool { return advD(a, "dungeons").Len() >= len(DUNGEONS) },
	func(a *Dict, s int) bool { return gi(a, "rescues") >= 1 },
	func(a *Dict, s int) bool { return gi(a, "rescues") >= 10 },
	func(a *Dict, s int) bool { return len(partyOf(a)) >= 6 },
}

func checkTitles(adv *Dict, now V) {
	sk := streak(adv, now)
	for i, name := range TITLE_NAMES {
		if inList(name, advL(adv, "titles")) {
			continue
		}
		ok := false
		try(func() { ok = TITLES[i](adv, sk) }, "Exception")
		if ok {
			l := advL(adv, "titles")
			l.a = append(l.a, name)
			adv.Set("last_title", dictOf("t", now, "name", name))
			return
		}
	}
}

func incKey(d *Dict, k string, by V) { d.Set(k, add(d.GetOr(k, I(0)), by)) }

var seasonEvent = map[string]bool{}

func init() {
	for _, s := range SEASON_EVENTS {
		seasonEvent[s] = true
	}
}

// applyOutcome は apply_outcome(adv, p, sid, n, now)。
func applyOutcome(st, adv *Dict, p *Plan, sid string, n, nowSec int64) *Dict {
	now := I64(nowSec)
	kind := p.Kind
	res := dictOf("n", n)
	first := lt(adv.Get("steps"), I(0))
	bi, bl := regionOf(journey(adv))
	region0 := p.Region
	if finishCycle(st, adv, p, res, n, nowSec) {
		adv.Set("steps", add(journey(adv), I(1)))
	} else if first {
		adv.Set("steps", journey(adv))
	}
	ai, al := regionOf(adv.Get("steps"))
	if ai != bi || !eq(al, bl) || first {
		adv.Set("last_region", dictOf("t", now, "i", I(ai), "lap", al))
	}
	if kind == "stele" {
		key := strconv.Itoa(region0) + "-" + strconv.Itoa(p.LoreI)
		isNew := !inList(key, advL(adv, "lore"))
		res.Set("new", isNew)
		if isNew {
			l := advL(adv, "lore")
			l.a = append(l.a, key)
		}
	}
	items := func() *Dict { return advD(adv, "items") }
	switch {
	case kind == "battle":
		won := truthy(gdGet(gd(gd(adv, "cyc"), "out"), "win"))
		if won && p.Base == "ぷるぷる" && p.SlimeChance && !truthy(adv.Get("slime")) {
			adv.Set("slime", p.Ename)
			res.Set("slime_join", true)
		}
	case kind == "dragon":
		won := truthy(gdGet(gd(gd(adv, "cyc"), "out"), "win"))
		if won && !truthy(adv.Get("drake")) && gi(advD(adv, "kills"), "ちびドラゴン") >= DRAKE_KILLS &&
			NewPyRandomV(add(mul(I64(n), I(4421)), I(9))).Random() < DRAKE_CHANCE {
			adv.Set("drake", true)
			res.Set("drake_join", true)
		}
	case kind == "owl":
		if !truthy(adv.Get("owl_joined")) {
			if willJoin(n, "owl", gi(adv, "owl"), OWL_JOIN) {
				adv.Set("owl_joined", true)
				res.Set("joined", true)
			}
			addInt(adv, "owl", 1)
		}
	case kind == "fishing":
		incKey(advD(adv, "fish"), p.Catch.Name, I(1))
	case kind == "traveler":
		if !inList(p.Tip, advL(adv, "tips")) {
			l := advL(adv, "tips")
			l.a = append(l.a, p.Tip)
		}
	case kind == "merchant":
		item, price, sword := merchantOffer(adv, p)
		if ge(adv.Get("gold"), I(price)) {
			adv.Set("gold", sub(adv.Get("gold"), I(price)))
			if sword {
				adv.Set("sword", add(adv.Get("sword"), I(1)))
			} else {
				incKey(items(), item, I(1))
			}
			res.Set("bought", item)
		}
	case kind == "puppy":
		met := gi(adv, "puppy")
		adv.Set("puppy", add(adv.Get("puppy"), I(1)))
		if !truthy(adv.Get("companion")) && willJoin(n, "puppy", met, PUPPY_JOIN) {
			adv.Set("companion", dictOf("sid", sid, "n", n))
			res.Set("joined", true)
		}
	case kind == "dig":
		name := p.Find.Name
		adv.Set("digs", add(adv.Get("digs"), I(1)))
		incKey(items(), name, I(1))
		if i, _ := reportOf(adv); i >= 0 && name == BUG_REPORT && !inList(itoa(i), advL(adv, "reports")) {
			l := advL(adv, "reports")
			l.a = append(l.a, itoa(i))
		}
		if name == "ふるいコイン" {
			adv.Set("gold", add(adv.Get("gold"), I(10)))
			adv.Set("earned", add(adv.Get("earned"), I(10)))
		}
	case kind == "cook":
		incKey(advD(adv, "dishes"), p.Dish, I(1))
	case kind == "rain":
		adv.Set("rains", add(adv.Get("rains"), I(1)))
	case kind == "town":
		adv.Set("towns", add(adv.Get("towns"), I(1)))
	case kind == "cat":
		met := gi(adv, "cat")
		adv.Set("cat", add(adv.Get("cat"), I(1)))
		if !truthy(adv.Get("cat_joined")) && willJoin(n, "cat", met, CAT_JOIN) {
			adv.Set("cat_joined", true)
			res.Set("joined", true)
		}
	case kind == "newyear":
		if !eq(adv.Get("otoshidama"), todayStr(now)) {
			adv.Set("otoshidama", todayStr(now))
			adv.Set("gold", add(adv.Get("gold"), I(50)))
			adv.Set("earned", add(adv.Get("earned"), I(50)))
		}
	case kind == "valentine":
		incKey(items(), "チョコレート", I(1))
	case kind == "tanabata":
		adv.Set("wishes", add(adv.Get("wishes"), I(1)))
	case kind == "fireworks":
		adv.Set("fireworks", add(adv.Get("fireworks"), I(1)))
	case kind == "star":
		adv.Set("wishes", add(adv.Get("wishes"), I(1)))
	case kind == "xmas":
		gainItem(adv, p.Item, 1)
	}
	// 今日のクエスト
	d, qk, qe, qn, qtext := dailyQuest(now)
	var q *Dict
	if qd, ok := adv.Get("quest").(*Dict); ok && eq(qd.Get("d"), d) {
		q = qd
	} else {
		q = dictOf("d", d, "prog", I(0), "done", false)
	}
	won := truthy(or(gdGet(gd(gd(adv, "cyc"), "out"), "win"), false))
	hit := (qk == "kill" && kind == "battle" && p.Base == qe && won) || (qk == "fish" && kind == "fishing") ||
		(qk == "dig" && kind == "dig") || (qk == "cook" && kind == "cook")
	if hit && !truthy(q.Index("done")) {
		q.Set("prog", add(q.Index("prog"), I(1)))
		if ge(q.Index("prog"), I(qn)) {
			q.Set("done", true)
			adv.Set("gold", add(adv.Get("gold"), I(100)))
			adv.Set("earned", add(adv.Get("earned"), I(100)))
			adv.Set("last_quest", dictOf("t", now, "text", qtext))
		}
	}
	adv.Set("quest", q)
	td := todayStr(now)
	if !inList(td, advL(adv, "days")) {
		l := add(advL(adv, "days"), listOf(td)).(*List)
		if len(l.a) > 30 {
			l.a = l.a[len(l.a)-30:]
		}
		adv.Set("days", l)
	}
	if seasonEvent[kind] && !inList(kind, advL(adv, "events")) {
		l := advL(adv, "events")
		l.a = append(l.a, kind)
	}
	checkTitles(adv, now)
	return res
}

func hasSuffix(s, suf string) bool { return len(s) >= len(suf) && s[len(s)-len(suf):] == suf }

// recordBoss は record_boss(st, sid, rec, now)。
func recordBoss(st *Dict, sid V, rec *Dict, now V) *Dict {
	var down V
	if rec != nil {
		down = rec.Get("boss_down")
	}
	if !(isNumber(down) && gt(down, I(0)) && sidOK(sid)) {
		return st
	}
	sids := sid.(string)
	if eq(advD(advOf(st), "boss_done").Get(sids), down) {
		return st
	}
	return saveAdv(st, func(adv *Dict) bool {
		if eq(advD(adv, "boss_done").Get(sids), down) {
			return false
		}
		advD(adv, "boss_done").Set(sids, down)
		incKey(advD(adv, "kills"), "バグの魔物", I(1))
		adv.Set("gold", add(adv.Get("gold"), I(200)))
		adv.Set("earned", add(adv.Get("earned"), I(200)))
		checkTitles(adv, now)
		return true
	})
}

func saveAdv(st *Dict, change func(*Dict) bool) *Dict {
	path := pjoin(STATE_DIR, "state.json")
	try(func() {
		osErr(makedirs(STATE_DIR, 0o700))
		osErr(withLock(pjoin(STATE_DIR, "lock"), func() {
			st = readState(path)
			adv := advOf(st)
			if !change(adv) {
				return
			}
			st = st.Copy()
			st.Set("adv", adv)
			tmp := pjoin(STATE_DIR, ".state."+strconv.Itoa(os.Getpid())+".tmp")
			osErr(writeReplace(tmp, path, st))
		}))
	}, "OSError")
	return st
}

// ---------------------------------------------------------------- 出来事の段取り
type Plan struct {
	Kind, Ename, Base, Trait string
	Exp, Dmg                 int
	Chest                    bool
	Item                     string
	Flee                     bool
	Bite                     int
	Catch                    Catch
	Tip, Style               string
	EnemyHit, Mimic          bool
	Shop                     ShopItem
	Broke                    bool
	Find                     Find
	Dish, Wish               string
	Shiny, Inn               bool
	Rumor                    string
	SlimeChance              bool
	Bursts                   [10]int
	Jelly                    Jelly
	LoreI, Song, Etalk       int
	Ptalk, Rtalk             float64
	Stop                     [2]int
	Region                   int
	Room                     int // ダンジョンの中の何部屋目か
	Lap                      V
}

func episodeWeights(now V) []Weighted {
	lt := ltime(now)
	w := append([]Weighted(nil), EPISODES...)
	h, mon, day := lt.Hour(), int(lt.Month()), lt.Day()
	if h >= 19 || h < 5 {
		w = append(w, Weighted{"star", 8}, Weighted{"owl", 5})
	}
	if mon == 12 && 20 <= day && day <= 25 {
		w = append(w, Weighted{"xmas", 25})
	}
	if mon == 1 && day <= 3 {
		w = append(w, Weighted{"newyear", 30})
	}
	if mon == 2 && 10 <= day && day <= 14 {
		w = append(w, Weighted{"valentine", 20})
	}
	if mon == 7 && day <= 7 {
		w = append(w, Weighted{"tanabata", 20})
	}
	md := mon*100 + day
	if 715 <= md && md <= 831 && 19 <= h && h <= 23 {
		w = append(w, Weighted{"fireworks", 15})
	}
	if mon == 10 && day >= 25 {
		w = append(w, Weighted{"halloween", 25})
	}
	return w
}

func validEpisode(k string) bool {
	for _, e := range EPISODES {
		if e.Name == k {
			return true
		}
	}
	for _, e := range EXTRA_EPISODES {
		if e == k {
			return true
		}
	}
	return false
}

func choiceS(r *PyRandom, xs []string) string { return xs[r.ChoiceIdx(len(xs))] }

func makePlan(rng *PyRandom, now V) *Plan {
	kind, hasKind := envLookup("HERO_EPISODE")
	ws := episodeWeights(now)
	total := 0
	for _, w := range ws {
		total += w.W
	}
	r := float64(rng.Random() * float64(total))
	var name string
	for _, w := range ws {
		name = w.Name
		r = float64(r - float64(w.W))
		if r < 0 {
			break
		}
	}
	if !(hasKind && validEpisode(kind)) {
		kind = name
	}
	p := &Plan{Kind: kind}
	p.Ename = choiceS(rng, sortedEnemies())
	p.Exp = rng.Randint(3, 15)
	p.Dmg = rng.Randint(5, 20)
	p.Chest = rng.Random() < 0.4
	p.Item = choiceS(rng, ITEMS)
	p.Flee = rng.Random() < 0.5
	p.Bite = rng.Randint(16, 20)
	cw := make([]int, len(CATCHES))
	for i, c := range CATCHES {
		cw[i] = c.W
	}
	p.Catch = CATCHES[rng.ChoicesIdx(cw)]
	p.Tip = choiceS(rng, TIPS)
	p.Style = choiceS(rng, []string{"sword", "sword", "magic", "critical"})
	p.EnemyHit = rng.Random() < 0.5
	p.Mimic = rng.Random() < 0.2
	p.Shop = SHOP[rng.ChoiceIdx(len(SHOP))]
	p.Broke = rng.Random() < 0.3
	fw := make([]int, len(DIG_FINDS))
	for i, f := range DIG_FINDS {
		fw[i] = f.W
	}
	p.Find = DIG_FINDS[rng.ChoicesIdx(fw)]
	p.Dish = choiceS(rng, DISHES)
	p.Wish = choiceS(rng, WISHES)
	p.Shiny = rng.Random() < 0.02
	p.Inn = rng.Random() < 0.5
	p.Rumor = choiceS(rng, RUMORS)
	p.SlimeChance = rng.Random() < SLIME_CHANCE
	for i := 0; i < 10; i++ {
		p.Bursts[i] = rng.Randrange(40, 200)
	}
	jw := make([]int, len(JELLIES))
	for i, j := range JELLIES {
		jw[i] = j.W
	}
	p.Jelly = JELLIES[rng.ChoicesIdx(jw)]
	p.LoreI = rng.Randrange(0, 3)
	p.Song = rng.Randrange(0, len(SONGS))
	p.Etalk = rng.Randrange(0, 3)
	p.Ptalk = rng.Random()
	p.Rtalk = rng.Random()
	p.Base = p.Ename
	p.Trait = "normal"
	if kind == "battle" && p.Ename == "ぷるぷる" {
		p.Ename, p.Trait = p.Jelly.Name, p.Jelly.Trait
	}
	if s, ok := SHINY[p.Ename]; kind == "battle" && p.Shiny && ok {
		p.Ename = s.Name
	}
	if kind == "golden" {
		p.Ename, p.Chest = "きんのぷるぷる", false
	}
	if kind == "halloween" {
		p.Ename, p.Base = "かぼちゃおばけ", "かぼちゃおばけ"
		p.Chest = false
	}
	switch {
	case kind == "battle" && p.Chest && p.Mimic:
		p.Stop = [2]int{18, 29}
	case kind == "battle" || kind == "golden" || kind == "halloween":
		if p.Chest {
			p.Stop = [2]int{18, 27}
		} else {
			p.Stop = [2]int{18, 22}
		}
	case kind == "dragon":
		p.Ename, p.Stop = "ちびドラゴン", [2]int{18, 29}
	case kind == "fishing":
		p.Stop = [2]int{12, p.Bite + 4}
	case kind == "traveler" || kind == "merchant" || kind == "bard":
		p.Stop = [2]int{14, 25}
	case kind == "stele":
		p.Stop = [2]int{12, 24}
	case kind == "puppy":
		p.Stop = [2]int{14, 20}
	case kind == "dig" || kind == "cook":
		p.Stop = [2]int{12, 22}
	case kind == "rain" || kind == "xmas" || kind == "town" || kind == "newyear" || kind == "tanabata" || kind == "fireworks":
		p.Stop = [2]int{12, 24}
	case kind == "cat" || kind == "valentine":
		p.Stop = [2]int{12, 22}
	case kind == "star":
		p.Stop = [2]int{12, 20}
	case kind == "owl":
		p.Stop = [2]int{12, 22}
	}
	return p
}

func floorDiv64(a, b int64) int64 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// planFor は plan_for(now, sid, adv) → (n, t, rng, p)。
func planFor(now int64, sid string, adv *Dict) (int64, int64, *PyRandom, *Plan) {
	n, t, rng, p := planRaw(now, sid, adv)
	overlay(p, adv, n)
	return n, t, rng, p
}

// planBase は、記録（cyc）を重ねる前の段取り。周期の始めに stepBegin が使う。
func planBase(now int64, sid string, adv *Dict) *Plan {
	_, _, _, p := planRaw(now, sid, adv)
	return p
}

func planRaw(now int64, sid string, adv *Dict) (int64, int64, *PyRandom, *Plan) {
	seed := int64(crc32.ChecksumIEEE([]byte(sid)))
	x := now + seed%CYCLE
	n := floorDiv64(x, CYCLE)
	t := x - n*CYCLE
	rng := NewPyRandomV(add(mul(I64(n), I(7919)), I64(seed)))
	p := makePlan(rng, I64(now))
	comp := adv.Get("companion")
	if p.Kind == "puppy" && truthy(comp) {
		cd := comp.(*Dict)
		if !(eq(cd.Get("sid"), sid) && eq(cd.Get("n"), n)) {
			p.Kind, p.Stop = "cook", [2]int{12, 22}
		}
	}
	p.Region, p.Lap = regionOf(journey(adv))
	boost := REGIONS[p.Region].Boost
	if p.Kind == "battle" && boost != "" && !p.Shiny && p.Base != "ぷるぷる" &&
		NewPyRandomV(add(mul(I64(n), I(31)), I(7))).Random() < 0.35 {
		p.Ename, p.Base = boost, boost
	} else if p.Kind == "battle" && p.Base != "ぷるぷる" && p.Ename == p.Base {
		// その地方だけの敵
		rr := NewPyRandomV(add(mul(I64(n), I(37)), I(11)))
		if pool := enemiesIn(p.Region); len(pool) > 0 && rr.Random() < 0.65 {
			e := pool[rr.ChoiceIdx(len(pool))]
			p.Ename, p.Base, p.Trait = e.Name, e.Name, e.Trait
		}
	}
	r := advD(adv, "res").Get(sid)
	if p.Kind == "owl" && truthy(adv.Get("owl_joined")) {
		rd, ok := r.(*Dict)
		if !(ok && eq(rd.Get("n"), n) && truthy(rd.Get("joined"))) {
			p.Kind, p.Stop = "star", [2]int{12, 20}
		}
	}
	if p.Kind == "cat" && truthy(adv.Get("cat_joined")) {
		rd, ok := r.(*Dict)
		if !(ok && eq(rd.Get("n"), n) && truthy(rd.Get("joined"))) {
			p.Kind, p.Stop = "dig", [2]int{12, 22}
		}
	}
	return n, t, rng, p
}

func I64(n int64) V { return n }

// recordCycle は record_cycle(st, sid, now)。
func recordCycle(st *Dict, sid string, now int64) *Dict {
	if !sidOK(sid) {
		return st
	}
	adv := advOf(st)
	n, t, _, p := planFor(now, sid, adv)
	r := advD(adv, "res").Get(sid)
	if rd, ok := r.(*Dict); int(t) < p.Stop[1] || (ok && eq(rd.Get("n"), n)) {
		return st
	}
	path := pjoin(STATE_DIR, "state.json")
	try(func() {
		osErr(makedirs(STATE_DIR, 0o700))
		osErr(withLock(pjoin(STATE_DIR, "lock"), func() {
			st = readState(path)
			adv := advOf(st)
			r := advD(adv, "res").Get(sid)
			if rd, ok := r.(*Dict); ok && eq(rd.Get("n"), n) {
				return
			}
			st.Set("adv", adv)
			n, _, _, p := planFor(now, sid, adv)
			advD(adv, "res").Set(sid, applyOutcome(st, adv, p, sid, n, now))
			live, ok := st.Get("sessions").(*Dict)
			if !ok {
				live = NewDict()
			}
			old := advD(adv, "res")
			kept := NewDict()
			for _, k := range old.keys {
				if live.Has(k) || k == sid {
					kept.Set(k, old.m[k])
				}
			}
			adv.Set("res", kept)
			st = st.Copy()
			st.Set("adv", adv)
			tmp := pjoin(STATE_DIR, ".state."+strconv.Itoa(os.Getpid())+".tmp")
			osErr(writeReplace(tmp, path, st))
		}))
	}, "OSError")
	return st
}

// beginCycle は、新しい周期の出来事を決めて保存する（同じ周期では 1 回だけ書く）。
func beginCycle(st *Dict, sid string, now int64) *Dict {
	adv := advOf(st)
	n := floorDiv64(now+int64(crc32.ChecksumIEEE([]byte(sid)))%CYCLE, CYCLE)
	if c := gd(adv, "cyc"); c != nil && eq(c.Get("n"), I64(n)) {
		return st
	}
	path := pjoin(STATE_DIR, "state.json")
	try(func() {
		osErr(makedirs(STATE_DIR, 0o700))
		osErr(withLock(pjoin(STATE_DIR, "lock"), func() {
			st = readState(path)
			adv := advOf(st)
			if !stepBegin(st, adv, sid, n, now) {
				return
			}
			st = st.Copy()
			st.Set("adv", adv)
			tmp := pjoin(STATE_DIR, ".state."+strconv.Itoa(os.Getpid())+".tmp")
			osErr(writeReplace(tmp, path, st))
		}))
	}, "OSError")
	return st
}

func gdGet(d *Dict, k string) V {
	if d == nil {
		return nil
	}
	return d.Get(k)
}

func enemiesIn(region int) []RegionEnemy {
	var out []RegionEnemy
	for _, e := range REGION_ENEMIES {
		for _, r := range e.Region {
			if r == region {
				out = append(out, e)
			}
		}
	}
	return out
}

func statusTalk(adv *Dict, now V) []string {
	var out []string
	if h := gd(adv, "hero"); h != nil {
		out = append(out, "わたしは "+itoa(gi(h, "gen"))+" 代目、"+gs(h, "job")+"の "+gs(h, "name"))
		if inj := gd(h, "inj"); inj != nil {
			out = append(out, INJURIES[gs(inj, "kind")].Name+"が いたむ…")
		}
	}
	if g := gd(adv, "grave"); g != nil {
		out = append(out, "先代 "+gs(g, "name")+"の墓を さがさなければ")
	}
	for _, w := range partyOf(adv) {
		if b := bondLv(adv, w); b >= 3 {
			out = append(out, BOND_TALK[w][b%len(BOND_TALK[w])])
		}
	}
	k := pySum(dictValues(advD(adv, "kills")))
	if truthy(k) {
		out = append(out, "これまでに "+pstr(k)+" 体のモンスターをたおした")
	}
	got, total := zukan(adv)
	out = append(out, "図鑑は "+strconv.Itoa(got)+"/"+strconv.Itoa(total)+" 埋まった")
	out = append(out, questLine(adv, now))
	if tl := advL(adv, "titles"); len(tl.a) > 0 {
		out = append(out, "『"+pstr(tl.a[len(tl.a)-1])+"』の名にかけて！")
	}
	if sk := streak(adv, now); sk >= 2 {
		out = append(out, "冒険は "+strconv.Itoa(sk)+" 日連続だ")
	}
	nxt := add(adv.Get("sword"), I(1))
	if lt(nxt, I(len(SWORDS))) {
		sw := SWORDS[toIndex(nxt)]
		out = append(out, sw.Name+"まで あと "+pstr(pyMax2(I(0), sub(I(sw.Price), adv.Get("gold"))))+"ゴールド")
	}
	if truthy(adv.Get("companion")) {
		out = append(out, "こいぬと一緒だと 心強いな")
	}
	return out
}

// questLine は「きょうのクエスト: …」の 1 行（status_talk と book で同じ）。
func questLine(adv *Dict, now V) string {
	d, _, _, qn, qtext := dailyQuest(now)
	var q *Dict
	if qd, ok := adv.Get("quest").(*Dict); ok && eq(qd.Get("d"), d) {
		q = qd
	} else {
		q = dictOf("prog", I(0), "done", false)
	}
	tail := ""
	if truthy(q.Index("done")) {
		tail = "（達成！）"
	} else {
		tail = "(" + pstr(q.Index("prog")) + "/" + strconv.Itoa(qn) + ")"
	}
	return "きょうのクエスト: " + qtext + " " + tail
}
