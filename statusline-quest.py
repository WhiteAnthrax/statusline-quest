#!/usr/bin/env python3
"""statusline-quest: Claude Code のステータスラインで、ドット絵の騎士が草原を冒険する。

表示（上から）:
  草原       HERO_MODE=octant なら 4 行（1 文字に 2×4 ドット）、既定は 8 行（▀ で 1 文字に 1×2 ドット）。
             吹き出しとゴールド・レベルは草原の 1 行目に重ねる
  情報 1 行  [user@host dir][branch] モデル effort 等
  情報 2 行  文脈 | 5h 枠 | 週の枠 | キャッシュ | 変更行 | 経過時間

動き: 作業中は 30 秒周期で「歩く → 出来事（EPISODES の表から重み付きで 1 つ）」。暇なときは焚き火のそばで眠る。
      周期の中身は「時刻＋セッション ID」から決める（1 秒ごとの起動が抜けても破綻しない）。
      冒険の記録（ゴールド・図鑑・称号・仲間）は ~/.claude/statusline-quest/state.json に保存する。

使い方（詳しくは README）:
  statusLine.command に `HERO_MODE=octant python3 -I ~/.claude/statusline-quest.py`
  hook（UserPromptSubmit / PostToolUse / PostToolUseFailure / Notification / Stop / StopFailure）に
  `python3 -I ~/.claude/statusline-quest.py hook`
  冒険の書: `python3 ~/.claude/statusline-quest.py book`
試験用の環境変数:
  HERO_NOW=<epoch 秒>   時刻を固定する
  HERO_WORKING=0|1      作業中かどうかを固定する
  HERO_EPISODE=<名前>   出来事を固定する
  HERO_THEME=day|evening|night  景色を固定する
  HERO_STATE_DIR=<dir>  記録の保存先を替える
  STATUSLINE_NO_HERO=1  草原を出さない
"""
import fcntl
import json
import re
import os
import random
import subprocess
import sys
import time
import unicodedata
import zlib

WORK_SECS = 45
CYCLE = 30
FIELD_H = 16  # ドット

# ---------------------------------------------------------------- 色（xterm 256 色）
PAL = {
    "k": 16,   # 縁取り・瞳（黒）
    "H": 160,  # 帽子（赤）
    "h": 88,   # 帽子のつば（暗い赤）
    "S": 223,  # 肌
    "B": 26,   # 鎧（青）
    "b": 18,   # 服の影
    "A": 75,   # 鎧・盾の明るい面
    "K": 220,  # 金
    "L": 94,   # 茶（靴・宝箱・薪）
    "l": 58,   # 暗い茶
    "G": 252,  # 刃（銀）
    "W": 231,  # 白
    "J": 208,  # ぷるぷる（橙）
    "j": 166,  # ぷるぷるの影
    "P": 98,   # こうもり（紫）
    "R": 196,  # 赤（こうもりの目・火）
    "Y": 226,  # 黄（火・光）
    "O": 208,  # 橙（火）
    "M": 219,  # ちょうちょ（桃）
    "U": 39,   # 池の水
    "V": 35,   # 魔法使いのローブ（緑）
    "F": 250,  # 魚（釣れた魚ごとに色を替える）
    "T": 28,   # もみの木（濃い緑）
    "E": 245,  # 石（灰）
    "D": 91,   # バグの魔物（濃い紫）
    "C": 215,  # ねこ（茶とら）
}
GRASS = 71      # 草原の地色
GRASS_D = 65    # 草のかげ
PATH = 180      # 道
PATH_D = 137    # 道の小石
PATH_TOP = 12   # 道が始まる段（ドット）
# 時間帯の景色。（草, 草のかげ, 道, 小石, 文字の色）。HERO_THEME=day|evening|night で固定できる（試験用）
THEMES = {"day": (GRASS, GRASS_D, PATH, PATH_D, 16),
          "evening": (143, 137, PATH, PATH_D, 16),
          "night": (22, 28, 58, 94, 231)}
THEME = ["day", 0, 0]  # 描く前に scene が（景色の名前, 時刻, 地方の番号）を入れる

# ---- コードの大陸の地方。作業した周期の数（journey）で順に進み、最後まで行くと次の周へ
# （名前, 着く周期, 昼の色（草, 草のかげ, 道, 小石）, 夜の色, 出やすい敵, 章の文, 独り言, 石碑の言い伝え）
REGIONS = [
    ("はじまりの草原", 0, None, None, None,
     "王都をたった騎士は、大陸をむしばむ『バグの王』のうわさを追って旅に出た。",
     ["王都が もう あんなに小さい", "はじまりの草原は 風がやさしい", "まずは ぷるぷるで 腕ならしだ",
      "旅の しおりを 書いておこう"],
     ["『はじめに 仕様あり。仕様は 人と共にあった』", "『小さく ためし、小さく なおせ』",
      "『名前は 体をあらわす。よく 名づけよ』"]),
    ("ささやきの森", 240, (29, 22, 137, 94), (23, 22, 94, 58), "きのこ",
     "木々が古い呪文（レガシーコード）をささやく森。だれも書いた者を知らない呪文が、今も動いている。",
     ["木が なにか ささやいている…", "この呪文、だれが書いたんだ…", "森の奥で コメントが光っている",
      "道に まよわないように 目印を…", "きのこが こっちを見ている"],
     ["『動いているものに 手を ふれるな…ただし テストがあれば 別』", "『この呪文を 書いた者は もういない』",
      "『読めぬ呪文は、読める呪文に 書き直せ』"]),
    ("こはくの砂丘", 720, (222, 179, 137, 94), (100, 58, 94, 52), "へび",
     "砂にうもれた古い神殿。かつての勇者たちが残したテストが、今も砂の下で答えを待っている。",
     ["のどが かわいた…", "砂の下に 何か うまっている", "しんきろう…いや、ビルドの光か",
      "足あとが すぐ消えてしまう", "神殿の 柱が 見えてきた"],
     ["『赤から 緑へ。それが 勇者の道』", "『テストなき 変更は 砂の城』", "『落ちたテストは、うそをつかない』"]),
    ("しろがね雪原", 1440, (153, 110, 145, 103), (61, 60, 59, 95), "おばけ",
     "すべてが凍りついた大地。ここでは、だれも書きかえない変数が、時を止めて眠っている。",
     ["はく息が しろい", "雪に 足あとを のこしていこう", "こおりの下で 何かが 動いた",
      "たき火が こいしい…", "しずかだ…ログも 出ていない"],
     ["『変わらぬものは、こおらせておけ』", "『こおった値は、だれにも こわせない』",
      "『とける前に、写しを とっておけ』"]),
    ("ほのおの山道", 2400, (130, 94, 180, 137), (52, 88, 94, 58), "こうもり",
     "火を吹く山。ちびドラゴンたちのすみかで、ここをこえた者だけがバグの王の城を見るという。",
     ["あつい…鎧が やけそうだ", "どこかで ドラゴンが ないている", "岩が ごろごろ 落ちてくる",
      "ここを こえれば 城が見えるはず", "溶岩に 本番環境を 落とさないように…"],
     ["『火の中で こそ、手順書が 光る』", "『本番に ふれる前に、ためしの山で ためせ』",
      "『もどれる道を 先に つくれ』"]),
    ("星ふる丘", 3600, (97, 61, 146, 103), (54, 53, 60, 59), "おばけ",
     "バグの王の城を見おろす丘。流れ星が、旅人の願いをとどけてくれるという。",
     ["城が 見える…あれが バグの王の…", "星が ちかい", "ここまで 来たんだな",
      "みんな、もう少しだ", "流れ星に 願いを…"],
     ["『バグの王は ほろびぬ。ただ ねむるだけ』", "『王を ねむらせるのは、ひとつひとつの 小さな修正』",
      "『旅を 終えた者は、また はじまりの草原へ』"]),
]
LAP = 4800  # 1 周の周期の数（約 40 時間ぶんの作業）
LORE = [(i, j, r[7][j]) for i, r in enumerate(REGIONS) for j in range(len(r[7]))]


def region_of(steps):
    """作業した周期の数 → （地方の番号, 周の数（0 から））。HERO_REGION=<番号> で固定できる（試験用）。"""
    fixed = os.environ.get("HERO_REGION")
    if fixed and fixed.isdigit() and int(fixed) < len(REGIONS):
        return int(fixed), 0
    lap, r = divmod(max(0, steps), LAP)
    idx = max(i for i, reg in enumerate(REGIONS) if r >= reg[1])
    return idx, lap


def region_palette(theme, idx):
    """景色の名前と地方 → （草, 草のかげ, 道, 小石, 文字の色）。"""
    base = THEMES[theme]
    reg = REGIONS[idx] if 0 <= idx < len(REGIONS) else REGIONS[0]
    if reg[2] is None:
        return base
    if theme == "night":
        return (*reg[3], base[4])
    return (*reg[2], base[4])


def theme_of(now):
    th = os.environ.get("HERO_THEME")
    if th in THEMES:
        return th
    h = time.localtime(now).tm_hour
    return "day" if 6 <= h < 16 else ("evening" if h < 19 else "night")

# ---------------------------------------------------------------- ドット絵（16×16、右向き）
# 足は胴体（列 4〜11）の中心の真下にそろえる。歩きの 2 コマで足の位置だけを変える。
# 青い鎧の騎士（オリジナル）。オクタント（2×4 ドットの升、騎士は x=2 から）に合わせて、
# どの升も背景を含めて 2 色以内になるよう描く（tools/clash.py で 0 を確かめる）。
# 背景が草色なので黒い縁取りは使わない（縁取りが 3 色目になって潰れの元だった）。
_HERO_TOP = [
    "......RR........",
    "......RR........",
    "....BBBBBB......",
    "...BBBBBBBB.....",
    "...BABBSSS......",
    "...BBBSSSkSS....",
    "...BBBSSSSS.....",
    "...BBBSSSS......",
    ".KKKBBBBBB......",
    "KKAABBBBBBSSGGGG",
    "KKAAKKKKKKS.....",
    ".KKKBBBBBB......",
]
HERO_WALK = [
    _HERO_TOP + [
        "....BBBBBB......",
        "....BB..BB......",
        "....LL..LL......",
        "....LL..LL......",
    ],
    _HERO_TOP + [
        "....BBBBBB......",
        "......BB........",
        "......LL........",
        "......LL........",
    ],
]
HERO_ATTACK = [
    "......RR....G...",
    "......RR....G...",
    "....BBBBBB..G...",
    "...BBBBBBBB.G...",
    "...BABBSSS..G...",
    "...BBBSSSkSSG...",
    "...BBBSSSSS.G...",
    "...BBBSSSS..G...",
    ".KKKBBBBBB..S...",
    "KKAABBBBBBSSS...",
    "KKAAKKKKKKS.....",
    ".KKKBBBBBB......",
    "....BBBBBB......",
    "....BB..BB......",
    "....LL..LL......",
    "....LL..LL......",
]
HERO_SLEEP = [
    "................",
    "................",
    "................",
    "................",
    "......RR........",
    "......RR........",
    "....BBBBBB......",
    "....BBBBBB......",
    "...BSSSSSSS.....",
    "...BSSSSkSS.....",
    "...BSSSSSS......",
    "...BSSSSSS......",
    "..BBBBBBBB......",
    "..BBKKKKBB......",
    "..BBBBBBLLLL....",
    "..BBBBBBLLLL....",
]
# 焚き火（縁取りなし、升に合わせる）
CAMPFIRE = [
    "................",
    "................",
    "................",
    "................",
    "................",
    ".......YY.......",
    "......YYYY......",
    "......YYYY......",
    ".....OOOOOO.....",
    "....OOOOOOOO....",
    "....OORRRROO....",
    "....OORRRROO....",
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "................",
    "................",
]
BLANK = ["................"] * 16
# ぷるぷる（縁取りなし、升に合わせる。2 コマ目は少しつぶれる）
_JELLY = BLANK[:6] + [
    "......JJJJ......",
    "....JJJJJJJJ....",
    "...JJJJJJJJJJ...",
    "..JJJJJJJJJJJJ..",
    "..JJkkJJJJkkJJ..",
    "..JJkkJJJJkkJJ..",
    "..JJJJJJJJJJJJ..",
    "..JJJJJJJJJJJJ..",
    "..JJJJJJJJJJJJ..",
    "....jjjjjjjj....",
]
_JELLY_2 = BLANK[:7] + [
    "......JJJJ......",
    "..JJJJJJJJJJJJ..",
    "..JJJJJJJJJJJJ..",
    "..JJkkJJJJkkJJ..",
    "..JJkkJJJJkkJJ..",
] + _JELLY[12:]
# こうもり（縁取りなし、升に合わせる。目は体の升の中だけに置く）
_BAT_UP = BLANK[:4] + [
    "PP............PP",
    "PPPP........PPPP",
    "PPPPPP.PP.PPPPPP",
    "PPPPPPPPPPPPPPPP",
    "..PPPPPPPPPPPP..",
    "......RPPR......",
    "......PPPP......",
    "......PPPP......",
] + BLANK[:4]
_BAT_DOWN = BLANK[:6] + [
    "......PPPP......",
    "......PPPP......",
    "PPPPPPPPPPPPPPPP",
    "PPPPPPRPPRPPPPPP",
    "PPPP..PPPP..PPPP",
    "PP....PPPP....PP",
] + BLANK[:4]
# おばけ（縁取りなし、升に合わせる。2 コマ目はすその揺れが変わる）
_GHOST = BLANK[:4] + [
    "......WWWW......",
    "....WWWWWWWW....",
    "...WWWWWWWWWW...",
    "..WWWWWWWWWWWW..",
    "..WWkkWWWWkkWW..",
    "..WWkkWWWWkkWW..",
    "..WWWWWkkWWWWW..",
    "..WWWWWWWWWWWW..",
    "..WWWWWWWWWWWW..",
    "..WWWWWWWWWWWW..",
    "..WW..WWWW..WW..",
    "..W....WW....W..",
]
_GHOST_2 = _GHOST[:14] + [
    "...WWW.WW.WWW...",
    "....W..WW..W....",
]
ENEMIES = {
    "ぷるぷる": [_JELLY, _JELLY_2],
    "こうもり": [_BAT_UP, _BAT_DOWN],
    "おばけ": [_GHOST, _GHOST_2],
}
# 宝箱（縁取りなし、升に合わせる）
_CHEST_BASE = [
    "..LLLLLKKLLLLL..",
    "..LLLLLKKLLLLL..",
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
]
CHEST_CLOSED = BLANK[:8] + [
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "..KKKKKKKKKKKK..",
] + _CHEST_BASE
CHEST_OPEN = BLANK[:4] + [
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "...Y..Y..Y..Y...",
    "..YYYYYYYYYYYY..",
    "..YYYYYYYYYYYY..",
    "..YYYYYYYYYYYY..",
] + _CHEST_BASE
POOF = BLANK[:4] + [
    "...Y.......Y....",
    "....Y.....Y.....",
    "................",
    ".......WW.......",
    "..YY..WWWW..YY..",
    ".......WW.......",
    "................",
    "....Y.....Y.....",
    "...Y.......Y....",
] + BLANK[:3]
# ---- ここから下の絵は、縁取りなしで升（横 2 × 縦 4、偶数の x に置く）に合わせて描く
_MUSHROOM = [
    "................",
    "................",
    "................",
    "................",
    "......RRRR......",
    "....RRRRRRRR....",
    "...RRRRRRRRRR...",
    "..RRRRWWRRRRRR..",
    "..RRWWRRRRWWRR..",
    "..RRWWRRRRWWRR..",
    "..RRRRRRRRRRRR..",
    "...RRRRRRRRRR...",
    "....WWWWWWWW....",
    "....WWkWWkWW....",
    "....WWkWWkWW....",
    "....WWWWWWWW....",
]
_MUSHROOM_BLINK = _MUSHROOM[:13] + ["....WWWWWWWW...."] + _MUSHROOM[14:]
_SNAKE = [
    "................",
    "................",
    "................",
    "................",
    "................",
    "................",
    "................",
    "................",
    "..........PPPP..",
    "..........PPkP..",
    "..........PPPPRR",
    "..........PPPP..",
    "..PPPPPPPPPPPP..",
    "..PPPPPPPPPPPP..",
    "..PPPPPPPPPPPP..",
    "....PPPPPPPP....",
]
_SNAKE_2 = _SNAKE[:10] + ["..........PPPP.."] + _SNAKE[11:]
ENEMIES["きのこ"] = [_MUSHROOM, _MUSHROOM_BLINK]
ENEMIES["へび"] = [_SNAKE, _SNAKE_2]
GOLD_PAL = {"J": 220, "j": 178}

