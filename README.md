# statusline-quest

[Claude Code](https://github.com/anthropics/claude-code) のステータスラインで、ドット絵の騎士が草原を冒険します。Claude が作業している間は歩いて戦い、手が空くと焚き火のそばで眠ります（会話のログが 45 秒以上更新されなければ「手が空いた」と見なします。hook は要りません）。

![画面のイメージ](docs/screenshot.png)

[English](#english) follows the Japanese section. The game itself also speaks English: set `HERO_LANG=en`.

## いちばん簡単な入れ方

Claude Code に頼むのがいちばん手軽です。貼る文は「[Claude Code に頼む](#claude-code-に頼む)」にあります。知らない README の指示を Claude に実行させることになるので、settings.json を書き換える前に中身を見せてもらうと安心です。

## 画面の構成

上の画像は草原の絵だけを並べたものです。実際の画面は次の形になります。

| 行 | 中身 | `HERO_MODE=octant` | 指定なし |
|---|---|---|---|
| 草原 | 騎士・仲間・敵の絵。1 行目に吹き出しの台詞と、右端に `騎士 HP64/64 MP16/16 1396G Lv10 ████░░`（職業・HP・MP・持っているゴールド・レベル・次のレベルまでの経験値）。戦いの間は自分の HP と敵の残り体力だけになる | 4 行 | 8 行 |
| 情報 1 | `[ユーザー@ホスト フォルダ][ブランチ]` モデル名・推論の設定 | 1 行 | 1 行 |
| 情報 2 | コンテキストの使用率・利用上限（5 時間・週）・キャッシュ・変更行数・経過時間 | 1 行 | 1 行 |

合計は `HERO_MODE=octant` で 6 行、指定なしで 10 行です。端末の幅が 46 桁より狭いと草原は出ず、情報の 2 行だけになります。吹き出しの台詞は 120 桁あれば切れずに出ます（狭いと末尾が切れます）。

## できること

- **大陸を旅する物語**: 舞台は「コードの大陸」。騎士は大陸をむしばむ「バグの王」を追って、作業した時間に応じて 6 つの地方（はじまりの草原・ささやきの森・こはくの砂丘・しろがね雪原・ほのおの山道・星ふる丘）を順に進む。地方ごとに草原の色・出やすい敵・独り言が変わり、章の物語は冒険の書で読める。最後の地方の先は 2 周目へ
- **30 秒ごとに出来事が 1 つ起きる**: 戦闘、釣り、古い石碑（地方の言い伝えを集められる。全 480 個。まだ読んでいないものから見つかる）、吟遊詩人（騎士の冒険を歌にする）、旅の魔法使い（Claude Code の小技を教えてくれる）、旅の商人、こいぬ、ねこ、穴掘り（むかしのバグレポートが出ると、中身が読める。全 30 通）、料理（地方ごとの名物もある）、にわか雨、村、ちびドラゴンなど。夜だけ流れ星とふくろう、季節ごとに正月・バレンタイン・七夕・夏の花火・ハロウィン・クリスマスの行事も起きる
- **作業に反応する**（hook を入れたときだけ）: 反応の一覧は「入れ方」の手順 3 の表にあります。出来事・経験値・ゴールド・図鑑は hook が無くても動きます
- **冒険者の一生**: HP・MP・毒・怪我があり、HP が尽きるとその冒険者は永久に倒れる。次の代は別の職業・名前で旅を受けつぐ（くわしくは「[冒険者の一生](#冒険者の一生)」）
- **育つ**: 経験値（変更した行数と、Claude が考えていた時間で増える）でレベルが上がる。ゴールドを貯めると、旅の商人からより強い剣を買える。「ほしのかけら」で剣を、「ひかるいし」で鎧を、村のかじ屋がきたえてくれる
- **地方の主とバグの王**: 6 つの地方の終わりに主が待ち、勝つまで次へ進めない。最後はバグの王との決戦で、冒険者たちが旅の途中で選んだ道によって結末が 3 通りに分かれる
- **ダンジョン**: ときどき（作業 4 時間に 1 回ほど）、地方ごとのダンジョン（古井戸の底・古木のうろ・砂に沈んだ神殿・氷の洞窟・溶岩の坑道・星の地下迷宮）の入口が見つかることがある。中は 2〜10 部屋で、入るたびに長さが変わる。部屋ごとに戦い・宝箱（中身は宝のこともあれば、はこおばけのことも）・罠・ふしぎな泉・休憩が待ち、いちばん奥の主を倒すと宝物庫にたどり着く。宝物庫では、そのダンジョンにしかない宝（ふしぎな力を持つ）が手に入る。中にいる間は旅が進まない。拾った物は外に出たときに持ち帰る。弱っているときは入らず、危なくなると引きかえす
- **分かれ道**: ときどき二択に出会い、冒険者が自分で決める。騎士や僧侶はなさけ深く、盗賊はちゃっかりしている
- **集める**: 図鑑 71 種（敵・主・魚・掘り出し物）、称号 45 種、仲間 6 種、毎日変わるクエスト
- **仲間**: こいぬ・ねこ・ぷるぷる（スライム）・ふくろう・ちびドラゴン・ようせい。どの仲間も、何度か出会ったあと、運がよければ加わる（すぐには そろわない）。一緒に歩くほどきずなが深まる（Lv10 まで。作業 1 日ぶんほどでは届かない）。こいぬは一緒に攻撃し、ねこは物を拾い、ぷるぷるは盾になり、ふくろうは攻撃をよけさせ、ちびドラゴンは火をふき、ようせいは戦いのあと傷を癒やす
- **景色が変わる**: 地方ごとに 4 つの場所（風車の丘、きのこの谷、オアシス、かまくらの村、ようがんの川、城の見える丘など、全 24 か所）があり、10 分ほど歩くと次の場所へ移る。昼・夕方・夜（ほたる）、4 月は桜。冬は雪が降り、1 時間ほどかけて少しずつ積もり、やむととけていく（ほのおの山道では積もらない）

Claude Code を複数の窓で同時に使っても、冒険は 1 つです。どの窓にも同じ騎士と同じ出来事が出て、進む速さは窓の数で変わりません（作業への反応とバグの魔物は窓ごと、経験値は窓ごとの作業量の合計）。

吹き出しの台詞と冒険の書（図鑑などを一覧で見るコマンド。下の節）は日本語です。冒険の記録（レベル・図鑑など）は `~/.claude/statusline-quest/state.json` に保存します。外部には何も送りません。

## 必要なもの

- Claude Code。2.1.352 で確かめました（これより古い版では、一部の設定が効かない可能性があります【要確認】）
- Linux（x86-64・ARM64）か macOS（Apple シリコン・Intel）。4 種類とも、GitHub Actions のそれぞれの環境で、起動・描画・hook・記録が動くことを自動テストしています。Claude Code に入れて使って確かめたのは Linux x86-64 だけです（macOS の iTerm2 での表示は、同じ出力の旧 Python 版で確かめました）。Windows では動きません（WSL は未確認）
- 色を 256 色以上出せる端末。Linux と macOS（iTerm2）で確かめました
- `HERO_MODE=octant`（推奨）を使う場合は、Unicode 16 の「オクタント」（U+1CD00〜）を描ける端末かフォント。Konsole 26.12 で描けることを確かめました。macOS の iTerm2 は、フォントを 1 つ足せば描けます（iTerm2 3.7.10 で確認。入れ方の手順 2）。macOS 標準の「ターミナル」は未確認です
- 入れるときに `curl` と、ハッシュを確かめる `sha256sum`（Linux）か `shasum`（macOS）

Go で書いた 1 つの実行ファイルで、Python などは要りません。1 秒ごとに 1 回起動し、1 回にかかる CPU 時間は 3〜4 ミリ秒ほどです（Linux x86-64 で測定）。

## 入れ方

実行ファイルと冒険の記録は、どちらも `~/.claude/statusline-quest/` の下に置きます。以前の Python 版（`~/.claude/statusline-quest.py`）を使っている人は、先に「[Python 版から移る場合](#python-版から移る場合)」を読んでください。

### Claude Code に頼む

Claude Code に次の文を貼ると、下の「手で入れる」の手順 1〜3 の作業を代わりに進めてくれます。手で入れるときに間違えやすいのは、settings.json にすでにある設定との合成（既存の hook の配列への追記、カンマの過不足、元の `statusLine` の控え）です。ここも任せられます。

```text
https://github.com/WhiteAnthrax/statusline-quest を README に沿って入れて。README は https://raw.githubusercontent.com/WhiteAnthrax/statusline-quest/main/README.md を curl で取得して原文で読み、JSON は書き写さずにそのまま使って。実行ファイルは README の手順 1 のとおり SHA256SUMS と照合してから置いて。~/.claude/settings.json は書き換える前に控えを取り、既存の hook は消さないで。作業への反応（hook）も入れて。オクタントが描けるかは私が画面で確かめるので、試し表示のコマンドを教えて、私が答えるまで statusLine は書かないで。描けなければ README の手順 2 のフォントの足し方を示して。フォントを足しても描けなければ HERO_MODE=octant を外して。
```

- hook が要らなければ、「作業への反応（hook）も入れて。」を消してから貼ってください。
- オクタントが描けるかどうかは、画面を見ている人にしか判断できません。そのため、答えを待つように頼んでいます。
- 開き直しは自分で行います。iTerm2（フォントを足したとき）と Claude Code（手順 4）は、Claude Code からは開き直せません。iTerm2 を開き直すと会話が止まります。元のフォルダに移ってから `claude --continue` で戻れば続けてもらえます（違う会話が開いたら `claude --resume` で選びます）。

### 手で入れる

1. **実行ファイルを置きます。** 次をまとめて、bash か zsh の端末に貼り付けます。OS と CPU に合ったファイルを [リリース](https://github.com/WhiteAnthrax/statusline-quest/releases/latest) から取り、一緒に置いてある `SHA256SUMS`（ハッシュの一覧）と照らし合わせてから、`~/.claude/statusline-quest/bin/statusline-quest` に置きます。ハッシュが合わなければ、何も置かずに止まります（この照合で分かるのは、取ってくる途中でファイルが壊れていないかまでです。リリースそのものが差し替えられた場合は防げません）。

   ```sh
   (
     set -e
     os=$(uname -s | tr '[:upper:]' '[:lower:]')
     case "$(uname -m)" in
       x86_64|amd64) arch=amd64 ;;
       arm64|aarch64) arch=arm64 ;;
       *) echo "この CPU 用の実行ファイルはありません: $(uname -m)" >&2; exit 1 ;;
     esac
     f=statusline-quest-$os-$arch
     url=https://github.com/WhiteAnthrax/statusline-quest/releases/latest/download
     dir=~/.claude/statusline-quest/bin
     mkdir -p "$dir"
     tmp=$(mktemp -d "$dir/.download.XXXXXX")
     trap 'rm -rf "$tmp"' EXIT
     curl -fsSL -o "$tmp/$f" "$url/$f"
     curl -fsSL -o "$tmp/SHA256SUMS" "$url/SHA256SUMS"
     cd "$tmp"
     grep " $f\$" SHA256SUMS > want || { echo "SHA256SUMS に $f がありません" >&2; exit 1; }
     if command -v sha256sum > /dev/null; then sha256sum -c want; else shasum -a 256 -c want; fi
     chmod +x "$f"
     "./$f" version
     mv "$f" "$dir/statusline-quest"
   )
   ```

   取ってきたファイルが動くこと（`statusline-quest v1.0.0` のように版が出ること）を確かめてから置きます。途中でエラーが出たときは何も置かれず、前に入れていた版もそのまま残るので、もう一度流せます。取ってくるファイルは次のどれかです。

   | OS・CPU | ファイル名 |
   |---|---|
   | Linux x86-64 | `statusline-quest-linux-amd64` |
   | Linux ARM64 | `statusline-quest-linux-arm64` |
   | macOS Apple シリコン（M1 以降） | `statusline-quest-darwin-arm64` |
   | macOS Intel | `statusline-quest-darwin-amd64` |

   版を固定して入れたいときは、`releases/latest/download` を `releases/download/v1.0.0` のように書き換えます。

   macOS 用は自動テストで動くことを確かめていますが、Mac の Claude Code に入れての確認はまだです。動かないときは issue で知らせてください。curl で取ったファイルには、macOS の「開発元を確認できない」という警告の印はふつう付きません【推定】。

2. **ステータスラインの設定を足します。** 書き換える前に、settings.json の控えを取っておくと、書き損じても戻せます（`cp ~/.claude/settings.json ~/.claude/settings.json.bak-$(date +%Y%m%d-%H%M)`）。次に、端末がオクタントを描けるかを試します。次の行で、ドットの四角が並べば描けています。

   ```sh
   printf '\U0001CD00\U0001CD01\U0001CD02\U0001CD03\n'
   ```

   `\U0001CD00` という文字がそのまま出た場合は、使っているシェルの printf が対応していないので、zsh か bash 4.2 以上で試してください（macOS の標準の bash 3.2 は対応していません【推定】）。

   四角（豆腐）や `?` が出たら、手元のフォントにオクタントが無いのがよくある原因です。macOS の iTerm2 なら、オクタントを持つフォント Cascadia Mono を入れると描けるようになります（iTerm2 3.7.10 と Cascadia Mono 2407.24 で確かめました。古い版を入れてある場合は更新してください）。Homebrew を使っている場合は次の 1 行で入ります。使っていない場合は、[Cascadia Code の配布ページ](https://github.com/microsoft/cascadia-code/releases)から zip を取り、中の `CascadiaMono.ttf` を開いて入れてください。

   ```sh
   brew install --cask font-cascadia-mono
   ```

   次に iTerm2 を開き直します。iTerm2 を終了すると、中で動いている Claude Code の会話も止まるので、区切りのよいところで行ってください（あとで `claude --continue` か `claude --resume` で再開できます）。⌘Q で終了して開き直したら、上の `printf` をもう一度試します。iTerm2 の設定は変えなくてかまいません。今のフォントに無い字は、入っているほかのフォントで自動的に補われます。

   フォントを足しても描けないときは、この README の以降の例（手順 2 の `statusLine`、手順 3 の最後の完成形、手順 4 の確認コマンド）のすべてから `HERO_MODE=octant ` を外してください（草原が 8 行になります）。

   `~/.claude/settings.json` の最上位に、次を足します。すでに `statusLine` がある場合は、2 つ目を足さずに中身を書き換えます。前後のキーとの間にカンマが要ります（完成形は手順 3 の最後にあります）。

   ```json
   "statusLine": {
     "type": "command",
     "command": "HERO_MODE=octant ~/.claude/statusline-quest/bin/statusline-quest",
     "refreshInterval": 1
   }
   ```

   - `statusLine` は 1 つしか置けません。すでにある場合は、元の設定を控えてから書き換えてください。
   - `refreshInterval` は描き直す間隔（秒）です。

3. **（任意）作業への反応を加えたい場合は、hook を足します。** hook が無くても騎士は歩きます。

   | hook のイベント | 騎士の反応 |
   |---|---|
   | `UserPromptSubmit`（依頼を出した） | 「よし、行くぞ！」と言って歩き出す |
   | `PostToolUseFailure`（ツールが失敗した） | 「いてっ！」と赤く光る。3 回続くと**バグの魔物**が現れる |
   | `PostToolUse`（ツールが成功した） | 「！」が出る。バグの魔物がいれば攻撃し、5 回で倒す |
   | `Notification`（許可を待っている） | こちらを振り返って「許可を待っています！」と言う |
   | `Stop`（応答が終わった） | 「ひと区切り！ おつかれさま」と言って休む |
   | `StopFailure`（エラーで止まった） | 「うっ…エラーで止まってしまった」と言う |

   `settings.json` の `hooks` に、次の 6 つを足します。すでに `hooks` がある場合は、外側の `"hooks": {` は書かずに、その中に各イベントを足します。同じイベント名がある場合は、そのイベントの配列（`[` と `]` の間）に、下の `{"hooks": [...]}` の塊を 1 つ足してください（既存の塊は消さない）。`statusline-quest/bin/statusline-quest` を呼ぶ塊がすでにあるイベントには足しません（2 つあると、1 回の出来事が 2 回数えられます）。

   ```json
   "hooks": {
     "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
     "PostToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
     "PostToolUseFailure": [{"matcher": "*", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
     "Notification": [{"matcher": "permission_prompt", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
     "Stop": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
     "StopFailure": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}]
   }
   ```

   hook は何も出力しないので、会話には何も入りません。書き込むのは `~/.claude/statusline-quest/events/` の下の、セッションごとの小さなイベントの記録（種類・時刻・ツール名）だけです。依頼の文やコマンドの中身は記録しません。14 日より古いイベントの記録は自動で消えます。

   settings.json がまだ無い・空の場合の完成形は次のとおりです。

   ```json
   {
     "statusLine": {"type": "command", "command": "HERO_MODE=octant ~/.claude/statusline-quest/bin/statusline-quest", "refreshInterval": 1},
     "hooks": {
       "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "PostToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "PostToolUseFailure": [{"matcher": "*", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "Notification": [{"matcher": "permission_prompt", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "Stop": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "StopFailure": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}]
     }
   }
   ```

   `jq` があれば、`jq empty ~/.claude/settings.json && echo OK` で JSON として正しいかを確かめられます。

4. **Claude Code を開き直してください。** 草原と情報の 2 行が出れば成功です。何も出ないときは、次で単体で動くかを試してください（草原の絵が出れば実行ファイルは動いています）。

   ```sh
   echo '{}' | COLUMNS=100 HERO_MODE=octant ~/.claude/statusline-quest/bin/statusline-quest
   ```

   何も出ないときによくある原因は、settings.json の JSON の誤り（カンマの過不足）です。作業しているフォルダの `.claude/settings.json` か `.claude/settings.local.json` に別の `statusLine` があると、そちらが優先される可能性もあります【推定】。情報の 2 行だけが出て草原が出ないときは、端末の幅が 46 桁より狭いのが原因です。

### Claude Code に入れてもらうとき

Claude Code がこのリポジトリを入れるときは、上の手順に加えて次を守ってください。

- 先に `claude --version` で版を確かめ、2.1.352 より古ければ、一部の設定が効かない可能性があることを利用者に伝える。
- 次に、settings.json に `statusline-quest.py` を含む呼び出しがあるかを見る。あれば Python 版が入っている。塊を足さずに、「[Python 版から移る場合](#python-版から移る場合)」に従って呼び出し先を置き換える。
- settings.json を書き換える前に、同じフォルダに日時入りの控え（例 `settings.json.bak-statusline-quest-20261218-1530`）を取る。既にある控えは上書きしない。
- 書き換える前に、変える内容（控えとの差分）を利用者に見せ、承認を得てから書く。整形（字下げ・キーの並び）は変えず、該当する部分だけを書き換える。
- statusline-quest 以外の `statusLine` がすでにあるときは、置き換えてよいかを利用者に確かめてから書き換える。
- 既存の hook は消さない。同じイベントがあれば、その配列に塊を足す。`statusline-quest/bin/statusline-quest`（Go から入れた場合はその場所）を呼ぶ塊がすでにあれば足さない。
- 置き換え・追加の後に、6 つのイベントがそろっていることを確かめ、欠けていれば足す。
- 手順 1 でハッシュが合わなかったら、そこで止めて利用者に知らせる。
- 書き換えた後に、settings.json が JSON として正しいこと、控えとの差分が `statusLine` と hook の分だけであること、手順 4 の試しのコマンドで草原が出ることを確かめ、入った版（手順 1 の出力）を利用者に伝える。
- オクタントが描けるかは利用者の画面でしか分からない。手順 2 の試し表示のコマンドを利用者に示し、答えを待ってから `statusLine` を書く。描けなければ手順 2 のフォントの足し方を示し、それでも描けなければ `HERO_MODE=octant` を外す。

### Go から入れる場合

Go 1.22 以降があれば、ソースから作って入れることもできます。

```sh
go install github.com/WhiteAnthrax/statusline-quest@latest
```

実行ファイルは `$(go env GOPATH)/bin/statusline-quest`（多くは `~/go/bin/statusline-quest`）にできます。この README の `~/.claude/statusline-quest/bin/statusline-quest` をすべて、その場所に読み替えてください。settings.json には `$(go env GOPATH)` のままではなく、実際のパスを書きます。更新は `go install` を流し直します。

### Python 版から移る場合

以前の版は Python の 1 ファイル（`~/.claude/statusline-quest.py`）でした。冒険の記録の場所（`~/.claude/statusline-quest/`）も形も同じなので、レベル・図鑑などはそのまま引き継がれます。手順 1 で実行ファイルを置き、settings.json で `statusline-quest.py` を呼んでいるところ（`python3 -I ~/.claude/statusline-quest.py` など。ステータスラインと hook のすべて）を `~/.claude/statusline-quest/bin/statusline-quest` に置き換えます。後ろの `hook` はそのまま残します。Python 版に無かったイベントがあれば、手順 3 のとおり足します。動くのを確かめたら、古い `~/.claude/statusline-quest.py` は消してかまいません。

## 冒険者の一生

| 職業 | 必殺技 | 特徴 |
|---|---|---|
| 騎士 | まもりの かまえ | HP が高く、次に受ける攻撃を半分にする |
| 魔法使い | ほのおの まほう | MP が高く、かたい敵にも魔法がよく効く |
| 盗賊 | ふいうち | 逃げ上手。かぎが無くても宝箱を開ける |
| 僧侶 | いやしの いのり | 自分の傷を癒やし、怪我の治りも早い |
| 狩人 | ねらいうち | いつも先に攻撃する。釣りと料理で多く回復する |
| 侍 | いあいぎり | 会心が出やすい。当たれば大きい |

- **回復**: 料理・宿屋（村）・雨宿りで回復します。Claude の手が空いている間も、焚き火で休んで回復します。危なくなると、やくそうを使ったり逃げたりします。
- **怪我**: 大きな攻撃を受けると、腕（攻撃が弱まる）・足（よけにくい）・頭（技が出にくい）を怪我します。作業 12 分ほどか、宿屋で治ります。
- **助けが来ることもある**: HP が尽きても、仲間や通りがかりの人（旅の僧侶・商人・村人・冒険者たち）が助けてくれることがあります。仲間が多いほど、助けは来やすくなります。助けられると代替わりせず、怪我をして、お礼にゴールドを少し渡します。ダンジョンの中なら外に運び出され、拾った物の半分を落とします。
- **倒れたら**: 次の代は、先代の 3 分の 1 のレベルと半分のゴールドで始まります。はじめの 40 分ほどは「先代の加護」で受けるダメージが減ります。剣と残りの持ち物は墓に残り、あとで墓を見つけると受けつげます。墓には、その人の旅に合わせた一文が刻まれています（その前にまた倒れると、前の墓は失われます）。
- **残るもの**: 図鑑・称号・石碑・仲間・旅の進み具合は、代替わりしても残ります（主に敗れたときは、30 分ほど手前から歩き直します）。
- **目安**: 早回しの計算では、1 人の平均は作業 2〜5 時間ほど（作業量が多いほど長生き）、1 周は 41〜52 時間ほどです。

ふだんは眺めているだけで進みます。次の代の職業を決めておきたいときだけ、次のコマンドを使います。

```sh
~/.claude/statusline-quest/bin/statusline-quest next 侍       # 次の代の職業（決めなければ、今と違う職業からランダム）
```

v1.0 から更新したときは、今のレベル・ゴールド・剣のまま、初代の騎士「アルト」として続きます。

## 冒険の書

今の冒険者・先祖たち・結末・図鑑・称号・仲間・持ち物を一覧で見られます。

```sh
~/.claude/statusline-quest/bin/statusline-quest book
```

## 設定

| 環境変数 | 意味 |
|---|---|
| `HERO_MODE=octant` | 1 文字に 2×4 ドットを詰めて、草原を 4 行にする（指定なしは 8 行） |
| `STATUSLINE_NO_HERO=1` | 草原を出さず、情報の 2 行だけにする |
| `HERO_LANG=en` | ゲームの台詞と表示、`book` を英語にする（指定なしは日本語）。記録は共通なので、いつでも切り替えられる |
| `HERO_STATE_DIR=<フォルダ>` | 記録の保存先を替える |

環境変数は、`HERO_MODE=octant ~/.claude/…` のように `command` の先頭に付けます。`HERO_STATE_DIR` を使うときは、ステータスライン・6 つの hook・`book` のすべてに同じ値を付けてください。付け忘れたものは既定の場所に書くので、冒険の記録が 2 か所に分かれます。

## 更新と消し方

- **更新**: 入れ方の手順 1 をもう一度流します（Go から入れた場合は `go install` を流し直します）。記録はそのまま引き継がれます。今の版は `~/.claude/statusline-quest/bin/statusline-quest version` で分かります。
- **消し方**: 次の 2 つを消します。
  1. `settings.json` の `statusLine` と、足した 6 つの hook。元の `statusLine` を控えていれば、その部分だけを戻します（控えのファイルごと戻すと、入れた後に加えた設定まで消えます）
  2. フォルダ `~/.claude/statusline-quest/`（実行ファイルと冒険の記録が入っています。`HERO_STATE_DIR` で記録の場所を替えた場合は、そのフォルダも。Go から入れた場合は `$(go env GOPATH)/bin/statusline-quest` も）

## 遊びの仕組みのヒント

村で聞ける村人のうわさにも出てきます。ネタばらしなので、知りたくない人は飛ばしてください。

- しろいぷるぷるは、とてもかたい
- こいぬは、何度も会うとなつく
- ふくろうは、夜にしか会えない
- ちびドラゴンを何匹も倒していると、1 匹なついてくることがある
- ようせいは、ダンジョンの泉にいる
- 商人は、お金があるとよい剣を出す
- 掘ると、でんせつのたまごが出ることもある

## ライセンス

MIT（[LICENSE](LICENSE)）。ドット絵と台詞はすべてこのリポジトリのためのオリジナルです。

---

## English

A pixel-art knight goes on an adventure in your [Claude Code](https://github.com/anthropics/claude-code) status line. He walks and fights while Claude is working, and sleeps by a campfire when it is idle (idle = the session transcript has not changed for 45 seconds; no hooks needed).

**The game speaks English with `HERO_LANG=en`** (speech bubbles, the labels, the adventure log); the commands below already include it. Without it, everything is in Japanese. The screenshot above shows the Japanese version. Progress is shared between the two, so you can switch at any time.

### Quickest install

Asking Claude Code is the easiest way; the prompt to paste is in [Ask Claude Code](#ask-claude-code). You are letting Claude act on instructions from a README you did not write, so ask it to show you the changes to `settings.json` before it writes them.

### Layout

The screenshot above shows only the field. The real status line looks like this:

| Rows | Content | `HERO_MODE=octant` | default |
|---|---|---|---|
| Field | Knight, companions and enemies. Speech bubble on the first row; at the right end, `Knight HP64/64 MP16/16 1396G Lv10 ████░░` (job, HP, MP, gold, level, and experience toward the next level); during a fight, only your HP and the enemy's remaining strength | 4 | 8 |
| Info 1 | `[user@host dir][branch]` model, reasoning effort | 1 | 1 |
| Info 2 | Context usage, usage limits (5-hour / weekly), cache, changed lines, elapsed time | 1 | 1 |

That is 6 rows with `HERO_MODE=octant` and 10 rows by default. The field is hidden when the terminal is narrower than 46 columns. Speech bubbles fit completely at 120 columns; narrower terminals cut off the end.

### Features

- **A journey across a continent**: the knight chases the Bug King across six regions (meadow, whispering forest, amber dunes, silver snowfield, fire mountain path, starfall hill), advancing with the time you spend working. Each region has its own colors, enemies and chatter, and its chapter of the story is in the adventure log. After the last region, a new lap begins.
- **An event every 30 seconds**: battles, fishing, ancient steles (collect 480 pieces of regional lore, unread ones first), a bard who turns your adventure into song, a wandering wizard who shares Claude Code tips, a merchant, a puppy, a cat, an owl at night, digging (old bug reports you dig up can be read, 30 in all), cooking (with regional specialities), rain showers, villages, a baby dragon, and more. Shooting stars at night, plus seasonal events (New Year, Valentine's Day, Tanabata, summer fireworks, Halloween, Christmas).
- **Reacts to your session** (only with the hooks installed): see the table in step 3 of Install. Events, experience, gold and the collection work without hooks.
- **One life per hero**: heroes have HP, MP, poison and injuries. When HP runs out that hero is gone for good, and an heir with a new name and one of six jobs (knight, mage, thief, priest, hunter, samurai) takes over with a third of the level and half the gold. The sword and items stay in a grave the heir may find. Sometimes help arrives in time: a companion or a passerby (a priest, a merchant, villagers, other adventurers) saves the hero, who then lives on with an injury and pays a little gold in thanks. More companions mean better odds. In a dungeon, the rescuers carry you out and half the loot is lost. Collections, titles, companions and travel progress are kept.
- **Progression**: experience (from changed lines and Claude's thinking time) raises the hero's level. Buy stronger swords from the merchant; the village smith uses star shards and shining stones to improve sword and armor.
- **Guardians and the Bug King**: a guardian blocks the end of each region until defeated. The final battle with the Bug King has three endings that depend on the choices your heroes made.
- **Dungeons**: now and then (about once every four hours of work), the hero may find the entrance to the region's dungeon (the Old Well, the Hollow of the Ancient Tree, the Sunken Temple, the Ice Cave, the Lava Mine, the Starlit Labyrinth). Each visit is 2 to 10 rooms long: battles, chests (treasure, or a mimic), traps, magic springs and rest stops, with a boss in the deepest room and a vault behind it holding a unique treasure with a special power. The journey pauses while you are inside, and loot is brought out when you leave. A weak hero won't go in, and turns back when things get dangerous.
- **Crossroads**: now and then the hero faces a two-way choice and decides alone, true to the job's temperament. Nothing needs your input; optionally, `statusline-quest next <job>` picks the next heir's job (knight, mage, thief, priest, hunter, samurai).
- **Collections**: 71 entries (enemies, guardians, fish and finds), 45 titles, 6 companions and a daily quest.
- **Companions**: puppy, cat, slime, owl, baby dragon and fairy. Each one may join after a few meetings if luck allows, so they don't all show up at once. Bonds grow the longer they walk with you (up to Lv10, which takes well over a day of work). The puppy joins attacks, the cat brings items, the slime shields you, the owl helps you dodge, the baby dragon breathes fire, and the fairy heals you after battle.
- **Scenery**: four places in each region (windmill hill, mushroom valley, oasis, igloo village, lava river, a view of the castle and more, 24 in all), changing about every 10 minutes of walking; day, evening and night (with fireflies), cherry blossoms in April. In winter, snow falls, slowly piles up over an hour or so, then melts away (except on the fire mountain).

If you run Claude Code in several terminals, they all share one adventure: every window shows the same knight and the same events, and extra windows do not speed it up (session reactions and the Bug Monster are per window; experience adds up across windows).

Progress is saved to `~/.claude/statusline-quest/state.json`. Nothing is sent anywhere.

### Requirements

- Claude Code (tested on 2.1.352; older versions may not support every setting — not verified)
- Linux (x86-64, ARM64) or macOS (Apple silicon, Intel). All four builds are tested automatically on their own platforms with GitHub Actions (startup, drawing, hooks and saved progress); actual use inside Claude Code has been verified only on Linux x86-64 (display in iTerm2 on macOS was verified with the earlier Python version, which produces the same output). Windows is not supported (WSL is untested).
- A terminal with at least 256 colors. Tested on Linux and macOS (iTerm2).
- For `HERO_MODE=octant` (recommended), a terminal or font that renders Unicode 16 octants (U+1CD00–). Verified on Konsole 26.12. iTerm2 on macOS works after adding one font (verified on iTerm2 3.7.10; see step 2 of Install). The macOS Terminal app is untested.
- For installing: `curl`, and `sha256sum` (Linux) or `shasum` (macOS) to verify the checksum.

It is a single executable written in Go; no Python or other runtime is needed. It starts once per second and uses about 3–4 ms of CPU time per run (measured on Linux x86-64).

### Install

Both the executable and your progress live under `~/.claude/statusline-quest/`. If you use the earlier Python version (`~/.claude/statusline-quest.py`), read [Moving from the Python version](#moving-from-the-python-version) first.

#### Ask Claude Code

Paste the following into Claude Code and it will do the work of steps 1–3 below for you. The error-prone part of a manual install is merging into an existing `settings.json` (appending to existing hook arrays, getting the commas right, backing up your old `statusLine`), and Claude Code can handle that too.

```text
Install https://github.com/WhiteAnthrax/statusline-quest following its README. Fetch https://raw.githubusercontent.com/WhiteAnthrax/statusline-quest/main/README.md with curl and read it verbatim; use its JSON as is instead of retyping it. Verify the executable against SHA256SUMS as in step 1 of the README before installing it. Back up ~/.claude/settings.json before changing it, and keep my existing hooks. Also add the optional hooks. Keep HERO_LANG=en so that the game is in English. I will check on screen whether octants render, so tell me the test command and do not write statusLine until I answer. If octants don't render, show me how to add a font as in step 2 of the README. If they still don't render after that, drop HERO_MODE=octant.
```

- If you don't want the hooks, delete "Also add the optional hooks." before pasting.
- Only the person looking at the screen can tell whether octants render, so the prompt asks Claude Code to wait for your answer.
- You do the restarts yourself: Claude Code cannot restart iTerm2 (after adding a font) or itself (step 4). Restarting iTerm2 stops the session; go back to the same folder and run `claude --continue` and it will carry on (if a different session opens, pick the right one with `claude --resume`).

#### Manual install

1. **Place the executable.** Paste this into a bash or zsh terminal. It downloads the file for your OS and CPU from the [latest release](https://github.com/WhiteAnthrax/statusline-quest/releases/latest), checks it against the `SHA256SUMS` file published with it, and only then installs it as `~/.claude/statusline-quest/bin/statusline-quest`. The checksum only catches files damaged in transit; it cannot detect a replaced release.

   ```sh
   (
     set -e
     os=$(uname -s | tr '[:upper:]' '[:lower:]')
     case "$(uname -m)" in
       x86_64|amd64) arch=amd64 ;;
       arm64|aarch64) arch=arm64 ;;
       *) echo "No executable for this CPU: $(uname -m)" >&2; exit 1 ;;
     esac
     f=statusline-quest-$os-$arch
     url=https://github.com/WhiteAnthrax/statusline-quest/releases/latest/download
     dir=~/.claude/statusline-quest/bin
     mkdir -p "$dir"
     tmp=$(mktemp -d "$dir/.download.XXXXXX")
     trap 'rm -rf "$tmp"' EXIT
     curl -fsSL -o "$tmp/$f" "$url/$f"
     curl -fsSL -o "$tmp/SHA256SUMS" "$url/SHA256SUMS"
     cd "$tmp"
     grep " $f\$" SHA256SUMS > want || { echo "SHA256SUMS has no entry for $f" >&2; exit 1; }
     if command -v sha256sum > /dev/null; then sha256sum -c want; else shasum -a 256 -c want; fi
     chmod +x "$f"
     "./$f" version
     mv "$f" "$dir/statusline-quest"
   )
   ```

   It installs the file only after it runs and prints a version such as `statusline-quest v1.0.0`; on any error nothing is installed and a previously installed version stays in place. The file it fetches is one of:

   | OS / CPU | File |
   |---|---|
   | Linux x86-64 | `statusline-quest-linux-amd64` |
   | Linux ARM64 | `statusline-quest-linux-arm64` |
   | macOS Apple silicon (M1 or later) | `statusline-quest-darwin-arm64` |
   | macOS Intel | `statusline-quest-darwin-amd64` |

   To pin a version, replace `releases/latest/download` with, for example, `releases/download/v1.0.0`.

   The macOS builds pass automated tests on macOS but have not yet been used inside Claude Code on a Mac; please open an issue if they do not run. Files downloaded with curl normally do not get macOS's "unverified developer" flag (not verified).

2. **Add the status line.** Back up `settings.json` first so you can recover from a typo (`cp ~/.claude/settings.json ~/.claude/settings.json.bak-$(date +%Y%m%d-%H%M)`). Then check that your terminal renders octants: `printf '\U0001CD00\U0001CD01\U0001CD02\U0001CD03\n'` should print dot patterns. If the text `\U0001CD00` itself is printed, your shell's printf does not support it; try zsh or bash 4.2+ (macOS's bundled bash 3.2 does not — not verified).

   If you see boxes or `?`, the usual cause is that none of your fonts has octant glyphs. On macOS with iTerm2, install Cascadia Mono, which includes them (verified on iTerm2 3.7.10 with Cascadia Mono 2407.24; update it if you have an older version). With Homebrew, run the line below; otherwise download the zip from the [Cascadia Code releases](https://github.com/microsoft/cascadia-code/releases) and open `CascadiaMono.ttf` to install it.

   ```sh
   brew install --cask font-cascadia-mono
   ```

   Next, restart iTerm2. Quitting it also stops any Claude Code session running inside, so do this at a good stopping point (resume later with `claude --continue` or `claude --resume`). Quit with ⌘Q, reopen it and run the `printf` line again. No iTerm2 settings need to change: missing characters are filled in from other installed fonts automatically.

   If octants still do not render, drop `HERO_MODE=octant ` from every example below (the `statusLine` in this step, the complete example at the end of step 3 and the test command in step 4); the field becomes 8 rows tall.

   Add this to the top level of `~/.claude/settings.json`. If a `statusLine` already exists, edit it instead of adding a second one. Mind the commas between keys (a complete example is at the end of step 3):

   ```json
   "statusLine": {
     "type": "command",
     "command": "HERO_LANG=en HERO_MODE=octant ~/.claude/statusline-quest/bin/statusline-quest",
     "refreshInterval": 1
   }
   ```

   Only one `statusLine` is allowed. If you already have one, back it up first.

3. **(Optional) Add the hooks** to make the knight react to your session. Add the six hooks from the complete example below to `hooks` in `settings.json`. If `hooks` already exists, add each event inside it (do not write a second `"hooks": {`). If an event already exists, append one `{"hooks": [...]}` element to its array instead of replacing it. Skip events that already have an element calling `statusline-quest/bin/statusline-quest` (two would count every event twice).

   | Hook event | Reaction |
   |---|---|
   | `UserPromptSubmit` | Cheers and starts walking |
   | `PostToolUseFailure` | Flashes red. Three failures in a row summon the **Bug Monster** |
   | `PostToolUse` | A "!" pops up; attacks the Bug Monster if present (five hits defeat it) |
   | `Notification` (permission prompt) | Turns around and says it is waiting for permission |
   | `Stop` | Says "good work" and takes a break |
   | `StopFailure` | Says it stopped on an error |

   The hooks print nothing, so nothing is added to the conversation. They only write a small per-session event record (type, time, tool name) under `~/.claude/statusline-quest/events/`. Prompts and command contents are never recorded. Event records older than 14 days are deleted automatically.

   Complete example for an empty or missing `settings.json`:

   ```json
   {
     "statusLine": {"type": "command", "command": "HERO_LANG=en HERO_MODE=octant ~/.claude/statusline-quest/bin/statusline-quest", "refreshInterval": 1},
     "hooks": {
       "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "PostToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "PostToolUseFailure": [{"matcher": "*", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "Notification": [{"matcher": "permission_prompt", "hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "Stop": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}],
       "StopFailure": [{"hooks": [{"type": "command", "command": "~/.claude/statusline-quest/bin/statusline-quest hook", "async": true, "timeout": 5}]}]
     }
   }
   ```

4. **Restart Claude Code.** You should see the field and the two info lines. If nothing appears, test the executable alone with `echo '{}' | COLUMNS=100 HERO_LANG=en HERO_MODE=octant ~/.claude/statusline-quest/bin/statusline-quest`, then check that `settings.json` is valid JSON (`jq empty ~/.claude/settings.json` if you have jq). A different `statusLine` in the project's `.claude/settings.json` or `.claude/settings.local.json` may also take precedence (not verified). If only the two info lines appear, the terminal is narrower than 46 columns.

#### When Claude Code installs it

When Claude Code installs this repository, follow the steps above and also:

- Check `claude --version` first; if it is older than 2.1.352, tell the user some settings may not work.
- Next, check whether `settings.json` calls `statusline-quest.py`; if so, the Python version is installed. Do not append; replace the commands as described in [Moving from the Python version](#moving-from-the-python-version).
- Before editing `settings.json`, back it up in the same folder with a timestamp (for example `settings.json.bak-statusline-quest-20261218-1530`). Never overwrite an existing backup.
- Before writing, show the user the change (the diff against the backup) and get approval. Keep the existing formatting (indentation, key order) and change only the relevant parts.
- If a `statusLine` other than statusline-quest already exists, ask the user before replacing it.
- Never remove existing hooks. If an event already exists, append to its array. Skip events that already call `statusline-quest/bin/statusline-quest` (or your Go install path).
- After replacing or adding, confirm all six events are present and add any that are missing.
- If the checksum in step 1 does not match, stop and tell the user.
- After editing, confirm that `settings.json` is valid JSON, that the diff against the backup contains only the `statusLine` and hooks, and that the test command in step 4 draws the field. Tell the user the installed version (the output of step 1).
- Only the user can see whether octants render. Show the user the test command from step 2 and wait for the answer before writing `statusLine`. If octants do not render, show the font instructions from step 2; if they still do not render, drop `HERO_MODE=octant`.

#### Install with Go

With Go 1.22 or later you can build it from source:

```sh
go install github.com/WhiteAnthrax/statusline-quest@latest
```

The executable goes to `$(go env GOPATH)/bin/statusline-quest` (usually `~/go/bin/statusline-quest`). Use that path everywhere this README says `~/.claude/statusline-quest/bin/statusline-quest`. Write the expanded path in `settings.json` (it does not expand `$(go env GOPATH)`). To update, run `go install` again.

#### Moving from the Python version

Earlier versions were a single Python file (`~/.claude/statusline-quest.py`). Progress is kept in the same place (`~/.claude/statusline-quest/`) and format, so your level and collection carry over. Place the executable with step 1, replace every call to `statusline-quest.py` in `settings.json` (such as `python3 -I ~/.claude/statusline-quest.py`, in the status line and all hooks) with `~/.claude/statusline-quest/bin/statusline-quest`, keeping the trailing `hook`. Add any of the six events the Python setup lacked, as in step 3. Once it works, you can delete the old `~/.claude/statusline-quest.py`.

### Adventure log

Shows your bestiary, titles, companions and items:

```sh
HERO_LANG=en ~/.claude/statusline-quest/bin/statusline-quest book
```

### Options

| Variable | Meaning |
|---|---|
| `HERO_MODE=octant` | Pack 2×4 dots per cell for a 4-row field (default: 8 rows) |
| `STATUSLINE_NO_HERO=1` | Hide the field and show only the two info lines |
| `HERO_LANG=en` | Show the game and `book` in English (default: Japanese). The hooks do not need it |
| `HERO_STATE_DIR=<dir>` | Change where progress is saved |

Put variables in front of the command, like `HERO_LANG=en HERO_MODE=octant ~/.claude/…`. If you use `HERO_STATE_DIR`, set the same value on the status line, all six hooks and `book`; otherwise records end up split between two places.

### Update and uninstall

- **Update**: run step 1 again (or `go install` again if you installed with Go). Your progress is kept. `~/.claude/statusline-quest/bin/statusline-quest version` shows the installed version.
- **Uninstall**: remove the `statusLine` and the six hooks from `settings.json` (if you backed up an earlier `statusLine`, restore just that part, not the whole backup file), then delete the `~/.claude/statusline-quest/` folder (it holds both the executable and your progress; also delete your `HERO_STATE_DIR` if you set one, and `$(go env GOPATH)/bin/statusline-quest` if you installed with Go).

### Hints (spoilers)

Villagers in the village also share these as rumors.

- The white slime is very tough.
- The puppy warms up to you if you meet it many times.
- The owl only appears at night.
- Defeat enough baby dragons and one may take a liking to you.
- The fairy lives in a dungeon spring.
- The merchant offers better swords when you have more gold.
- Digging may turn up a legendary egg.

### License

MIT (see [LICENSE](LICENSE)). All pixel art and text are original to this repository.
