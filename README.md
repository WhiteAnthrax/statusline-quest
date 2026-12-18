# statusline-quest

[Claude Code](https://github.com/anthropics/claude-code) のステータスラインで、ドット絵の騎士が草原を冒険します。Claude が作業している間は歩いて戦い、手が空くと焚き火のそばで眠ります（会話の記録が 45 秒以上更新されなければ「手が空いた」と見なします。hook は要りません）。

![画面のイメージ](docs/screenshot.png)

[English](#english) follows the Japanese section.

## 画面の構成

上の画像は草原の絵だけを並べたものです。実際の画面は次の形になります。

| 行 | 中身 | `HERO_MODE=octant` | 指定なし |
|---|---|---|---|
| 草原 | 騎士・仲間・敵の絵。1 行目に吹き出しの台詞と、右端に `2687G Lv26 ████░░`（持っているゴールド・レベル・次のレベルまでの経験値。6 マスが全部埋まるとレベルが上がる） | 4 行 | 8 行 |
| 情報 1 | `[ユーザー@ホスト フォルダ][ブランチ]` モデル名・推論の設定 | 1 行 | 1 行 |
| 情報 2 | コンテキストの使用率・利用上限（5 時間・週）・キャッシュ・変更行数・経過時間 | 1 行 | 1 行 |

合計は `HERO_MODE=octant` で 6 行、指定なしで 10 行です。端末の幅が 46 桁より狭いと草原は出ず、情報の 2 行だけになります。吹き出しの台詞は 120 桁あれば切れずに出ます（狭いと末尾が切れます）。

## できること

- **大陸を旅する物語**: 舞台は「コードの大陸」。騎士は大陸をむしばむ「バグの王」を追って、作業した時間に応じて 6 つの地方（はじまりの草原・ささやきの森・こはくの砂丘・しろがね雪原・ほのおの山道・星ふる丘）を順に進む。地方ごとに草原の色・出やすい敵・独り言が変わり、章の物語は冒険の書で読める。最後の地方の先は 2 周目へ
- **30 秒ごとに出来事が 1 つ起きる**: 戦闘、釣り、古い石碑（地方の言い伝えを集められる。全 18 個）、吟遊詩人（騎士の冒険を歌にする）、旅の魔法使い（Claude Code の小技を教えてくれる）、旅の商人、こいぬ、ねこ、穴掘り、料理、にわか雨、村、ちびドラゴンなど。夜だけ流れ星、季節ごとに正月・バレンタイン・七夕・夏の花火・ハロウィン・クリスマスの行事も起きる
- **作業に反応する**（hook を入れたときだけ）: 反応の一覧は「入れ方」の手順 3 の表にあります。出来事・経験値・ゴールド・図鑑は hook が無くても動きます
- **育つ**: 経験値（変更した行数と、Claude が考えていた時間で増える）でレベルが上がり、鎧の色が変わる。ゴールドを貯めると、旅の商人からより強い剣を買える
- **集める**: 図鑑（敵・魚・掘り出し物の 31 種）、称号 31 種、仲間（こいぬ・ねこ・ぷるぷる＝スライム。出来事で何度も会うと仲間になり、仲間になった全員が騎士の後ろに並んでついてくる。ぷるぷるは色ごとに性質が違う）、毎日変わるクエスト
- **景色が変わる**: 昼・夕方・夜（ほたる）、冬は雪、4 月は桜

Claude Code を複数の窓で同時に使っても、冒険は 1 つです。どの窓にも同じ騎士と同じ出来事が出て、進む速さは窓の数で変わりません（作業への反応とバグの魔物は窓ごと、経験値は窓ごとの作業量の合計）。

吹き出しの台詞と冒険の書（図鑑などを一覧で見るコマンド。下の節）は日本語です。記録は `~/.claude/statusline-quest/state.json` に保存します。外部には何も送りません。

## 必要なもの

- Claude Code。2.1.352 で確かめました
- Python 3（標準ライブラリだけで動きます）。3.11・3.13・3.14 で確かめました。macOS の Command Line Tools に付く 3.9.6 でも動きました（`python3 --version` を実行して導入を促されたら、先に Command Line Tools を入れてください）
- 色を 256 色以上出せる端末。Linux と macOS（iTerm2）で確かめました。WSL は未確認です。Windows では動きません（ファイルのロックに `fcntl` を使うため）
- `HERO_MODE=octant`（推奨）を使う場合は、Unicode 16 の「オクタント」（U+1CD00〜）を描ける端末かフォント。Konsole 26.12 で描けることを確かめました。macOS の iTerm2 は、フォントを 1 つ足せば描けます（iTerm2 3.7.10 で確認。入れ方の手順 2）。macOS 標準の「ターミナル」は未確認です

## 入れ方

### Claude Code に頼むのがいちばん手軽

Claude Code に次の文を貼ると、下の「手で入れる」の手順 1〜3 の作業を代わりに進めてくれます。手で入れるときに間違えやすいのは、settings.json にすでにある設定との合成（既存の hook の配列への追記、カンマの過不足、元の `statusLine` の控え）です。ここも任せられます。

```text
https://github.com/WhiteAnthrax/statusline-quest を README に沿って入れて。README は https://raw.githubusercontent.com/WhiteAnthrax/statusline-quest/main/README.md を curl で取得して原文で読み、JSON は書き写さずにそのまま使って。本体は実行する前に中身を確かめて。~/.claude/settings.json は書き換える前に控えを取り、既存の hook は消さないで。作業への反応（hook）も入れて。オクタントが描けるかは私が画面で確かめるので、試し表示のコマンドを教えて、私が答えるまで statusLine は書かないで。描けなければ README の手順 2 のフォントの足し方を示して。フォントを足しても描けなければ HERO_MODE=octant を外して。
```

- hook が要らなければ、「作業への反応（hook）も入れて。」を消してから貼ってください。
- オクタントが描けるかどうかは、画面を見ている人にしか判断できません。そのため、答えを待つように頼んでいます。
- 開き直しは自分で行います。iTerm2（フォントを足したとき）と Claude Code（手順 4）は、Claude Code からは開き直せません。iTerm2 を開き直すと会話が止まります。元のフォルダに移ってから `claude --continue` で戻れば続けてもらえます（違う会話が開いたら `claude --resume` で選びます）。

### 手で入れる

1. 本体を置きます。1 ファイルの Python なので、使う前に開いて中身を確かめられます。

   ```sh
   curl -fsSL -o ~/.claude/statusline-quest.py https://raw.githubusercontent.com/WhiteAnthrax/statusline-quest/main/statusline-quest.py
   ```

2. 端末がオクタントを描けるかを先に試します。次の行で、ドットの四角が並べば描けています。

   ```sh
   printf '\U0001CD00\U0001CD01\U0001CD02\U0001CD03\n'
   ```

   四角（豆腐）や `?` が出たら、手元のフォントにオクタントが無いのがよくある原因です。macOS の iTerm2 なら、オクタントを持つフォント Cascadia Mono を入れると描けるようになります（iTerm2 3.7.10 と Cascadia Mono 2407.24 で確かめました。古い版を入れてある場合は更新してください）。Homebrew を使っている場合は次の 1 行で入ります。使っていない場合は、[Cascadia Code の配布ページ](https://github.com/microsoft/cascadia-code/releases)から zip を取り、中の `CascadiaMono.ttf` を開いて入れてください。

   ```sh
   brew install --cask font-cascadia-mono
   ```

   次に iTerm2 を開き直します。iTerm2 を終了すると、中で動いている Claude Code の会話も止まるので、区切りのよいところで行ってください（あとで `claude --continue` か `claude --resume` で再開できます）。⌘Q で終了して開き直したら、上の `printf` をもう一度試します。iTerm2 の設定は変えなくてかまいません。今のフォントに無い字は、入っているほかのフォントで自動的に補われます。

   フォントを足しても描けないときは、この README の以降の例（手順 2 の `statusLine`、手順 3 の後の完成形、手順 4 の確認コマンド）のすべてから `HERO_MODE=octant ` を外してください（草原が 8 行になります）。

   `~/.claude/settings.json` の最上位に、ステータスラインの設定を足します（前後のキーとの間にカンマが要ります。完成形は手順 3 の後の例を見てください）。

   ```json
   "statusLine": {
     "type": "command",
     "command": "HERO_MODE=octant python3 -I ~/.claude/statusline-quest.py",
     "refreshInterval": 1
   }
   ```

   - `statusLine` は 1 つしか置けません。すでにある場合は置き換わるので、元の設定を控えてから書き換えてください。
   - `refreshInterval` は描き直す間隔（秒）です。1 秒ごとに Python を 1 回起こします（1 回 0.1 秒ほど）。
   - `python3 -I` は、Python を周りの環境変数やフォルダの影響を受けない形で動かす指定です。

3. （任意）作業への反応を加えたい場合は、hook を足します。hook が無くても騎士は歩きます。

   | hook のイベント | 騎士の反応 |
   |---|---|
   | `UserPromptSubmit`（依頼を出した） | 「よし、行くぞ！」と言って歩き出す |
   | `PostToolUseFailure`（ツールが失敗した） | 「いてっ！」と赤く光る。3 回続くと**バグの魔物**が現れる |
   | `PostToolUse`（ツールが成功した） | 「！」が出る。バグの魔物がいれば攻撃し、5 回で倒す |
   | `Notification`（許可を待っている） | こちらを振り返って「許可を待っています！」と言う |
   | `Stop`（応答が終わった） | 「ひと区切り！ おつかれさま」と言って休む |
   | `StopFailure`（エラーで止まった） | 「うっ…エラーで止まってしまった」と言う |

   `settings.json` の `hooks` に、次の 6 つを足します。すでに同じイベント名がある場合は、そのイベントの配列（`[` と `]` の間）に、下の `{"hooks": [...]}` の塊を 1 つ足してください（既存の塊は消さない）。

   ```json
   "hooks": {
     "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}],
     "PostToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}],
     "PostToolUseFailure": [{"matcher": "*", "hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}],
     "Notification": [{"matcher": "permission_prompt", "hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}],
     "Stop": [{"hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}],
     "StopFailure": [{"hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}]
   }
   ```

   hook は何も出力しないので、会話には何も入りません。書き込むのは `~/.claude/statusline-quest/events/` の下の、セッションごとの小さな記録（イベントの種類・時刻・ツール名）だけです。依頼の文やコマンドの中身は記録しません。14 日より古い記録は自動で消えます。

   settings.json がまだ無い・空の場合の完成形は次のとおりです（hook は 2 つだけ書き、残りは同じ形で続けます）。

   ```json
   {
     "statusLine": {"type": "command", "command": "HERO_MODE=octant python3 -I ~/.claude/statusline-quest.py", "refreshInterval": 1},
     "hooks": {
       "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}],
       "Stop": [{"hooks": [{"type": "command", "command": "python3 -I ~/.claude/statusline-quest.py hook", "async": true, "timeout": 5}]}]
     }
   }
   ```

   書いた後は `python3 -m json.tool ~/.claude/settings.json > /dev/null && echo OK` で、JSON として正しいかを確かめられます。

4. Claude Code を開き直してください。草原と情報の 2 行が出れば成功です。何も出ないときは、次で単体で動くかを試してください（草原の絵が出れば本体は動いています）。

   ```sh
   echo '{}' | COLUMNS=100 HERO_MODE=octant python3 -I ~/.claude/statusline-quest.py
   ```

   よくある原因は、`python3` が無い、settings.json の JSON の誤り（カンマの過不足）、端末の幅が 46 桁より狭い、のどれかです。

## 冒険の書

図鑑・称号・仲間・持ち物を一覧で見られます。

```sh
python3 -I ~/.claude/statusline-quest.py book
```

## 設定

| 環境変数 | 意味 |
|---|---|
| `HERO_MODE=octant` | 1 文字に 2×4 ドットを詰めて、草原を 4 行にする（指定なしは 8 行） |
| `STATUSLINE_NO_HERO=1` | 草原を出さず、情報の 2 行だけにする |
| `HERO_STATE_DIR=<フォルダ>` | 記録の保存先を替える |

環境変数は、`HERO_MODE=octant python3 …` のように `command` の先頭に付けます。`HERO_STATE_DIR` を使うときは、ステータスライン・6 つの hook・`book` のすべてに同じ値を付けてください。付け忘れたものは既定の場所に記録を書くので、記録が分かれます。

## 更新と消し方

- **更新**: 入れ方の手順 1 をもう一度流します。記録はそのまま引き継がれます。
- **消し方**: 次の 3 つを消します。
  1. `settings.json` の `statusLine` と、足した 6 つの hook（控えておいた元の `statusLine` があれば戻す）
  2. 本体 `~/.claude/statusline-quest.py`
  3. 記録のフォルダ `~/.claude/statusline-quest/`（`HERO_STATE_DIR` で替えた場合はそのフォルダ）

## 遊びの仕組みのヒント

村で聞ける村人のうわさにも出てきます。ネタばらしなので、知りたくない人は飛ばしてください。

- しろいぷるぷるは、とてもかたい
- こいぬは、何度も会うとなつく
- 商人は、お金があるとよい剣を出す
- 掘ると、でんせつのたまごが出ることもある

## ライセンス

MIT（[LICENSE](LICENSE)）。ドット絵と台詞はすべてこのリポジトリのためのオリジナルです。

---

## English

A pixel-art knight goes on an adventure in your [Claude Code](https://github.com/anthropics/claude-code) status line. He walks and fights while Claude is working, and sleeps by a campfire when it is idle (idle = the session transcript has not changed for 45 seconds; no hooks needed).

**Note: all in-game text (speech bubbles, the adventure log) is in Japanese.**

### Layout

The screenshot above shows only the field. The real status line looks like this:

| Rows | Content | `HERO_MODE=octant` | default |
|---|---|---|---|
| Field | Knight, companions and enemies. Speech bubble on the first row; at the right end, `2687G Lv26 ████░░` (gold, level, and experience toward the next level: the level goes up when all six blocks are filled) | 4 | 8 |
| Info 1 | `[user@host dir][branch]` model, reasoning effort | 1 | 1 |
| Info 2 | Context usage, usage limits (5-hour / weekly), cache, changed lines, elapsed time | 1 | 1 |

That is 6 rows with `HERO_MODE=octant` and 10 rows by default. The field is hidden when the terminal is narrower than 46 columns. Speech bubbles fit completely at 120 columns; narrower terminals cut off the end.

### Features

- **A journey across a continent**: the knight chases the Bug King across six regions (meadow, whispering forest, amber dunes, silver snowfield, fire mountain path, starfall hill), advancing with the time you spend working. Each region has its own colors, enemies and chatter, and its chapter of the story is in the adventure log. After the last region, a new lap begins.
- **An event every 30 seconds**: battles, fishing, ancient steles (collect 18 pieces of regional lore), a bard who turns your adventure into song, a wandering wizard who shares Claude Code tips, a merchant, a puppy, a cat, digging, cooking, rain showers, villages, a baby dragon, and more. Shooting stars at night, plus seasonal events (New Year, Valentine's Day, Tanabata, summer fireworks, Halloween, Christmas).
- **Reacts to your session** (only with the hooks installed): see the table in step 3 of Install. Events, experience, gold and the collection work without hooks.
- **Progression**: experience (from changed lines and Claude's thinking time) raises your level and changes the armor color. Save gold to buy stronger swords from the merchant.
- **Collections**: a collection of 31 entries (enemies, fish and finds), 31 titles, companions (puppy, cat, slime; meet one often enough and it joins you, and every companion follows behind the knight; each slime color has its own trait) and a daily quest.
- **Scenery**: day, evening and night (with fireflies), snow in winter, cherry blossoms in April.

If you run Claude Code in several terminals, they all share one adventure: every window shows the same knight and the same events, and extra windows do not speed it up (session reactions and the Bug Monster are per window; experience adds up across windows).

Progress is saved to `~/.claude/statusline-quest/state.json`. Nothing is sent anywhere.

### Requirements

- Claude Code (tested on 2.1.352)
- Python 3, standard library only (tested on 3.11, 3.13 and 3.14; also works with 3.9.6, the one that comes with the macOS Command Line Tools; if `python3 --version` asks you to install them, do that first)
- A terminal with at least 256 colors. Tested on Linux and macOS (iTerm2); WSL is untested. Windows is not supported (it uses `fcntl` for file locking).
- For `HERO_MODE=octant` (recommended), a terminal or font that renders Unicode 16 octants (U+1CD00–). Verified on Konsole 26.12. iTerm2 on macOS works after adding one font (verified on iTerm2 3.7.10; see step 2 of Install). The macOS Terminal app is untested.

### Install

#### Easiest: ask Claude Code

Paste the following into Claude Code and it will do the work of steps 1–3 below for you. The error-prone part of a manual install is merging into an existing `settings.json` (appending to existing hook arrays, getting the commas right, backing up your old `statusLine`), and Claude Code can handle that too.

```text
Install https://github.com/WhiteAnthrax/statusline-quest following its README. Fetch https://raw.githubusercontent.com/WhiteAnthrax/statusline-quest/main/README.md with curl and read it verbatim; use its JSON as is instead of retyping it. Read the script before running it. Back up ~/.claude/settings.json before changing it, and keep my existing hooks. Also add the optional hooks. I will check on screen whether octants render, so tell me the test command and do not write statusLine until I answer. If octants don't render, show me how to add a font as in step 2 of the README. If they still don't render after that, drop HERO_MODE=octant.
```

- If you don't want the hooks, delete "Also add the optional hooks." before pasting.
- Only the person looking at the screen can tell whether octants render, so the prompt asks Claude Code to wait for your answer.
- You do the restarts yourself: Claude Code cannot restart iTerm2 (after adding a font) or itself (step 4). Restarting iTerm2 stops the session; go back to the same folder and run `claude --continue` and it will carry on (if a different session opens, pick the right one with `claude --resume`).

#### Manual install

1. Download the script (a single Python file you can read before using):

   ```sh
   curl -fsSL -o ~/.claude/statusline-quest.py https://raw.githubusercontent.com/WhiteAnthrax/statusline-quest/main/statusline-quest.py
   ```

2. Check that your terminal renders octants: `printf '\U0001CD00\U0001CD01\U0001CD02\U0001CD03\n'` should print dot patterns. If you see boxes or `?`, the usual cause is that none of your fonts has octant glyphs. On macOS with iTerm2, install Cascadia Mono, which includes them (verified on iTerm2 3.7.10 with Cascadia Mono 2407.24; update it if you have an older version). With Homebrew, run the line below; otherwise download the zip from the [Cascadia Code releases](https://github.com/microsoft/cascadia-code/releases) and open `CascadiaMono.ttf` to install it.

   ```sh
   brew install --cask font-cascadia-mono
   ```

   Next, restart iTerm2. Quitting it also stops any Claude Code session running inside, so do this at a good stopping point (resume later with `claude --continue` or `claude --resume`). Quit with ⌘Q, reopen it and run the `printf` line again. No iTerm2 settings need to change: missing characters are filled in from other installed fonts automatically.

   If octants still do not render, drop `HERO_MODE=octant ` from every command below (the `statusLine` in this step and the test command in step 4); the field becomes 8 rows tall.

   Add this to the top level of `~/.claude/settings.json` (mind the commas between keys):

   ```json
   "statusLine": {
     "type": "command",
     "command": "HERO_MODE=octant python3 -I ~/.claude/statusline-quest.py",
     "refreshInterval": 1
   }
   ```

   - Only one `statusLine` is allowed, so an existing one will be replaced. Back it up first.
   - `refreshInterval` is in seconds; each refresh starts Python once (about 0.1 s). `-I` runs Python isolated from environment variables and the current folder.

3. (Optional) To make the knight react to your session, add the six hooks shown in [step 3 of the Japanese section](#入れ方) (the JSON block is language-neutral). If an event already exists in your `hooks`, append one `{"hooks": [...]}` element to its array instead of replacing it.

   | Hook event | Reaction |
   |---|---|
   | `UserPromptSubmit` | Cheers and starts walking |
   | `PostToolUseFailure` | Flashes red. Three failures in a row summon the **Bug Monster** |
   | `PostToolUse` | A "!" pops up; attacks the Bug Monster if present (five hits defeat it) |
   | `Notification` (permission prompt) | Turns around and says it is waiting for permission |
   | `Stop` | Says "good work" and takes a break |
   | `StopFailure` | Says it stopped on an error |

   The hooks print nothing, so nothing is added to the conversation. They only write a small per-session record (event type, time, tool name) under `~/.claude/statusline-quest/events/`. Prompts and command contents are never recorded. Records older than 14 days are deleted automatically.

4. Restart Claude Code. You should see the field and the two info lines. If nothing appears, test the script alone with `echo '{}' | COLUMNS=100 HERO_MODE=octant python3 -I ~/.claude/statusline-quest.py`, then check that `python3` exists, that `settings.json` is valid JSON (`python3 -m json.tool ~/.claude/settings.json`), and that the terminal is at least 46 columns wide.

### Adventure log

Shows your bestiary, titles, companions and items:

```sh
python3 -I ~/.claude/statusline-quest.py book
```

### Options

| Variable | Meaning |
|---|---|
| `HERO_MODE=octant` | Pack 2×4 dots per cell for a 4-row field (default: 8 rows) |
| `STATUSLINE_NO_HERO=1` | Hide the field and show only the two info lines |
| `HERO_STATE_DIR=<dir>` | Change where progress is saved |

Put variables in front of the command, like `HERO_MODE=octant python3 …`. If you use `HERO_STATE_DIR`, set the same value on the status line, all six hooks and `book`; otherwise records end up split between two places.

### Update and uninstall

- **Update**: run step 1 again. Your progress is kept.
- **Uninstall**: remove the `statusLine` (restore your backup if you had one) and the six hooks from `settings.json`, delete `~/.claude/statusline-quest.py`, and delete the `~/.claude/statusline-quest/` folder (or your `HERO_STATE_DIR`).

### Hints (spoilers)

Villagers in the village also share these as rumors.


- The white slime is very tough.
- The puppy warms up to you if you meet it many times.
- The merchant offers better swords when you have more gold.
- Digging may turn up a legendary egg.

### License

MIT (see [LICENSE](LICENSE)). All pixel art and text are original to this repository.