POND = BLANK[:8] + [
    "......UUUU......",
    "....UUUUUUUU....",
    "..UUUUUUUUUUUU..",
    "..UUUUUUUUUUUU..",
    "..UUUUUUUUUUUU..",
    "..UUUUUUUUUUUU..",
    "....UUUUUUUU....",
    "......UUUU......",
]
BOBBER_UP = BLANK[:10] + ["........RR......"] * 2 + BLANK[:4]
BOBBER_DOWN = BLANK[:12] + ["........RR......"] * 2 + BLANK[:2]
FISH = BLANK[:4] + [
    ".....FFFF..F....",
    "....FFFFFFFF....",
    "....FFFFFFFF....",
    ".....FFFF..F....",
] + BLANK[:8]
BOOT = BLANK[:4] + [
    "......LL........",
    "......LL........",
    "......LLLL......",
    "......LLLL......",
] + BLANK[:8]
# （名前, 魚の色。None はながぐつ, 重み）
CATCHES = [("こぶな", 250, 30), ("にじます", 211, 25), ("なまず", 101, 15), ("ながぐつ", None, 15), ("きんのコイ", 220, 5),
           ("にじいろのさかな", 213, 1)]

WIZARD = [
    "..YY....PP......",
    "..YY...PPPP.....",
    "..YY..PPPPPP....",
    "..YYPPPPPPPPPP..",
    "..LL..SSSSSS....",
    "..LL..SkSSkS....",
    "..LL..SSSSSS....",
    "..LL..SSSSSS....",
    "..LL..WWWWWW....",
    "..LL..VWWWWV....",
    "..LLVVVVVVVVVV..",
    "..LLVVVVVVVVVV..",
    "..LLVVVVVVVVVV..",
    "..LLVVVVVVVVVV..",
    "..LLVVVVVVVVVV..",
    "..LLVVVVVVVVVV..",
]
# 魔法使いが教えてくれる Claude Code の小技（確かなものだけ）
TIPS = ["/compact で荷物を軽くできるぞ", "/clear で新しい旅を始められる",
        "Shift+Tab で進め方を切り替えられる", "Esc で作業を止められる",
        "/resume で前の旅の続きができる", "/model で仲間を替えられる",
        "/config で設定を変えられるぞ", "! を先に打つと自分でコマンドを打てる",
        "/init で CLAUDE.md を作れるぞ", "/context で 荷物の中身を見られる",
        "/permissions で 許可を見直せる", "/agents で 手下（サブエージェント）を作れる"]

BUG_BOSS = [
    "...k........k...",
    "....k......k....",
    ".....k....k.....",
    "......k..k......",
    "....DDDDDDDD....",
    "...DDDRDDRDDD...",
    "...DDDRDDRDDD...",
    "....DDDDDDDD....",
    "kk.DDDDDDDDDD.kk",
    "..DDDDDDDDDDDD..",
    "kkDDDDDDDDDDDDkk",
    "..DDDDDDDDDDDD..",
    "kk.DYYDDYYDDD.kk",
    "...DDDDDDDDDD...",
    "kk..DDDDDDDD..kk",
    "....DDDDDDDD....",
]
BUG_BOSS_2 = [r.replace("kk", "..") if i in (8, 12) else r for i, r in enumerate(BUG_BOSS)]
BUG_BOSS_2 = [("kk" + r[2:-2] + "kk") if i in (9, 13) else r for i, r in enumerate(BUG_BOSS_2)]
CAT = BLANK[:7] + [
    "..........C..C..",
    "..C.......CCCC..",
    "..C.......CkCk..",
    "..C.......CCCC..",
    "..C.CCCCCCCCCC..",
    "....CCCCCCCCCC..",
    "....CCCCCCCCCC..",
    "....C.C....C.C..",
    "....C.C....C.C..",
]
CAT_2 = CAT[:14] + [".....C.C....C.C.", ".....C.C....C.C."]
CAT_JOIN = 8  # ねこに何回会うと仲間になるか
KADOMATSU = ["....TT..TT..TT.."] * 12 + ["..LLLLLLLLLLLL.."] * 4
HEART = BLANK[:4] + ["....RR..RR......", "...RRRRRRRR.....", "....RRRRRR......", ".....RRRR.......",
                     "......RR........"] + BLANK[:7]
PUMPKIN = BLANK[:4] + [".......TT......."] * 4 + [
    "...OOOOOOOOOO...",
    "..OOkkOOOOkkOO..",
    "..OOkkOOOOkkOO..",
    "..OOOOOOOOOOOO..",
    "..OOkOkOOkOkOO..",
    "..OOOkOOkOOOOO..",
    "..OOOOOOOOOOOO..",
    "...OOOOOOOOOO...",
]
SPECIAL_ENEMIES = {"かぼちゃおばけ": [PUMPKIN, PUMPKIN]}
TANZAKU = (["......TT........"] * 4 + ["......TTRR......"] * 3 + ["......TT........"]
           + ["....YYTT........"] * 3 + ["......TT........"] + ["......TTMM......"] * 3 + ["......TT........"])
BURST = ["...F....", ".F.F.F..", "..FFF...", "FFF.FFF.", "..FFF...", ".F.F.F..", "...F....", "........"]
STELE = BLANK[:4] + [
    "....EEEEEEEE....",
    "....EFFFFFFE....",
    "....EEEEEEEE....",
    "....EFFFFEEE....",
    "....EEEEEEEE....",
    "....EFFFFFFE....",
    "....EEEEEEEE....",
    "....EFFFEEEE....",
    "....EEEEEEEE....",
    "....EEEEEEEE....",
    "....EEEEEEEE....",
    "....EEEEEEEE....",
]
BARD_PAL = {"P": 130, "V": 166, "Y": 220}  # 吟遊詩人（魔法使いの絵の色ちがい）
HOUSE = [
    "......RRRR......",
    "....RRRRRRRR....",
    "..RRRRRRRRRRRR..",
    "RRRRRRRRRRRRRRRR",
    "..WWWWWWWWWWWW..",
    "..WWYYWWWWYYWW..",
    "..WWYYWWWWYYWW..",
    "..WWWWWWWWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
    "..WWWWWLLWWWWW..",
]
# 村人のうわさ（遊びの仕組みのヒントになる）
RUMORS = ["くろいぷるぷるを見た者がいるらしい", "池のぬしは にじいろに光るそうだ",
          "掘ると でんせつのたまごが出ることも…", "こいぬは 何度も会うと なつくらしい",
          "バグの魔物は 失敗が続くと あらわれる", "しろいぷるぷるは とてもかたいぞ",
          "商人は お金があると よい剣を出すらしい", "夜になると ほたるが飛ぶよ",
          "森の木は 古い呪文を ささやくそうだ", "砂丘の神殿には 勇者のテストが ねむっている",
          "雪原では 時が とまっているらしい", "山には ちびドラゴンの すみかが あるとか",
          "星ふる丘から バグの王の城が 見えるんだって", "石碑を ぜんぶ読むと 何かが わかるらしい",
          "吟遊詩人は 旅の話を 歌にするそうだ", "バグの王は 小さな修正で ねむるという"]
BUTTERFLY = [["M..M", "MMMM", "MMMM", "M..M"], [".MM.", ".MM.", ".MM.", ".MM."]]
EXCLAIM = BLANK[:4] + ["YY", "YY", "..", "YY"]  # 道具が成功したときの「！」

ITEMS = ["やくそう", "ひかるいし", "ふしぎなかぎ", "せいすい", "ほしのかけら", "20ゴールド"]
CHATTER = ["いい天気だ", "どこまで行こうか", "コードの森は深い…", "ふんふん♪", "テストは通るかな", "宝はどこだ",
           "風が気持ちいい", "バグの気配がする…", "この先に何があるんだろう", "レベルを上げて出直そうか",
           "おなかが すいてきた", "靴ひもが ほどけた", "今日は いいことが ありそう", "剣を みがいておこう",
           "地図の はしっこまで 行ってみたい", "あの雲、ぷるぷるみたいだ", "うしろで だれかが 呼んだ気が…",
           "ちゃんと コミットしたかな", "そろそろ 休けいしようか", "この道で あってるのかな"]
# 仲間どうしのかけ合い（仲間がいるときだけ）
PARTY_TALK = {"puppy": ["こいぬ「わん！」", "こいぬが しっぽを ふっている", "こいぬが 何か かぎつけた",
                        "こいぬ「くぅん…（おなかすいた）」"],
              "cat": ["ねこ「…（あくび）」", "ねこが ちょうちょを 目で追っている", "ねこが 先に 行ってしまった",
                      "ねこ「にゃ」（ついてこい、らしい）"],
              "slime": ["ぷるぷる「ぷるん」", "ぷるぷるが はずんでいる", "ぷるぷるが こいぬに のっかった",
                        "ぷるぷる「ぷるる…」（ごきげん）"]}
# 敵の動き（戦闘の前に 1 つ）
ENEMY_TALK = {"ぷるぷる": ["は ぷるぷる ふるえている", "は とびはねて いる", "は なかまを 呼ぼうとしている"],
              "こうもり": ["は ばさばさと 飛びまわっている", "は きーきー ないている", "は さかさまに ぶらさがった"],
              "おばけ": ["は すうっと 消えかけた", "は うらめしそうに こちらを見ている", "は くすくす わらっている"],
              "きのこ": ["は 胞子を まきちらしている", "は もぞもぞ 歩いてくる", "は じっと していて こわい"],
              "へび": ["は しゅるしゅる 近づいてくる", "は とぐろを まいた", "は 舌を ちろちろ 出している"]}
# 吟遊詩人の歌（{kills} などは記録から入れる）
SONGS = ["♪ 青き騎士は {region}を ゆく ♪", "♪ たおした魔物は {kills} ♪ 剣は {sword} ♪",
         "♪ ゆけ ゆけ 騎士よ バグの王は {left} ♪", "♪ {party}と ともに 歩む 旅 ♪",
         "♪ 金貨 {gold} まい ちゃりん ちゃりん ♪", "♪ 石碑の ことばは {lore} ♪"]
TOOL_TALK = {"Bash": "呪文（コマンド）を唱えている…", "Edit": "巻物を書き直している", "Write": "新しい巻物を書いている",
             "Read": "古文書を読んでいる", "Grep": "手がかりを探している", "Glob": "地図を広げている",
             "WebSearch": "遠くの町のうわさを集めている", "WebFetch": "遠くの町から便りが届いた",
             "Agent": "仲間に用事を頼んだ", "Task": "仲間に用事を頼んだ"}
MERCHANT = [
    "................",
    "................",
    "......LLLL......",
    "....LLLLLLLL....",
    "LLLL..SSSSSS....",
    "LLLL..SkSSkS....",
    "LLLL..SSSSSS....",
    "LLLL..SSSSSS....",
    "LLLLOOOOOOOO....",
    "LLLLOOOOOOOO....",
    "LLLLOOOOOOOO....",
    "LLLLOOOOOOOO....",
    "LLLLOOOOOOOO....",
    "LLLLOOOOOOOO....",
    "....OOOOOOOO....",
    "....OOOOOOOO....",
]
SHOP = [("やくそう", 8), ("あまいパン", 5), ("せいすい", 20), ("ぎんのコンパス", 50), ("ふしぎなちず", 120), ("ひかるいし", 30)]

DRAGON = [
    "................",
    "................",
    "..........RR....",
    "..........RRRR..",
    "RR........RRRRRR",
    "RRRR......RRkRRR",
    "RRRRRR....RRRRRR",
    "RRRRRRRR..RRRR..",
    "..RRRRRRRRRRRR..",
    "....RRRRRRRRRR..",
    "....RRYYYYYYRR..",
    "....RRYYYYYYRR..",
    "RRRRRRYYYYYYRR..",
    "RRRRRRYYYYYYRR..",
    "......RR..RR....",
    "......RR..RR....",
]
DRAGON_2 = DRAGON[:4] + [
    "..........RRRRRR",
    "..........RRkRRR",
    "RR........RRRRRR",
    "RRRRRRRR..RRRR..",
] + DRAGON[8:]
FLAME = BLANK[:8] + ["OOOOOO..", "OOOOOOOO", "OOOOOOOO", "OOOOOO.."]

MIMIC = BLANK[:4] + [
    "..LLLLLLLLLLLL..",
    "..LLLLLLLLLLLL..",
    "..LLRLLLLLLRLL..",
    "..LLLLLLLLLLLL..",
    "..WkWkWkWkWkWk..",
    "..kkkkkkkkkkkk..",
    "..kkkkkkkkkkkk..",
    "..kkkkkkkkkkkk..",
] + _CHEST_BASE

PUPPY = BLANK[:8] + [
    "..........WWWW..",
    "..........WkWW..",
    "..W.......WWWWkk",
    "..W.WWWWWWWWWW..",
    "....WWWWWWWWWW..",
    "....WWWWWWWWWW..",
    "....WW..WW..WW..",
    "....WW..WW..WW..",
]
PUPPY_2 = PUPPY[:14] + [
    ".....WW..WW..WW.",
    ".....WW..WW..WW.",
]

