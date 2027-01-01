# LINE CLI：個人 LINE 帳號的指令列用戶端

[English](../../README.md) | 繁體中文（台灣） | [日本語](README.ja.md) | [ภาษาไทย](README.th.md)

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](../../LICENSE)

**LINE CLI** 是以 Go 撰寫的非官方工具，讓你使用個人 LINE 帳號，
從終端機或指令稿讀取聊天室、傳送訊息與檔案、下載附件，並接收即時事件。
支援 **macOS、Linux 與 Windows**，不需要機器人帳號或 LINE Messaging API。
[閱讀文件](https://kongesque.github.io/line-cli/zh-tw/)。

![LINE CLI：在終端機傳送個人 LINE 訊息、分享檔案與自動化](../assets/banner.png)

<a id="install-line-cli"></a>

## 安裝 LINE CLI

**macOS，使用 Homebrew**

```sh
brew install kongesque/tap/line-cli
```

**macOS 或 Linux，使用安裝程式**

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

在 Linux 桌面上，`line` 會將金鑰存在桌面金鑰圈。Debian 或 Ubuntu 請在登入前執行
`sudo apt install libsecret-tools gnome-keyring`。

**Windows，在 PowerShell 中**

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

開啟新的終端機並執行 `line version` 確認安裝結果。發行版執行檔未經簽署。
如果 Windows 顯示「An Application Control policy has blocked this file」，在變更任何安全性設定之前，
請先閱讀 [Smart App Control 的說明](https://kongesque.github.io/line-cli/zh-tw/start/install/#windows)。
關閉 Smart App Control 會讓所有應用程式都失去這項保護。
手動下載、自訂安裝資料夾與解除安裝，請見[安裝指南](https://kongesque.github.io/line-cli/zh-tw/start/install/)。

<a id="quick-start-send-your-first-line-message"></a>

## 快速上手：傳送第一則 LINE 訊息

> [!IMPORTANT]
> LINE 會將 LINE CLI 視為另一台 Android 裝置。使用 LINE CLI 登入時，LINE 可能會登出另一個同類型的工作階段。
> 手機上的 LINE 會保持登入。
>
> **從 v0.8.0 或更早版本升級？** 已儲存的工作階段會在 LINE for Chrome 於 2027 年 1 月 26 日終止服務時失效。
> 請在服務終止前依序執行 `line logout` 和 `line login` 完成切換。詳情請見 [LINE 官方公告](https://help.line.me/line/smartphone?contentId=200001456)。

登入：

```sh
line login
```

用手機上的 LINE 掃描 QR 碼並核准登入，若出現提示再輸入 PIN。請等到出現 **Session saved securely**。

- **QR 碼登入失敗？** 改用[電子郵件與密碼](https://kongesque.github.io/line-cli/zh-tw/start/login-options/)登入，
  執行 `line login --email you@example.com`。密碼不會儲存。
- **在伺服器或透過 SSH 使用？** 請見[無頭環境登入](https://kongesque.github.io/line-cli/zh-tw/guides/linux-servers/)。

聊天室支援時，訊息會使用 LINE 的端對端加密功能 Letter Sealing。LINE 回報不支援時，
訊息會透過 HTTPS/TLS 傳送，**LINE 可以讀取內容**。加上 `--require-e2ee` 可阻擋這類傳送。

接著瀏覽聊天室並傳送訊息：

```sh
line whoami     # 確認目前帳號
line chats      # 列出聊天室
line messages   # 選擇聊天室並讀取近期訊息
line send       # 選擇收件人並輸入訊息
```

指令會提示你補上未指定的資料；按 Ctrl-C 可取消。遇到問題請執行 `line doctor`。

<a id="line-messaging-commands"></a>

## LINE 訊息操作指令

| 想做什麼 | 指令 |
| --- | --- |
| 尋找好友 | `line contacts --search "Alice"` |
| 讀取近期訊息 | `line messages "Alice" --limit 20` |
| 傳送文字訊息 | `line send "Alice" --text "Hello!"` |
| 傳送檔案 | `line send "Alice" --file ./report.pdf` |
| 下載照片、影片、音訊或檔案 | `line download` |
| 查看有未讀訊息的聊天室 | `line chats --unread` |
| 將聊天室標為已讀 | `line read "Alice"` |
| 接受或拒絕群組邀請 | `line invites` |
| 串流接收即時事件 | `line watch` |
| 檢查設定 | `line doctor` |

讀取不會傳送已讀回條，只有 `line read` 會。選項請用 `line help COMMAND` 查看。
回覆、表情回應、較舊的歷史紀錄等，請見[使用指南](https://kongesque.github.io/line-cli/zh-tw/guides/)。

<a id="automate-line-with-json-and-shell-scripts"></a>

## 使用 JSON 與 shell 指令稿自動化 LINE

加入 `--json` 可取得結構化輸出。此選項會停用互動式提示，請提供所有必要參數；
名稱可能變動，因此請使用聊天室 ID：

```sh
line chats --search "Family" --json
line --read-only messages CHAT_ID --json
```

`--read-only` 會阻擋傳送與其他變更，適合搭配代理程式使用。傳送不會自動重試；
如果結果不明確，請先到 LINE 確認，再決定要不要重做。請見[指令稿](https://kongesque.github.io/line-cli/zh-tw/guides/scripts/)
與 [JSON 參考](../JSON.md)。

## 加密與使用限制

- **加密：** 傳送結果會顯示是否使用了 Letter Sealing。缺少金鑰或發生網路錯誤時會停止傳送，不會改在沒有 Letter Sealing 的情況下送出。
  請見[傳送與加密](https://kongesque.github.io/line-cli/zh-tw/guides/send/)。
- **工作階段：** 每位作業系統使用者只能保存一個 LINE 帳號，
  工作階段會[儲存](https://kongesque.github.io/line-cli/zh-tw/guides/account/#儲存位置與登出)在系統的憑證儲存區或加密檔案中。
  `line logout` 會撤銷工作階段。
- **相容性：** LINE CLI 使用 LINE 的非官方用戶端協定，LINE 端的變更可能導致無法使用。
- **不支援：** 不保證完整歷史紀錄；傳送檔案上限為 20 MiB；無法傳送貼圖、原生音訊與影片。
  請見[所有使用限制](https://kongesque.github.io/line-cli/zh-tw/reference/limitations/)。

## 更新、協助與參與開發

- **更新：** 先停止執行中的 `line` 指令與 watcher，再執行 `line update`；
  Homebrew 請使用 `brew upgrade line-cli`。另請參閱[變更紀錄](../../CHANGELOG.md)。
- **回報錯誤：** [建立 issue](https://github.com/kongesque/line-cli/issues) 並附上 `line doctor` 的輸出。
  請勿提供密碼、權杖、QR 碼或私人訊息。安全性問題請[私下回報](../../SECURITY.md)。
- **參與開發：** 請見[參與開發指南](../../CONTRIBUTING.md)（英文）與
  [原始碼建置](https://kongesque.github.io/line-cli/zh-tw/reference/build/)。

## 授權與來源

LINE CLI 與 LINE 無關，也未獲 LINE 背書。本專案衍生自
[beeper/line](https://github.com/beeper/line)；共用的協定與加密程式碼保留
上游著作權聲明與來源資訊。

以 [MIT 授權條款](../../LICENSE)發布。
