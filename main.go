// statusline-quest: Claude Code のステータスラインで、ドット絵の騎士が草原を冒険する。
//
// 使い方:
//
//	statusLine.command に `HERO_MODE=octant statusline-quest`
//	hook（UserPromptSubmit / PostToolUse / PostToolUseFailure / Notification / Stop / StopFailure）に `statusline-quest hook`
//	冒険の書: `statusline-quest book`
//
//	次の代の職業を決める: `statusline-quest next <職業>`
//	版の表示: `statusline-quest version`
//
// 環境変数・記録（~/.claude/statusline-quest/ の state.json・events/）の形は旧 Python 版と同じで、そのまま引き継げる。
package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// version はリリースのビルドで -ldflags "-X main.version=v1.0.0" のように埋める。
var version = "dev"

const (
	RESET   = "\x1b[0m"
	DIM     = "\x1b[2m"
	BOLD    = "\x1b[1m"
	RED     = "\x1b[31m"
	GREEN   = "\x1b[32m"
	YELLOW  = "\x1b[33m"
	CYAN    = "\x1b[36m"
	MAGENTA = "\x1b[35m"
)

func main() {
	setupLocalTime()
	code := run()
	os.Exit(code)
}

// run は Python の `if __name__ == "__main__":` の部分。捕まえていない例外は、Python と同じく出力なし・終了コード 1。
func run() (code int) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*PyExc); ok {
				os.Stderr.WriteString("statusline-quest: " + e.Kind + ": " + e.Msg + "\n")
			} else {
				os.Stderr.WriteString("statusline-quest: internal error\n")
				panic(r)
			}
			code = 1
		}
	}()
	initGlobals()
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "hook" {
		hookMain()
		return 0
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		os.Stdout.WriteString("statusline-quest " + version + "\n")
		return 0
	}
	if len(args) == 1 && args[0] == "book" {
		writeOut(tr(bookMain()))
		return 0
	}
	if len(args) >= 1 && args[0] == "next" {
		arg := ""
		if len(args) == 2 {
			arg = args[1]
		}
		msg, ok := nextMain(arg)
		writeOut(tr(msg) + "\n")
		if !ok {
			return 2
		}
		return 0
	}
	writeOut(statusMain())
	return 0
}

// writeOut は sys.stdout.write（UTF-8 で書けない片割れのサロゲートは UnicodeEncodeError）。
func writeOut(s string) {
	if hasSurrogate(s) {
		raise("UnicodeError", "'utf-8' codec can't encode character: surrogates not allowed")
	}
	os.Stdout.WriteString(s)
}

func readStdin() (string, bool) {
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", false
	}
	if !utf8.Valid(b) {
		return "", false
	}
	return string(b), true
}

// asTime は int64 に収まらない時刻を、Python が time.localtime で落ちるのと同じく例外にする。
func asTime(v V) int64 {
	n, ok := v.(int64)
	if !ok {
		raise("OverflowError", "timestamp out of range for platform time_t")
	}
	return n
}

func pyTimeNow() float64 {
	ns := time.Now().UnixNano()
	if ns%1000000000 == 0 {
		return float64(ns / 1000000000)
	}
	return float64(ns) / 1e9
}