DIG_MARK = BLANK[:12] + ["....RR..RR......", "......RR........", "......RR........", "....RR..RR......"]
HOLE = BLANK[:12] + ["..llllllllll....", "..llllllllll....", "..llllllllll....", "..llllllllll...."]
FOUND = BLANK[:4] + ["......FFFF......", "......FFFF......", "......FFFF......", "......FFFF......"] + BLANK[:8]
# （名前, 色, 重み）
DIG_FINDS = [("ほしのかけら", 226, 10), ("ふるいコイン", 220, 10), ("ただのいし", 245, 10), ("きらきらのたね", 120, 10),
             ("むかしのバグレポート", 231, 10), ("でんせつのたまご", 231, 1)]
# 色違いの敵（戦闘の 2%）: 元の名前 → (色違いの名前, 色の差し替え)
SHINY = {"こうもり": ("あかいこうもり", {"P": 160}),
         "おばけ": ("ももいろおばけ", {"W": 219}), "きのこ": ("あおきのこ", {"R": 33}),
         "へび": ("きんのへび", {"P": 220})}
# ぷるぷる一族: 同じ形で色ごとに性格が違う。（名前, 色の差し替え, 性格, 重み, ゴールドの倍率）
JELLIES = [("ぷるぷる", {}, "normal", 40, 1),
           ("あおぷるぷる", {"J": 33, "j": 25}, "fast", 15, 2),
           ("あかぷるぷる", {"J": 196, "j": 124}, "strong", 12, 2),
           ("むらさきぷるぷる", {"J": 135, "j": 97}, "poison", 12, 2),
           ("しろぷるぷる", {"J": 255, "j": 250}, "hard", 10, 3),
           ("ももぷるぷる", {"J": 218, "j": 175}, "heal", 9, 2),
           ("くろぷるぷる", {"J": 238, "j": 235, "k": 196}, "rare", 2, 10)]
JELLY_NAMES = {j[0] for j in JELLIES}

MEAT = BLANK[:4] + ["......WLLW......", "......WLLW......", "......LLLL......", "......LLLL......"] + BLANK[:8]
DISHES = ["きのこのスープ", "やきざかな", "ほかほかのパン", "ぷるぷるゼリー", "やさいのシチュー"]

TREE = [
    ".......YY.......",
    "......YYYY......",
    "......YYYY......",
    ".......YY.......",
    "......TTTT......",
    ".....TTRTTT.....",
    "....TTTTTYTT....",
    "...TTTTTTTTTT...",
    "...TTTTTTTTTT...",
    "..TTRTTTTTTYTT..",
    "..TTRTTTTTTYTT..",
    ".TTTTTTTTTTTTTT.",
    "......LLLL......",
    "......LLLL......",
    "......LLLL......",
    "......LLLL......",
]
STAR_STREAK = ["YYYYYYWW"]
WISHES = ["バグがなくなりますように", "テストが全部通りますように", "定時で帰れますように", "レビューが一発で通りますように"]
BIRDS = [["k..k....", ".kk....."], [".kk.....", "k..k...."]]

# 出来事（重み）。HERO_EPISODE=<名前> で固定できる（試験用）。季節・時間帯で出るものは episode_weights で足す
EPISODES = [("stele", 7), ("bard", 6), ("battle", 40), ("golden", 4), ("dragon", 3), ("fishing", 12), ("traveler", 10),
            ("merchant", 8), ("puppy", 8), ("dig", 8), ("cook", 7), ("rain", 6), ("town", 7), ("cat", 7)]
EXTRA_EPISODES = ("star", "xmas", "newyear", "valentine", "tanabata", "fireworks", "halloween")
SEASON_EVENTS = ("xmas", "newyear", "valentine", "tanabata", "fireworks", "halloween")


def episode_weights(now):
    lt = time.localtime(now)
    w = list(EPISODES)
    if lt.tm_hour >= 19 or lt.tm_hour < 5:
        w.append(("star", 8))
    md = (lt.tm_mon, lt.tm_mday)
    if lt.tm_mon == 12 and 20 <= lt.tm_mday <= 25:
        w.append(("xmas", 25))
    if lt.tm_mon == 1 and lt.tm_mday <= 3:
        w.append(("newyear", 30))
    if lt.tm_mon == 2 and 10 <= lt.tm_mday <= 14:
        w.append(("valentine", 20))
    if lt.tm_mon == 7 and lt.tm_mday <= 7:
        w.append(("tanabata", 20))
    if (7, 15) <= md <= (8, 31) and 19 <= lt.tm_hour <= 23:
        w.append(("fireworks", 15))
    if lt.tm_mon == 10 and lt.tm_mday >= 25:
        w.append(("halloween", 25))
    return w


