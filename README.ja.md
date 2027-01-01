# LINE CLI：個人のLINEアカウント向けコマンドラインクライアント

[English](README.md) | [繁體中文（台灣）](README.zh-TW.md) | 日本語 | [ภาษาไทย](README.th.md)

**LINE CLI** は、個人のLINEアカウントをターミナルから使うためのGo製の非公式CLIです。
トークの閲覧、メッセージやファイルの送信、添付ファイルのダウンロード、イベントの受信ができます。
**macOS、Linux、Windows**に対応し、対話形式の操作とJSON出力を利用できます。
ボットアカウントやLINE Messaging APIの設定は不要です。

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/kongesque/line-cli)](https://github.com/kongesque/line-cli/blob/main/go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[ドキュメント](https://kongesque.github.io/line-cli/ja/) · [インストール](#install-line-cli) · [クイックスタート](#quick-start-send-your-first-line-message) · [コマンド](#line-messaging-commands) · [自動化](#automate-line-with-json-and-shell-scripts)

![LINE CLI：ターミナルから個人のLINEでメッセージ送信、ファイル共有、自動化](banner.png)

このREADMEは開発ブランチの説明です。リリース済みバージョンについては該当タグのREADMEと
`line COMMAND --help` を確認してください。[変更履歴](CHANGELOG.md)も参照してください。

<a id="install-line-cli"></a>

## LINE CLIのインストール

### macOS：Homebrew

```sh
brew install kongesque/tap/line-cli
```

### macOS／Linux：単体バイナリのインストーラー

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

インストーラーがOSとCPUアーキテクチャを判別し、リリースのチェックサムを検証して、
`line` を `~/.local/bin` にインストールします。`PATH` 設定を反映するための案内が
表示された場合は、ターミナルを開き直してください。
現在のシェルですぐに使うには `export PATH="$HOME/.local/bin:$PATH"` を実行します。

**Linuxデスクトップ：** DebianやUbuntuでは、ログインする前に、認証情報の保存に使うパッケージをインストールします。

```sh
sudo apt install libsecret-tools gnome-keyring
```

`line` はデスクトップセッションから実行し、同じD-BusセッションでSecret Serviceのキーリングが
動作していて、ロックも解除されていることを確認してください。デスクトップのキーリングがない
サーバーやSSHでは、下記のヘッドレス環境でのログインを使ってください。

### Windows：PowerShell

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

インストーラーがチェックサムを検証し、`line.exe` を `%LOCALAPPDATA%\line-cli\bin` に
インストールして、そのフォルダーをユーザーの `PATH` に追加します。
インストール後にPowerShellを開き直すと、`line` を実行できます。
Windowsでは追加のキーリング用パッケージは不要です。

[リリースをダウンロード](https://github.com/kongesque/line-cli/releases/latest)するか、
[ソースからビルド](#build-and-contribute)することもできます。リリース版バイナリは
署名・公証されていません。

Windowsに「An Application Control policy has blocked this file」と表示される場合は、
署名されていないことが原因で、Smart App Controlが `line.exe` をブロックしていると考えられます。
特定のアプリだけを例外にすることはできません。自分でビルドした実行ファイルも署名されていないため、
同じようにブロックされる可能性があります。そのPCでLINE CLIを実行する方法として分かっているのは、
Smart App Controlをオフにすることだけです。オフにすると、すべてのアプリに対する保護がなくなります。
それを受け入れられない場合は、そのPCにLINE CLIをインストールしないでください。詳しくは
[MicrosoftのSmart App Controlに関するFAQ](https://support.microsoft.com/ja-jp/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)を参照してください。

インストールを確認します。

```sh
line version
```

<a id="quick-start-send-your-first-line-message"></a>

## クイックスタート：最初のLINEメッセージを送信

> [!IMPORTANT]
> LINEはLINE CLIを追加のAndroid端末として扱います。LINE CLIでログインすると、同じ種類の別の端末ではLINEからログアウトされることがあります。スマートフォンのLINEはログインしたままです。保存できるアカウントはOSユーザーごとに1つです。
>
> **v0.8.0以前からアップグレードする場合：** 保存済みのセッションは、LINE for Chromeのサービスが終了する2027年1月26日まで使えます。それまでに `line logout`、`line login` の順に実行して切り替えてください。詳しくは[LINEの公式案内](https://help.line.me/line/smartphone?contentId=200001456)と[Issue #46](https://github.com/kongesque/line-cli/issues/46)をご覧ください。

### 1. スマートフォンのLINEでログイン

```sh
line login
```

スマートフォンのLINEのスキャナーでターミナルのQRコードを読み取り、ログインを承認します。
PINの入力を求められた場合は、表示された番号を入力してください。
**Session saved securely** と表示されるまで待ってください。
QRログインが完了するのは、LINEがLetter Sealingキーを返した場合だけです。返さない場合、セッションは保存されません。

LINEアカウントにメールアドレスとパスワードを設定済みなら、次の方法でもログインできます。QRログインがうまくいかない場合にも使えます。

```sh
line login --email you@example.com
```

パスワードは入力中も画面に表示されません。求められた場合はスマートフォンで認証を完了してください。
パスワードは保存されません。

<details>
<summary>LinuxサーバーやSSH：デスクトップのキーリングなしでログイン</summary>

通常のUnixユーザーと対話式ターミナルを使ってください。リモート接続では `ssh -t user@host` を使えます。
ヘッドレスストレージには、systemd 256–259の `/usr/bin/systemd-creds` と、
動作するユーザー認証情報ブローカーが必要です。

```sh
line login --headless
```

メールアドレスとパスワードを使う場合は `line login --headless --email you@example.com` を実行します。
確認時に **Host key; no TPM** に同意してください。この保存方式はディスク全体のコピーに対する保護や
TPM保護を提供しません。初回の設定にはターミナルでの対話操作とスマートフォンでの承認が必要です。

**Session saved securely** と表示されたら `line auth status --check` を実行します。
以降は同じUnixユーザーで下記のコマンドを実行し、`--headless` は付けません。

</details>

### 2. トークを閲覧してメッセージを送信

```sh
line whoami     # ログイン中のアカウントを確認
line chats      # トーク一覧を表示
line messages   # トークを選んで最近のメッセージを閲覧
line send       # 送信先を選んでメッセージを入力
```

対話式ターミナルでは、必要な情報が不足しているとCLIが入力を促します。
Ctrl-Cでキャンセルできます。次の例のようにトーク名を直接指定することもできます。

送信に成功すると `Sent to … · end-to-end encrypted` と表示されます。
非E2EE送信の場合は `Sent to … · transport encrypted (no E2EE)` と表示されます。

<a id="line-messaging-commands"></a>

## LINEメッセージの操作コマンド

| 操作 | コマンド |
| --- | --- |
| 友だちを検索 | `line contacts --search "Alice"` |
| 最近のメッセージを閲覧 | `line messages "Alice" --limit 20` |
| テキストメッセージを送信 | `line send "Alice" --text "Hello!"` |
| ファイルを送信 | `line send "Alice" --file ./report.pdf` |
| 写真、動画、音声、ファイルをダウンロード | `line download` |
| 未読のあるトークを表示 | `line chats --unread` |
| トークを既読にする | `line read "Alice"` |
| グループ招待を承認・拒否 | `line invites` |
| リアルタイムイベントを受信 | `line watch` |
| 設定を診断 | `line doctor` |

`Alice` は完全なトークID、または他と重複しないトーク名に置き換えてください。名前は全体を指定し、大文字と小文字は区別しません。
ターミナルでは、部分一致や同名の場合に選択肢が表示されます。スクリプトでは
`line chats --search "Alice" --show-ids` で表示される完全なIDを使います。
閲覧では既読通知を送りません。既読にするのは `line read` だけです。
オプションは `line help COMMAND` で、返信、リアクション、ページ分割は
[ドキュメント](https://kongesque.github.io/line-cli/ja/guides/)で確認できます。[シェル補完](https://kongesque.github.io/line-cli/ja/reference/completion/)の説明もあります。

<a id="automate-line-with-json-and-shell-scripts"></a>

## JSONとシェルスクリプトでLINEを自動化

`--json` を付けると、構造化データをstdoutに、診断メッセージをstderrに出力します。
`--json` と `--stdin` は対話式の入力を無効にするため、必要な引数をすべて指定してください。
名前は変更されることがあるので、スクリプトでは完全なトークIDを使います。

```sh
line chats --search "Family" --json
line messages CHAT_ID --limit 20 --json
line send CHAT_ID --stdin --json < message.txt
line watch --json > events.ndjson
```

`CHAT_ID` は `line chats --json` で取得します。イベント出力はNDJSONで、受信側はrevisionで重複を除いてください。
フィールドとエラーの形式は[JSONリファレンス](docs/JSON.md)を参照してください。

サーバーの状態を変更する操作は1回だけ試行します。送信などの応答を受け取れなかった場合は、
繰り返す前にLINEで結果を確認してください。スクリプトやエージェントに読み取りだけを許可するには、
コマンドの前に `--read-only` を付けるか、`LINE_CLI_READ_ONLY=1` を設定します。

```sh
LINE_CLI_READ_ONLY=1 line messages CHAT_ID --json
```

読み取り専用モードでは、送信、既読通知、リアクション、送信取消、招待の変更、ブロック操作、ログイン、
ログアウト、移行、更新のインストールを、LINEに接続する前に拒否します。
[読み取り専用モード](https://kongesque.github.io/line-cli/ja/guides/scripts/#読み取り専用モード)を参照してください。

## Letter Sealingによる暗号化とセッションのセキュリティ

トークとメッセージの種類が対応していれば、LINE CLIはLINEのエンドツーエンド暗号化「Letter Sealing」を使います。
LINEがLetter Sealingに非対応と明示した場合も、HTTPS/TLSで転送中のメッセージを保護します。
Letter Sealingを利用すると、LINEのサーバーもメッセージの内容を読み取れません。
すべての送信でエンドツーエンド暗号化が必要な場合は、`--require-e2ee` を指定してください。

[送信と暗号化](https://kongesque.github.io/line-cli/ja/guides/send/)・
[セッションの保存](https://kongesque.github.io/line-cli/ja/guides/account/#保存先とログアウト)を参照してください。

## 制限事項

- Letter Sealingの対応範囲は、トークとメッセージの種類によって異なります。
  LINEが非対応と明示した場合は、HTTPS/TLSで通信を暗号化して送信します。
  詳しくは[LINE暗号化レポート2025（英語）](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)を参照してください。
- 履歴は1ページ最大100件です。`--page --json` とカーソルを使うと、取得できる範囲で古い履歴をさかのぼれますが、
  全履歴の取得は保証されません。閲覧では既読通知を送りません（既読にするには `line read`）。古い暗号化メッセージの一部は読めないことがあります。
- ファイル送信は最大20 MiBです。メディアのダウンロードもデフォルトでは20 MiBまでで、`--max-size` で1 GiBまで引き上げられます。`--file` は元のバイト列を保持し、通常のファイルとして表示されます。
  `--image` はJPEGまたは静止PNGをJPEGに変換し、トーク内に表示される画像として送信します。
  動画・音声の専用送信とスタンプ送信には対応していません。外部メディアのURLからダウンロードする際は、LINEの認証情報を送らず、公開ネットワーク向けのSSRF対策とサイズ制限を適用します。
- LINE CLIはLINEの非公式クライアントプロトコル（LEGY、または2027年1月26日までは
  LINE for Chrome）を使用します。サーバー側の変更によって
  互換性に影響が出る場合があり、一部の処理にはより幅広い実環境での検証が必要です。

## LINE CLIの更新

アップグレード前に実行中のコマンドとイベント監視プロセスを停止してください。
新旧バージョンの同時実行には対応していません。

```sh
line update --check   # インストールせずに最新版を確認
line update           # 対応する場合は更新し、それ以外は手順を表示
```

Homebrewでは `brew upgrade line-cli` を実行します。その他のインストール方法は
[更新ガイド](https://kongesque.github.io/line-cli/ja/guides/update/)を参照してください。

## ドキュメントとサポート

[ドキュメント](https://kongesque.github.io/line-cli/ja/)または[ドキュメント一覧](docs/README.md)を参照してください（リファレンスは英語です）。
不具合や機能要望は [GitHub Issues](https://github.com/kongesque/line-cli/issues) へ。
不具合の報告には `line doctor` の出力（トークン、鍵、ID、名前、メッセージは含みません）、コマンド、
機密情報を除いたエラーを添えてください。
パスワード、トークン、QRログインの値、私的なメッセージは含めないでください。

<a id="build-and-contribute"></a>

## ビルドと開発への参加

ソースからのビルドには **Go 1.27.5** が必要です。macOSではXcode Command Line ToolsとCGOも必要です。
設定と開発時の検証は[ソースからのビルド](https://kongesque.github.io/line-cli/ja/reference/build/)と
[開発への参加](CONTRIBUTING.md)（英語）を参照してください。

## ライセンスと由来

LINE CLIはLINEと提携しておらず、LINEの承認を受けたものでもありません。
[beeper/line](https://github.com/beeper/line)をもとに開発されており、共有するプロトコルと
暗号化コードには、アップストリームの著作権表示と由来を保持しています。
MatrixコネクターとBeeperのデプロイ環境は、このプロジェクトには含まれません。

[MIT License](LICENSE)のもとで配布されています。
