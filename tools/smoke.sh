#!/usr/bin/env bash
# 実行ファイルが実際に動くかを、一時フォルダの記録だけを使って確かめる。
# 使い方: tools/smoke.sh <実行ファイル>
set -euo pipefail

die() { echo "NG: $*" >&2; exit 1; }

[ $# -eq 1 ] || die "使い方: $0 <実行ファイル>"
bin=$1
chmod +x "$bin"
case "$bin" in */*) ;; *) bin=./$bin ;; esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export HERO_STATE_DIR="$tmp/state" COLUMNS=120

"$bin" version

# 描画: octant は草原 4 行、指定なしは 8 行。どちらも後ろに情報の行が付く
input='{"session_id":"smoke","cwd":"/","model":{"display_name":"Test"},"context_window":{"used_percentage":12}}'
lines=$(echo "$input" | HERO_MODE=octant HERO_WORKING=1 "$bin" | wc -l | tr -d ' ')
[ "$lines" = 6 ] || die "octant の行数が $lines（期待 6）"
lines=$(echo "$input" | HERO_WORKING=1 "$bin" | wc -l | tr -d ' ')
[ "$lines" = 10 ] || die "通常の行数が $lines（期待 10）"

# hook: 何も出力せず、イベントを記録する
out=$(echo '{"hook_event_name":"Stop","session_id":"smoke"}' | "$bin" hook)
[ -z "$out" ] || die "hook が出力した: $out"
grep -q '"ev": "stop"' "$tmp/state/events/smoke.json" || die "hook の記録が無い"

# 同じ会話を開いた 2 つの窓から、違う累計が交互に届いても経験値が増え続けない
for i in 1 2 3 4 5; do
  for api in 60000 120000; do
    echo "{\"session_id\":\"two\",\"cost\":{\"total_api_duration_ms\":$api}}" |
      HERO_NOW=$((1797622000 + i)) "$bin" > /dev/null
  done
done
grep -q '"xp": 10,' "$tmp/state/state.json" || die "経験値がおかしい: $(cat "$tmp/state/state.json")"

"$bin" book > /dev/null

# 英語版
case "$(HERO_LANG=en "$bin" book)" in *"Adventure Log"*) ;; *) false ;; esac || die "英語の冒険の書が出ない"
esc=$(printf '\033')
text=$(echo "$input" | HERO_LANG=en HERO_MODE=octant HERO_WORKING=0 "$bin" | sed "s/$esc\[[0-9;]*m//g")
case "$text" in *"Knight HP"*) ;; *) false ;; esac || die "英語の草原が出ない"
echo "OK"
