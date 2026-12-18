package main

// time.localtime() の写し。Go の time.Local は TZ=JST-9 のような POSIX 形式の値を読めず UTC にしてしまうので、
// libc と同じ順（TZ が無ければ /etc/localtime、ファイル名として読めればそれ、読めなければ POSIX 形式の規則）で決める。

import (
	"os"
	"strings"
	"time"
)

type posixRule struct {
	kind    byte // 'J'（1..365、2/29 を数えない）・'D'（0..365）・'M'（月.週.曜日）
	n       int  // J・D の日
	m, w, d int
	secs    int // その日の何秒に切り替わるか（その時点の地方時）
}

type posixTZ struct {
	stdName, dstName string
	stdOff, dstOff   int // UTC からの差（東が正、秒）
	hasDST           bool
	start, end       posixRule
}

var (
	tzLoc   *time.Location
	tzPosix *posixTZ
)

func setupLocalTime() {
	tz, ok := os.LookupEnv("TZ")
	if !ok {
		tzLoc = time.Local
		return
	}
	if tz == "" {
		tzLoc = time.UTC
		return
	}
	name := tz
	colon := strings.HasPrefix(name, ":")
	if colon {
		name = name[1:]
	}
	if strings.HasPrefix(name, "/") {
		if b, err := os.ReadFile(name); err == nil {
			if l, err := time.LoadLocationFromTZData(name, b); err == nil {
				tzLoc = l
				return
			}
		}
	} else if name != "" {
		if l, err := time.LoadLocation(name); err == nil {
			tzLoc = l
			return
		}
	}
	if !colon {
		if p, ok := parsePosixTZ(tz); ok {
			tzPosix = p
			return
		}
	}
	tzLoc = time.UTC
}

func parseTZName(s string) (string, string, bool) {
	if strings.HasPrefix(s, "<") {
		i := strings.IndexByte(s, '>')
		if i < 4 {
			return "", s, false
		}
		return s[1:i], s[i+1:], true
	}
	i := 0
	for i < len(s) && (s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
		i++
	}
	if i < 3 {
		return "", s, false
	}
	return s[:i], s[i:], true
}

// parseHMS は [+-]hh[:mm[:ss]] を秒にする。
func parseHMS(s string, maxH int) (int, string, bool) {
	sign := 1
	if s != "" && (s[0] == '+' || s[0] == '-') {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	num := func() (int, bool) {
		j := 0
		v := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' && j < 3 {
			v = v*10 + int(s[j]-'0')
			j++
		}
		if j == 0 {
			return 0, false
		}
		s = s[j:]
		return v, true
	}
	h, ok := num()
	if !ok || h > maxH {
		return 0, s, false
	}
	secs := h * 3600
	if strings.HasPrefix(s, ":") {
		s = s[1:]
		m, ok := num()
		if !ok || m > 59 {
			return 0, s, false
		}
		secs += m * 60
		if strings.HasPrefix(s, ":") {
			s = s[1:]
			x, ok := num()
			if !ok || x > 59 {
				return 0, s, false
			}
			secs += x
		}
	}
	return sign * secs, s, true
}

func parseRule(s string) (posixRule, string, bool) {
	var r posixRule
	r.secs = 7200
	readInt := func() (int, bool) {
		j, v := 0, 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			v = v*10 + int(s[j]-'0')
			j++
		}
		if j == 0 {
			return 0, false
		}
		s = s[j:]
		return v, true
	}
	switch {
	case strings.HasPrefix(s, "J"):
		s = s[1:]
		n, ok := readInt()
		if !ok || n < 1 || n > 365 {
			return r, s, false
		}
		r.kind, r.n = 'J', n
	case strings.HasPrefix(s, "M"):
		s = s[1:]
		m, ok := readInt()
		if !ok || m < 1 || m > 12 || !strings.HasPrefix(s, ".") {
			return r, s, false
		}
		s = s[1:]
		w, ok := readInt()
		if !ok || w < 1 || w > 5 || !strings.HasPrefix(s, ".") {
			return r, s, false
		}
		s = s[1:]
		d, ok := readInt()
		if !ok || d > 6 {
			return r, s, false
		}
		r.kind, r.m, r.w, r.d = 'M', m, w, d
	default:
		n, ok := readInt()
		if !ok || n > 365 {
			return r, s, false
		}
		r.kind, r.n = 'D', n
	}
	if strings.HasPrefix(s, "/") {
		v, rest, ok := parseHMS(s[1:], 167)
		if !ok {
			return r, s, false
		}
		r.secs, s = v, rest
	}
	return r, s, true
}

func parsePosixTZ(s string) (*posixTZ, bool) {
	p := &posixTZ{}
	var ok bool
	if p.stdName, s, ok = parseTZName(s); !ok {
		return nil, false
	}
	off, rest, ok := parseHMS(s, 24)
	if !ok {
		return nil, false
	}
	p.stdOff, s = -off, rest
	if s == "" {
		return p, true
	}
	if p.dstName, s, ok = parseTZName(s); !ok {
		return nil, false
	}
	p.hasDST = true
	p.dstOff = p.stdOff + 3600
	if s != "" && s[0] != ',' {
		off, rest, ok := parseHMS(s, 24)
		if !ok {
			return nil, false
		}
		p.dstOff, s = -off, rest
	}
	if s == "" {
		s = ",M3.2.0,M11.1.0"
	}
	if s[0] != ',' {
		return nil, false
	}
	if p.start, s, ok = parseRule(s[1:]); !ok || !strings.HasPrefix(s, ",") {
		return nil, false
	}
	if p.end, s, ok = parseRule(s[1:]); !ok || s != "" {
		return nil, false
	}
	return p, true
}

func isLeap(y int) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

// ruleTime は year 年の切り替えの時刻（UTC の秒）。off はその時点まで使っていた UTC との差。
func ruleTime(r posixRule, year int, off int) int64 {
	jan1 := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	var day int
	switch r.kind {
	case 'J':
		day = r.n - 1
		if isLeap(year) && r.n >= 60 {
			day++
		}
	case 'D':
		day = r.n
	case 'M':
		first := time.Date(year, time.Month(r.m), 1, 0, 0, 0, 0, time.UTC)
		wd := int(first.Weekday())
		dd := (r.d - wd + 7) % 7
		dd += (r.w - 1) * 7
		dim := time.Date(year, time.Month(r.m)+1, 0, 0, 0, 0, 0, time.UTC).Day()
		for dd >= dim {
			dd -= 7
		}
		day = first.YearDay() - 1 + dd
	}
	return jan1 + int64(day)*86400 + int64(r.secs) - int64(off)
}

// pyLocaltime は time.localtime(sec)。
func pyLocaltime(sec int64) time.Time {
	if tzPosix == nil {
		return time.Unix(sec, 0).In(tzLoc)
	}
	p := tzPosix
	off, name := p.stdOff, p.stdName
	if p.hasDST {
		year := time.Unix(sec, 0).UTC().Year()
		st := ruleTime(p.start, year, p.stdOff)
		en := ruleTime(p.end, year, p.dstOff)
		var dst bool
		if st < en {
			dst = sec >= st && sec < en
		} else {
			dst = sec < en || sec >= st
		}
		if dst {
			off, name = p.dstOff, p.dstName
		}
	}
	return time.Unix(sec, 0).In(time.FixedZone(name, off))
}

// pyWday は tm_wday（月曜が 0）。
func pyWday(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }
