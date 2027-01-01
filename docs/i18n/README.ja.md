# LINE CLI：個人のLINEアカウント向けコマンドラインクライアント

[English](../../README.md) | [繁體中文（台灣）](README.zh-TW.md) | 日本語 | [ภาษาไทย](README.th.md)

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](../../LICENSE)

**LINE CLI** は、個人のLINEアカウントを使うためのGo製の非公式CLIです。
ターミナルやスクリプトから、トークの閲覧、メッセージやファイルの送信、添付ファイルのダウンロード、イベントの受信ができます。
**macOS、Linux、Windows**に対応し、ボットアカウントやLINE Messaging APIは不要です。
[ドキュメントを読む](https://kongesque.github.io/line-cli/ja/)

![LINE CLI：ターミナルから個人のLINEでメッセージ送信、ファイル共有、自動化](../assets/banner.png)

<a id="install-line-cli"></a>

## LINE CLIのインストール

**macOS（Homebrew）**

```sh
brew install kongesque/tap/line-cli
```

**macOS／Linux（インストーラー）**

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

Linuxデスクトップでは、`line` は鍵をデスクトップのキーリングに保存します。DebianやUbuntuでは、
ログインする前に `sudo apt install libsecret-tools gnome-keyring` を実行してください。

**Windows（PowerShell）**

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

新しいターミナルを開き、`line version` でインストールを確認します。リリース版バイナリは署名されていません。
Windowsに「An Application Control policy has blocked this file」と表示された場合は、セキュリティ設定を変更する前に
[Smart App Controlについての説明](https://kongesque.github.io/line-cli/ja/start/install/#windows)を読んでください。
Smart App Controlをオフにすると、すべてのアプリに対する保護がなくなります。
[インストールガイド](https://kongesque.github.io/line-cli/ja/start/install/)では、
手動でのダウンロード、インストール先の変更、アンインストールについても説明しています。

<a id="quick-start-send-your-first-line-message"></a>

## クイックスタート：最初のLINEメッセージを送信

> [!IMPORTANT]
> LINEはLINE CLIを追加のAndroid端末として扱います。LINE CLIでログインすると、同じ種類の別の端末ではLINEからログアウトされることがあります。スマートフォンのLINEはログインしたままです。
>
> **v0.8.0以前からアップグレードする場合：** 保存済みのセッションは、LINE for Chromeのサービスが終了する2027年1月26日に使えなくなります。それまでに `line logout`、`line login` の順に実行して切り替えてください。詳しくは[LINEの公式案内](https://help.line.me/line/smartphone?contentId=200001456)をご覧ください。

ログインします。

```sh
line login
```

スマートフォンのLINEでQRコードを読み取ってログインを承認し、求められた場合はPINを入力します。
**Session saved securely** と表示されるまで待ってください。

- **QRログインがうまくいかない場合：** `line login --email you@example.com` で
  [メールアドレスとパスワード](https://kongesque.github.io/line-cli/ja/start/login-options/)を使ってログインできます。パスワードは保存されません。
- **サーバーやSSHで使う場合：** [ヘッドレス環境でのログイン](https://kongesque.github.io/line-cli/ja/guides/linux-servers/)を参照してください。

トークが対応していれば、メッセージにはLINEのエンドツーエンド暗号化「Letter Sealing」が使われます。
LINEが非対応と報告した場合はHTTPS/TLSで送信され、**LINEは内容を読めます**。
`--require-e2ee` を指定すると、このような送信を止められます。

次に、トークを見てメッセージを送ります。

```sh
line whoami     # ログイン中のアカウントを確認
line chats      # トーク一覧を表示
line messages   # トークを選んで最近のメッセージを閲覧
line send       # 送信先を選んでメッセージを入力
```

指定していない項目はコマンドが入力を促します。Ctrl-Cでキャンセルできます。
問題がある場合は `line doctor` を実行してください。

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

閲覧では既読通知を送りません。既読にするのは `line read` だけです。オプションは `line help COMMAND` で確認できます。
返信、リアクション、古い履歴などは[ガイド](https://kongesque.github.io/line-cli/ja/guides/)を参照してください。

<a id="automate-line-with-json-and-shell-scripts"></a>

## JSONとシェルスクリプトでLINEを自動化

`--json` を付けると構造化データを出力します。対話式の入力は無効になるため、引数をすべて指定してください。
名前は変更されることがあるので、トークIDを使います。

```sh
line chats --search "Family" --json
line --read-only messages CHAT_ID --json
```

`--read-only` は送信などの変更操作を拒否するので、エージェントに使わせる場合に便利です。
送信は自動で再試行されません。結果がはっきりしない場合は、繰り返す前にLINEで確認してください。
[スクリプト](https://kongesque.github.io/line-cli/ja/guides/scripts/)と[JSONリファレンス](../JSON.md)も参照してください。

## 暗号化と制限事項

- **暗号化：** 送信結果に、Letter Sealingが使われたかどうかが表示されます。鍵がない場合やネットワークエラーの場合は、
  暗号化を弱めて送らずに送信を中止します。[送信と暗号化](https://kongesque.github.io/line-cli/ja/guides/send/)を参照してください。
- **セッション：** 保存できるLINEアカウントはOSユーザーごとに1つで、OSの認証情報ストレージまたは暗号化ファイルに
  [保存](https://kongesque.github.io/line-cli/ja/guides/account/#保存先とログアウト)します。`line logout` で無効化できます。
- **互換性：** LINE CLIはLINEの非公式クライアントプロトコルを使うため、LINE側の変更で動かなくなる可能性があります。
- **未対応：** 全履歴の取得は保証されません。送信できるファイルは20 MiBまでで、スタンプや音声・動画メッセージは送れません。
  [すべての制限事項](https://kongesque.github.io/line-cli/ja/reference/limitations/)を参照してください。

## 更新、サポート、開発への参加

- **更新：** 実行中の `line` コマンドとイベント監視を停止してから `line update` を実行します。
  Homebrewでは `brew upgrade line-cli` を使います。[変更履歴](../../CHANGELOG.md)も参照してください。
- **不具合の報告：** `line doctor` の出力を添えて[Issueを作成](https://github.com/kongesque/line-cli/issues)してください。
  パスワード、トークン、QRコード、私的なメッセージは含めないでください。セキュリティの問題は[非公開で報告](../../SECURITY.md)してください。
- **開発への参加：** [開発への参加](../../CONTRIBUTING.md)（英語）と
  [ソースからのビルド](https://kongesque.github.io/line-cli/ja/reference/build/)を参照してください。

## ライセンスと由来

LINE CLIはLINEと提携しておらず、LINEの承認を受けたものでもありません。
[beeper/line](https://github.com/beeper/line)をもとに開発されており、共有するプロトコルと
暗号化コードには、アップストリームの著作権表示と由来を保持しています。

[MIT License](../../LICENSE)のもとで配布されています。