func statusMain() string {
	data := NewDict()
	try(func() {
		s, ok := readStdin()
		if !ok {
			raise("UnicodeError", "stdin")
		}
		if s == "" {
			s = "{}"
		}
		if d, ok := jsonLoads(s).(*Dict); ok {
			data = d
		}
	}, "Exception")
	var nowV V
	if e := try(func() {
		hn := envStr("HERO_NOW")
		if hn != "" {
			nowV = pyIntStr(hn)
		} else {
			nowV = pyIntConv(pyTimeNow())
		}
	}, "ValueError"); e != nil {
		nowV = pyIntConv(pyTimeNow())
	}
	var out []string
	if envStr("STATUSLINE_NO_HERO") != "1" {
		var cols V = I(80)
		if e := try(func() {
			if c := envStr("COLUMNS"); c != "" {
				cols = pyIntStr(c)
			}
		}, "ValueError"); e != nil {
			cols = I(80)
		}
		wc := pyMin2(sub(cols, I(6)), I(120))
		if ge(wc, I(40)) {
			wcells := toIndex(wc)
			sid := clean(or(data.Get("session_id"), ""))
			st := updateXP(data, nowV)
			rec := hookRecord(data.Get("session_id"))
			// 元のコードは int64 に収まらない時刻でも経験値の記録までは進み、時刻の変換（localtime）で落ちる
			now := asTime(nowV)
			if isWorking(data, now, rec) {
				st = beginCycle(st, WORLD, now)
				st = recordCycle(st, WORLD, now)
			}
			st = recordBoss(st, sid, rec, I64(now))
			wpx := wcells
			if MODE == "octant" {
				wpx = wcells * 2
			}
			out = append(out, scene(now, WORLD, wpx, isWorking(data, now, rec), warning(data), st, rec).render()...)
		}
	}
	l1, l2 := infoLines(data, asTime(nowV))
	out = append(out, l1)
	if l2 != "" {
		out = append(out, l2)
	}
	return strings.Join(out, "\n") + "\n"
}

// ---------------------------------------------------------------- hook（作業への反応）
func hookRecord(sid V) *Dict {
	if !sidOK(sid) {
		return nil
	}
	rec := readState(pjoin(EVENTS_DIR, sid.(string)+".json"))
	if isNumber(rec.Get("t")) {
		return rec
	}
	return nil
}

func bossStep(old *Dict, kind string, now V) *Dict {
	var fails V = I(0)
	if f := old.Get("fails"); isInt(f) {
		fails = f
	}
	var boss V
	if b, ok := old.Get("boss").(*Dict); ok {
		boss = b
	}
	if truthy(boss) {
		bd := boss.(*Dict)
		if !(isInt(bd.Get("hp")) && isNumber(bd.Get("t")) && lt(sub(now, bd.Index("t")), I(BOSS_STALE))) {
			boss = nil
		}
	}
	var down V = I(0)
	if d := old.Get("boss_down"); isNumber(d) {
		down = d
	}
	switch kind {
	case "fail":
		fails = add(fails, I(1))
		if truthy(boss) {
			boss = dictOf("hp", pyMin2(I(BOSS_HP), add(boss.(*Dict).Index("hp"), I(1))), "t", now, "last", "fail")
		} else if ge(fails, I(BOSS_FAILS)) {
			boss, fails = dictOf("hp", I(BOSS_HP), "t", now, "last", "appear"), I(0)
		}
	case "ok":
		fails = I(0)
		if truthy(boss) {
			hp := boss.(*Dict).Index("hp")
			if le(hp, I(1)) {
				boss, down = nil, now
			} else {
				boss = dictOf("hp", sub(hp, I(1)), "t", now, "last", "ok")
			}
		}
	case "start":
		fails = I(0)
	}
	return dictOf("fails", fails, "boss", boss, "boss_down", down)
}