def rain(f, now):
    it = int(now)
    for i in range(f.w // 2):
        x = (i * 29 + 3 - it) % f.w
        y = (it * 3 + i * 7) % PATH_TOP
        f.px[y][x] = 159


def hour_talk(now):
    lt = time.localtime(now)
    h = lt.tm_hour
    if lt.tm_mon == 1 and lt.tm_mday <= 3:
        return "あけましておめでとう！"
    if lt.tm_mon == 12 and lt.tm_mday in (24, 25):
        return "メリークリスマス！"
    if lt.tm_wday == 0 and h < 12:
        return "月曜日、がんばろう"
    if lt.tm_wday == 4 and h >= 15:
        return "あしたは週末だ！"
    if 5 <= h < 10:
        return "おはよう！ 今日もいい冒険を"
    if 11 <= h < 14:
        return "そろそろお昼ごはんかな"
    if 17 <= h < 20:
        return "日が暮れてきた"
    if h >= 22 or h < 4:
        return "夜ふかしは ほどほどに…"
    return None


def seasonal(f, now):
    """12〜2 月は雪、4 月は桜の花びら。草の段（地面より上）にだけ降らせる。"""
    mon = time.localtime(now).tm_mon
    if mon in (12, 1, 2):
        color, drift = 255, 0
    elif mon == 4:
        color, drift = 218, 1
    else:
        return
    it = int(now)
    for i in range(f.w // 6):
        x = (i * 53 + 7 - drift * it) % f.w
        y = (it + i * 5) % PATH_TOP
        f.px[y][x] = color


def flip(spr):
    return [row[::-1] for row in spr]


def flash(spr):
    return ["".join(ch if ch in ".k" else "W" for ch in row) for row in spr]


# ---------------------------------------------------------------- 描画
# HERO_MODE=octant で、1 文字に 2×4 ドット（Unicode 16 のオクタント文字）を詰めて描く。
# 野原が 8 行 → 4 行になる。1 文字 2 色までなので、3 色以上の升は見た目に近い 2 色に寄せる。
MODE = os.environ.get("HERO_MODE") or "half"


def xterm_rgb(n):
    base = [(0, 0, 0), (205, 0, 0), (0, 205, 0), (205, 205, 0), (0, 0, 238), (205, 0, 205),
            (0, 205, 205), (229, 229, 229), (127, 127, 127), (255, 0, 0), (0, 255, 0),
            (255, 255, 0), (92, 92, 255), (255, 0, 255), (0, 255, 255), (255, 255, 255)]
    if n < 16:
        return base[n]
    if n < 232:
        n -= 16
        v = [0, 95, 135, 175, 215, 255]
        return (v[n // 36], v[n // 6 % 6], v[n % 6])
    g = 8 + (n - 232) * 10
    return (g, g, g)


# 2×4 の形（ビット: 1 2 / 3 4 / 5 6 / 7 8 の順に下位から）→ 文字。256 通りを直接書く
# （Python の文字の資料から作ると、Unicode 16 を知らない古い Python で表が欠けるため）。
# オクタント（U+1CD00〜）に無い形は、ブロック要素（▀▌▚ 等）と U+1FB82/85・U+1CEA0/A3/A8/AB・U+1FBE6/E7 で埋める。
_OCTANT_CHARS = (
    " \U0001CEA8\U0001CEAB\U0001FB82\U0001CD00▘\U0001CD01\U0001CD02\U0001CD03\U0001CD04▝\U0001CD05\U0001CD06\U0001CD07\U0001CD08▀"
    "\U0001CD09\U0001CD0A\U0001CD0B\U0001CD0C\U0001FBE6\U0001CD0D\U0001CD0E\U0001CD0F\U0001CD10\U0001CD11\U0001CD12\U0001CD13\U0001CD14\U0001CD15\U0001CD16\U0001CD17"
    "\U0001CD18\U0001CD19\U0001CD1A\U0001CD1B\U0001CD1C\U0001CD1D\U0001CD1E\U0001CD1F\U0001FBE7\U0001CD20\U0001CD21\U0001CD22\U0001CD23\U0001CD24\U0001CD25\U0001CD26"
    "\U0001CD27\U0001CD28\U0001CD29\U0001CD2A\U0001CD2B\U0001CD2C\U0001CD2D\U0001CD2E\U0001CD2F\U0001CD30\U0001CD31\U0001CD32\U0001CD33\U0001CD34\U0001CD35\U0001FB85"
    "\U0001CEA3\U0001CD36\U0001CD37\U0001CD38\U0001CD39\U0001CD3A\U0001CD3B\U0001CD3C\U0001CD3D\U0001CD3E\U0001CD3F\U0001CD40\U0001CD41\U0001CD42\U0001CD43\U0001CD44"
    "▖\U0001CD45\U0001CD46\U0001CD47\U0001CD48▌\U0001CD49\U0001CD4A\U0001CD4B\U0001CD4C▞\U0001CD4D\U0001CD4E\U0001CD4F\U0001CD50▛"
    "\U0001CD51\U0001CD52\U0001CD53\U0001CD54\U0001CD55\U0001CD56\U0001CD57\U0001CD58\U0001CD59\U0001CD5A\U0001CD5B\U0001CD5C\U0001CD5D\U0001CD5E\U0001CD5F\U0001CD60"
    "\U0001CD61\U0001CD62\U0001CD63\U0001CD64\U0001CD65\U0001CD66\U0001CD67\U0001CD68\U0001CD69\U0001CD6A\U0001CD6B\U0001CD6C\U0001CD6D\U0001CD6E\U0001CD6F\U0001CD70"
    "\U0001CEA0\U0001CD71\U0001CD72\U0001CD73\U0001CD74\U0001CD75\U0001CD76\U0001CD77\U0001CD78\U0001CD79\U0001CD7A\U0001CD7B\U0001CD7C\U0001CD7D\U0001CD7E\U0001CD7F"
    "\U0001CD80\U0001CD81\U0001CD82\U0001CD83\U0001CD84\U0001CD85\U0001CD86\U0001CD87\U0001CD88\U0001CD89\U0001CD8A\U0001CD8B\U0001CD8C\U0001CD8D\U0001CD8E\U0001CD8F"
    "▗\U0001CD90\U0001CD91\U0001CD92\U0001CD93▚\U0001CD94\U0001CD95\U0001CD96\U0001CD97▐\U0001CD98\U0001CD99\U0001CD9A\U0001CD9B▜"
    "\U0001CD9C\U0001CD9D\U0001CD9E\U0001CD9F\U0001CDA0\U0001CDA1\U0001CDA2\U0001CDA3\U0001CDA4\U0001CDA5\U0001CDA6\U0001CDA7\U0001CDA8\U0001CDA9\U0001CDAA\U0001CDAB"
    "▂\U0001CDAC\U0001CDAD\U0001CDAE\U0001CDAF\U0001CDB0\U0001CDB1\U0001CDB2\U0001CDB3\U0001CDB4\U0001CDB5\U0001CDB6\U0001CDB7\U0001CDB8\U0001CDB9\U0001CDBA"
    "\U0001CDBB\U0001CDBC\U0001CDBD\U0001CDBE\U0001CDBF\U0001CDC0\U0001CDC1\U0001CDC2\U0001CDC3\U0001CDC4\U0001CDC5\U0001CDC6\U0001CDC7\U0001CDC8\U0001CDC9\U0001CDCA"
    "\U0001CDCB\U0001CDCC\U0001CDCD\U0001CDCE\U0001CDCF\U0001CDD0\U0001CDD1\U0001CDD2\U0001CDD3\U0001CDD4\U0001CDD5\U0001CDD6\U0001CDD7\U0001CDD8\U0001CDD9\U0001CDDA"
    "▄\U0001CDDB\U0001CDDC\U0001CDDD\U0001CDDE▙\U0001CDDF\U0001CDE0\U0001CDE1\U0001CDE2▟\U0001CDE3▆\U0001CDE4\U0001CDE5█"
)


def _octant_table():
    return {i: ch for i, ch in enumerate(_OCTANT_CHARS)}


OCTANT = _octant_table() if MODE == "octant" else {}


# 2 色に寄せるときの重み。縁取り・目・飾りを残し、背景を先に捨てる
K_WEIGHT = float(os.environ.get("HERO_KW") or 2.0)
def _weight(c, bg=(GRASS, PATH)):
    if c == 16:
        return K_WEIGHT  # 縁取り・目
    if c in (PAL["R"], PAL["K"], PAL["A"], PAL["Y"], PAL["G"]):
        return 2.5  # 房・金・照り返し・刃
    if c in bg:
        return 0.6  # 背景
    return 1.0


def two_colors(px8, bg=(GRASS, PATH)):
    """8 ドットの色を 2 色に寄せる。返り値 (前景, 背景, 前景のビット)。"""
    cs = list(dict.fromkeys(px8))
    if len(cs) == 1:
        return cs[0], cs[0], 0
    rgb = {c: xterm_rgb(c) for c in cs}

    def d(a, b):
        return sum((x - y) ** 2 for x, y in zip(rgb[a], rgb[b]))
    best = None
    for i in range(len(cs)):
        for j in range(i + 1, len(cs)):
            a, b = cs[i], cs[j]
            err = sum(_weight(c, bg) * min(d(c, a), d(c, b)) for c in px8)
            if best is None or err < best[0]:
                best = (err, a, b)
    _, a, b = best
    near_a = [d(c, a) <= d(c, b) for c in px8]
    # フォントの文字は升の縁まで届かず、すき間に背景色が見える。
    # ドットの多い色（同数なら草・道の地色）を背景にして、すき間を目立たなくする
    na = sum(near_a)
    if na > 4 or (na == 4 and a in bg):
        a, b = b, a
        near_a = [not v for v in near_a]
    bits = sum(1 << k for k, v in enumerate(near_a) if v)
    return a, b, bits
def disp_width(s):
    return sum(2 if unicodedata.east_asian_width(ch) in "WF" else 1 for ch in s)


class Field:
    def __init__(self, wcells, scroll):
        self.w = wcells
        self.theme, now = THEME[0], THEME[1]
        grass, grass_d, path, path_d, self.fg = region_palette(self.theme, THEME[2] if len(THEME) > 2 else 0)
        self.grass, self.path = grass, path
        night = self.theme == "night"
        self.px = [[grass] * self.w for _ in range(FIELD_H)]
        for y in range(FIELD_H):
            for x in range(self.w):
                h = zlib.crc32(f"{x + scroll},{y}".encode()) % 100
                if y >= PATH_TOP:
                    self.px[y][x] = path_d if h < 6 else path
                elif y == PATH_TOP - 1:
                    self.px[y][x] = grass_d if h < 40 else grass
                else:
                    if h < 3 and night:
                        if (x * 7 + y * 3 + int(now)) % 4 == 0:
                            self.px[y][x] = 190  # ほたる（点いたり消えたり）
                    elif h < 2:
                        self.px[y][x] = 230  # 白い花
                    elif h < 3:
                        self.px[y][x] = 227  # 黄色い花
                    elif h < 12:
                        self.px[y][x] = grass_d
        self.texts = []
        self.tscale = 2 if MODE == "octant" else 1  # 文字 1 つが何ドット幅か
        self.mask = set()  # 絵を置いたドット

    def blit(self, spr, x0, pal=None, dy=0):
        pal = {**PAL, **(pal or {})}
        for y, row in enumerate(spr):
            yy = y + dy
            if not 0 <= yy < FIELD_H:
                continue
            for i, ch in enumerate(row):
                x = x0 + i
                if ch != "." and 0 <= x < self.w:
                    self.px[yy][x] = pal[ch]
                    self.mask.add((yy, x))

    def put_text(self, x0, s, limit=None):
        s = re.sub(r"\x1b\[[0-9;]*m", "", s)
        if limit is not None:  # 表示幅 limit 文字までに切る（全角の途中では切らない）
            out, wsum = "", 0
            for ch in s:
                wd = 2 if unicodedata.east_asian_width(ch) in "WF" else 1
                if wsum + wd > limit:
                    break
                out += ch
                wsum += wd
            s = out
        self.texts.append((max(0, x0), s))

    def render(self):
        if self.tscale == 2:
            return self.render_octant()
        lines = []
        for ly in range(FIELD_H // 2):
            out = []
            cur = None
            x = 0
            text_cells = {}
            if ly == 0:
                for tx, s in self.texts:
                    pos = tx
                    for ch in s:
                        wd = 2 if unicodedata.east_asian_width(ch) in "WF" else 1
                        if pos + wd > self.w:
                            break
                        text_cells[pos] = (ch, wd)
                        pos += wd
            while x < self.w:
                if x in text_cells:
                    ch, wd = text_cells[x]
                    bg = self.px[0][x]
                    out.append(f"\033[1;38;5;{self.fg};48;5;{bg}m{ch}")
                    cur = None
                    x += wd
                    continue
                top, bot = self.px[ly * 2][x], self.px[ly * 2 + 1][x]
                if (top, bot) != cur:
                    out.append(f"\033[0;38;5;{top};48;5;{bot}m")
                    cur = (top, bot)
                out.append("▀")
                x += 1
            out.append("\033[0m")
            lines.append("".join(out))
        return lines


# ---------------------------------------------------------------- レベルと経験値
# 経験値 = 変更行数 + Claude の考えていた時間（API 待ち 6 秒で 1）。
# どちらもセッションの累計値（cost.*）の「増えた分」だけを足す。減ったら（/clear）起点を取り直す。
# 初めて見たセッションは、その時点の累計を起点にする（再開したセッションの二重計上を防ぐ）。
STATE_DIR = os.environ.get("HERO_STATE_DIR") or os.path.expanduser("~/.claude/statusline-quest")
SID_RE = re.compile(r"^[A-Za-z0-9_-]{1,80}$")
API_MS_PER_XP = 6000
KEEP_SESSION_SECS = 14 * 86400
LEVELUP_SHOW = 15
# レベルごとの鎧の色（鎧, 影, 刃）
# 鎧はどの段も青系（利用者の希望 2026-12-18「鎧は青系がいいな」）。Lv20 からは剣が金になる
TIERS = [(50, 69, 62, "K"), (30, 39, 31, "K"), (20, 33, 25, "K"),
         (10, 32, 24, "G"), (5, 27, 19, "G"), (1, 26, 18, "G")]


def level_of(xp):
    lv, need_total = 1, 0
    while xp >= need_total + 25 * lv:
        need_total += 25 * lv
        lv += 1
    return lv, xp - need_total, 25 * lv


def _read_state(path):
    try:
        with open(path) as fh:
            st = json.load(fh)
        if isinstance(st, dict):
            return st
    except (OSError, ValueError):
        pass
    return {}


def update_xp(data, now):
    """状態を読み、増えた分があれば足して保存する。失敗しても描画は続ける。"""
    path = os.path.join(STATE_DIR, "state.json")
    st = _read_state(path)
    sid = data.get("session_id")
    lines = (num(get(data, "cost", "total_lines_added")) or 0) + (num(get(data, "cost", "total_lines_removed")) or 0)
    api = num(get(data, "cost", "total_api_duration_ms")) or 0
    if not (isinstance(sid, str) and SID_RE.match(sid)):
        return st
    cur = (st.get("sessions") or {}).get(sid)
    if isinstance(cur, dict) and cur.get("lines") == lines and cur.get("api") == api and now - cur.get("seen", 0) < 3600:
        return st  # 変化なし（書かない）
    try:
        os.makedirs(STATE_DIR, mode=0o700, exist_ok=True)
        with open(os.path.join(STATE_DIR, "lock"), "a") as lk:
            fcntl.flock(lk, fcntl.LOCK_EX)
            st = _read_state(path)
            sessions = st.get("sessions") if isinstance(st.get("sessions"), dict) else {}
            xp = st.get("xp") if isinstance(st.get("xp"), int) else 0
            old_lv = level_of(xp)[0]
            cur = sessions.get(sid)
            gain = 0
            if isinstance(cur, dict):
                ol, oa = cur.get("lines", 0), cur.get("api", 0)
                if lines >= ol:
                    gain += int(lines - ol)
                if api >= oa:
                    gain += int(api // API_MS_PER_XP - oa // API_MS_PER_XP)
            sessions[sid] = {"lines": lines, "api": api, "seen": now}
            sessions = {k: v for k, v in sessions.items()
                        if isinstance(v, dict) and now - v.get("seen", 0) < KEEP_SESSION_SECS}
            xp += max(0, gain)
            st = {**st, "xp": xp, "sessions": sessions, "last_levelup": st.get("last_levelup", 0)}
            if level_of(xp)[0] > old_lv:
                st["last_levelup"] = now
            tmp = os.path.join(STATE_DIR, f".state.{os.getpid()}.tmp")
            with open(tmp, "w") as fh:
                json.dump(st, fh)
            os.replace(tmp, path)
    except OSError:
        pass
    return st


def fmt_gold(g):
    return f"{g / 10000:.1f}万G" if g >= 10000 else f"{g}G"


def level_view(st, now, wcells):
    xp = st.get("xp") if isinstance(st.get("xp"), int) else 0
    lv, into, need = level_of(xp)
    fill = into * 6 // need
    adv = adv_of(st)
    label = f"{fmt_gold(adv['gold'])} Lv{lv} " + "█" * fill + "░" * (6 - fill)
    tier = next(t for t in TIERS if lv >= t[0])
    pal = {"B": tier[1], "b": tier[2], "G": SWORDS[adv["sword"]][2]}
    lvup = now - (st.get("last_levelup") or 0) < LEVELUP_SHOW
    return lv, label, pal, lvup


# ---------------------------------------------------------------- 冒険の記録（図鑑・ゴールド・称号・仲間・クエスト）
# state.json の "adv" に入れる。書くのは 1 つの出来事が終わったとき（周期の後半）に 1 回だけ。
# 進み方の目安: 1 セッションで 1 時間に約 1,700 ゴールド。最上位の剣まで作業時間で約 50 時間
SWORDS = [("たびのけん", 0, 252), ("ブロンズソード", 2000, 173), ("シルバーソード", 8000, 255),
          ("ミスリルソード", 25000, 123), ("ほしのつるぎ", 80000, 226)]
PUPPY_JOIN = 10  # こいぬに何回会うと仲間になるか


def adv_of(st):
    a = st.get("adv") if isinstance(st.get("adv"), dict) else {}
    d = {"gold": 0, "earned": 0, "kills": {}, "fish": {}, "items": {}, "dishes": {}, "tips": [],
         "wishes": 0, "rains": 0, "digs": 0, "puppy": 0, "companion": None, "sword": 0,
         "titles": [], "last_title": None, "quest": None, "last_quest": None, "days": [], "res": {},
         "boss_done": {}, "towns": 0, "cat": 0, "cat_joined": False, "slime": "",
         "events": [], "otoshidama": "", "fireworks": 0, "steps": -1, "lore": [], "last_region": None}
    for k, v in d.items():
        cur = a.get(k)
        if k not in a or (v is None and not (cur is None or isinstance(cur, dict))) \
                or (v is not None and not isinstance(cur, type(v))):
            a[k] = v
    if not isinstance(a.get("gold"), int):
        a["gold"] = 0
    a["sword"] = a["sword"] if isinstance(a["sword"], int) and 0 <= a["sword"] < len(SWORDS) else 0
    return a


def journey(adv):
    """作業した周期の数。記録が無い古い記録は、これまでの出来事の数から見積もる。"""
    if adv["steps"] >= 0:
        return adv["steps"]
    return (sum(adv["kills"].values()) + sum(adv["fish"].values()) + adv["digs"] + adv["towns"] + adv["rains"]
            + adv["wishes"] + adv["puppy"] + adv["cat"] + sum(adv["dishes"].values()) + len(adv["tips"]))


def merchant_offer(adv, p):
    nxt = adv["sword"] + 1
    if nxt < len(SWORDS) and adv["gold"] >= SWORDS[nxt][1]:
        return SWORDS[nxt][0], SWORDS[nxt][1], True
    item, price = p["shop"]
    return item, price, False


def today_str(now):
    return time.strftime("%Y-%m-%d", time.localtime(now))


def daily_quest(now):
    d = today_str(now)
    r = random.Random(d)
    kind = r.choice(["kill", "kill", "fish", "dig", "cook"])
    if kind == "kill":
        e = r.choice(sorted(ENEMIES))
        k = r.randint(3, 6)
        return d, kind, e, k, f"{e}を {k} 体たおす"
    k = r.randint(2, 4)
    return d, kind, None, k, {"fish": f"魚を {k} ひき釣る", "dig": f"{k} 回 穴を掘る", "cook": f"{k} 回 料理する"}[kind]


def streak(adv, now):
    days = set(adv["days"])
    n, t = 0, now
    while today_str(t) in days:
        n += 1
        t -= 86400
    return n


def zukan(adv):
    want = set(ENEMIES) | {"きんのぷるぷる", "ちびドラゴン", "はこおばけ", "バグの魔物"} | {v[0] for v in SHINY.values()} | JELLY_NAMES
    want_f = {c[0] for c in CATCHES}
    want_i = {f[0] for f in DIG_FINDS}
    got = len(want & set(adv["kills"])) + len(want_f & set(adv["fish"])) + len(want_i & set(adv["items"]))
    return got, len(want) + len(want_f) + len(want_i)


TITLES = [
    ("かけだしの冒険者", lambda a, s: sum(a["kills"].values()) >= 1),
    ("ぷるぷるハンター", lambda a, s: sum(v for k, v in a["kills"].items() if k in JELLY_NAMES) >= 100),
    ("ぷるぷる博士", lambda a, s: JELLY_NAMES <= set(a["kills"])),
    ("百戦錬磨", lambda a, s: sum(a["kills"].values()) >= 100),
    ("千の戦いをこえし者", lambda a, s: sum(a["kills"].values()) >= 1000),
    ("伝説の勇者", lambda a, s: sum(a["kills"].values()) >= 5000),
    ("ドラゴンスレイヤー", lambda a, s: a["kills"].get("ちびドラゴン", 0) >= 1),
    ("きんいろハンター", lambda a, s: a["kills"].get("きんのぷるぷる", 0) >= 10),
    ("つりびと", lambda a, s: sum(a["fish"].values()) >= 10),
    ("つりの名人", lambda a, s: sum(a["fish"].values()) >= 100),
    ("コイの主", lambda a, s: a["fish"].get("きんのコイ", 0) >= 1),
    ("穴掘り名人", lambda a, s: a["digs"] >= 50),
    ("料理人", lambda a, s: sum(a["dishes"].values()) >= 30),
    ("ねがいごとの人", lambda a, s: a["wishes"] >= 10),
    ("物知り", lambda a, s: len(a["tips"]) >= len(TIPS)),
    ("こいぬの友", lambda a, s: bool(a["companion"])),
    ("大金持ち", lambda a, s: a["earned"] >= 50000),
    ("伝説の剣の持ち主", lambda a, s: a["sword"] == len(SWORDS) - 1),
    ("毎日の冒険者", lambda a, s: s >= 3),
    ("ひたむきな冒険者", lambda a, s: s >= 7),
    ("ひと月の旅人", lambda a, s: s >= 30),
    ("旅なれた者", lambda a, s: a["towns"] >= 20),
    ("ねこの友", lambda a, s: a["cat_joined"]),
    ("ぷるぷるの友", lambda a, s: bool(a["slime"])),
    ("にぎやかな一行", lambda a, s: len(party_of(a)) >= 3),
    ("季節の旅人", lambda a, s: len(a["events"]) >= 3),
    ("バグバスター", lambda a, s: a["kills"].get("バグの魔物", 0) >= 1),
    ("デバッグの達人", lambda a, s: a["kills"].get("バグの魔物", 0) >= 10),
    ("図鑑コンプリート", lambda a, s: zukan(a)[0] == zukan(a)[1]),
    ("石碑の語り部", lambda a, s: len(set(a["lore"])) >= len(LORE)),
    ("大陸をめぐった者", lambda a, s: region_of(journey(a))[1] >= 1),
]


def apply_outcome(adv, p, sid, n, now):
    """終わった出来事の結果を記録に足す。返り値はこの周期の結果（描画で使う）。"""
    kind, res = p["kind"], {"n": n}
    first = adv["steps"] < 0  # 旅の記録が無かった（入れ替えた直後）。今いる地方を知らせる
    before = region_of(journey(adv))
    adv["steps"] = journey(adv) + 1
    after = region_of(adv["steps"])
    if after != before or first:
        adv["last_region"] = {"t": now, "i": after[0], "lap": after[1]}
    if kind == "stele":
        key = f"{p['region']}-{p['lore_i']}"
        res["new"] = key not in adv["lore"]
        if res["new"]:
            adv["lore"].append(key)

    def kill(name, gold):
        adv["kills"][name] = adv["kills"].get(name, 0) + 1
        adv["gold"] += gold
        adv["earned"] += gold
    if kind == "battle" and p.get("trait") == "fast" and p["flee"]:
        pass  # 逃げられた
    elif kind == "battle":
        kill(p["ename"], p["exp"] * (p["jelly"][4] if p.get("base") == "ぷるぷる" else 1))
        if p.get("base") == "ぷるぷる" and p.get("slime_chance") and not adv["slime"]:
            adv["slime"] = p["ename"]
            res["slime_join"] = True
        if p["chest"]:
            if p["mimic"]:
                kill("はこおばけ", 0)
            if p["item"].endswith("ゴールド"):
                adv["gold"] += 20
                adv["earned"] += 20
            else:
                adv["items"][p["item"]] = adv["items"].get(p["item"], 0) + 1
    elif kind == "halloween":
        kill("かぼちゃおばけ", p["exp"] * 2)
        adv["items"]["おかし"] = adv["items"].get("おかし", 0) + 1
    elif kind == "golden" and not p["flee"]:
        kill("きんのぷるぷる", 100)
    elif kind == "dragon":
        kill("ちびドラゴン", 300)
    elif kind == "fishing":
        name = p["catch"][0]
        adv["fish"][name] = adv["fish"].get(name, 0) + 1
    elif kind == "traveler":
        if p["tip"] not in adv["tips"]:
            adv["tips"].append(p["tip"])
    elif kind == "merchant":
        item, price, sword = merchant_offer(adv, p)
        if adv["gold"] >= price:
            adv["gold"] -= price
            if sword:
                adv["sword"] += 1
            else:
                adv["items"][item] = adv["items"].get(item, 0) + 1
            res["bought"] = item
    elif kind == "puppy":
        adv["puppy"] += 1
        if adv["puppy"] >= PUPPY_JOIN and not adv["companion"]:
            adv["companion"] = {"sid": sid, "n": n}
            res["joined"] = True
    elif kind == "dig":
        name = p["find"][0]
        adv["digs"] += 1
        adv["items"][name] = adv["items"].get(name, 0) + 1
        if name == "ふるいコイン":
            adv["gold"] += 10
            adv["earned"] += 10
    elif kind == "cook":
        adv["dishes"][p["dish"]] = adv["dishes"].get(p["dish"], 0) + 1
    elif kind == "rain":
        adv["rains"] += 1
    elif kind == "town":
        adv["towns"] += 1
    elif kind == "cat":
        adv["cat"] += 1
        if adv["cat"] >= CAT_JOIN and not adv["cat_joined"]:
            adv["cat_joined"] = True
            res["joined"] = True
    elif kind == "newyear":
        if adv["otoshidama"] != today_str(now):
            adv["otoshidama"] = today_str(now)
            adv["gold"] += 50
            adv["earned"] += 50
    elif kind == "valentine":
        adv["items"]["チョコレート"] = adv["items"].get("チョコレート", 0) + 1
    elif kind == "tanabata":
        adv["wishes"] += 1
    elif kind == "fireworks":
        adv["fireworks"] += 1
    elif kind == "star":
        adv["wishes"] += 1
    elif kind == "xmas":
        adv["items"][p["item"]] = adv["items"].get(p["item"], 0) + 1
    # 今日のクエスト
    d, qk, qe, qn, qtext = daily_quest(now)
    q = adv["quest"] if isinstance(adv["quest"], dict) and adv["quest"].get("d") == d else {"d": d, "prog": 0, "done": False}
    hit = (qk == "kill" and kind in ("battle",) and p.get("base") == qe) or (qk == "fish" and kind == "fishing") \
        or (qk == "dig" and kind == "dig") or (qk == "cook" and kind == "cook")
    if hit and not q["done"]:
        q["prog"] += 1
        if q["prog"] >= qn:
            q["done"] = True
            adv["gold"] += 100
            adv["earned"] += 100
            adv["last_quest"] = {"t": now, "text": qtext}
    adv["quest"] = q
    # 冒険した日（連続日数）
    td = today_str(now)
    if td not in adv["days"]:
        adv["days"] = (adv["days"] + [td])[-30:]
    if kind in SEASON_EVENTS and kind not in adv["events"]:
        adv["events"].append(kind)
    check_titles(adv, now)
    return res


def record_boss(st, sid, rec, now):
    """バグの魔物を倒した記録（hook の記録の boss_down）を、1 度だけ冒険の記録に足す。"""
    down = rec.get("boss_down") if isinstance(rec, dict) else None
    if not (isinstance(down, (int, float)) and down > 0 and isinstance(sid, str) and SID_RE.match(sid)):
        return st
    if adv_of(st)["boss_done"].get(sid) == down:
        return st

    def change(adv):
        if adv["boss_done"].get(sid) == down:
            return False
        adv["boss_done"][sid] = down
        adv["kills"]["バグの魔物"] = adv["kills"].get("バグの魔物", 0) + 1
        adv["gold"] += 200
        adv["earned"] += 200
        check_titles(adv, now)
        return True
    return save_adv(st, change)


def save_adv(st, change):
    """state.json をロックして読み直し、change(adv) が True なら保存する。"""
    path = os.path.join(STATE_DIR, "state.json")
    try:
        os.makedirs(STATE_DIR, mode=0o700, exist_ok=True)
        with open(os.path.join(STATE_DIR, "lock"), "a") as lk:
            fcntl.flock(lk, fcntl.LOCK_EX)
            st = _read_state(path)
            adv = adv_of(st)
            if not change(adv):
                return st
            st = {**st, "adv": adv}
            tmp = os.path.join(STATE_DIR, f".state.{os.getpid()}.tmp")
            with open(tmp, "w") as fh:
                json.dump(st, fh)
            os.replace(tmp, path)
    except OSError:
        pass
    return st


def check_titles(adv, now):
    sk = streak(adv, now)
    for name, cond in TITLES:
        if name not in adv["titles"]:
            try:
                ok = cond(adv, sk)
            except Exception:
                ok = False
            if ok:
                adv["titles"].append(name)
                adv["last_title"] = {"t": now, "name": name}
                return  # 1 回に 1 つずつ知らせる


def party_of(adv):
    out = []
    if adv["companion"]:
        out.append("puppy")
    if adv["cat_joined"]:
        out.append("cat")
    if adv["slime"]:
        out.append("slime")
    return out


FOLLOW_TALK = {"puppy": "こいぬも かみついた！", "cat": "ねこが ひっかいた！", "slime": "なかまのぷるぷるが たいあたり！"}


def draw_follower(f, adv, who, moving, t, x=0):
    step = moving and t % 2 == 0
    if who == "puppy":
        f.blit(PUPPY_2 if step else PUPPY, x)
    elif who == "cat":
        f.blit(CAT_2 if step else CAT, x)
    elif who == "slime":
        pal = next((j[1] for j in JELLIES if j[0] == adv["slime"]), {})
        f.blit(_JELLY_2 if step else _JELLY, x, pal or None)


# 冒険は全部の窓で 1 つ（窓をいくつ開いても同じ騎士・同じ出来事で、進む速さは変わらない）。
# 出来事の種と「記録した周期」の印に、セッション ID の代わりにこの名前を使う。
# 経験値・バグの魔物・作業への反応は、今までどおり窓（セッション）ごと。
WORLD = "world"


def plan_for(now, sid, adv):
    seed = zlib.crc32(sid.encode())
    n, t = divmod(int(now) + seed % CYCLE, CYCLE)
    rng = random.Random(n * 7919 + seed)
    p = make_plan(rng, now)
    comp = adv["companion"]
    if p["kind"] == "puppy" and comp and not (comp.get("sid") == sid and comp.get("n") == n):
        p["kind"], p["stop"] = "cook", (12, 22)  # 仲間になった後は、こいぬとの出会いの代わりに料理
    p["region"], p["lap"] = region_of(journey(adv))
    boost = REGIONS[p["region"]][4]
    if p["kind"] == "battle" and boost and not p["shiny"] and p["base"] != "ぷるぷる" \
            and random.Random(n * 31 + 7).random() < 0.35:
        p["ename"] = p["base"] = boost  # 地方に多い敵
    r = adv["res"].get(sid)
    if p["kind"] == "cat" and adv["cat_joined"] and not (isinstance(r, dict) and r.get("n") == n and r.get("joined")):
        p["kind"], p["stop"] = "dig", (12, 22)  # 仲間になった後は、ねこの代わりに穴掘り
    return n, t, rng, p


def record_cycle(st, sid, now):
    """出来事が終わった周期を、1 度だけ記録に足して保存する。"""
    if not (isinstance(sid, str) and SID_RE.match(sid)):
        return st
    adv = adv_of(st)
    n, t, _, p = plan_for(now, sid, adv)
    r = adv["res"].get(sid)
    if t < p["stop"][1] or (isinstance(r, dict) and r.get("n") == n):
        return st
    path = os.path.join(STATE_DIR, "state.json")
    try:
        os.makedirs(STATE_DIR, mode=0o700, exist_ok=True)
        with open(os.path.join(STATE_DIR, "lock"), "a") as lk:
            fcntl.flock(lk, fcntl.LOCK_EX)
            st = _read_state(path)
            adv = adv_of(st)
            r = adv["res"].get(sid)
            if isinstance(r, dict) and r.get("n") == n:
                return st
            adv["res"][sid] = apply_outcome(adv, p, sid, n, now)
            live = st.get("sessions") if isinstance(st.get("sessions"), dict) else {}
            adv["res"] = {k: v for k, v in adv["res"].items() if k in live or k == sid}
            st = {**st, "adv": adv}
            tmp = os.path.join(STATE_DIR, f".state.{os.getpid()}.tmp")
            with open(tmp, "w") as fh:
                json.dump(st, fh)
            os.replace(tmp, path)
    except OSError:
        pass
    return st


def status_talk(adv, now):
    """歩きながら、冒険の記録を話す。"""
    out = []
    k = sum(adv["kills"].values())
    if k:
        out.append(f"これまでに {k} 体のモンスターをたおした")
    got, total = zukan(adv)
    out.append(f"図鑑は {got}/{total} 埋まった")
    d, qk, qe, qn, qtext = daily_quest(now)
    q = adv["quest"] if isinstance(adv["quest"], dict) and adv["quest"].get("d") == d else {"prog": 0, "done": False}
    out.append(f"きょうのクエスト: {qtext} " + ("（達成！）" if q["done"] else f"({q['prog']}/{qn})"))
    if adv["titles"]:
        out.append(f"『{adv['titles'][-1]}』の名にかけて！")
    sk = streak(adv, now)
    if sk >= 2:
        out.append(f"冒険は {sk} 日連続だ")
    nxt = adv["sword"] + 1
    if nxt < len(SWORDS):
        out.append(f"{SWORDS[nxt][0]}まで あと {max(0, SWORDS[nxt][1] - adv['gold'])}ゴールド")
    if adv["companion"]:
        out.append("こいぬと一緒だと 心強いな")
    return out


SPARKLE = [
    "Y..............Y",
    "................",
    "..Y.........Y...",
    "................",
    "Y..............Y",
    "................",
    "...............Y",
    "Y...............",
    "................",
    "..Y..........Y..",
] + ["................"] * 6


# ---------------------------------------------------------------- hook（作業への反応）
# settings.json の hook から `statusline-quest.py hook` で呼ばれる。何も出力せず、常に exit 0。
# 書くのは events/<session_id>.json だけ（イベントの種類・時刻・ツール名。ツールの中身は書かない）。
EVENTS_DIR = os.path.join(STATE_DIR, "events")
HOOK_MAP = {  # イベント → (種類, 作業中か。None は前の値のまま)
    "UserPromptSubmit": ("start", True),
    "PostToolUse": ("ok", None),
    "PostToolUseFailure": ("fail", None),
    "Notification": ("perm", None),
    "Stop": ("stop", False),
    "StopFailure": ("error", False),
}
BUSY_STALE = 1800  # 作業中の旗がこの秒数更新されなければ、落ちたセッションとみなす
IDLE_FALLBACK = 300  # 旗が立っていても、hook の記録も会話記録もこの秒数動かなければ暇とみなす（Esc の中断・権限の拒否で Stop が来ない場合）


BOSS_FAILS = 3     # ツールの失敗がこの回数続くと、バグの魔物があらわれる
BOSS_HP = 5        # 成功 1 回で 1 減る。失敗すると 1 回復する
BOSS_STALE = 3600  # この秒数なにも起きなければ、魔物は去る
BOSS_DOWN_SHOW = 10


def boss_step(old, kind, now):
    """前の記録とイベントから、失敗の連続数・魔物の状態を決める。"""
    fails = old.get("fails") if isinstance(old.get("fails"), int) else 0
    boss = old.get("boss") if isinstance(old.get("boss"), dict) else None
    if boss and not (isinstance(boss.get("hp"), int) and isinstance(boss.get("t"), (int, float))
                     and now - boss["t"] < BOSS_STALE):
        boss = None
    down = old.get("boss_down") if isinstance(old.get("boss_down"), (int, float)) else 0
    if kind == "fail":
        fails += 1
        if boss:
            boss = {"hp": min(BOSS_HP, boss["hp"] + 1), "t": now, "last": "fail"}
        elif fails >= BOSS_FAILS:
            boss, fails = {"hp": BOSS_HP, "t": now, "last": "appear"}, 0
    elif kind == "ok":
        fails = 0
        if boss:
            if boss["hp"] <= 1:
                boss, down = None, now
            else:
                boss = {"hp": boss["hp"] - 1, "t": now, "last": "ok"}
    elif kind == "start":
        fails = 0
    return {"fails": fails, "boss": boss, "boss_down": down}


def hook_main():
    try:
        data = json.loads(sys.stdin.read() or "{}")
        ev = data.get("hook_event_name")
        sid = data.get("session_id")
        if ev not in HOOK_MAP or not (isinstance(sid, str) and SID_RE.match(sid)):
            return
        if ev == "Notification" and data.get("notification_type") not in (None, "permission_prompt"):
            return
        kind, busy = HOOK_MAP[ev]
        now = time.time()
        os.makedirs(EVENTS_DIR, mode=0o700, exist_ok=True)
        path = os.path.join(EVENTS_DIR, sid + ".json")
        # 同じセッションの hook は同時に届くことがある（ツールの並列実行）。読み書きを順番待ちにする
        with open(os.path.join(EVENTS_DIR, ".lock"), "a") as lk:
            fcntl.flock(lk, fcntl.LOCK_EX)
            now = time.time()  # 順番が来てから時刻を取る（待つ前の時刻だと、先に書いた記録より古く見えて捨ててしまう）
            old = _read_state(path)
            if isinstance(old.get("t"), (int, float)) and old["t"] > now:
                return  # 後から届いた古いイベント
            if busy is None:
                busy = bool(old.get("busy", kind != "stop"))
                if kind in ("ok", "fail", "perm"):
                    busy = True
            tool = data.get("tool_name")
            rec = {"ev": kind, "t": now, "busy": busy,
                   "tool": clean(tool)[:40] if isinstance(tool, str) else ""}
            rec.update(boss_step(old, kind, now))
            tmp = os.path.join(EVENTS_DIR, f".{sid}.{os.getpid()}.tmp")
            with open(tmp, "w") as fh:
                json.dump(rec, fh)
            os.replace(tmp, path)
        if kind == "stop":  # 古い記録の掃除（14 日）
            for name in os.listdir(EVENTS_DIR):
                if name == ".lock":  # 順番待ちに使う（開くだけでは更新時刻が変わらない）
                    continue
                fp = os.path.join(EVENTS_DIR, name)
                try:
                    if now - os.stat(fp).st_mtime > KEEP_SESSION_SECS:
                        os.unlink(fp)
                except OSError:
                    pass
    except Exception:
        pass


def hook_record(sid):
    if not (isinstance(sid, str) and SID_RE.match(sid)):
        return None
    rec = _read_state(os.path.join(EVENTS_DIR, sid + ".json"))
    return rec if isinstance(rec.get("t"), (int, float)) else None


def _render_octant(self):
    cols = self.w // 2
    lines = []
    for ly in range(FIELD_H // 4):
        text_cells = {}
        if ly == 0:
            for tx, s in self.texts:
                pos = tx // 2
                for ch in s:
                    wd = 2 if unicodedata.east_asian_width(ch) in "WF" else 1
                    if pos + wd > cols:
                        break
                    text_cells[pos] = (ch, wd)
                    pos += wd
        out, cur, cx = [], None, 0
        while cx < cols:
            if cx in text_cells:
                ch, wd = text_cells[cx]
                out.append(f"\033[1;38;5;{self.fg};48;5;{self.grass}m{ch}")
                cur = None
                cx += wd
                continue
            cells = [(ly * 4 + r, cx * 2 + c) for r in range(4) for c in range(2)]
            px8 = [self.px[y][x] for y, x in cells]
            if any(yx in self.mask for yx in cells):
                # 絵のある升では、背景の模様（草の濃淡・花・小石）を地の色にそろえる
                px8 = [self.px[y][x] if (y, x) in self.mask else (self.grass if y < PATH_TOP else self.path)
                       for y, x in cells]
            fg, bg, bits = two_colors(px8, (self.grass, self.path))
            if (fg, bg) != cur:
                out.append(f"\033[0;38;5;{fg};48;5;{bg}m")
                cur = (fg, bg)
            out.append(OCTANT[bits])
            cx += 1
        out.append("\033[0m")
        lines.append("".join(out))
    return lines


Field.render_octant = _render_octant


def scene(now, sid, wcells, working, warn, st=None, rec=None):
    st = st or {}
    adv = adv_of(st)
    region, lap = region_of(journey(adv))
    THEME[:] = [theme_of(now), now, region]
    party = party_of(adv)
    # 仲間は全員、仲間になった順に騎士の後ろ（左）へ一列に並ぶ。草原が狭ければ入るだけ
    party = party[:max(0, (wcells - 64) // 16)]
    comp = bool(party)
    hx = 16 * len(party) if comp else 2
    tx = hx + 18  # 吹き出しの位置
    lv, lv_label, hpal, lvup = level_view(st, now, wcells)
    if not working:
        f = Field(wcells, 0)
        seasonal(f, now)
        for i, who in enumerate(party):
            draw_follower(f, adv, who, False, 0, hx - 16 * (i + 1))
        f.blit(HERO_SLEEP, hx, hpal)
        if rec and rec.get("ev") == "stop" and now - rec["t"] < 8:
            put_bubble(f, hx + 4, "ひと区切り！ おつかれさま" + (("  " + warn) if warn else ""), lv_label, wcells)
            return f
        if rec and rec.get("ev") == "error" and now - rec["t"] < 60:
            put_bubble(f, hx + 4, "うっ…エラーで止まってしまった", lv_label, wcells)
            return f
        f.blit(CAMPFIRE, hx + 16)
        put_bubble(f, hx + 4, "zZ" + (("  " + warn) if warn else ""), lv_label, wcells)
        return f

    n, t, rng, p = plan_for(now, sid, adv)
    res = adv["res"].get(sid) if isinstance(adv["res"].get(sid), dict) and adv["res"][sid].get("n") == n else {}
    ev = rec.get("ev") if rec else None
    age = now - rec["t"] if rec else 1e9
    # 歩きながらの独り言（時間帯・直前の道具・いつもの台詞）
    talk = [rng.choice(CHATTER)]
    ht = hour_talk(now)
    if ht and rng.random() < 0.3:
        talk = [ht]
    tool = (rec or {}).get("tool") or ""
    tt = "ふしぎな道具を使った" if tool.startswith("mcp__") else TOOL_TALK.get(tool)
    if tt and age < 60 and rng.random() < 0.5:
        talk = [tt]
    if rng.random() < 0.4:
        talk = [rng.choice(status_talk(adv, now))]
    if p.get("rtalk", 1) < 0.25:
        talk = [REGIONS[region][6][n % len(REGIONS[region][6])]]  # 地方の独り言
    if party and p.get("ptalk", 1) < 0.2:
        who = party[n % len(party)]
        talk = [PARTY_TALK[who][(n // 3) % len(PARTY_TALK[who])]]  # 仲間のようす
    chat_at = rng.randint(2, 8)
    ambient = rng.choice(["butterfly", "birds", None, None])

    contact = hx + 16  # 升の区切り（偶数）にそろえる
    far = wcells - 16
    s0, s1 = p["stop"]
    walked = t if t < s0 else (s0 if t < s1 else s0 + t - s1)
    f = Field(wcells, (n * CYCLE + walked) * 2)
    seasonal(f, now)

    hero = HERO_WALK[t % 2]
    bubble = ""
    if t < 12 and chat_at <= t < chat_at + 3:
        bubble = f"「{talk[0]}」"
    if p["kind"] == "rain" and 12 <= t < 22:
        rain(f, now)
    # ちょうちょ・鳥は、騎士や近づいてくる物より奥（右）を飛んでいる間だけ描く（重なると色が潰れる）
    vx = visitor_x(p["kind"], t, contact, far)
    clear = lambda x0, w: x0 >= contact + 24 and (vx is None or x0 + w <= vx - 2 or x0 >= vx + 28)
    if t < 12 and ambient == "butterfly":
        bx = far - 4 * t
        bx -= bx % 2
        if clear(bx, 10):
            f.blit(BUTTERFLY[t % 2], bx, dy=4)
    elif t < 12 and ambient == "birds":
        bx = far - 6 * t
        bx -= bx % 2
        if clear(bx, 20):
            f.blit(BIRDS[t % 2], bx, dy=4)
            f.blit(BIRDS[(t + 1) % 2], bx + 10, dy=4)
    boss = rec.get("boss") if rec and isinstance(rec.get("boss"), dict) and isinstance(rec["boss"].get("hp"), int) \
        and now - rec["boss"].get("t", 0) < BOSS_STALE else None
    down = rec.get("boss_down") if rec and isinstance(rec.get("boss_down"), (int, float)) else 0
    boss_bubble = None
    if boss or 0 <= now - down < BOSS_DOWN_SHOW:
        f = Field(wcells, (n * CYCLE) * 2)
        seasonal(f, now)
        hero, bubble = HERO_WALK[0], ""
        if boss:
            hp = max(0, min(BOSS_HP, boss["hp"]))
            bar = "■" * hp + "□" * (BOSS_HP - hp)
            last, bage = boss.get("last"), now - boss.get("t", 0)
            if last == "ok" and bage < 3:
                hero = HERO_ATTACK
                f.blit(flip(flash(BUG_BOSS)), contact)
                boss_bubble = f"やあっ！ バグの魔物に ダメージ！ HP{bar}"
            else:
                # 現れてから 4 秒は、右端から目の前へ近づいてくる
                bx = come(int(bage), 0, 4, contact, far) if last == "appear" and 0 <= bage < 4 else contact
                f.blit(flip(BUG_BOSS if t % 2 else BUG_BOSS_2), bx)
                if last == "appear" and bage < 8:
                    boss_bubble = f"バグの魔物があらわれた！ 失敗が続いている… HP{bar}"
                elif last == "fail" and bage < 4:
                    boss_bubble = f"バグの魔物の はんげき！ 力をつけた… HP{bar}"
                else:
                    boss_bubble = f"バグの魔物 HP{bar}  成功するたびに 攻撃！"
        else:
            if now - down < 2:
                f.blit(POOF, contact)
            boss_bubble = "バグの魔物をたおした！ 200ゴールド"
    else:
        hero, bubble = draw_episode(f, p, t, hero, bubble, contact, far, s1, now, adv, res)
    if p["kind"] == "battle" and 18 <= t < 22 and t % 2 == 1:
        if p.get("trait") == "strong":
            hpal = {**hpal, "B": PAL["R"], "b": PAL["h"], "S": 210}
        elif p.get("trait") == "poison":
            hpal = {**hpal, "S": 183}
    if comp:
        for i, who in enumerate(party):
            draw_follower(f, adv, who, t < s0 or t >= s1, t + i, hx - 16 * (i + 1))
        if p["kind"] in ("battle", "golden", "halloween") and t == 21 and not boss_bubble:
            bubble = FOLLOW_TALK[party[n % len(party)]]
    if p["kind"] == "battle" and res.get("slime_join") and s1 <= t < s1 + 4 and not boss_bubble:
        bubble = f"{p['ename']}が おきあがって なかまになった！"
    if p["kind"] in ("traveler", "merchant", "xmas", "town") and 9 <= t <= 24:
        tx = contact + 18  # 帽子・星が吹き出しに隠れないよう、右へずらす
    if p["kind"] == "dragon" and 12 <= t < 29:
        tx = contact + 26

    dy = 0
    if ev == "perm":
        # 許可待ち: 出来事をやめて、こちらを振り返って待つ
        f = Field(wcells, (n * CYCLE + walked) * 2)
        seasonal(f, now)
        hero = flip(HERO_WALK[0])
        bubble = "許可を待っています！"
    elif ev == "fail" and age < 4:
        hpal = {**hpal, "B": PAL["R"], "b": PAL["h"], "S": 210}
        bubble = "いてっ！" + (f" {rec.get('tool')}が失敗した" if rec.get("tool") else "")
    elif ev == "ok" and age < 2:
        f.blit(EXCLAIM, hx + 14)  # 「！」（跳ねると升からずれて色が潰れるので、記号で知らせる）
    elif ev == "start" and age < 4:
        bubble = "よし、行くぞ！"
    f.blit(hero, hx, hpal, dy)
    if boss_bubble and ev != "perm":
        bubble = boss_bubble
    lq, lt = adv["last_quest"], adv["last_title"]
    if isinstance(lq, dict) and 0 <= now - lq.get("t", 0) < 8:
        bubble = f"クエスト達成！「{lq.get('text', '')}」 100ゴールド"
    if isinstance(lt, dict) and 0 <= now - lt.get("t", 0) < 8:
        bubble = f"称号『{lt.get('name', '')}』を手に入れた！"
    lr = adv["last_region"]
    if isinstance(lr, dict) and isinstance(lr.get("i"), int) and 0 <= lr["i"] < len(REGIONS):
        age_r = now - lr.get("t", 0)
        if 0 <= age_r < 6:
            if lr["i"] == 0 and lr.get("lap", 0) >= 1:
                bubble = f"バグの王を ねむらせた！ {lr['lap'] + 1} 周目の旅が はじまる"
            else:
                bubble = f"第{lr['i'] + 1}章 {REGIONS[lr['i']][0]}に たどりついた！"
        elif 6 <= age_r < 14:
            bubble = REGIONS[lr["i"]][5][:40]
    if lvup:
        f.blit(SPARKLE, hx)
        bubble = f"レベルアップ！ Lv{lv} になった！"
    if warn and not bubble:
        bubble = warn
    put_bubble(f, tx, bubble, lv_label, wcells)
    return f


def make_plan(rng, now=0):
    """この周期の出来事と、その中の乱数を先にすべて決める（毎秒の起動で同じ結果になるように）。"""
    kind = os.environ.get("HERO_EPISODE")
    ws = episode_weights(now)
    r = rng.random() * sum(w for _, w in ws)
    for name, w in ws:
        r -= w
        if r < 0:
            break
    kind = kind if kind in dict(EPISODES) or kind in EXTRA_EPISODES else name
    p = {"kind": kind,
         "ename": rng.choice(sorted(ENEMIES)), "exp": rng.randint(3, 15), "dmg": rng.randint(5, 20),
         "chest": rng.random() < 0.4, "item": rng.choice(ITEMS), "flee": rng.random() < 0.5,
         "bite": rng.randint(16, 20), "catch": rng.choices(CATCHES, weights=[c[2] for c in CATCHES])[0],
         "tip": rng.choice(TIPS),
         "style": rng.choice(["sword", "sword", "magic", "critical"]),
         "enemy_hit": rng.random() < 0.5, "mimic": rng.random() < 0.2,
         "shop": rng.choice(SHOP), "broke": rng.random() < 0.3,
         "find": rng.choices(DIG_FINDS, weights=[d[2] for d in DIG_FINDS])[0], "dish": rng.choice(DISHES), "wish": rng.choice(WISHES),
         "shiny": rng.random() < 0.02, "inn": rng.random() < 0.5, "rumor": rng.choice(RUMORS),
         "slime_chance": rng.random() < 0.03, "bursts": [rng.randrange(40, 200) for _ in range(10)],
         "jelly": rng.choices(JELLIES, weights=[j[3] for j in JELLIES])[0],
         "lore_i": rng.randrange(3), "song": rng.randrange(len(SONGS)), "etalk": rng.randrange(3),
         "ptalk": rng.random(), "rtalk": rng.random()}
    p["base"] = p["ename"]
    p["trait"] = "normal"
    if kind == "battle" and p["ename"] == "ぷるぷる":
        p["ename"], p["trait"] = p["jelly"][0], p["jelly"][2]
    if kind == "battle" and p["shiny"] and p["ename"] in SHINY:
        p["ename"] = SHINY[p["ename"]][0]
    if kind == "golden":
        p["ename"], p["chest"] = "きんのぷるぷる", False
    if kind == "halloween":
        p["ename"] = p["base"] = "かぼちゃおばけ"
        p["chest"] = False
    if kind == "battle" and p["chest"] and p["mimic"]:
        p["stop"] = (18, 29)
    elif kind in ("battle", "golden", "halloween"):
        p["stop"] = (18, 27 if p["chest"] else 22)
    elif kind == "dragon":
        p["ename"], p["stop"] = "ちびドラゴン", (18, 29)
    elif kind == "fishing":
        p["stop"] = (12, p["bite"] + 4)
    elif kind in ("traveler", "merchant", "bard"):
        p["stop"] = (14, 25)
    elif kind == "stele":
        p["stop"] = (12, 24)
    elif kind == "puppy":
        p["stop"] = (14, 20)
    elif kind in ("dig", "cook"):
        p["stop"] = (12, 22)
    elif kind in ("rain", "xmas", "town", "newyear", "tanabata", "fireworks"):
        p["stop"] = (12, 24)
    elif kind in ("cat", "valentine"):
        p["stop"] = (12, 22)
    elif kind == "star":
        p["stop"] = (12, 20)
    return p


# 右端から来る物の時間（来始める秒, 着く秒）。鳥やちょうちょを重ねないために使う
VISIT = {"battle": (8, 18), "golden": (8, 18), "halloween": (8, 18), "dragon": (8, 18),
         "merchant": (6, 14), "puppy": (6, 14), "traveler": (6, 14),
         "fishing": (0, 12), "dig": (0, 12), "cook": (0, 12), "xmas": (0, 12), "cat": (0, 12),
         "newyear": (0, 12), "tanabata": (0, 12), "town": (0, 12), "stele": (0, 12), "bard": (6, 14)}


def visitor_x(kind, t, contact, far):
    """この秒に右端から来ている物の左端（来ていなければ None）。"""
    if kind not in VISIT:
        return None
    t0, t1 = VISIT[kind]
    if not t0 <= t < t1:
        return None
    return come(t, t0, t1, contact + (8 if kind == "dragon" else 0), far)


def come(t, t0, t1, contact, far):
    """t0 秒に右端の外（far+16）を出て、t1 秒に contact へ着く位置（升に合わせて偶数）。草原が広いほど速く来る。"""
    x = round(contact + (far + 16 - contact) * (t1 - t) / (t1 - t0))
    return x - x % 2


def draw_episode(f, p, t, hero, bubble, contact, far, s1, now=0, adv=None, res=None):
    adv = adv if adv is not None else adv_of({})
    res = res or {}
    kind = p["kind"]
    if kind in ("battle", "golden", "halloween"):
        ename = p["ename"]
        espr = ENEMIES.get(p.get("base", ename)) or SPECIAL_ENEMIES.get(ename) or ENEMIES["ぷるぷる"]
        shiny = kind == "battle" and p.get("shiny") and p.get("base") in SHINY
        epal = GOLD_PAL if kind == "golden" else (SHINY[p["base"]][1] if shiny else None)
        trait = p.get("trait", "normal")
        if p.get("base") == "ぷるぷる" and kind == "battle":
            epal = p["jelly"][1] or None
        fled = (kind == "golden" or trait == "fast") and p["flee"]
        if 8 <= t < 18:
            ex = come(t, 8, 18, contact, far)
            f.blit(flip(espr[t % 2]), ex, epal)
            bubble = ("めずらしい " if shiny else "") + f"{ename}があらわれた！" + ("　まぶしい！" if kind == "golden" else "") \
                + {"rare": "　おそろしい気配…", "hard": "　かたそうだ", "fast": "　すばしこそうだ"}.get(trait, "")
            et = ENEMY_TALK.get(p.get("base"))
            if t >= 15 and et and kind == "battle":
                bubble = ename + et[p.get("etalk", 0) % len(et)]
        elif 18 <= t < 22:
            if fled and t >= 20:
                hero = HERO_WALK[0]
                if t == 20:
                    f.blit(POOF, contact)
                bubble = f"{ename}は すばやく にげだした！" if trait == "fast" else f"{ename}はにげだした…"
            else:
                attack = t % 2 == 0
                hero = HERO_ATTACK if attack else HERO_WALK[0]
                magic = attack and p["style"] == "magic"
                hit = flash(espr[0]) if attack else espr[t % 2]
                f.blit(flip(hit), contact, {"W": PAL["O"]} if magic else (None if attack else epal))
                if not attack:
                    if trait == "strong":
                        bubble = f"{ename}の たいあたり！ {p['dmg']} のダメージ！ いたい！"
                    elif trait == "poison":
                        bubble = f"{ename}の どくのいき！ 顔色がわるくなった…"
                    elif trait == "heal":
                        bubble = f"{ename}は 傷をなおした"
                    else:
                        bubble = f"{ename}のこうげき！ " + (f"{p['dmg'] // 2} のダメージをうけた" if p["enemy_hit"] else "ひらりとかわした")
                elif trait == "hard" and t < 20:
                    bubble = f"かきん！ {ename}に 1 のダメージ…"
                elif trait == "hard":
                    bubble = f"会心のひとふり！ かたい{ename}を わった！"
                elif magic:
                    bubble = f"ほのおのまほう！ {ename}に {p['dmg'] * 2} のダメージ"
                elif p["style"] == "critical" and t == 20:
                    bubble = f"クリティカル！ {ename}に {p['dmg'] * 3} のダメージ"
                else:
                    bubble = f"やあっ！ {ename}に {p['dmg']} のダメージ"
        elif 22 <= t < 24 and not fled:
            if t == 22:
                f.blit(POOF, contact)
            gold = 100 if kind == "golden" else p["exp"] * (p["jelly"][4] if p.get("base") == "ぷるぷる" else (2 if kind == "halloween" else 1))
            bubble = f"{ename}をたおした！ {gold}ゴールド" + (" 大もうけだ！" if kind == "golden" else "")
            if kind == "halloween":
                bubble = "トリック・オア・トリート！ おかしを もらった"
        elif p["chest"] and p["mimic"] and 24 <= t < 29:
            hero = HERO_WALK[0]
            if t == 24:
                f.blit(CHEST_CLOSED, contact)
                bubble = "たからばこだ！"
            elif t < 27:
                f.blit(MIMIC, contact)
                bubble = "はこおばけだった！" if t == 25 else "はこおばけが かみついてきた！"
            elif t == 27:
                hero = HERO_ATTACK
                f.blit(flash(MIMIC), contact)
                bubble = "えいっ！ はこおばけをたおした！"
            else:
                bubble = f"はこおばけは {p['item']}を おとしていった"
        elif p["chest"] and 24 <= t < 27:
            hero = HERO_WALK[0]
            f.blit(CHEST_CLOSED if t == 24 else CHEST_OPEN, contact)
            bubble = "たからばこだ！" if t == 24 else f"{p['item']}をてにいれた！"
    elif kind == "fishing":
        b = p["bite"]
        if t < 12:
            f.blit(POND, come(t, 0, 12, contact, far))  # 歩きながら池が近づく
        elif 12 <= t < s1:
            f.blit(POND, contact)
            hero = HERO_WALK[0]
            if t < 14:
                bubble = "池だ。ひとやすみして つりをしよう"
            elif t < b:
                f.blit(BOBBER_UP, contact)
                bubble = "…" * (1 + t % 3)
            elif t == b:
                f.blit(BOBBER_DOWN, contact)
                bubble = "！ かかった！"
            else:
                name, color, _ = p["catch"]
                if color is None:
                    f.blit(BOOT, contact)
                    bubble = "ながぐつだ…　はずれ"
                else:
                    f.blit(FISH, contact, {"F": color})
                    bubble = f"{name}をつりあげた！" + (" 大当たり！" if name == "きんのコイ" else "")
    elif kind == "dragon":
        dx = contact + 8  # 炎を吐く間をあける
        if 8 <= t < 18:
            ex = come(t, 8, 18, dx, far)
            f.blit(flip(DRAGON if t % 2 else DRAGON_2), ex)
            bubble = "ちびドラゴンがあらわれた！ つよそうだ…" if t >= 14 else "なにか大きな影が…"
        elif 18 <= t < 26:
            r = (t - 18) % 4
            if r == 0:
                hero = HERO_ATTACK
                f.blit(flip(flash(DRAGON)), dx)
                bubble = f"やあっ！ ちびドラゴンに {p['dmg']} のダメージ"
            elif r == 1:
                hero = HERO_WALK[0]
                f.blit(flip(DRAGON_2), dx)
                f.blit(flip(FLAME), contact)
                bubble = "ちびドラゴンは ほのおをはいた！"
            elif r == 2:
                hero = HERO_ATTACK
                f.blit(flip(flash(DRAGON)), dx, {"W": PAL["O"]})
                bubble = f"ほのおのまほう！ {p['dmg'] * 2} のダメージ"
            else:
                hero = HERO_WALK[0]
                f.blit(flip(DRAGON), dx)
                bubble = "ちびドラゴンは こちらをにらんでいる…"
        elif 26 <= t < 29:
            hero = HERO_WALK[0]
            if t == 26:
                f.blit(POOF, dx)
            bubble = "ちびドラゴンをたおした！ 300ゴールド" if t < 28 else "すごい！ 伝説になれるかも"
    elif kind == "merchant":
        if 6 <= t < 14:
            f.blit(flip(MERCHANT), come(t, 6, 14, contact, far))
            bubble = "だれか来る…"
        elif 14 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(flip(MERCHANT), contact)
            item, price, sword = merchant_offer(adv, p)
            if t < 17:
                bubble = "たびの しょうにんに であった"
            elif t < 20:
                bubble = f"「{item}はいかが？ {price}ゴールドだよ」" + (" 「よく切れるよ」" if sword else "")
            elif adv["gold"] < price:
                bubble = f"おかねがたりない…（{adv['gold']}ゴールド） またこんど！"
            elif sword:
                bubble = f"{item}を手に入れた！ 剣が光っている…"
            else:
                bubble = f"{item}をかった！ 「まいどあり！」"
        elif t == 24:
            hero = HERO_WALK[0]
            f.blit(MERCHANT, contact)
            bubble = "「よい旅を！」"
        elif t > 24:
            f.blit(MERCHANT, contact + 2 * (t - 24))
    elif kind == "puppy":
        if 6 <= t < 14:
            f.blit(flip(PUPPY if t % 2 else PUPPY_2), come(t, 6, 14, contact, far))
            bubble = "こいぬが かけよってきた！"
        elif 14 <= t < 20:
            hero = HERO_WALK[0]
            f.blit(flip(PUPPY if t % 2 else PUPPY_2), contact)
            bubble = ["ワン！ ワンワン！", "なでなで…", "しっぽを ふっている", "ワン！"][(t - 14) % 4]
        elif t >= 20:
            f.blit(PUPPY if t % 2 else PUPPY_2, contact)
            if res.get("joined"):
                bubble = "こいぬが なかまになった！" if t < 25 else "これからは ずっと一緒だ"
            else:
                left = PUPPY_JOIN - adv["puppy"]
                bubble = "こいぬが ついてくる♪" if t < 27 else ("こいぬは おうちへ かえっていった" + (f"（あと {left} 回会えば…？）" if left > 0 else ""))
    elif kind == "dig":
        name, color, _ = p["find"]
        if t < 12:
            f.blit(DIG_MARK, come(t, 0, 12, contact, far))
        elif 12 <= t < 14:
            hero = HERO_WALK[0]
            f.blit(DIG_MARK, contact)
            bubble = "あやしい場所がある… 掘ってみよう"
        elif 14 <= t < 18:
            hero = HERO_ATTACK if t % 2 == 0 else HERO_WALK[0]
            f.blit(HOLE, contact)
            bubble = "ざくざく…"
        elif 18 <= t < 22:
            hero = HERO_WALK[0]
            f.blit(HOLE, contact)
            f.blit(FOUND, contact, {"F": color})
            bubble = f"{name}を ほりあてた！"
    elif kind == "cook":
        if t < 12:
            f.blit(CAMPFIRE, come(t, 0, 12, contact, far))
        elif 12 <= t < 22:
            hero = HERO_WALK[0]
            f.blit(CAMPFIRE, contact)
            if t < 14:
                bubble = "ひとやすみして 料理しよう"
            elif t < 18:
                f.blit(MEAT, contact)
                bubble = "じゅうじゅう…" + "♪" * (t % 2)
            else:
                bubble = f"{p['dish']}ができた！ おいしい！"
    elif kind == "rain":
        if 12 <= t < 24:
            hero = HERO_WALK[0]
            bubble = "にわか雨だ！" if t < 14 else ("雨宿りしよう…" if t < 22 else "雨があがった！")
    elif kind == "star":
        if 12 <= t < 20:
            hero = HERO_WALK[0]
            if 13 <= t < 16:
                sx = far - 16 * (t - 13)
                f.blit(STAR_STREAK, sx - sx % 2, dy=4)
            bubble = "あっ、流れ星だ！" if t < 16 else f"「{p['wish']}」"
    elif kind == "xmas":
        if t < 12:
            f.blit(TREE, come(t, 0, 12, contact, far))
        elif 12 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(TREE, contact)
            bubble = "クリスマスツリーだ！" if t < 16 else ("メリークリスマス！" if t < 20 else f"{p['item']}を プレゼントにもらった！")
    elif kind == "cat":
        joined_now = res.get("joined") or (not adv["cat_joined"] and adv["cat"] + 1 >= CAT_JOIN)
        if t < 12:
            f.blit(flip(CAT), come(t, 0, 12, contact, far))
        elif 12 <= t < 22:
            hero = HERO_WALK[0]
            f.blit(flip(CAT if t % 3 else CAT_2), contact)
            if t < 14:
                bubble = "ねこが ひなたぼっこしている"
            elif t < 18:
                bubble = ["にゃー", "なでなで…", "ごろごろ…", "にゃ？"][(t - 14) % 4]
            elif joined_now:
                bubble = "ねこが なかまになった！"
            else:
                left = CAT_JOIN - adv["cat"] - 1
                bubble = "ねこは どこかへ いってしまった" + (f"（あと {left} 回会えば…？）" if left > 0 else "")
        elif t >= 22 and joined_now:
            f.blit(CAT if t % 2 else CAT_2, contact)
    elif kind == "newyear":
        if t < 12:
            f.blit(KADOMATSU, come(t, 0, 12, contact, far))
        elif 12 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(KADOMATSU, contact)
            bubble = "門松だ" if t < 15 else ("あけましておめでとう！" if t < 19 else "お年玉を もらった！（1 日 1 回 50ゴールド）")
    elif kind == "valentine":
        if 12 <= t < 22:
            hero = HERO_WALK[0]
            hx2 = max(contact, far - 8 * (t - 12))
            f.blit(HEART, hx2 - hx2 % 2)
            bubble = "ハートが とんできた…？" if t < 16 else "チョコレートを もらった！ うれしい"
    elif kind == "tanabata":
        if t < 12:
            f.blit(TANZAKU, come(t, 0, 12, contact, far))
        elif 12 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(TANZAKU, contact)
            bubble = "ささかざりだ" if t < 15 else ("たんざくに ねがいごとを…" if t < 18 else f"「{p['wish']}」")
    elif kind == "fireworks":
        if 12 <= t < 24:
            hero = HERO_WALK[0]
            colors = [226, 213, 196, 51, 118]
            slots = max(3, (far - contact - 4) // 12)  # 花火どうしが重ならない枠（幅 12 ドット）
            base = p["bursts"][(t - 12) % 10]
            for i in range(3):
                bx = contact + 4 + 12 * ((base + i * (slots // 3)) % slots)
                f.blit(BURST, bx, {"F": colors[(t + i) % len(colors)]}, dy=4 if (t + i) % 2 else 0)
            bubble = "花火だ！" if t < 15 else ("たまやー！" if t % 4 < 2 else "かぎやー！")
    elif kind == "town":
        if t < 12:
            f.blit(HOUSE, come(t, 0, 12, contact, far))
        elif 12 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(HOUSE, contact)
            if t < 14:
                bubble = "むらに ついた"
            elif p["inn"]:
                bubble = "やどやに とまった…" if t < 17 else ("zZ… ぐっすり" if t < 21 else "げんき いっぱいだ！")
            else:
                bubble = f"むらびと「{p['rumor']}」"
    elif kind == "stele":
        if t < 12:
            f.blit(STELE, come(t, 0, 12, contact, far))
        elif 12 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(STELE, contact)
            lore = REGIONS[p["region"]][7][p["lore_i"]]
            if t < 15:
                bubble = "古い石碑が ある…"
            elif t < 22:
                bubble = lore
            else:
                bubble = "新しい言い伝えを 書きとめた" if res.get("new") else "前にも 読んだ言い伝えだ"
    elif kind == "bard":
        if 6 <= t < 14:
            f.blit(flip(WIZARD), come(t, 6, 14, contact, far), BARD_PAL)
            bubble = "どこからか 歌が聞こえる…"
        elif 14 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(flip(WIZARD), contact, BARD_PAL)
            if t < 16:
                bubble = "吟遊詩人「あなたの旅を 歌にしましょう」"
            else:
                names = {"puppy": "こいぬ", "cat": "ねこ", "slime": "ぷるぷる"}
                party = "・".join(names[w] for w in party_of(adv)) or "ひとり"
                reg, lap = p["region"], p["lap"]
                left = "まだ遠い" if reg < 4 else ("すぐそこ" if reg < 5 else "目の前")
                bubble = SONGS[p["song"]].format(
                    region=REGIONS[reg][0], kills=f"{sum(adv['kills'].values())} 体", sword=SWORDS[adv["sword"]][0],
                    left=left, party=party, gold=adv["gold"], lore=f"{len(set(adv['lore']))} こ 読んだ")
        elif t == 24:
            hero = HERO_WALK[0]
            f.blit(WIZARD, contact, BARD_PAL)
            bubble = "吟遊詩人「また どこかで」"
        elif t > 24:
            f.blit(WIZARD, contact + 2 * (t - 24), BARD_PAL)
    elif kind == "traveler":
        if 6 <= t < 14:
            f.blit(flip(WIZARD), come(t, 6, 14, contact, far))
            bubble = "だれか来る…"
        elif 14 <= t < 24:
            hero = HERO_WALK[0]
            f.blit(flip(WIZARD), contact)
            bubble = "たびの まほうつかいに であった" if t < 16 else f"「{p['tip']}」"
        elif t == 24:
            hero = HERO_WALK[0]
            f.blit(WIZARD, contact)
            bubble = "「では、よい旅を」"
        elif t > 24:
            f.blit(WIZARD, contact + 2 * (t - 24))
    return hero, bubble


# ---------------------------------------------------------------- 情報 2 行
RESET = "\033[0m"
DIM = "\033[2m"
BOLD = "\033[1m"
RED, GREEN, YELLOW, CYAN, MAGENTA = "\033[31m", "\033[32m", "\033[33m", "\033[36m", "\033[35m"


def clean(s):
    return "".join(ch for ch in str(s) if ch >= " " and ch != "\x7f")


def num(v):
    return v if isinstance(v, (int, float)) and not isinstance(v, bool) else None


def pct_color(p):
    return RED if p >= 80 else YELLOW if p >= 50 else GREEN


def fmt_dur(s):
    s = max(0, int(s))
    if s >= 86400:
        return f"{s // 86400}d{s % 86400 // 3600}h"
    if s >= 3600:
        return f"{s // 3600}h{s % 3600 // 60:02d}m"
    return f"{(s + 59) // 60}m"


def get(d, *path):
    for k in path:
        if not isinstance(d, dict):
            return None
        d = d.get(k)
    return d


def info_lines(data, now):
    cwd = get(data, "workspace", "current_dir") or data.get("cwd") or ""
    home = os.path.expanduser("~")
    disp = "~" + cwd[len(home):] if cwd == home or cwd.startswith(home + "/") else cwd
    branch = ""
    if cwd and os.path.isdir(cwd):
        try:
            r = subprocess.run(["git", "-C", cwd, "--no-optional-locks", "rev-parse", "--abbrev-ref", "HEAD"],
                               capture_output=True, text=True, timeout=0.5)
            if r.returncode == 0:
                branch = r.stdout.strip()
        except Exception:
            pass
    user = os.environ.get("USER") or ""
    host = os.uname().nodename.split(".")[0]

    l1 = f"[{BOLD}\033[30m\033[41m{clean(user)}@{clean(host)}{RESET} {clean(disp)}]"
    if branch:
        l1 += f"[{clean(branch)}]"
    wt = get(data, "workspace", "git_worktree")
    if wt:
        l1 += f"{DIM}(wt:{clean(wt)}){RESET}"
    l1 += " " + clean(get(data, "model", "display_name") or "")
    eff = get(data, "effort", "level")
    if eff:
        l1 += f" {DIM}effort:{RESET}{clean(eff)}"
    if data.get("fast_mode") is True:
        l1 += f" {YELLOW}⚡fast{RESET}"
    if get(data, "thinking", "enabled") is False:
        l1 += f" {DIM}no-think{RESET}"
    prn = get(data, "pr", "number")
    if isinstance(prn, int) and not isinstance(prn, bool):
        st = get(data, "pr", "review_state") or ""
        pc = {"approved": GREEN, "changes_requested": RED, "draft": DIM}.get(st, CYAN)
        l1 += f" {pc}PR#{prn}{' ' + clean(st) if st else ''}{RESET}"

    parts = []
    up = num(get(data, "context_window", "used_percentage"))
    if up is not None:
        p = max(0, min(100, round(up)))
        filled = (p * 8 + 50) // 100
        seg = f"ctx {pct_color(p)}{'▓' * filled}{'░' * (8 - filled)} {p}%{RESET}"
        if data.get("exceeds_200k_tokens") is True:
            seg += f" {RED}>200k{RESET}"
        parts.append(seg)
    for key, label, always in (("five_hour", "5h", True), ("seven_day", "週", False)):
        v = num(get(data, "rate_limits", key, "used_percentage"))
        if v is None:
            continue
        p = round(v)
        seg = f"{label} {pct_color(p)}{p}%{RESET}"
        ra = num(get(data, "rate_limits", key, "resets_at"))
        if ra is not None and (always or p >= 50):
            seg += f"{DIM}(残{fmt_dur(ra - now)}){RESET}"
        parts.append(seg)
    warm = get(data, "prompt_cache", "warm")
    if warm is True:
        exp_at = num(get(data, "prompt_cache", "expires_at"))
        left = exp_at - now if exp_at is not None else None
        seg = f"cache {YELLOW if left is not None and 0 < left < 120 else GREEN}温{RESET}"
        if left is not None and left > 0:
            seg += f"{DIM}(残{fmt_dur(left)}){RESET}"
        hr = num(get(data, "prompt_cache", "hit_ratio"))
        if hr is not None:
            seg += f" {DIM}hit{round(hr * 100)}%{RESET}"
        parts.append(seg)
    elif warm is False:
        parts.append(f"cache {CYAN}冷{RESET}")
    add = num(get(data, "cost", "total_lines_added")) or 0
    rem = num(get(data, "cost", "total_lines_removed")) or 0
    if add + rem > 0:
        parts.append(f"{GREEN}+{int(add)}{RESET}/{RED}-{int(rem)}{RESET}")
    dur = num(get(data, "cost", "total_duration_ms")) or 0
    if dur > 0:
        parts.append(f"{MAGENTA}{fmt_dur(dur / 1000)}{RESET}")
    return l1, f" {DIM}|{RESET} ".join(parts)


def warning(data):
    """状態に応じた勇者のひとこと（優先の高い順）。"""
    up = num(get(data, "context_window", "used_percentage"))
    r5 = num(get(data, "rate_limits", "five_hour", "used_percentage"))
    r7 = num(get(data, "rate_limits", "seven_day", "used_percentage"))
    if r5 is not None and r5 >= 90:
        return f"{RED}「5時間枠が尽きそうだ！」{RESET}"
    if up is not None and up >= 80:
        return f"{YELLOW}「荷物が重い…そろそろ /compact か」{RESET}"
    if r7 is not None and r7 >= 80:
        return f"{YELLOW}「今週の体力が残りわずか…」{RESET}"
    if r5 is not None and r5 >= 80:
        return f"{YELLOW}「5時間枠に気をつけよう」{RESET}"
    return ""


def is_working(data, now, rec=None):
    forced = os.environ.get("HERO_WORKING")
    if forced in ("0", "1"):
        return forced == "1"
    if rec is not None:
        if not rec.get("busy") or now - rec["t"] >= BUSY_STALE:
            return False
        last = rec["t"]
        tp = data.get("transcript_path")
        if isinstance(tp, str) and tp:
            try:
                last = max(last, os.stat(tp).st_mtime)
            except OSError:
                pass
        return now - last < IDLE_FALLBACK
    tp = data.get("transcript_path")
    if isinstance(tp, str) and tp:
        try:
            return now - os.stat(tp).st_mtime < WORK_SECS
        except OSError:
            return False
    return False


def hero_cells(cols):
    """草原の幅（文字数）。端末が広ければ広げる（上限 120）。"""
    return min(cols - 6, 120)


def put_bubble(f, tx, bubble, lv_label, wcells):
    """吹き出しとゴールド・レベル表示を草原の 1 行目に置く。吹き出しが収まらないときは、その間だけ表示を隠す。"""
    room = (wcells - tx) // f.tscale - 1
    lab = len(lv_label) + 2
    if bubble and disp_width(bubble) > room - lab:
        f.put_text(tx, bubble, limit=room)
        return
    f.put_text(wcells - (len(lv_label) + 1) * f.tscale, lv_label)
    if bubble:
        f.put_text(tx, bubble, limit=room - lab)


def main():
    try:
        data = json.loads(sys.stdin.read() or "{}")
        if not isinstance(data, dict):
            data = {}
    except Exception:
        data = {}
    try:
        now = int(os.environ.get("HERO_NOW") or time.time())
    except ValueError:
        now = int(time.time())

    out = []
    if os.environ.get("STATUSLINE_NO_HERO") != "1":
        try:
            cols = int(os.environ.get("COLUMNS") or 80)
        except ValueError:
            cols = 80
        wcells = hero_cells(cols)
        if wcells >= 40:
            sid = clean(data.get("session_id") or "")
            st = update_xp(data, now)
            rec = hook_record(data.get("session_id"))
            if is_working(data, now, rec):
                st = record_cycle(st, WORLD, now)
            st = record_boss(st, sid, rec, now)
            wpx = wcells * 2 if MODE == "octant" else wcells
            out.extend(scene(now, WORLD, wpx, is_working(data, now, rec), warning(data), st, rec).render())
    l1, l2 = info_lines(data, now)
    out.append(l1)
    if l2:
        out.append(l2)
    sys.stdout.write("\n".join(out) + "\n")


def book_main():
    """`statusline-quest.py book`: 冒険の記録を端末に一覧で出す。"""
    st = _read_state(os.path.join(STATE_DIR, "state.json"))
    adv = adv_of(st)
    now = time.time()
    xp = st.get("xp") if isinstance(st.get("xp"), int) else 0
    lv, into, need = level_of(xp)
    Y, C, G, D, R = "\033[1;33m", "\033[1;36m", "\033[32m", "\033[2m", RESET
    out = [f"{Y}━━━━━━━━━━━━ 冒険の書 ━━━━━━━━━━━━{R}",
           f"Lv{lv}  経験値 {xp}（次のレベルまで {need - into}）",
           f"ゴールド {adv['gold']}（これまでに稼いだ {adv['earned']}）"]
    nxt = adv["sword"] + 1
    out.append(f"剣: {SWORDS[adv['sword']][0]}" + (f"  {D}次は {SWORDS[nxt][0]}（{SWORDS[nxt][1]}ゴールド）{R}" if nxt < len(SWORDS) else "  （最強の剣！）"))
    names = {"puppy": "こいぬ", "cat": "ねこ", "slime": adv["slime"]}
    party = [names[w] for w in party_of(adv)]
    hint = []
    if not adv["companion"]:
        hint.append(f"こいぬに会った {adv['puppy']}/{PUPPY_JOIN} 回")
    if not adv["cat_joined"]:
        hint.append(f"ねこに会った {adv['cat']}/{CAT_JOIN} 回")
    out.append("仲間: " + ("・".join(party) if party else "まだいない") + (f"  {D}（{'、'.join(hint)}）{R}" if hint else ""))
    d, qk, qe, qn, qtext = daily_quest(now)
    q = adv["quest"] if isinstance(adv["quest"], dict) and adv["quest"].get("d") == d else {"prog": 0, "done": False}
    out.append(f"きょうのクエスト: {qtext} " + ("（達成！）" if q["done"] else f"({q['prog']}/{qn})"))
    out.append(f"冒険の連続日数: {streak(adv, now)} 日")
    out.append("")
    steps = journey(adv)
    ri, lap = region_of(steps)
    nxt_r = REGIONS[ri + 1][1] - steps % LAP if ri + 1 < len(REGIONS) else LAP - steps % LAP
    out.append(f"{C}旅の記録{R}  {lap + 1} 周目  第{ri + 1}章 {REGIONS[ri][0]}"
               + f"  {D}（次の地方まで あと約 {max(1, nxt_r) * CYCLE // 60} 分の作業）{R}")
    out.append(f"  {REGIONS[ri][5]}")
    read = set(adv["lore"])
    out.append(f"{C}石碑の言い伝え {len(read & {f'{i}-{j}' for i, j, _ in LORE})}/{len(LORE)}{R}")
    for i, j, text in LORE:
        if f"{i}-{j}" in read:
            out.append(f"  {G}{REGIONS[i][0]}{R} {text}")
    out.append("")
    got = [n for n, _ in TITLES if n in adv["titles"]]
    out.append(f"{C}称号 {len(got)}/{len(TITLES)}{R}")
    out.append("  " + "  ".join(f"『{n}』" for n in got) + (f"  {D}？？？ ×{len(TITLES) - len(got)}{R}" if len(got) < len(TITLES) else ""))
    zg, zt = zukan(adv)
    out.append(f"{C}図鑑 {zg}/{zt}{R}")
    mons = sorted(set(ENEMIES) | {"きんのぷるぷる", "ちびドラゴン", "はこおばけ", "バグの魔物"} | {v[0] for v in SHINY.values()} | JELLY_NAMES)
    for title, names, book in [("モンスター", mons, adv["kills"]), ("魚", [c[0] for c in CATCHES], adv["fish"]),
                               ("掘り出し物", [f[0] for f in DIG_FINDS], adv["items"])]:
        cells = [f"{n}×{book[n]}" if n in book else f"{D}？？？{R}" for n in names]
        out.append(f"  {G}{title}{R}: " + "  ".join(cells))
    others = {k: v for k, v in adv["items"].items() if k not in {f[0] for f in DIG_FINDS}}
    if others:
        out.append("持ち物: " + "  ".join(f"{k}×{v}" for k, v in sorted(others.items())))
    if adv["dishes"]:
        out.append("作った料理: " + "  ".join(f"{k}×{v}" for k, v in sorted(adv["dishes"].items())))
    out.append(f"覚えた小技: {len(adv['tips'])}/{len(TIPS)}  願いごと: {adv['wishes']} 回  雨宿り: {adv['rains']} 回")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    if sys.argv[1:] == ["hook"]:
        hook_main()
        sys.exit(0)
    if sys.argv[1:] == ["book"]:
        book_main()
        sys.exit(0)
    main()
