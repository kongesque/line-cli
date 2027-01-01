# LINE CLIガイド

[English](CLI.md) | [繁體中文（台灣）](CLI.zh-TW.md) | 日本語 | [ภาษาไทย](CLI.th.md)

`main` ブランチのドキュメントは、開発中の内容に基づいています。インストール済みのリリースの動作は、`line version`、`line COMMAND --help`、該当リリースタグのガイドで確認してください。アップグレード時の注意点は[変更履歴](../CHANGELOG.md)を参照してください。

[はじめに](#get-started) · [日常のコマンド](#daily-commands) · [アップデート](#update) · [スクリプト](#scripting) · [アカウント](#account-and-session) · [Linuxサーバー](#linux-servers) · [トラブルシューティング](#troubleshooting) · [リファレンス](#reference)

個人のLINEアカウントをターミナルから使えます。トークの閲覧、メッセージやファイルの送信、添付ファイルのダウンロード、新着イベントの受信ができます。ターミナルでは選択肢に沿って対話式に操作でき、スクリプト向けにはJSONも出力できます。

> [!IMPORTANT]
> LINEはLINE CLIを追加のAndroid端末として扱います。LINE CLIでログインすると、同じ種類の別の端末ではLINEからログアウトされることがあります。スマートフォンのLINEはログインしたままです。
>
> **v0.8.0以前からアップグレードする場合：** 保存済みのセッションは、LINE for Chromeのサービスが終了する2027年1月26日まで使えます。それまでに `line logout`、`line login` の順に実行して切り替えてください。詳しくは[LEGYトランスポート](#legy-transport)を参照してください。

<a id="get-started"></a>

## はじめに

<a id="install"></a>

### インストール

LINE CLIは、macOS、Linux、Windows（amd64とarm64）で動く単一の実行ファイルです。下のインストーラーが環境に合ったビルドを選びます。

<a id="macos-and-linux"></a>

#### macOSとLinux

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

インストーラーは環境に合ったリリースを選び、チェックサムを検証して `line` を `~/.local/bin` に配置し、一般的なシェルの `PATH` にも追加します。案内が表示されたら、ターミナルを開き直してください。今のシェルですぐ使うには `export PATH="$HOME/.local/bin:$PATH"` を実行します。

macOSではHomebrewも使えます。

```sh
brew install kongesque/tap/line-cli
```

<a id="windows"></a>

#### Windows

PowerShellで次を実行します。

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

リリースのチェックサムを検証してから `line.exe` を `%LOCALAPPDATA%\line-cli\bin` にインストールし、そのフォルダーをユーザーの `PATH` に追加します。必要に応じてPowerShellを開き直してください。

Windowsに「アプリケーション制御ポリシーによってこのファイルがブロックされました」と表示される場合は、
署名されていないことが原因で、スマート アプリ コントロールが `line.exe` をブロックしていると考えられます。
特定のアプリだけを例外にすることはできません。自分でビルドした実行ファイルも署名されていないため、
同じようにブロックされる可能性があります。そのPCでLINE CLIを実行する方法として分かっているのは、
スマート アプリ コントロールをオフにすることだけです。オフにすると、すべてのアプリに対する保護がなくなります。
それを受け入れられない場合は、そのPCにLINE CLIをインストールしないでください。詳しくは
[Microsoftのスマート アプリ コントロールに関するFAQ](https://support.microsoft.com/ja-jp/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)を参照してください。

<a id="check-the-install"></a>

#### インストールの確認

```sh
line version
line help
```

リリース版バイナリはまだ署名・公証されていません。[GitHub Releases](https://github.com/kongesque/line-cli/releases/latest)で内容を確認できます。

<a id="linux-desktop-keyring"></a>

#### Linuxデスクトップのキーリング

Linuxデスクトップでは、ストレージの鍵をデスクトップのキーリングに保存します。DebianやUbuntuでは次のパッケージをインストールしてください。

```sh
sudo apt install libsecret-tools gnome-keyring
```

キーリングは、`line` と同じD-Busセッションで動作し、ロックも解除されている必要があります。キーリングのないサーバーやSSHホストでは `line login --headless` を使います。[Linuxサーバー](#linux-servers)を参照してください。

<a id="install-to-another-folder"></a>

#### 別のフォルダーにインストールする

どちらのインストーラーも `LINE_CLI_INSTALL_DIR` を参照します。

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | LINE_CLI_INSTALL_DIR="$HOME/bin" sh
```

```powershell
$env:LINE_CLI_INSTALL_DIR = "$HOME\Tools\line"
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

フォルダーを指定すると、macOS・Linux版のインストーラーはシェルの設定ファイルを変更しません。そのフォルダーがまだ `PATH` にない場合は、自分で追加するための `export PATH` 行が表示されます。Windows版は通常どおり、フォルダーをユーザーの `PATH` に追加します。`line update` は、選んだフォルダーをそのまま使います。

<a id="download-a-release-yourself"></a>

#### リリースを手動でダウンロードする

各[リリース](https://github.com/kongesque/line-cli/releases/latest)には、システムごとのアーカイブ `line-OS-ARCH.tar.gz`（OSは `darwin`、`linux`、`windows` のいずれか、ARCHは `amd64` か `arm64`）と、`SHA256SUMS.txt` があります。Linuxでの例：

```sh
curl -fLO https://github.com/kongesque/line-cli/releases/latest/download/line-linux-amd64.tar.gz
curl -fLO https://github.com/kongesque/line-cli/releases/latest/download/SHA256SUMS.txt
grep ' line-linux-amd64.tar.gz$' SHA256SUMS.txt | sha256sum -c   # macOS: shasum -a 256 -c
tar -xzf line-linux-amd64.tar.gz
```

`line` を `PATH` の通ったフォルダーに移動してください。Windowsでは、`Get-FileHash line-windows-amd64.tar.gz` の結果を `SHA256SUMS.txt` の該当行と照合してから、`tar -xzf` で `line.exe` を取り出します。ブラウザーでダウンロードしたファイルをmacOSがブロックする場合は、上のように `curl` でダウンロードするか、インストーラーかHomebrewを使ってください。

チェックサムで分かるのはダウンロードの破損です。誰がそのファイルをビルドしたかは証明できません。

この方法でインストールすると記録ファイル `.line-cli-install` が作られないため、`line update` は実行ファイルを置き換えず、リリースページを表示します。自動更新を使うには、インストーラーを実行してください。

<a id="uninstall"></a>

#### アンインストール

`line` を削除する前に、まずログアウトしてください。この端末のセッションが失効し、保存済みの認証情報が削除されます。

```sh
line logout
```

次に、インストールした方法に合わせて実行ファイルを削除します。

| インストール方法 | 削除するコマンド |
| --- | --- |
| Homebrew | `brew uninstall line-cli` |
| macOS・Linuxのインストーラー | `rm ~/.local/bin/line ~/.local/bin/.line-cli-install` |
| Windowsのインストーラー | `Remove-Item -Recurse "$env:LOCALAPPDATA\line-cli"` |

Windowsでは、ユーザーの `PATH` から `%LOCALAPPDATA%\line-cli\bin` も削除してください（「アカウントの環境変数を編集」で検索できます）。macOSとLinuxでは、インストーラーがシェルの設定ファイルに `# Added by the LINE CLI installer` と、その下の `export PATH` 行を追加している場合があります。`~/.local/bin` をほかで使っていなければ、両方の行を削除してください。

ログアウト後も、ロックファイルの入った小さな `line-cli` フォルダーが残ります（Linuxは `~/.config/line-cli`、macOSは `~/Library/Caches/line-cli`）。LINE CLIを使わなくなったら削除してください。

<a id="sign-in-and-send-your-first-message"></a>
<a id="sign-in"></a>

### ログイン

QRコードまたはメールアドレスで一度ログインし、スマートフォンで承認します。セッションは保存され、以降のコマンドで使われます。

環境に合ったログインコマンドを実行します。

| 環境 | コマンド |
| --- | --- |
| macOS、Windows、またはロック解除済みのデスクトップキーリングがあるLinux | `line login` |
| デスクトップキーリングがないLinuxサーバーやSSHホスト | `line login --headless` |

1. スマートフォンのLINEでQRコードを読み取り、ログインを承認します。
2. PINが表示されたら、先頭のゼロも含めてスマートフォンに入力します。
3. **Session saved securely** と表示されるまで待ちます。

QRログインには、利用可能なLetter Sealingキーが必要です。ヘッドレス環境の要件は[Linuxサーバー](#linux-servers)を参照してください。

メールアドレスとパスワードでログインする場合は、[ログインのオプション](#login-options)を参照してください。パスワードは入力が表示されないプロンプトで入力し、保存されることはありません。パスワードを渡すオプションや環境変数はありません。

<a id="send-your-first-message"></a>

#### 最初のメッセージを送る

アカウントを確認してから、トークを選びます。

```sh
line whoami
line chats
line messages
line send
```

`line send` を実行すると、送信先を選ぶよう求められます。メッセージを入力してEnterキーを押します。

<a id="login-options-and-qr-help"></a>
<a id="login-options"></a>

### ログインのオプション

デフォルトはQRログインです。別の方法でログインする場合や、保存済みのセッションを置き換える場合は、次のオプションを使います。

| コマンド | 用途 |
| --- | --- |
| `line login --qr` | QRログインを明示的に指定します（デフォルト）。 |
| `line login --email ADDRESS` | LINEアカウントに設定済みのメールアドレスとパスワードを使い、スマートフォンでの認証を経てログインします。 |
| `line login --email ADDRESS --require-pin` | この端末の保存済み証明書を送らず、必ずスマートフォンで認証します。 |
| `line login --headless --email ADDRESS` | Linuxのヘッドレスストレージを使ってメールアドレスでログインします。 |
| `line login --qr-url` | 信頼できるローカルのQRツール用に、1回限りのQRの値を出力します。 |
| `line login --force` | 保存済みセッションを置き換える前の確認を省略します。 |
| `line login --transport chrome` | LEGYの代わりにLINE for Chromeとしてログインします。2027年1月26日まで利用できます。[LEGYトランスポート](#legy-transport)を参照してください。 |

`--email` は `--qr` や `--qr-url` と併用できず、`--require-pin` には `--email` が必要です。どちらのQRモードも入力に対話式ターミナルが必要ですが、stdoutはリダイレクトできます。進行状況、QRコード、PIN、警告はstderrに、最後の成功メッセージはstdoutに出力します。

<a id="qr-login-problems"></a>

#### QRログインの問題

- **QRコードがターミナルの幅に収まらない：** CLIは必要な横幅を表示し、`--qr-url` を案内します。コードの端を切り落とすことはありません。`NO_COLOR` を設定すると、明示的な色指定が無効になります。
- **QRの値を外部に出さない：** `--qr-url` は信頼できるローカルツールでのみ使ってください。値を共有、アップロード、保存しないでください。出力した値はターミナルのスクロールバックに残ります。QR画像は保存されません。`QRCODE_DEBUG` は、QRエンコーダーがデータを書き出す可能性があるため、未設定にしてください。
- **QRコードの期限切れ：** LINE側で期限切れが確認されると、CLIは新しいコードを表示できます（1回のログインで最大3つ）。ネットワークエラーとPINのタイムアウトは再試行しません。カウントダウンは目安です。簡易的なターミナルやリダイレクトしたstderrでは、状態の変化だけを表示します。
- **証明書エラー：** 保存済みのQR証明書が拒否されても、PIN認証には切り替わりません。不明な証明書エラーの場合もログインは停止します。メールアドレスを設定済みのアカウントであれば、メールログインを試してください。`Diagnostic: verifyCertificate` の行に含まれるのは数値コードだけで、QRの値、PIN、証明書、トークン、サーバーの生の応答は含まれません。
- **Letter Sealingキーがない：** LINEがログインを承認しても利用可能なキーを返さない場合、CLIはセッションを保存せず、アカウントをE2EE非対応とも見なしません。LINE側では別のセカンダリデバイスのセッション（`--transport chrome` の場合は以前のChrome形式のセッション）がすでにログアウトされている可能性があり、再試行すると再びログアウトされることがあります。メールアドレスを設定済みのアカウントであれば、メールログインを試してください。`Diagnostic: qrCodeLoginV2 metadata` の行に含まれるのは固定のフィールド状態と件数だけで、鍵、トークン、サーバーの生の応答は含まれません。LINEが返したキーをCLIが利用できない場合は、`Diagnostic: login keychain` の行に、あらかじめ決められた理由と、原因が特定のキーにあるときはリスト内の位置が表示されます。この行はそのままGitHubのIssueに貼り付けられます。

<a id="signing-in-again-with-email"></a>

#### メールアドレスでの再ログイン

メールログインでは、この端末用のLINE証明書を保存します。次に同じアドレスで `line login --email` を実行するとこの証明書を送るため、LINEがスマートフォンでの認証を省略することがあります。

その場合、LINEは新しいLetter Sealingキーを送りません。保存済みのキーは、アカウントの現在のLINE上のキーと一致する場合にのみ維持されます。一致しない場合は何も保存せず、`--require-pin` を案内します。LINEが認証を求めた場合は、通常どおりPINが表示されます。

QRログインやログアウトの後、別のメールアドレスでのログイン時、および `--require-pin` の指定時には証明書を送信しません。証明書を使ったログインが失敗しても、証明書なしで自動的に再試行することはありません。

<a id="legy-transport"></a>

#### LEGYトランスポート

LINEは2027年1月26日にLINE for Chromeを終了します。`line login` は、LINEのネイティブなエンドポイントであるLEGYを通じて、Androidのセカンダリデバイスとしてログインします。`--transport chrome` を指定すると、LINE for Chromeとしてログインできます。これはサービス終了までの代替手段です。この選択肢は今後のリリースで削除されます。`LINE_CLI_TRANSPORT`（`legy` または `chrome`）で `line login` の既定値を設定でき、`--transport` はこの変数より優先されます。

- **再ログイン：** セッションはログインしたときのトランスポートを使い続けます。LINE for Chromeのセッションも、有効期限が切れるか再ログインするまでは同じトランスポートを使います。LEGYに移行するには `line login` を実行してください。保存済みの証明書とLetter Sealingキーは、トランスポートをまたいで再利用されません。
- **置き換えられるセッション：** LEGYでのログインはChrome形式のセッションを使わないため、LINE for Chromeはログインしたままです。Androidのセカンダリデバイスとして動作する別のLINEセッションがログアウトされる場合があります。
- **コマンド：** コマンドはどちらのトランスポートでも同じように動作しますが、既知の違いが1つあります。LEGYでは公式アカウントやビジネスアカウントのプロフィールを取得できません。LINEがそのようなアカウントを連絡先に含めない場合、そのアカウントは名前なしで表示され、`line contacts --mid` でも取得できないと表示されます。`line watch` はChromeのイベントストリームの代わりにLEGYをロングポーリングします。`line doctor` は `session` の下にトランスポートを報告し、LEGYではLINEアプリのバージョンも報告します。LEGYの応答には `Date` ヘッダーがないため、`line doctor` は時刻の確認を省略します。LEGYのセッションではLINE for Chromeのサービス終了も通知しません。
- **アプリのバージョン：** LEGYのセッションは、LINE for Android 26.6.2として接続します。line-cliが更新される前にLINEがこのバージョンを受け付けなくなった場合は、すべてのコマンドで `LINE_CLI_LEGY_APP_VERSION` に `26.7.1` のような現在のバージョンを設定してください。`MAJOR.MINOR.PATCH` の形式でない値を指定すると、どちらのトランスポートでも、LINEに接続する前にコマンドが停止します。LINE for Chromeのセッションは、有効な値を無視します。
- **キー：** LEGYでは、Letter Sealingキーを生のキーペアとしてセッションに保存し、LINE for Chromeの暗号ランタイムを使わずにGoで処理します。

<a id="saved-sessions-and-cancellation"></a>
<a id="timeouts-and-cancellation"></a>

### タイムアウトとキャンセル

コマンドの制限時間の設定、安全な中止の方法、途中で止めた操作やログインの扱いを説明します。

<a id="timeouts"></a>

#### タイムアウト

次のコマンドは `--timeout DURATION` を受け付けます。

| コマンド | デフォルト |
| --- | --- |
| `download` | `2m` |
| `doctor` | `30s` |
| `logout` | `15s` |
| `whoami`、`contacts`、`chats`、`members`、`invites`、`messages`、`send`、`read`、`react`、`unsend` | `0`（制限時間なし） |

```sh
line send "Alice" --text "Hello" --timeout 30s
```

制限時間は、オプションの解析後から計測します。対象は、プロンプトとstdin、名前やメッセージの検索、認証の復旧、鍵の準備、転送です。`--timeout 0` で無効にできますが、個々のHTTPタイムアウトは引き続き適用されます。制限時間を過ぎると、通常は終了コード1を返します。

<a id="ctrl-c-and-signals"></a>

#### Ctrl-Cとシグナル

Ctrl-Cでプロンプト、QRのポーリング、通常のリクエストをキャンセルできます。SIGINTでは終了コード130、SIGTERMでは143を返します。パスワード入力時にオフにした端末のエコーは、CLIが終了する前に元へ戻します。従来のメールログインのリクエストは、それぞれのHTTPタイムアウトに従います。ローカルの暗号化処理とファイルの書き込みは、実行中のステップを終えてからキャンセルを判定します。

中断した変更が、すでにLINEに届いている場合があります。もう一度実行する前にLINEで確認してください。CLIが自動で再送することはありません。後続のアップロードや出力が失敗しても、確認済みの送信結果と、作成済みの非E2EEファイルメッセージのIDは保持されます。そのため、成功の出力とシグナルによる終了コードが同時に返ることがあります。

<a id="replacing-a-saved-session"></a>

#### 保存済みセッションの置き換え

ログイン時はLINEに接続する前にローカルストレージを検査し、有効な保存済みセッションがある場合は置き換えてよいか尋ねます。既存のセッションを残すには **no** と答えてください。`--force` で省略できるのはこの確認だけで、ストレージの検査、ヘッドレス環境の同意確認、セッション競合やプロトコルエラーの判定は通常どおり適用されます。

新しいセッションを保存する前にキャンセルした場合、ローカルにある以前のセッションは残ります。ただし、LINE側では別のセカンダリデバイスのセッション（`--transport chrome` の場合は以前のChrome形式のセッション）がすでにログアウトされている可能性があり、ログインは自動で再試行されません。保存できたかどうかわからない場合は、`line auth status --check` を実行してください。古いコピーを復元したり、そのままログインし直したりしないでください。保存完了後にシグナルを受け取った場合でも、保存完了のメッセージは出力されます。

<a id="daily-commands"></a>

## 日常のコマンド

<a id="let-the-cli-guide-you"></a>
<a id="interactive-mode"></a>

### 対話モード

ターミナルでは、トークやメッセージの指定を省略して一覧から選べます。

```sh
line messages
line send
line download
line read
line invites
line react
line unsend
```

番号で選ぶか、名前の一部を入力して検索します。`n` と `p` でページを移動し、`q` でキャンセル、Ctrl-Cで中止します。`--json`、`--error-format=json`、`--stdin` を使うと対話プロンプトが無効になるため、必須の引数はすべて渡してください。

<a id="find-chats-and-people"></a>
<a id="chats-and-contacts"></a>

### トークと連絡先

トークや相手を探し、スクリプトで使うIDを確認します。

```sh
line chats
line chats --search "Family"
line chats --unread
line chats --all --limit 50
line chats --show-ids
line contacts
line contacts --search "Alice"
```

`chats` はトーク一覧、`contacts` は友だち一覧を表示します。どちらもデフォルトでは20件を表示し、`--limit N` で件数を変更、`--limit 0` で全件を表示します。JSON出力では、`--limit` を指定しない限り一致する全件が返ります。`chats --all` を付けると、非アクティブなトークも含まれます。

`chats --unread` は、LINEが報告する未読数が1以上のトークだけを表示します。`--search`、`--limit`、`--all`、`--show-ids`、`--json`、`--details` と併用できます。LINEが未読数を返さないトークは除外されます。未読数が返されないだけでは、未読メッセージがあるとは限らないためです。未読トークを一覧表示しても既読にはなりません。既読にするには [`line read`](#mark-as-read) を使います。

<a id="naming-a-chat"></a>

#### トークの指定方法

`CHAT` を受け取るコマンドには、連絡先・ルーム・グループの完全なID、または1件のトークだけに一致する名前（大文字・小文字を区別しない）を渡せます。スペースを含む名前は引用符で囲んでください。

ターミナルでは、どのトークとも完全には一致しない名前や、複数のトークに一致する名前を指定すると、その名前を含むトークと連絡先の選択肢が表示されます。選ぶまで何も送信・変更されません。ターミナル以外（スクリプト、`--json`、`--stdin`）ではエラーになり、似た名前を完全なIDとともに最大5件表示します。部分一致や似た名前の候補を、選択なしに送信などの変更操作へ使うことはありません。名前は変わることがあるため、スクリプトではIDを使ってください。

<a id="look-up-other-people"></a>

#### 他のユーザーを調べる

友だち一覧にいないユーザーを調べるには、完全なユーザーMID、公開LINE ID（`--userid`）、または国際形式の電話番号（`--phone`）を使います。

```sh
line contacts --mid USER_MID
line contacts --mid FIRST_USER_MID --mid SECOND_USER_MID --json
line contacts --userid @alice --json
line contacts --phone "+81 9012345678" --json
line contacts --blocked --show-ids
line contacts block USER_MID
line contacts unblock USER_MID --json
```

- **`--mid`：** 対象ごとに繰り返し指定できます。指定したIDだけを入力順に検索し、同一IDの重複を除いたうえで、要求したすべてのIDについて結果を表示します。グループやルームのID、表示名、公開LINE IDではなく、完全なユーザーMIDを使ってください。使える形式は、従来の `u` に続く小文字16進数32文字、または現在の `u`／`U` に続くbase64url 43文字です。
- **`--userid`：** 先頭の `@` は付けても付けなくてもよく、付いていれば取り除かれます。IDは小文字に変換されます。
- **`--phone`：** `+` で始まる国際形式の番号を指定します（例：`+819012345678`、`"+81 9012345678"`）。
- いずれの方法でも友だちには追加されません。一致するユーザーが見つからない場合、`--userid` と `--phone` は終了コード1を返します（`--error-format=json` では `not_found`）。
- **`--blocked`：** ブロック中の連絡先とブロック済みのおすすめを、取得できれば名前付きで一覧表示します。`--read-only` モードでも使えます。
- **`contacts block` と `contacts unblock`：** 完全なユーザーMIDを指定します（自分のアカウントや、グループ・ルームのIDは指定できません）。どちらも保存済みのリクエスト連番を1つ確保して1回だけ試行し、`--read-only` モードでは拒否されます。

`--mid`、`--userid`、`--phone`、`--blocked` は互いに組み合わせられず、`--search` や `--limit` とも併用できません。スクリプト向けの出力は[連絡先検索のJSON](#contact-lookup-json)を参照してください。

<a id="how-names-are-shown"></a>

#### 名前の表示

MIDは必ず名前と一緒に表示されます。自分で設定した連絡先名は、プロフィール名より優先されます。`(unavailable)` はLINEがそのプロフィールを返さなかったこと、`(name unavailable)` はLINEが返したプロフィールに使える名前がなかったことを示します。どちらも、アカウントが削除されたかどうかを示すものではありません。

従来の複数人ルーム（IDが `r` で始まるもの）も `chats` に表示されます。名前のないルームには、メンバーから作った名前が付きます。LINEの通常の連絡先検索で公式アカウントやビジネスアカウントが返されない場合、`chats`、`contacts`、`messages --details --resolve-names`、`watch` は、そのアカウントのプロフィールから名前を取得します。

<a id="read-messages"></a>

### メッセージを読む

トークの最新メッセージをターミナルに表示するか、JSONで出力します。

```sh
line messages "Alice"
line messages "Alice" --limit 50
line messages "Alice" --show-ids
line messages CHAT_ID --json
```

`messages` は最新の20件を表示します。`--limit` には1〜100を指定できます。通常の出力は古い順に並び、`--json` だけを指定した場合はLINEが返した順序のままです。`--show-ids` を付けると、返信、リアクション、ダウンロード、送信取消に必要なIDを表示します。

メッセージを読んでも既読通知は送られず、本文がローカルに保存されることもありません。トークを既読にするには [`line read`](#mark-as-read) を使います。LINEが端末の鍵を提供しなくなった古い暗号化メッセージは、読めない場合があります。

`messages` と通常出力の `watch` では、ノートとアルバム（コンテンツ種別16および平文の `POSTNOTIFICATION` ラッパー）が次のように表示されます。ノートは `[Note: <first line>]` に続けて、残りの行と許可リスト内のLINEリンク、アルバムは `[Album: <title>]` とリンクです。

<a id="check-message-ids-without-decrypting"></a>

#### 復号せずにメッセージIDを確認する

本文の表示や鍵の取得をせずに、LINEが返したメッセージIDを確認するには、次を実行します。

```sh
line --error-format=json messages "Chat name" --diagnostics --json --limit 50
```

`--diagnostics` には `--json` が必要で、`--details`、`--resolve-names`、`--page`、`--cursor` とは併用できません。目的のIDが見当たらなくても、今回の応答に含まれていなかったことだけを意味します。詳しくは[診断フィールド](JSON.md#history-diagnostics)を参照してください。

<a id="history-pagination-json"></a>
<a id="older-history-json"></a>

### 過去の履歴（JSON）

```sh
line messages CHAT_ID --page --json --limit 50
line messages CHAT_ID --page --json --limit 50 --cursor 'NEXT_CURSOR'
```

`--page` には `--json` が必要で、`--cursor` にはその両方が必要です。1回の呼び出しで1ページを返します。ページには `schema_version: 1`、`chat_id`、`order: "newest_first"`、`messages`、`exhausted`、`stop_reason` が含まれ、履歴を最後まで取得していなければ `next_cursor` も含まれます。メッセージIDは文字列で、各ページは数値IDの新しい順に並びます。

`next_cursor` は変更せず、同じトークに対して渡してください。カーソルには正確な配信時刻とメッセージIDが記録されており、作成時刻は使いません。不正なカーソルや別のトークのカーソルは、履歴を取得する前にエラーになります。トーク名は先にIDへ解決されます。

| `stop_reason` | 意味 |
| --- | --- |
| `count_limit` | 指定した件数のメッセージを返しました。 |
| `page_limit` | ページは指定件数より少ないものの、空ではありません。 |
| `end_of_available_history` | カーソル自身のメッセージを除くと、残りのメッセージがありません。`exhausted: true` になり、`next_cursor` が省略されるのはこの場合だけです。 |

返された件数が指定より少なくても、履歴の末尾とは限りません。100件を指定しても、カーソル自身のメッセージが1件分を使うため99件になることがあり、カーソルから空のページが返ることもあります。読めるのは、LINEがこのクライアントにまだ提供している履歴だけです。すべての履歴も、一定の保存期間も保証されません。

配信時刻の欠落、不正なページ、先に進まないページはエラーになります。`--timeout` は取得とデコードに適用されます。タイムアウトやキャンセルはエラーとして扱われ、履歴の終わりとして報告されることはありません。一部のメッセージを復号できない場合も、ページとカーソルを出力したうえで0以外の終了コードを返します。続ける前に各メッセージの状態を確認してください。`--page` を付けない場合、`--json` はこれまでどおり単純な配列を返します。

<a id="detailed-content-and-chat-json"></a>
<a id="detailed-json"></a>

### 詳細JSON

```sh
line chats --details --json
line messages CHAT_ID --details --json --resolve-names
line messages CHAT_ID --details --page --json --limit 50
```

`--details` には `--json` が必要です。デコード済みのコンテンツと、未知の値を明示した `schema_version: 1` のエンベロープを返します。送信者名を取得するには `--resolve-names` を追加します。通常のJSONと `watch` の形式は変わりません。一部のメッセージを復号できない場合も結果は出力され、終了コードは0以外になります。フィールド、状態、制限については[詳細JSONのリファレンス](JSON.md#detailed-content)を参照してください。

<a id="list-group-members-and-mention-someone"></a>
<a id="members-and-mentions"></a>

### メンバーとメンション

グループのメンバーを一覧表示し、メッセージで相手をメンションします。

```sh
line members "Family group" --json
line members "Family group" --timeout 30s
line send "Family group" --text '😀 @Alex' --mentions '[{"start":3,"end":8,"mid":"USER_MID"}]'
line send "Family group" --text '@All hello' --mentions '[{"start":0,"end":4,"all":true}]'
```

`members` は、グループの現在のメンバー（`members`）と招待中のユーザー（`invitees`）を分けて、MID順に一覧表示します。他のコマンドで `USER_MID` を指定する箇所には、ここで取得したMIDを使えます。`--timeout` と `--error-format=json` に対応し、暗号鍵のネゴシエーションや登録、既読通知の送信はしません。

1対1のトークには対応していません。従来の複数人ルーム（`r...`）には対応しており、常に `invitees: []` と `invitees_complete: true` を返します。

<a id="member-json"></a>

#### メンバーのJSON

各エントリには、`mid`、表示名の `name`（取得できない場合は `null`）、`name_status`（`resolved` または `unavailable`）、`self` が含まれます。`schema_version: 1` のエンベロープには、`chat`、`members_complete`、`invitees_complete` も含まれます。

- リストが空でも存在していれば「完全」、省略されているか `null` であれば「不完全」として扱います。
- 完全性が表すのはメンバー一覧の応答そのものであり、プロフィールの取得可否やその後のメンバー変動は含みません。
- プロフィールの取得に失敗した場合、名前は取得不可になりますが、メンバーは残ります。
- `self` はLINEの応答に自分が含まれていた場合にのみ設定され、応答にないメンバーをCLI側で補完することはありません。

<a id="mentions"></a>

#### メンション

`--mentions` には、最大100件の範囲を表すJSON配列を指定します。

- `start` は開始位置（含む）、`end` は終了位置（含まない）で、元の本文のUTF-16コード単位で数えます。`😀` は2単位です。
- 各範囲には、完全なユーザーの `mid` か `"all": true` のどちらかが必要です。全員へのメンションは、グループかルームでのみ使えます。
- 範囲を重ねたり、サロゲートペアを分割したりすることはできません。
- 本文に `@name` と入力しただけではメンションになりません。
- メンションは `--text`、`--stdin`、`--reply-to` と併用できますが、`--file`、`--image`、プロンプトで入力するメッセージとは併用できません。

不正なメンションは、セッションを開く前に拒否されます。1回だけ試行するルールと暗号化のルールは通常どおり適用されます。メンション情報は、LINE for Chromeと同じく、暗号化された本文の外に置きます。

スクリプトでは、加工前のstdinの文字列とオフセットが一致するようにしてください。

```sh
printf '%s' '😀 @Alex' | line send "Family group" --stdin --reply-to MESSAGE_ID --mentions '[{"start":3,"end":8,"mid":"USER_MID"}]' --json
```

<a id="accept-or-reject-group-invitations"></a>
<a id="group-invitations"></a>

### グループ招待

```sh
line invites
line invites --json
line invites accept GROUP_ID
line invites reject GROUP_ID --json
```

`line invites` は、保留中のグループ招待をグループ名と完全なID付きで一覧表示します。ターミナルでは続けて、招待ごとに承認、拒否、スキップを選べます。

`accept` と `reject` には完全なグループIDを指定します。招待段階のグループはまだトークとして扱われないため、名前では指定できません。CLIはまず現在の保留リストにそのIDがあるか確認し、なければ `invalid_arguments` で停止して何も送信しません。

承認するとグループに参加します。暗号鍵の登録や取得、既読通知の送信はしません。そのグループで最初に `line send` を実行したときに、通常どおりグループ鍵が登録されることがあります。各変更は保存済みのリクエスト連番を使い、1回だけ試行します。結果が不明な場合は、再試行する前に `line invites` で確認してください。`--read-only` では `accept` と `reject` は拒否されますが、招待の一覧は表示できます。

CLIが送るどのリクエストでも、LINEは招待者の情報を返さないため、招待した人は表示されません。グループ名を取得できない場合も、招待は `name: null`、`name_status: "unavailable"` として一覧に表示されます。

<a id="send-messages-and-files"></a>

### メッセージやファイルを送信する

個人またはグループに、テキスト、ファイル、画像を送信します。

```sh
line send "Alice" --text "Hello!"
line send "Alice" --stdin < message.txt
line send "Alice" --text "Sounds good" --reply-to MESSAGE_ID
line send "Family group" --file ./report.pdf
line send "Family group" --file ./report.pdf --reply-to MESSAGE_ID
```

次のいずれか1つを指定します。

| オプション | 送信する内容 | 上限 |
| --- | --- | --- |
| `--text` | テキストメッセージ。 | 1〜10,000 UTF-16コード単位。 |
| `--stdin` | 標準入力から読み込んだテキスト。 | 1〜10,000 UTF-16コード単位。 |
| `--file` | 任意のファイル。画像、動画、音声も、元のバイト列のまま通常のファイルとして届きます。 | 20 MiB。 |
| `--image` | 画像メッセージとして送る静止画像（JPEGまたはPNG）。[画像メッセージ](#native-images)を参照してください。 | 20 MiB。 |

<a id="encryption"></a>

#### 暗号化

LINEがそのトークで対応していれば、送信にはLetter Sealingを使います。LINEがE2EE非対応と明示した場合、CLIは確認せずにHTTPS/TLSで送信します。転送中のデータは暗号化されますが、LINEは内容を読めます。スクリプト、`--json`、`--error-format=json`、`--stdin` でも同じ動作で、確認を求めることはありません。

Letter Sealingでのみ送信するには、次のように指定します。

```sh
line send CHAT_ID --file ./report.pdf --require-e2ee --json
```

E2EEを利用できない場合は、何も送信する前に `encryption_required` で停止します。

ファイルのE2EE対応は、テキストとは別に判定されます。機能情報の欠落や不正、鍵の不足、不完全なメンバー一覧、通信エラーが発生した場合に、Letter Sealingなしの送信へ切り替わることはありません。グループ鍵を登録するのは、自分で実行した送信で、現在のメンバーの完全な一覧がそろっている場合だけです。[LINE暗号化レポート2025（英語）](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)は、公式クライアントにおけるTLS、Letter Sealing、メディアのE2EEを説明しています。このCLIのメディア送受信が公式クライアントとどう動作するかについては、別途検証が必要です。

<a id="receipts"></a>

#### 送信結果

ターミナルの送信結果には `end-to-end encrypted` または `transport encrypted (no E2EE)` と表示されます。`--json` では、メッセージID、トークID、暗号化の状態、グループ鍵の登録、リクエスト連番を報告します。JSONの `encrypted: false` はLetter Sealingを使っていないことを示しますが、転送はHTTPS/TLSで保護されています。

> [!CAUTION]
> 送信、アップロード、その他のリモート変更は、それぞれ1回だけ試行されます。非E2EEのファイルメッセージは、アップロードが失敗する前に作成されている場合があり、構造化エラーにはその確認済みIDが残ります。結果が不明な場合は、再試行する前にLINEで確認してください。

<a id="native-images"></a>

#### 画像メッセージ

`--image` で送った画像は、トーク内にそのまま表示されます。

```sh
line send CHAT_ID --image ./screenshot.png --json
```

LINEが暗号化画像への対応を報告しているトークでは、画像をLetter Sealingで送信します。同じ暗号化済みJPEGを、画像本体とプレビューとして2回アップロードします。小さいプレビューを別に暗号化すると、画像の暗号化ストリームが再利用されるためです。そのため、アップロード量はJPEGの2倍になります。このようなトークでLetter Sealingの鍵を利用できない場合は、HTTPS/TLSに切り替えず、`encryption_required` で停止します。

LINEがそのトークで非E2EEの画像だけに明示的に対応している場合、転送はHTTPS/TLSで保護されますが、LINEは画像を読めます。これを防ぐには `--require-e2ee` を付けます。

`--image` が受け付けるのは、実際のJPEGまたは静止PNGのデータです。上限は20 MiB、デコード後4,000万ピクセル、1辺16,384ピクセルです。CLIはセッションを開く前にEXIFの向きを適用し、メタデータを削除し、透明部分を白で塗りつぶします。そのうえで縦横比を保ったまま総ピクセル数を1280×1280以内に収め、品質60のJPEGに変換します。

GIF、アニメーションPNG、BMP、WebP、音声・動画メッセージ、画像での返信には対応していません。画像は、テキスト、stdin、ファイル、メンションと併用できません。暗号化した画像は、実際のLINEの1対1のトーク1件とグループトーク1件で検証済みで、受信者のスマートフォンでトーク内に表示されました。[プロトコルの検証資料](protocol/endpoints/image-send.md)を参照してください。

<a id="download-or-change-a-message"></a>
<a id="download-react-unsend"></a>

### ダウンロード・リアクション・送信取消

添付ファイルの保存、メッセージへのリアクション、送信したメッセージの取り消しができます。

メッセージIDは `line messages CHAT --show-ids` または `--json` で確認します。

```sh
line download "Alice" --message MESSAGE_ID --output ./received.pdf
line download "Alice" --message IMAGE_MESSAGE_ID --output ./photo.jpg
line download "Weekend Trip" --message ALBUM_MESSAGE_ID --preview 2 --output ./thumb-2.jpg
line download "Work" --message FILE_MESSAGE_ID --output ./video.mp4 --max-size 200MiB --timeout 10m
line react "Alice" --message MESSAGE_ID --reaction love
line react "Alice" --message MESSAGE_ID --remove
line unsend "Alice" --message MY_MESSAGE_ID
```

リアクションは `like`、`love`、`laugh`、`surprise`、`sad`、`angry` です。送信を取り消せるのは自分のメッセージだけで、LINEのルールが適用されます。

<a id="how-the-message-is-found"></a>

#### 対象メッセージの検索

ダウンロード、リアクション、送信取消、`send --reply-to` は、指定したトークだけを検索します。検索の上限は10ページ（1ページ100件）または30秒で、認証の復旧にかかる時間も含みます。`--timeout` がそれより短い場合は、そちらが優先されます。メッセージはそのトーク内に存在する必要があり、送信取消では自分のメッセージかどうかも確認します。返信では、アップロード、グループ鍵の登録、送信の前に対象が見つかっている必要があります。全トークを対象としたID検索ではありません。

| 結果 | 意味 |
| --- | --- |
| `message_not_found` | 過去のページが空で返されました。 |
| `lookup_incomplete` | 10ページの上限に達しました。 |
| `deadline_exceeded` | 制限時間に達しました。 |

いずれの結果も、メッセージが存在しなかったことを証明するものではありません。対話式の選択肢には最新100件だけが表示されます。さらに前を探すには、古いメッセージのIDを直接指定してください。`messages --page` では、この検索よりも前までさかのぼれます。

<a id="downloads"></a>

#### ダウンロード

`download` は、画像、動画、音声、ファイル、同じトーク内のアルバムのプレビューを、20 MiBまで、または `--max-size` で指定した上限まで保存します。デフォルトの制限時間は2分です（`--timeout` で変更できます）。バイト列はそのまま保存されるため、出力ファイルの拡張子を変えても形式は変換されません。ダウンロードは保存前に暗号化データを検証し、既存のファイルを上書きせず、メッセージ内の情報から出力先パスを決めることもありません。メッセージの読み取りやダウンロードで、グループの暗号鍵を登録することはありません。

さらに大きいファイルを保存するには、`--output PATH` に `--max-size SIZE` を付けます。`SIZE` は整数に単位を付けて（省略可）、`100MiB`、`500MB`、`1GiB` のように指定します。指定できる最大値は `1GiB` です。2分以内に終わらない可能性がある場合は、`--timeout` も長くしてください。データはメモリーに溜めず、`PATH` と同じディレクトリの一時ファイルに書き込みます。`PATH` が作成されるのは、ダウンロードと検証が完了した後だけです。暗号化ファイルの復号中は、ファイルサイズの約2倍の空き容量が必要です。`--output -` とアルバムのプレビューの上限は20 MiBのままです。

上限を超えるファイルは `attachment_too_large` で失敗します。エラーメッセージには上限と、LINEがサイズを報告している場合はファイルサイズが表示されます。

プレビューのサムネイルがあるアルバム投稿では、`--preview N` でサムネイルを選べます（1から数え、デフォルトは `1`）。対話式の `line download` では、複数のプレビューがあるアルバムに `(N previews)` と表示され、どれを保存するか尋ねられます。ノート、別のトークから共有されたアルバム、ダウンロードできるプレビューのないアルバムは `unsupported_content` で失敗します。それ以外の添付ファイルに `--preview` を指定すると `invalid_arguments` で失敗します。

`DOWNLOAD_URL` で外部メディアを指す非暗号化メッセージ（公式アカウントやCDNのメディアなど）は、制限付きの専用接続でダウンロードします。この接続のルールは次のとおりです。

- ループバック、プライベート、リンクローカル、CGNAT、ドキュメント用、予約済みのアドレスと、NAT64でマッピングされたプライベートアドレスを遮断します。
- 標準以外のポート、ユーザー情報、URLフラグメントを拒否します。
- リダイレクトは最大3回までで、同じサイズ上限を適用します。
- 外部ホストにLINEの認証ヘッダーを送ることはありません。

`DOWNLOAD_URL` を持つ暗号化メッセージは拒否され、暗号化なしでダウンロードされることはありません。

<a id="album-previews-in-scripts"></a>

#### スクリプトでのアルバムプレビュー

ダウンロードできるアルバムのプレビューを探すには、`messages --details --json` の `content.post.preview_count > 0` を確認します。ネイティブのコンテンツ種別 `16` と、平文の種別0ラッパーの両方が対象です。

```sh
line --error-format=json messages CHAT_ID --details --json --limit 100 |
  jq -c '.messages[] | select(.content.post.type == "album" and .content.post.preview_count > 0) |
         {chat_id, message_id: .id, title: .content.post.title, preview_count: .content.post.preview_count}'

line --error-format=json download CHAT_ID --message ALBUM_MESSAGE_ID \
  --preview 1 --output ./thumb-1.jpg --json
```

<a id="send-a-download-to-another-program"></a>

#### ダウンロードを別のプログラムに渡す

トークとメッセージのIDを明示して指定します。

```sh
# Bashなどpipefailに対応するシェルの場合：
set -o pipefail
line download CHAT_ID --message MESSAGE_ID --output - | consumer
```

`consumer` は使用するプログラムに置き換えてください。このときstdoutには添付ファイルのバイト列だけが出力され、診断情報はstderrに出力されます。プロンプトと `--json` は使えず、CLIはバイナリデータをターミナルに書き出しません。実際に `-` という名前のファイルへ保存したい場合は `--output ./-` を使います。

暗号化メディアは最初の1バイトを書き出す前に検証されるため、ダウンロードや検証に失敗した場合は何も出力されません。出力の開始後にパイプが切断されたりキャンセルされたりすると、途中までのデータが残ることがあります。終了ステータスを確認し、`pipefail` を使ってください。ファイルに保存するときは `--output PATH` を使ってください。シェルの `>` によるリダイレクトでは、CLIが実行される前に既存のファイルが空になることがあります。

<a id="mark-a-chat-as-read"></a>
<a id="mark-as-read"></a>

### 既読にする

メッセージを読んだことを、トークの相手に知らせます。

メッセージの閲覧、イベントの受信、ダウンロードでは既読になりません。既読通知を送るには `line read` を実行します。トークの他のメンバーには **既読** と表示されます。

```sh
line read "Alice"
line read CHAT_ID --message MESSAGE_ID --json
```

`--message` を省略すると、最新50件のうち、他の人が送った最も新しいメッセージまで既読にします。該当するメッセージがなければ何も送信せず、`message_not_found` で失敗します。`--message` を指定する場合、そのメッセージは指定したトークにあり（リアクションと同じ方法で検索します）、他の人が送ったものである必要があります。自分のメッセージは既読にできません。

ターミナルでトークを指定せずに `line read` を実行すると、トークを選べます。未読メッセージのあるトークが先頭に表示され、送信前に確認を求められます。

他のリモート変更と同様に、既読通知は保存済みのリクエスト連番を使い、1回だけ試行します。結果が不明な場合は、再実行する前にLINEで確認してください。`--read-only` では拒否されます。JSONの結果には `action: "read"`、`chat_id`、`message_id`、`request_sequence` が含まれます。

<a id="watch-new-events"></a>
<a id="watch-events"></a>

### イベントの受信

新着メッセージなどのLINEイベントを、届くたびに受信します。

```sh
line watch
line watch --timeout 30s
line watch --limit 10
line watch --from-now
line watch --json | your-program
```

ターミナルでは、`watch` はメッセージごとに、時刻、トーク、送信者、本文または添付ファイルの種類を1行で表示します。

```text
14:05  Alice: See you at 7 ↵ bring snacks
14:06  Family · Bob: Running late
14:07  You → Alice: On my way
```

トークやユーザーごとに名前を1回取得してキャッシュし、取得できなかった場合はIDを表示します。その他のイベントは、`--verbose` を付けない限り表示されません。表示されないイベントも保存済みの位置は進みますが、`--limit` の件数には数えません。

stdoutがターミナルでない場合（パイプやファイル）や `--json` を指定した場合、`watch` はstdoutに1行1件のJSONイベントを、以前のリリースと同じ形式で出力します。状態メッセージはstderrに出力されます。ターミナルで `watch` を実行するスクリプトでは、`--json` を指定してください。

初回はLINEの現在の位置から始まります。2回目以降は保存されたチェックポイントから再開します。`--from-now` を指定するとチェックポイントを破棄し、新しいイベントから始めます。

| イベント | 意味 |
| --- | --- |
| `message` | メッセージが送信または受信されました。 |
| `operation` | LINEのその他の通知です。 |
| `resync_required` | LINEがイベントの欠落を報告しました。トークとメッセージを再取得してください。 |

重複の除去には `revision` を使ってください。イベントを書き出してからチェックポイントを保存するまでの間にプロセスが止まると、そのイベントがもう一度出力されることがあります。同時に実行できるwatcherは1つだけです。

<a id="updating-line-cli"></a>
<a id="update"></a>

## アップデート

新しいリリースを確認し、インストールします。

```sh
line update --check
line update
line update --check --json
```

`update` は、インストール済みのバージョン、GitHubの最新の安定版リリース、LINE CLIのインストール方法、検出した実行ファイルを表示します。ログインしていなくても使えます。`--check` は確認して次の手順を示すだけで、インストールやセッションロックの取得はしません。他のコマンドが更新を確認することはありません。

| インストール方法 | `line update` の動作 |
| --- | --- |
| macOSまたはLinuxの公式インストーラー | 新しい安定版があれば、ダウンロードして検証し、実行ファイルを置き換えます。 |
| Homebrew | `brew upgrade line-cli` を表示します。実行ファイルは引き続きHomebrewが管理します。 |
| Windowsの公式インストーラー | このコマンドの終了後に実行する、PowerShellのインストールコマンドを表示します。 |
| ソースからのビルド | リリースタグとビルド手順を案内します。 |
| その他 | リリースページを表示し、インストールしたときと同じ方法で更新するよう案内します。 |

<a id="when-self-update-works"></a>

#### 自己更新できる条件

実行ファイルを直接置き換えるのは、公式リリースのビルドで、同じフォルダーに公式インストーラーが作る記録ファイル `.line-cli-install` がある場合だけです。コピーしたバイナリ、記録ファイルのない古いインストール、ソースからのビルドはそのまま残します。これらは、インストールしたときと同じ方法で更新してください。公式インストーラーを再実行すると、記録ファイルが作成されます。インストール先のフォルダーを変更していても動作します。Windowsでは、表示されるコマンドが検出したフォルダーを `LINE_CLI_INSTALL_DIR` に設定するため、変更したインストール先が維持されます。

<a id="before-you-update"></a>

#### 更新の前に

実行中のコマンドとwatcherを停止してください。watcherを再起動するサービスも対象です。置き換え処理は、認証情報を読まずにwatcherとセッションのロックを取得し、どちらかのロックが使用中なら続行しません。インストーラーを同時に実行しないでください。

<a id="how-the-update-is-installed"></a>

#### 更新のしくみ

アップデーターは確認したリリースタグからアセットをダウンロードし、そのリリースのSHA-256チェックサムでアーカイブを検証します。新しい実行ファイルを同じフォルダーに用意してから、アトミックな名前変更で置き換えます。ダウンロード、チェックサムの検証、展開のいずれかに失敗した場合、インストール済みの実行ファイルは変更されません。ダウンロードと展開にはサイズの上限があります。sudoの使用、インストールの再試行、より新しいバージョンからのダウングレード、開発版やプレリリース版の順序の推測はしません。

<a id="json-output"></a>

#### JSON出力

`--json` はstdoutに結果を1つ出力し、診断情報はstderrに出力します。インストールの挙動も通常出力時と同じです。何も変更せずに確認だけをするには、**`--check` と `--json` の両方**を指定してください。フィールドには `current_version`、`latest_version`、`status`、`installation`、`executable`、`can_self_update`、`release_url` と、省略可能な `instructions`、`upgrade_command` があります。

| `status` | 意味 |
| --- | --- |
| `update_available`、`up_to_date`、`ahead`、`unknown_version` | 確認の結果。 |
| `updated` | インストールしました。`latest_version` がインストールされたバージョンになります。 |
| `updated_unconfirmed` | 実行ファイルは置き換えられましたが、フォルダーをディスクに同期できませんでした。再試行する前に `line version` を実行してください。 |
| `failed` | インストールされませんでした。 |

`current_version` は常に、コマンドを起動したバージョンです。`can_self_update` は自己更新に対応しているかどうかを示すもので、新しいバージョンがあるかどうかは示しません。

確認に成功した場合と手順を表示した場合は、更新があっても終了コード0を返します。確認やインストールに失敗した場合は0以外を返します。最初の確認に失敗した場合はJSONを出力しません。インストールに失敗した場合は、結果を出力してからエラー終了します。キャンセル時は通常のシグナルの終了コードを使います。

<a id="use-from-scripts"></a>
<a id="scripting"></a>

## スクリプト

JSON出力、構造化エラー、読み取り専用モードを使って、スクリプトやエージェントからLINE CLIを実行します。

<a id="json-output-and-exit-codes"></a>

### JSON出力と終了コード

```sh
line whoami --json
line contacts --json
line contacts --mid USER_MID --json
line chats --search "Family" --json
line messages CHAT_ID --json
line send CHAT_ID --stdin --json < message.txt
```

- 完全なトークIDを使い、メッセージIDは文字列のまま扱ってください。
- `--json`、`--error-format=json`、`--stdin` を使うと対話プロンプトが無効になるため、必須の引数はすべて渡してください。
- JSONとヘルプはstdoutに、診断情報はstderrに出力されます。
- 結果が空の一覧は `[]` です。

| 終了コード | 意味 |
| --- | --- |
| `0` | 成功、またはヘルプを表示しました。 |
| `1` | CLIまたはネットワークのエラー。 |
| `65`–`78` | ストレージのエラー。[ストレージの終了コード](#storage-exit-codes)を参照してください。 |
| `130`、`143` | SIGINTまたはSIGTERMで停止しました。 |

| コマンド | 主なJSONフィールド |
| --- | --- |
| `whoami` | プロフィールとアカウントID。 |
| `contacts` | 友だちの名前とID。 |
| `contacts --mid MID` | 重複を除いた要求MIDごとに1件のレコードと、検索の状態。 |
| `contacts --userid HANDLE`、`contacts --phone +CCNUMBER` | 解決された連絡先のオブジェクト1件（一致しない場合は `not_found` で終了コード1）。 |
| `contacts --blocked` | ブロック中の連絡先とブロック済みのおすすめの配列。 |
| `contacts block`、`contacts unblock` | 操作（`block_contact` または `unblock_contact`）、`chat_id`、`request_sequence`。 |
| `chats` | ID、種類、未読数、省略可能な最終アクティビティの時刻。 |
| `messages` | ID、送信者、時刻、内容、暗号化、状態。 |
| `send` | メッセージID、トークID、暗号化、グループ鍵の登録、リクエスト連番。 |
| `download` | 出力先のパス、バイト数、メッセージID。 |
| `read`、`react`、`unsend` | 操作、トークID、メッセージID、リクエスト連番。 |
| `invites` | `schema_version: 1` と `invitations`（`chat_id`、nullになりうる `name`、`name_status`）。 |
| `invites accept`、`invites reject` | 操作（`accept_invitation` または `reject_invitation`）、トークID、リクエスト連番。 |
| `watch` | 1行に1件のJSONイベント。 |
| `update` | インストール済みと最新のバージョン、状態、インストール方法、次の手順。確認だけをする場合は `--check --json` を使います。 |
| `doctor` | `schema_version: 1`、`checks`（`id`、`status`、`message`、省略可能な `next_step` と文字列の `details`）、状態ごとの件数を表す `summary`。 |

一部のメッセージを復号できない場合も、`messages --json` は各メッセージの状態を含む配列全体を出力してから、終了コード1を返します。暗号化されたチャンクやサーバーの生の応答は出力しません。

<a id="structured-errors"></a>

### 構造化エラー

コマンドの前に `--error-format=json` を付けると、stderrに構造化エラーが1件出力されます。成功時の結果や部分的な結果は、通常どおりJSONとしてstdoutに出力されます。

```sh
line --error-format=json send CHAT_ID --stdin --json < message.txt
```

`--read-only` の前後どちらにも指定でき、付けるとプロンプトは無効になります。主要なコマンドと `auth status` で使えます。ログイン、ログアウト、移行、イベント受信（watch）、アップデート（update）では、処理を始める前に拒否されるため、それぞれの通常の診断出力を使ってください。

各エラーには、安定したコードと処理の段階が含まれます。メッセージ操作では、判明しているトークとメッセージのID、リクエスト連番、操作を試行したかどうか、その結果、準備やアップロードの各段階も報告します。アップロードが失敗してもファイルメッセージが確認済みになることがあり、結果の書き出しに失敗しても送信は確認済みのままです。

`unknown` の操作は、ネットワークエラーの後であっても自動で再試行しないでください。先にLINEで確認してください。ストレージとシグナルの終了コードは変わりません。[エラーのフィールド、コード、例](JSON.md#errors)を参照してください。

<a id="read-only-mode"></a>

### 読み取り専用モード

スクリプトやエージェントに読み取りだけを許可するには、コマンドの前に `--read-only` を付けるか、`LINE_CLI_READ_ONLY=1` を設定します。

```sh
line --read-only messages CHAT_ID --json
LINE_CLI_READ_ONLY=1 line chats --json
line --read-only --error-format=json send CHAT_ID --text "hi"   # 拒否されます
```

**拒否されるもの：** `send`、`read`、`react`、`unsend`、`invites accept`、`invites reject`、`contacts block`、`contacts unblock`、`login`、`logout`、`auth migrate`、`update` によるインストール。これらは、プロンプト、stdin、添付ファイル、セッションロック、認証情報の保存先、ネットワーク、リクエスト連番のいずれにも触れる前に停止します。

**使えるもの：** 読み取り（`contacts --blocked`、`--userid`、`--phone` を含む）、`watch`（再開位置はローカルに保存されます）、`download`、`auth status`、`doctor`、`update --check`、`help`、`version`。読み取りでも、アクセストークンが更新されることはあります。

`LINE_CLI_READ_ONLY` には、`1` または `true`（有効）と、`0`、`false`、未設定（無効）を指定できます。それ以外の値では、すべてのコマンドが `invalid_arguments` で失敗するため、入力ミスで保護が知らないうちに外れることはありません。`--read-only=false` で環境変数を上書きすることはできません。拒否されたコマンドは終了コード1を返し、JSONのエラーコードは `read_only`（段階は `preparation`）です。メッセージ操作では `attempted: false` と `outcome: "not_attempted"` が報告されます。読み取り専用モードでも、コマンドのヘルプは表示できます。

<a id="json-lookup-results"></a>
<a id="contact-lookup-json"></a>

### 連絡先検索のJSON

`contacts --mid MID --json` は、IDが1つの場合でも配列を返します。各レコードには、通常の連絡先フィールドである `mid`、`displayName`、`displayNameOverridden`、`statusMessage`、`picturePath` に加えて、次のフィールドがあります。

| フィールド | 意味 |
| --- | --- |
| `effectiveDisplayName` | 自分で設定した名前。設定していない場合はプロフィール名。名前を取得できない場合は空です。 |
| `status` | LINEがプロフィールを返した場合は `resolved`、そのMIDを返さなかった場合は `unavailable`。 |

プロフィールを取得できなかった場合も、要求した `mid` と、空の名前・プロフィールのフィールドを持つレコードが出力されます。返されたプロフィールの名前が空のこともあるため、表示するときはMIDで代用してください。入力したIDが重複していると1件にまとめられるため、レコードの対応付けには `mid` を使ってください。

LINEがすべてのプロフィールを返した場合、コマンドは終了コード0を返します。取得できないものがあった場合は、配列全体を出力し、その件数をstderrに報告して終了コード1を返します。この配列は部分的な結果として利用できます。ネットワーク、認証、不正な応答のエラーでは、それより前のバッチが成功していても配列は出力されません。

<a id="account-and-session"></a>

## アカウントとセッション

セッションの保存先と状態の確認方法、ログアウトの手順を説明します。

<a id="where-your-session-is-stored"></a>
<a id="storage-and-sign-out"></a>

### 保存先とログアウト

CLIが保持するLINEアカウントは、OSのユーザーごとに1つです。

| システム | セッションの保存先 |
| --- | --- |
| macOS | キーチェーン。 |
| Linux | 暗号化されたセッションファイル。その鍵はSecret Serviceに保存されます。 |
| Windows | Windowsアカウント（DPAPI）で保護された暗号化セッションファイル。 |

パスワードはログインにだけ使われ、保存されることはありません。コマンドはセッションを更新する間ロックをかけます。セッションが使用中と表示された場合は、他のコマンドが終わってから再試行してください。

<a id="check-local-storage"></a>

#### ローカルストレージの確認

```sh
line auth status
line auth status --check --json
```

`auth status` は、ローカルストレージを読み取れるかどうかを確認します。LINEへの接続やトークンの更新はせず、保存済みのログインが今も有効かどうかまでは検証しません。読み取れないストレージは、ログアウト状態ではなく読み取り不能として報告されます。

`--check` を付けると、ロック解除プロンプトを出さずに試せる範囲で、ストレージへの書き込み可否も検査します。macOSのキーチェーンとLinuxのSecret Serviceでは `interactive_check_required` と報告されることがあり、完全な書き込み検査は対話式のログイン時に実施されます。再起動後のヘッドレス環境でのアクセスは、実際のマシンで確認するまで `expected_not_verified` のままです。

<a id="sign-out"></a>

#### ログアウト

```sh
line logout
line logout --local-only
```

`line logout` は、LINEサーバー上でこの端末のセッションを失効させてから（`--timeout` で変更可能、デフォルトは `15s`）、保存済みの認証情報を削除します。スマートフォンや他の端末はログアウトされず、LINEアカウントもそのまま有効です。LINEがセッションはすでにログアウト済みと応答した場合も、ローカルの認証情報は削除されます。オフラインなどで失効に失敗した場合、ローカルの認証情報は残ります。オンラインになってから再試行するか、`--local-only` でLINEに接続せずに削除してください。

<a id="token-refresh"></a>

### トークンの更新

アクセストークンの更新時期はLINEが決めます。ログインから数日で更新が必要になることもあるため、固定の有効期間を前提にしないでください。保存済みのリフレッシュトークンが使える間は、再起動後もCLIが自動でアクセストークンを更新します。LINEが更新を拒否した場合、コマンドはその旨を表示して `line login` の実行を求めます（JSONのコードは `authentication_failed`）。時間をおいて再試行しても解決しません。リフレッシュトークンがない場合も `line login` が必要です。

読み取りのリクエストは、認証情報を更新して1回だけ再試行することがあります。送信、リアクション、送信取消、アップロードが自動で繰り返されることはありません。結果が不確かな操作を繰り返す前に、LINEで確認してください。watcherは必要に応じて、保存済みの認証情報で再接続します。

保存済みのセッションが無効になるのは、LINEのサーバーから明示的なログアウトの通知があった場合だけです。トークンの期限切れ、一般的なHTTP 401や403、更新の拒否、ネットワーク障害だけでは無効になりません。LEGYでは、LINEがトークンの更新を `INVALID_REQUEST` で拒否した場合も、ログアウトの通知として扱います。ログアウトの通知から、別のクライアントにセッションが置き換えられたかどうかがわかるとは限りません。トークンの更新後にストレージへの保存が失敗した場合、新しいトークンを保存できたか保証できないため、以降のリクエストは停止します。

更新のタイミング、再試行のルール、その根拠については、[トークンとセッションの監査](SESSION.md#token-refresh)を参照してください。

<a id="linux-servers-and-headless-storage"></a>
<a id="linux-servers"></a>

## Linuxサーバー

デスクトップキーリングがないサーバーで、ログイン、コマンドの実行、watcherの常時稼働を行います。

<a id="enroll-without-an-unlocked-keyring"></a>
<a id="headless-sign-in"></a>

### ヘッドレスログイン

ロック解除済みのデスクトップキーリングがないサーバーやSSHホストでは、この方法を使います。次の環境が必要です。

- 通常のUnixアカウントと対話式ターミナル（SSHでは `ssh -t user@host` で接続します）
- systemd 256〜259の信頼できる `/usr/bin/systemd-creds`（それより古いバージョンや、未検証の新しいバージョンは拒否されます）
- 稼働しているユーザー認証情報ブローカー

```sh
line login --headless
line auth status --check --json
```

最初のコマンドはQRログインを使います。メールアドレスとパスワードを使う場合は、代わりに `line login --headless --email you@example.com` を実行します。ストレージを確認する前に、**Session saved securely** と表示されるまで待ってください。`--headless` は保存方式を切り替えるだけで、ログイン自体には引き続きターミナルとスマートフォンが必要です。

LINEに接続する前に、CLIは **Host key; no TPM** への同意を求めます。これは `--force` でも省略できません。この鍵は、他の非特権ユーザーからセッションを保護しますが、root、自分のアカウントで動作するマルウェア、ディスク全体のコピーからは保護できず、TPMによる保護もありません。セッションの保存前にキャンセルした場合、新しいローカルセッションは残りません。

設定後の通常のコマンドには `--headless` は不要です。再ログインしても、選んだ保存方法がそのまま使われます。`login --headless` が既存のネイティブセッションを変換したり上書きしたりすることはありません。コマンド、SSH、cron、サービスでは、同じUnixアカウントと設定フォルダーを使ってください。

Debian 13（systemd 257）とUbuntu 26.04（systemd 259）は、使い捨てのVMで検証済みです。対象のその他のバージョンでは、実機で動作することを確認してください。UniPiと物理TPMでの動作は検証されていません。

<a id="move-an-existing-linux-session"></a>
<a id="move-an-existing-session"></a>

### 既存セッションの移行

動作しているネイティブのLinuxセッションをヘッドレスストレージに移すには、次を実行します。

```sh
line auth migrate --storage=headless
```

移行には対話式ターミナルが必要で、ログイン時と同様にホスト鍵のみの保護に対する明示的な同意を求められます。先にwatcher、自動化処理、古いバージョンのCLIを停止してください。トークン、暗号鍵、リクエスト連番、watchのチェックポイントはそのまま引き継がれ、LINEへの接続やパスワードの入力は必要ありません。

移行が途中で止まった場合は、同じコマンドをもう一度実行してください。`migration.pending` を削除したり、`session.enc` を手動で置き換えたりしないでください。後処理が終わるまで、`line auth status` は `migration_pending` を報告します。復旧のしくみは[ヘッドレスストレージの内部仕様](SESSION.md#headless-storage-engine)で説明しています。

<a id="run-a-watcher-without-a-login-session"></a>
<a id="run-a-watcher-service"></a>

### watcherをサービスで動かす

専用の非特権アカウントで、対話式にログインします。再起動後、サービスと同じユーザー・同じ環境で `line auth status --check` を実行し、`HOME` と `XDG_CONFIG_HOME` をそろえておいてください。CLIがサービスやcronジョブを作成することはありません。

systemdのユーザーサービスにする場合は、そのアカウントで次の内容を `~/.config/systemd/user/line-watch.service` として保存します。`line` を別の場所にインストールした場合は `ExecStart` を変更してください。`%h` はアカウントのホームフォルダーです。ユーザーサービスには `User=` を追加しないでください。

```ini
[Unit]
Description=LINE event watcher
StartLimitIntervalSec=300
StartLimitBurst=5

[Service]
Environment=HOME=%h
Environment=XDG_CONFIG_HOME=%h/.config
UMask=0077
NoNewPrivileges=true
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
LockPersonality=true
MemoryDenyWriteExecute=true
ExecStart=%h/.local/bin/line watch
Restart=on-failure
RestartSec=15s
RestartPreventExitStatus=65 69 74 78

[Install]
WantedBy=default.target
```

これらの設定は、[issue #3](https://github.com/kongesque/line-cli/issues/3)で報告されたDebian 13、systemd 257.13、ARM64のマシンで動作しました。サービスを有効にする前に、自分のマシンでも確認してください。`AF_UNIX` は認証情報ブローカーの動作に、`AF_INET` と `AF_INET6` はLINEへの接続とDNSに必要です。

```sh
systemctl --user daemon-reload
systemctl --user start line-watch.service
systemctl --user status line-watch.service
# ストレージとwatcherが動作することを確認してから有効にします：
systemctl --user enable line-watch.service
```

対話ログインなしでユーザーサービスを起動するには、管理者によるlingeringの有効化が必要になる場合があります。システムサービスにする場合は、`User=linebot` を追加し、両方の環境変数に `/home/linebot` の明示的なパスを使い、`WantedBy=multi-user.target` を設定します。

watchの出力には私的なメッセージが含まれます。ジャーナルと出力ファイルへのアクセスを制限してください。cronジョブでも同じアカウントとパスを使い、`umask 077` を設定してください。

<a id="diagnose-a-headless-service"></a>
<a id="diagnose-a-service"></a>

### サービスの問題を調べる

[issue #3](https://github.com/kongesque/line-cli/issues/3)のユーザーサービスでは、次のsystemd設定で失敗しました。

| 設定 | 結果 |
| --- | --- |
| `PrivateTmp=true` | ヘッドレスヘルパーを利用できず、終了コード69。 |
| `ProtectSystem=strict` | ヘッドレスヘルパーを利用できず、終了コード69。 |
| `ProtectHome=read-only` | ファイル書き込みの失敗などにより、0以外で終了。 |

初期構成のユニットには、これらの設定や `PrivateUsers=` を含めないでください。`ReadWritePaths=%h/.config/line-cli` を追加するだけでは、失敗は解消しませんでした。これらは1つのユーザーサービス環境での結果であり、すべてのシステムサービスに当てはまるルールではありません。

systemdが作成するユーザー名前空間により、ユーザーごとのサービスからホストのrootユーザーが見えなくなることがあります。`PrivateUsers=true` を設定すると、root所有のヘルパーが未マッピングの所有者として見える場合があります（[systemd 257のドキュメント](https://github.com/systemd/systemd/blob/v257/man/systemd.exec.xml)）。CLIは、所有者と権限を検証できないヘルパーを拒否します。読み取り専用のマウントは、ロック、パスの記録、更新されたトークン、リクエスト連番、watchのチェックポイントの書き込みも妨げることがあります。`$XDG_CONFIG_HOME/line-cli` と `$HOME/.config/line-cli` は、別のフォルダーであっても両方に書き込み権限が必要です。

サービスユーザーで `line auth status --check --json` を、対話式と、同じ環境・同じ保護設定の一時的なユニット内の両方で実行してください。必要に応じて実行ファイルのパスを変更します。

```sh
systemd-run --user --wait --collect \
  --property=Environment=HOME="$HOME" \
  --property=Environment=XDG_CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}" \
  --property=UMask=0077 \
  --property=NoNewPrivileges=true \
  --property='RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6' \
  --property=LockPersonality=true \
  --property=MemoryDenyWriteExecute=true \
  "$HOME/.local/bin/line" auth status --check --json
```

この確認はローカルで完結し、LINEには接続しません。サンドボックスの設定は1つずつ変更してください。

- `headless_helper_untrusted`（終了コード69）：ヘルパーまたはその親フォルダーが、所有者または権限の確認に失敗しました。エラーに示されたサンドボックス設定と、実際のインストール先の権限を確認してください。
- `headless_unavailable`：ヘルパーの検出、バージョンの確認、またはrootとしての実行に失敗しました。失敗した手順はエラーに示されます。
- `storage_unavailable`：認証情報ブローカーの処理またはデータの復号（unseal）に失敗した可能性があります。ヘルパーのstderrは表示されません。

再ログインやファイルの削除を検討する前に、サービス環境を動作する状態に戻してください。サービスが停止した場合は、ストレージを修復してから `systemctl --user reset-failed line-watch.service` を実行し、サービスを再び起動します。終了コード69では、watcherの自動再起動が止まります。この再起動ポリシーが、送信やその他のリモート変更に適用されることはありません。

<a id="linux-session-files-and-upgrades"></a>
<a id="session-files-and-upgrades"></a>

### セッションファイルとアップグレード

Linuxでは、暗号化されたセッションファイルと2つのプロセスロックは `$XDG_CONFIG_HOME/line-cli`（通常は `~/.config/line-cli`）にあります。`XDG_CACHE_HOME` を変更してもロックの場所は変わりません。このフォルダーは `0700`、その中のファイルは `0600` の非公開にしてください。CLIは、安全でない所有者、誤ったファイル種別、フォルダーやファイルのシンボリックリンク、ハードリンクされたファイルを拒否します。既存の親フォルダーの権限は変更しません。

ログイン時は、入力を求める前にストレージを確認し、LINEへ接続する直前にもセッションとストレージを再確認します。書き込みは一時的な別の認証情報の項目やファイルに対して行うため、使用中のセッションはそのまま残ります。ストレージが読み取れない場合や破損している場合は、先にアクセスを復旧するか、明示的にログアウトしてローカルセッションを削除してください。入力中に別のログインやログアウトでセッションが変更された場合は、コマンドを最初からやり直してください。

Linuxでは、これまでに確認したセッションのパスも `$HOME/.config/line-cli` の `native-paths.json` に記録します。以前のリリースで別の `XDG_CONFIG_HOME` を使っていた場合は、移行やログアウトの前に、古い場所ごとに `line auth status` を1回ずつ実行してください。こうすることで、別のフォルダーがまだ必要とする鍵をCLIが削除しないようにできます。近道としてパスの記録やロックファイルを削除しないでください。

このロック配置のバージョンにアップグレードする前に、古いコマンドとwatcherを停止してください。古いバイナリと新しいバイナリを同時に実行することはサポートされていません。ロックファイルはログアウト後も残しておいてください。ネイティブのLinuxストレージはSecret Serviceのキーリングごとに1つの鍵を使うため、複数の設定フォルダーで複数のアカウントを使い分ける方法はサポートされていません。

永続化が不確かであることを示すエラーが表示された場合、ファイルはすでに書き換わっている可能性があります。同じローカル操作を繰り返し、古いコピーは復元しないでください。ログアウト時は非公開の復旧用記録を保持するため、再実行すれば中断された後処理を完了できます。

<a id="storage-exit-codes"></a>

### ストレージの終了コード

| コード | 意味 |
| --- | --- |
| 65 | 形式の不正、鍵の不足、認証の失敗、または保護方式の不一致。 |
| 69 | ストレージやヘルパーの利用不可、またはタイムアウト。 |
| 74 | 永続化が不確か、または確認用データの後処理に失敗。 |
| 75 | ローカルでの競合、ログイン中のストレージの変更、またはヘルパーのキャンセル。 |
| 78 | 設定、同意、移行、修復、または対話式の確認が必要。 |

シグナルが優先され、SIGINTでは130、SIGTERMでは143を返します。その他のCLI・ネットワークエラーは終了コード1です。ストレージを利用できない場合でも、`auth status --json` は状態オブジェクトを出力してから、対応するコードで終了することがあります。

<a id="troubleshooting"></a>

## トラブルシューティング

インストール、ログイン、送信がうまくいかない原因を調べます。

まずは `line doctor` を実行してください。何も変更せず、未ログイン状態や `--read-only` モードでも使えます。

```sh
line doctor
line doctor --offline      # ネットワークなし：リリース、ログイン、時刻の確認を省略
line doctor --json
```

インストール済みのバージョンと `PATH` 上の他のコピー、ローカルストレージ、保存済みセッション、LINEがそのセッションを受け付けるかどうか、Letter Sealingキー、時刻のずれ、watcherを確認し、問題があれば次の手順を提案します。

`--json` を指定すると、`line_auth` のチェックでは、アクセストークンの発行日時（`token_issued_at`）と、line-cliがトークンを更新する日時（`refresh_due`）もUTCで報告します。LEGYでは、`next_access_header` が `seen` または `absent` となり、LINEの応答に `x-line-next-access` ヘッダーが含まれていたかどうかを示します。トークンの値は表示しません。

LINE for Chromeのセッションでターミナルから `line doctor` を実行すると、LINE for Chromeが2027年1月26日に終了することを知らせ、その日までに `line logout` を実行してから `line login` を実行し、LEGYに切り替えるよう案内します。UTCで同日以降は、ログインの確認で本来「Could not reach LINE」と表示される場合に、LINE for Chromeのサービスが終了したことを知らせ、同じ手順で再ログインするよう案内します。

各チェックは、`version`、`install`、`storage`、`session`、`line_auth`、`e2ee_keys`、`clock`、`watch` という安定したIDとともに、`pass`、`warn`、`fail`、`skipped` のいずれかを報告します。終了コード1になるのは、いずれかのチェックが失敗した場合だけです。ログインの確認はプロフィールを1回読むだけです。通常の読み取りと同様にアクセストークンを更新することはありますが、再ログインはしません。watcherの確認では、watcherのロックを一時的に試し、すぐに解放します。

レポートではホームフォルダー内のパスを `~/…` と表示し、トークン、鍵、ユーザーやトークのID、名前、メールアドレス、メッセージ、サーバーの応答は含みません。そのため、GitHubのIssueにそのまま貼り付けられます。

| 症状 | 次に確認すること |
| --- | --- |
| ドキュメントに記載されたオプションが不明と表示される | `line version` と `line COMMAND --help` を実行し、そのリリースタグのドキュメントと比べてください。`line update --check` で更新を確認できます。`PATH` 上に `line` が複数ある場合は、`line doctor` が警告します。 |
| `encryption_required` | LINEがE2EE非対応と報告し、`--require-e2ee` によって送信が止められました。このオプションを外すとHTTPS/TLSで送信しますが、LINEはその内容を読めます。`--image` で、LINEが暗号化画像を求めているのにLetter Sealingの鍵がないと報告した場合は、オプションを外しても画像は送信されません。 |
| ログインやSSH上のサービスがストレージにアクセスできない | 同じユーザーと環境で `line auth status --check --json` を実行してください。[サービスの問題を調べる](#diagnose-a-service)の手順に従い、エラーを回避するためにセッションファイルを削除しないでください。 |
| 送信に失敗した、または最近の履歴に見当たらない | 繰り返す前にLINEで確認してください。[構造化エラー](#structured-errors)で、確認済みの操作と結果が不明な操作を区別できます。最近の履歴にないからといって、配信されなかったとは限りません。 |
| 履歴ページの件数が少ない、または一部を読めない | `exhausted` がtrueでない限り、そのページのカーソルで続けてください。各メッセージの状態と終了コードを確認してください。古い鍵や履歴を取得できない場合があります。 |

不具合を報告するときは、`line doctor` の出力、実行したコマンド、非公開情報を除いたエラーを含めてください。トークン、パスワード、QRやPINの値、鍵、私的なメッセージは絶対に含めないでください。

<a id="reference"></a>

## リファレンス

<a id="command-help"></a>
<a id="built-in-help"></a>

### 組み込みヘルプ

ターミナルから離れずに、コマンドやオプションの使い方を調べられます。

`line help` は、用途別のコマンド一覧に加え、グローバルオプションと、スクリプトやエージェント向けの注意事項を表示します。`line help COMMAND` は、そのコマンドのオプションを用途別にまとめ、使用例と、そのコマンドの解説ページへのリンク（[ドキュメントサイト](https://kongesque.github.io/line-cli/)）も表示します。

```sh
line help
line help send
line send --help
```

ヘルプはstdoutに出力され、終了コード0を返すため、`line send --help | less` のように使えます。ターミナルでは見出しが太字になります。パイプに出力する場合や、`NO_COLOR` または `TERM=dumb` を設定した場合はプレーンテキストになります。コマンドやオプションを打ち間違えると、`unknown option --limt; did you mean --limit?` のように最も近い候補を1行で表示し、終了コード1を返します。グローバルオプション（`--read-only`、`--error-format`）はコマンドの前に指定します。

<a id="shell-completion"></a>

### シェル補完

`line completion SHELL` は、コマンド、サブコマンド、オプション、リアクションなどの固定値を補完するスクリプトを出力します。セッションを読み取らず、ネットワークにも接続しません。アップグレードした後は、スクリプトを生成し直してください。

Bash（一度保存し、`~/.bashrc` から読み込みます）：

```sh
line completion bash > ~/.line-completion.bash
echo 'source ~/.line-completion.bash' >> ~/.bashrc
```

Zsh（`~/.zshrc` で `compinit` が実行される前に、ファイルを `fpath` 上に置きます）：

```sh
mkdir -p ~/.zfunc
line completion zsh > ~/.zfunc/_line
# ~/.zshrcでcompinitより前に記述： fpath=(~/.zfunc $fpath)
```

Fish：

```sh
line completion fish > ~/.config/fish/completions/line.fish
```

PowerShell（`$PROFILE` に追加します）：

```powershell
line completion powershell | Out-String | Invoke-Expression
```

トーク名、メッセージID、その他のアカウント情報は補完されません。補完するにはセッションを読み取る必要があるためです。Homebrewは、まだこれらのスクリプトをインストールしません。

<a id="build-from-source"></a>

### ソースからビルドする

GitとGo 1.27.5が必要です。macOSではさらに、キーチェーン対応のためにXcode Command Line ToolsとCGOが必要です。

macOSまたはLinuxの場合：

```sh
git clone https://github.com/kongesque/line-cli.git
cd line-cli
./install.sh
```

Windowsの場合は、PowerShellで次を実行します。

```powershell
git clone https://github.com/kongesque/line-cli.git
Set-Location line-cli
$env:CGO_ENABLED = "0"
go build -trimpath -o .\bin\line.exe ./cmd/line
.\bin\line.exe help
```

開発者向けのチェック、テスト用データ、プラットフォーム統合、リリース手順については、[開発ガイド](DEVELOPMENT.md)を参照してください。通常のテストは合成データと擬似APIを使います。実際のLINEを使うテストには、明示的な許可が必要です。

<a id="current-limitations"></a>
<a id="limitations"></a>

### 制限事項

LINE CLIが対応していない機能と、利用上の制限です。

- LINEがE2EE非対応と報告した場合、送信にはHTTPS/TLSが使われ、LINEは内容を読めます。`--require-e2ee` を指定すると、このような送信を止められます。[LINE暗号化レポート2025（英語）](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)を参照してください。
- 保存できるLINEアカウントは、OSのユーザーごとに1つです。
- QRログインには、利用可能なLetter Sealingキーが必要です。
- 履歴の1ページは最大100件です。まだ取得できる古い履歴は、`--page --json` とそのカーソルで読めます。操作や返信の対象の検索は、10ページまたは30秒で終了します。
- ファイルを送るには、LINEがメディアへの対応を報告している必要があります。非E2EEの場合はHTTPS/TLSで送信します。音声・動画メッセージ、アニメーション画像、画像での返信、スタンプは送信できません。
- ダウンロードは、20 MiBまで（`--max-size` と `--output PATH` を使う場合は1 GiBまで）の画像、動画、音声、ファイルに対応しています。外部メディアのURLからダウンロードするのは、非暗号化メッセージの場合だけです。
- メッセージを読んでも既読通知は送られません。既読にするには `line read` を使います。
- リリース版バイナリは署名も公証もされていません。
- LINEのプロトコルが変更されると、互換性に影響する場合があります。一部の処理には、より幅広い実環境での検証が必要です。

LINE CLIは `beeper/line` から派生した独立プロジェクトです。LINEの公式製品ではなく、BeeperやMatrixホームサーバーも不要です。