func hookMain() {
	try(func() {
		s, ok := readStdin()
		if !ok {
			raise("UnicodeError", "stdin")
		}
		if s == "" {
			s = "{}"
		}
		dv := jsonLoads(s)
		ev := dget(dv, "hook_event_name")
		data := dv.(*Dict)
		sid := data.Get("session_id")
		evs, isS := ev.(string)
		hk, known := HOOK_MAP[evs]
		if !isS || !known || !sidOK(sid) {
			return
		}
		if evs == "Notification" {
			nt := data.Get("notification_type")
			if !(nt == nil || eq(nt, "permission_prompt")) {
				return
			}
		}
		kind, busy := hk.kind, hk.busy
		sids := sid.(string)
		osErr(makedirs(EVENTS_DIR, 0o700))
		path := pjoin(EVENTS_DIR, sids+".json")
		var now float64
		stop := false
		osErr(withLock(pjoin(EVENTS_DIR, ".lock"), func() {
			now = pyTimeNow()
			old := readState(path)
			if t := old.Get("t"); isNumber(t) && gt(t, now) {
				stop = true
				return
			}
			if busy == nil {
				busy = truthy(old.GetOr("busy", kind != "stop"))
				if kind == "ok" || kind == "fail" || kind == "perm" {
					busy = true
				}
			}
			tool := data.Get("tool_name")
			ts := ""
			if s, ok := tool.(string); ok {
				ts = sliceRunes(clean(s), 40)
			}
			rec := dictOf("ev", kind, "t", now, "busy", busy, "tool", ts)
			bs := bossStep(old, kind, now)
			for _, k := range bs.keys {
				rec.Set(k, bs.m[k])
			}
			tmp := pjoin(EVENTS_DIR, "."+sids+"."+strconv.Itoa(os.Getpid())+".tmp")
			osErr(writeReplace(tmp, path, rec))
		}))
		if stop {
			return
		}
		if kind == "stop" { // 古い記録の掃除（14 日）
			dir, err := os.Open(EVENTS_DIR)
			osErr(err)
			names, err := dir.Readdirnames(-1)
			dir.Close()
			osErr(err)
			for _, name := range names {
				if name == ".lock" {
					continue
				}
				fp := pjoin(EVENTS_DIR, name)
				m, err := statMtime(fp)
				if err != nil {
					continue
				}
				if now-m > KEEP_SESSION_SECS {
					os.Remove(fp)
				}
			}
		}
	}, "Exception")
}

// ---------------------------------------------------------------- 情報 2 行
func pctColor(p V) string {
	if ge(p, I(80)) {
		return RED
	}
	if ge(p, I(50)) {
		return YELLOW
	}
	return GREEN
}

func fmtDur(sv V) string {
	s := pyMax2(I(0), pyIntConv(sv))
	if ge(s, I(86400)) {
		return pstr(floordiv(s, I(86400))) + "d" + pstr(floordiv(mod(s, I(86400)), I(3600))) + "h"
	}
	if ge(s, I(3600)) {
		m := pstr(floordiv(mod(s, I(3600)), I(60)))
		if len(m) < 2 {
			m = "0" + m
		}
		return pstr(floordiv(s, I(3600))) + "h" + m + "m"
	}
	return pstr(floordiv(add(s, I(59)), I(60))) + "m"
}

func sortStrings(xs []string) { sort.Strings(xs) }

func homeDir() string {
	return expandUser("~")
}

// hasGitAbove は、dir かその上のどこかに .git（フォルダでもファイルでもよい）があるか、
// または bare リポジトリ（HEAD と objects がある）か。git と同じく symlink を解いた実際の場所で上へたどる。
func hasGitAbove(dir string) bool {
	d, err := filepath.EvalSymlinks(dir)
	if err == nil {
		d, err = filepath.Abs(d)
	}
	if err != nil {
		return true // 判断できないときは git に任せる
	}
	for {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return true
		}
		if fi, err := os.Stat(filepath.Join(d, "HEAD")); err == nil && fi.Mode().IsRegular() {
			if fi, err := os.Stat(filepath.Join(d, "objects")); err == nil && fi.IsDir() {
				return true
			}
		}
		parent := filepath.Dir(d)
		if parent == d {
			return false
		}
		d = parent
	}
}

// gitBranch は git -C cwd --no-optional-locks rev-parse --abbrev-ref HEAD（0.5 秒で打ち切る）。
func gitBranch(cwd string) string {
	path, ok, nul := fsencode(cwd)
	if !ok || nul {
		return ""
	}
	// リポジトリの外では git を呼ばない（結果はどのみち空）。開発者用の道具が入っていない Mac では、
	// git を呼ぶたびに「インストールしますか」の画面が出るため。GIT_DIR が指定されていれば git に任せる。
	if _, ok := os.LookupEnv("GIT_DIR"); !ok && !hasGitAbove(path) {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", path, "--no-optional-locks", "rev-parse", "--abbrev-ref", "HEAD")
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	cmd.WaitDelay = 100 * time.Millisecond
	if err := cmd.Run(); err != nil {
		return ""
	}
	if ctx.Err() != nil {
		return ""
	}
	b := so.Bytes()
	if !utf8.Valid(b) {
		return ""
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return pyStrip(s)
}

func infoLines(data *Dict, now int64) (string, string) {
	nowV := I64(now)
	cwdV := or(or(getp(data, "workspace", "current_dir"), data.Get("cwd")), "")
	home := homeDir()
	cwd, isS := cwdV.(string)
	if !isS {
		// 元のコード: cwd == home が偽になり、cwd.startswith で AttributeError
		raise("AttributeError", "'"+typeName(cwdV)+"' object has no attribute 'startswith'")
	}
	disp := cwd
	if cwd == home || strings.HasPrefix(cwd, home+"/") {
		disp = "~" + cwd[len(home):]
	}
	branch := ""
	if cwd != "" {
		if p, ok, nul := fsencode(cwd); ok && !nul && isDir(p) {
			branch = gitBranch(cwd)
		}
	}
	user := envStr("USER")
	host := hostName()
	if i := strings.IndexByte(host, '.'); i >= 0 {
		host = host[:i]
	}
	l1 := "[" + BOLD + "\x1b[30m\x1b[41m" + clean(user) + "@" + clean(host) + RESET + " " + clean(disp) + "]"
	if branch != "" {
		l1 += "[" + clean(branch) + "]"
	}
	if wt := getp(data, "workspace", "git_worktree"); truthy(wt) {
		l1 += DIM + "(wt:" + clean(wt) + ")" + RESET
	}
	l1 += " " + clean(or(getp(data, "model", "display_name"), ""))
	if eff := getp(data, "effort", "level"); truthy(eff) {
		l1 += " " + DIM + "effort:" + RESET + clean(eff)
	}
	if fm := data.Get("fast_mode"); fm == true {
		l1 += " " + YELLOW + "⚡fast" + RESET
	}
	if te := getp(data, "thinking", "enabled"); te == false {
		l1 += " " + DIM + "no-think" + RESET
	}
	if prn := getp(data, "pr", "number"); isInt(prn) && !isBool(prn) {
		stv := or(getp(data, "pr", "review_state"), "")
		pc := CYAN
		switch x := stv.(type) {
		case string:
			switch x {
			case "approved":
				pc = GREEN
			case "changes_requested":
				pc = RED
			case "draft":
				pc = DIM
			}
		case *List, *Dict:
			raise("TypeError", "unhashable type: '"+typeName(stv)+"'")
		default:
			// 数・True などは辞書のキーと一致しない（True は 1 と同じだが、キーは文字列だけ）
		}
		tail := ""
		if truthy(stv) {
			tail = " " + clean(stv)
		}
		l1 += " " + pc + "PR#" + pstr(prn) + tail + RESET
	}

	var parts []string
	if up := numv(getp(data, "context_window", "used_percentage")); up != nil {
		p := pyMax2(I(0), pyMin2(I(100), pyRound(up)))
		filled := toIndex(floordiv(add(mul(p, I(8)), I(50)), I(100)))
		seg := "ctx " + pctColor(p) + repeatStr("▓", filled) + repeatStr("░", 8-filled) + " " + pstr(p) + "%" + RESET
		if data.Get("exceeds_200k_tokens") == true {
			seg += " " + RED + ">200k" + RESET
		}
		parts = append(parts, seg)
	}
	for _, rl := range []struct {
		key, label string
		always     bool
	}{{"five_hour", "5h", true}, {"seven_day", "週", false}} {
		v := numv(getp(data, "rate_limits", rl.key, "used_percentage"))
		if v == nil {
			continue
		}
		p := pyRound(v)
		seg := tr(rl.label) + " " + pctColor(p) + pstr(p) + "%" + RESET
		ra := numv(getp(data, "rate_limits", rl.key, "resets_at"))
		if ra != nil && (rl.always || ge(p, I(50))) {
			seg += DIM + tr("(残") + fmtDur(sub(ra, nowV)) + ")" + RESET
		}
		parts = append(parts, seg)
	}
	warm := getp(data, "prompt_cache", "warm")
	if warm == true {
		expAt := numv(getp(data, "prompt_cache", "expires_at"))
		var left V
		if expAt != nil {
			left = sub(expAt, nowV)
		}
		col := GREEN
		if left != nil && lt(I(0), left) && lt(left, I(120)) {
			col = YELLOW
		}
		seg := "cache " + col + tr("温") + RESET
		if left != nil && gt(left, I(0)) {
			seg += DIM + tr("(残") + fmtDur(left) + ")" + RESET
		}
		if hr := numv(getp(data, "prompt_cache", "hit_ratio")); hr != nil {
			seg += " " + DIM + "hit" + pstr(pyRound(mul(hr, I(100)))) + "%" + RESET
		}
		parts = append(parts, seg)
	} else if warm == false {
		parts = append(parts, "cache "+CYAN+tr("冷")+RESET)
	}
	addV := or(numv(getp(data, "cost", "total_lines_added")), I(0))
	remV := or(numv(getp(data, "cost", "total_lines_removed")), I(0))
	if gt(add(addV, remV), I(0)) {
		parts = append(parts, GREEN+"+"+pstr(pyIntConv(addV))+RESET+"/"+RED+"-"+pstr(pyIntConv(remV))+RESET)
	}
	dur := or(numv(getp(data, "cost", "total_duration_ms")), I(0))
	if gt(dur, I(0)) {
		parts = append(parts, MAGENTA+fmtDur(truediv(dur, I(1000)))+RESET)
	}
	return l1, strings.Join(parts, " "+DIM+"|"+RESET+" ")
}

func hostName() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return fsdecode(h)
}

func warning(data *Dict) string {
	up := numv(getp(data, "context_window", "used_percentage"))
	r5 := numv(getp(data, "rate_limits", "five_hour", "used_percentage"))
	r7 := numv(getp(data, "rate_limits", "seven_day", "used_percentage"))
	if r5 != nil && ge(r5, I(90)) {
		return RED + "「5時間枠が尽きそうだ！」" + RESET
	}
	if up != nil && ge(up, I(80)) {
		return YELLOW + "「荷物が重い…そろそろ /compact か」" + RESET
	}
	if r7 != nil && ge(r7, I(80)) {
		return YELLOW + "「今週の体力が残りわずか…」" + RESET
	}
	if r5 != nil && ge(r5, I(80)) {
		return YELLOW + "「5時間枠に気をつけよう」" + RESET
	}
	return ""
}

// statPath は os.stat(tp).st_mtime。OSError は ok=false、パスに NUL・変換できない文字があれば ValueError。
func statMtimePath(tp string) (float64, bool) {
	p, ok, nul := fsencode(tp)
	if nul {
		raise("ValueError", "embedded null byte")
	}
	if !ok {
		raise("UnicodeError", "'utf-8' codec can't encode character: surrogates not allowed")
	}
	m, err := statMtime(p)
	if err != nil {
		return 0, false
	}
	return m, true
}

// statMtime は os.stat(p).st_mtime（秒 + ナノ秒 * 1e-9）。
func statMtime(p string) (float64, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return 0, err
	}
	mt := fi.ModTime()
	return float64(float64(mt.Unix()) + float64(float64(mt.Nanosecond())*1e-9)), nil
}

func isWorking(data *Dict, now int64, rec *Dict) bool {
	nowV := I64(now)
	forced := envStr("HERO_WORKING")
	if forced == "0" || forced == "1" {
		return forced == "1"
	}
	if rec != nil {
		if !truthy(rec.Get("busy")) || ge(sub(nowV, rec.Index("t")), I(BUSY_STALE)) {
			return false
		}
		last := rec.Index("t")
		if tp, ok := data.Get("transcript_path").(string); ok && tp != "" {
			if m, ok := statMtimePath(tp); ok {
				last = pyMax2(last, m)
			}
		}
		return lt(sub(nowV, last), I(IDLE_FALLBACK))
	}
	if tp, ok := data.Get("transcript_path").(string); ok && tp != "" {
		m, ok := statMtimePath(tp)
		if !ok {
			return false
		}
		return lt(sub(nowV, m), I(WORK_SECS))
	}
	return false
}

// ---------------------------------------------------------------- 冒険の書
func bookMain() string {
	st := readState(pjoin(STATE_DIR, "state.json"))
	adv := advOf(st)
	var now V = pyTimeNow()
	st.Set("adv", adv)
	xp := heroXP(st)
	lv, into, need := levelOf(xp)
	Y, C, G, D, R := "\x1b[1;33m", "\x1b[1;36m", "\x1b[32m", "\x1b[2m", RESET
	out := []string{Y + "━━━━━━━━━━━━ 冒険の書 ━━━━━━━━━━━━" + R,
		heroLine(st, adv, lv), "Lv" + itoa(lv) + "  経験値 " + pstr(xp) + "（次のレベルまで " + pstr(sub(I(need), into)) + "）",
		"ゴールド " + pstr(adv.Get("gold")) + "（これまでに稼いだ " + pstr(adv.Get("earned")) + "）"}
	nxt := add(adv.Get("sword"), I(1))
	line := "剣: " + SWORDS[toIndex(adv.Get("sword"))].Name
	if lt(nxt, I(len(SWORDS))) {
		sw := SWORDS[toIndex(nxt)]
		line += "  " + D + "次は " + sw.Name + "（" + itoa(sw.Price) + "ゴールド）" + R
	} else {
		line += "  （最強の剣！）"
	}
	out = append(out, line)
	out = append(out, gearLine(adv))
	names := map[string]string{"puppy": "こいぬ", "cat": "ねこ", "slime": pstr(adv.Get("slime")), "owl": "ふくろう", "drake": "ちびドラゴン", "fairy": "ようせい"}
	var party, hint []string
	for _, w := range partyOf(adv) {
		party = append(party, names[w]+" きずなLv"+itoa(bondLv(adv, w)))
	}
	if !truthy(adv.Get("companion")) {
		hint = append(hint, "こいぬに会った "+pstr(adv.Get("puppy"))+"/"+itoa(PUPPY_JOIN)+" 回")
	}
	if !truthy(adv.Get("cat_joined")) {
		hint = append(hint, "ねこに会った "+pstr(adv.Get("cat"))+"/"+itoa(CAT_JOIN)+" 回")
	}
	line = "仲間: "
	if len(party) > 0 {
		line += strings.Join(party, "・")
	} else {
		line += "まだいない"
	}
	if len(hint) > 0 {
		line += "  " + D + "（" + strings.Join(hint, "、") + "）" + R
	}
	out = append(out, line)
	out = append(out, questLine(adv, now))
	out = append(out, "冒険の連続日数: "+itoa(streak(adv, now))+" 日")
	out = append(out, "")
	steps := journey(adv)
	ri, lap := regionOf(steps)
	var nxtR V
	if ri+1 < len(REGIONS) {
		nxtR = sub(I(REGIONS[ri+1].At), mod(steps, I(LAP)))
	} else {
		nxtR = sub(I(LAP), mod(steps, I(LAP)))
	}
	out = append(out, C+"旅の記録"+R+"  "+pstr(add(lap, I(1)))+" 周目  第"+itoa(ri+1)+"章 "+REGIONS[ri].Name+
		"  "+D+"（次の地方まで あと約 "+pstr(floordiv(mul(pyMax2(I(1), nxtR), I(CYCLE)), I(60)))+" 分の作業）"+R)
	out = append(out, "  "+REGIONS[ri].Chapter)
	out = append(out, questBook(adv, ri, C, G, D, R)...)
	read := pySet(advL(adv, "lore").a)
	cnt := 0
	for _, l := range LORE {
		if read[hashKey(itoa(l.I)+"-"+itoa(l.J))] {
			cnt++
		}
	}
	out = append(out, C+"石碑の言い伝え "+itoa(cnt)+"/"+itoa(len(LORE))+R)
	for _, l := range LORE {
		if read[hashKey(itoa(l.I)+"-"+itoa(l.J))] {
			out = append(out, "  "+G+REGIONS[l.I].Name+R+" "+l.Text)
		}
	}
	out = append(out, reportBook(adv, C, D, R)...)
	out = append(out, dungeonBook(adv, C, D, R)...)
	out = append(out, "")
	var got []string
	for _, n := range TITLE_NAMES {
		if inList(n, advL(adv, "titles")) {
			got = append(got, n)
		}
	}
	out = append(out, C+"称号 "+itoa(len(got))+"/"+itoa(len(TITLE_NAMES))+R)
	var tl []string
	for _, n := range got {
		tl = append(tl, "『"+n+"』")
	}
	line = "  " + strings.Join(tl, "  ")
	if len(got) < len(TITLE_NAMES) {
		line += "  " + D + "？？？ ×" + itoa(len(TITLE_NAMES)-len(got)) + R
	}
	out = append(out, line)
	zg, zt := zukan(adv)
	out = append(out, C+"図鑑 "+itoa(zg)+"/"+itoa(zt)+R)
	want, _, _ := zukanWant()
	var mons []string
	for k := range want {
		mons = append(mons, k)
	}
	sortStrings(mons)
	var fishN, findN []string
	for _, c := range CATCHES {
		fishN = append(fishN, c.Name)
	}
	findSet := map[string]bool{}
	for _, f := range DIG_FINDS {
		findN = append(findN, f.Name)
		findSet[f.Name] = true
	}
	for _, sec := range []struct {
		title string
		names []string
		book  *Dict
	}{{"モンスター", mons, advD(adv, "kills")}, {"魚", fishN, advD(adv, "fish")}, {"掘り出し物", findN, advD(adv, "items")}} {
		var cells []string
		for _, n := range sec.names {
			if sec.book.Has(n) {
				cells = append(cells, n+"×"+pstr(sec.book.Get(n)))
			} else {
				cells = append(cells, D+"？？？"+R)
			}
		}
		out = append(out, "  "+G+sec.title+R+": "+strings.Join(cells, "  "))
	}
	items := advD(adv, "items")
	var others []string
	for _, k := range items.keys {
		if !findSet[k] && gi(items, k) > 0 {
			others = append(others, k)
		}
	}
	if len(others) > 0 {
		sortStrings(others)
		var cs []string
		for _, k := range others {
			cs = append(cs, k+"×"+pstr(items.Get(k)))
		}
		out = append(out, "持ち物: "+strings.Join(cs, "  "))
	}
	if dishes := advD(adv, "dishes"); dishes.Len() > 0 {
		ks := append([]string(nil), dishes.keys...)
		sortStrings(ks)
		var cs []string
		for _, k := range ks {
			cs = append(cs, k+"×"+pstr(dishes.Get(k)))
		}
		out = append(out, "作った料理: "+strings.Join(cs, "  "))
	}
	out = append(out, "覚えた小技: "+itoa(len(advL(adv, "tips").a))+"/"+itoa(len(TIPS))+"  願いごと: "+pstr(adv.Get("wishes"))+" 回  雨宿り: "+pstr(adv.Get("rains"))+" 回")
	return strings.Join(out, "\n") + "\n"
}
