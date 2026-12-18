package main

import (
	"fmt"
	"testing"
)

const testSID = "11111111-2222-3333-4444-555555555555"

// feed は、会話 sid の累計（変更行数・考えた時間）を 1 回届けて、記録後の経験値を返す。
func feed(t *testing.T, sid string, lines, apiMS, now int) int64 {
	t.Helper()
	data := jsonLoads(fmt.Sprintf(
		`{"session_id":%q,"cost":{"total_lines_added":%d,"total_lines_removed":0,"total_api_duration_ms":%d}}`,
		sid, lines, apiMS)).(*Dict)
	updateXP(data, I(now))
	xp, ok := xpOf(readState(pjoin(STATE_DIR, "state.json"))).(int64)
	if !ok {
		t.Fatal("経験値が整数ではない")
	}
	return xp
}

func useTempState(t *testing.T) {
	t.Helper()
	old := STATE_DIR
	STATE_DIR = t.TempDir()
	t.Cleanup(func() { STATE_DIR = old })
}

func wantXP(t *testing.T, got, want int64) {
	t.Helper()
	if got != want {
		t.Fatalf("経験値 = %d, 期待 = %d", got, want)
	}
}

// 同じ会話を 2 つの窓で開き、違う累計が毎秒交互に届いても、経験値は増え続けない。
func TestUpdateXPTwoWindowsSameSession(t *testing.T) {
	useTempState(t)
	now := 1797622000
	feed(t, testSID, 10, 80345, now)
	want := feed(t, testSID, 30, 134472, now) // 20 行 + (22-13)
	wantXP(t, want, 29)
	for i := 1; i <= 7300; i += 73 { // 1 時間ごとの書き直しもまたぐ
		wantXP(t, feed(t, testSID, 10, 80345, now+i), want)
		wantXP(t, feed(t, testSID, 30, 134472, now+i), want)
	}
	// 進んだほうの窓で作業すれば、増えた分だけ入る
	wantXP(t, feed(t, testSID, 31, 140472, now+8000), want+2)
}

// 行数と時間の片方だけが進んだ窓があっても、それぞれの最大値で数える。
func TestUpdateXPTracksEachMaximum(t *testing.T) {
	useTempState(t)
	feed(t, testSID, 0, 60000, 100)
	wantXP(t, feed(t, testSID, 5, 30000, 101), 5)
	wantXP(t, feed(t, testSID, 0, 66000, 102), 6)
	wantXP(t, feed(t, testSID, 5, 30000, 103), 6)
}

// 1 つの窓での加算と、別の会話（/clear の後など）の起点は、これまでどおり。
func TestUpdateXPSingleWindowAndNewSession(t *testing.T) {
	useTempState(t)
	wantXP(t, feed(t, testSID, 100, 600000, 100), 0) // 初めて見た会話は起点にするだけ
	wantXP(t, feed(t, testSID, 103, 612000, 101), 5)
	other := "99999999-2222-3333-4444-555555555555"
	wantXP(t, feed(t, other, 0, 0, 102), 5)
	wantXP(t, feed(t, other, 2, 6000, 103), 8)
}
