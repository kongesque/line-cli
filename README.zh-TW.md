# LINE CLI：個人 LINE 帳號的指令列用戶端

[English](README.md) | 繁體中文（台灣） | [日本語](README.ja.md) | [ภาษาไทย](README.th.md)

**LINE CLI** 是以 Go 撰寫的非官方工具，讓你能在終端機使用個人 LINE 帳號，
讀取聊天室、傳送訊息與檔案、下載附件，並接收即時事件。
支援 **macOS、Linux 與 Windows**，可使用互動式提示或 JSON 輸出，
不需要機器人帳號或設定 LINE Messaging API。

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/kongesque/line-cli)](https://github.com/kongesque/line-cli/blob/main/go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[文件](https://kongesque.github.io/line-cli/zh-tw/) · [安裝](#install-line-cli) · [快速上手](#quick-start-send-your-first-line-message) · [指令](#line-messaging-commands) · [自動化](#automate-line-with-json-and-shell-scripts)

![LINE CLI：在終端機傳送個人 LINE 訊息、分享檔案與自動化](banner.png)

本 README 說明開發分支。已發布版本請查看該標籤的 README 與 `line COMMAND --help`。
升級前請參閱[變更紀錄](CHANGELOG.md)。

<a id="install-line-cli"></a>

## 安裝 LINE CLI

### macOS：Homebrew

```sh
brew install kongesque/tap/line-cli
```

### macOS 與 Linux：獨立執行檔安裝程式

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

安裝程式會偵測作業系統與 CPU 架構、驗證發行檔的檢查碼，並將 `line`
安裝至 `~/.local/bin`。若安裝程式提示需要套用 `PATH` 設定，請重新開啟終端機；
想在目前的 shell 直接使用，可執行 `export PATH="$HOME/.local/bin:$PATH"`。

**Linux 桌面：** Debian 或 Ubuntu 請在登入前安裝憑證儲存套件：

```sh
sudo apt install libsecret-tools gnome-keyring
```

請從桌面工作階段執行 `line`，並確認 Secret Service 金鑰圈已啟動、解鎖，
且與 `line` 位於同一個 D-Bus 工作階段。沒有桌面金鑰圈的伺服器或 SSH 環境，
請使用下方的無頭環境登入方式。

### Windows：PowerShell

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

安裝程式會驗證檢查碼，將 `line.exe` 安裝到 `%LOCALAPPDATA%\line-cli\bin`，
並將該資料夾加入使用者的 `PATH`。
安裝完成後請開啟新的 PowerShell 視窗，才能找到 `line`。Windows 不需要額外安裝金鑰圈套件。

你也可以[下載發行檔](https://github.com/kongesque/line-cli/releases/latest)
或[從原始碼建置](#build-and-contribute)。發行檔尚未經過數位簽署或公證。

如果 Windows 顯示「An Application Control policy has blocked this file」，
很可能是 Smart App Control 因為 `line.exe` 未經簽署而封鎖它。
Smart App Control 無法只為單一應用程式設定例外；你自行建置的執行檔同樣未經簽署，
因此也可能被封鎖。就我們所知，要在該電腦上執行 LINE CLI，只能關閉 Smart App Control，
而這會讓所有應用程式都失去這項保護。如果你無法接受，請不要在該電腦上安裝 LINE CLI。
詳情請參閱 [Microsoft 的 Smart App Control 常見問題](https://support.microsoft.com/zh-tw/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)。

確認安裝結果：

```sh
line version
```

<a id="quick-start-send-your-first-line-message"></a>

## 快速上手：傳送第一則 LINE 訊息

> [!IMPORTANT]
> LINE 會將 LINE CLI 視為另一台 Android 裝置。使用 LINE CLI 登入時，LINE 可能會登出另一個同類型的工作階段。
> 手機上的 LINE 會保持登入。每位作業系統使用者可在 LINE CLI 儲存一個帳號。
>
> **從 v0.8.0 或更早版本升級？** 已儲存的工作階段可繼續使用，直到 LINE for Chrome 於 2027 年 1 月 26 日終止服務。
> 請在服務終止前依序執行 `line logout` 和 `line login` 完成切換。詳情請見 [LINE 官方公告](https://help.line.me/line/smartphone?contentId=200001456)與 [issue #46](https://github.com/kongesque/line-cli/issues/46)。

### 1. 使用手機上的 LINE 登入

```sh
line login
```

用手機 LINE 的掃描器掃描終端機上的 QR 碼，核准登入後，依提示輸入畫面上顯示的 PIN。
請等到出現 **Session saved securely**。
只有在 LINE 傳回 Letter Sealing 金鑰時，QR 碼登入才會完成；否則不會儲存工作階段。

若 LINE 帳號已設定電子郵件與密碼，可改用下列方式登入，QR 碼登入失敗時也適用：

```sh
line login --email you@example.com
```

請依提示輸入密碼（輸入內容不會顯示），並在需要時完成手機驗證。密碼不會儲存。

<details>
<summary>Linux 伺服器或 SSH：不使用桌面金鑰圈登入</summary>

請使用一般 Unix 使用者帳號與互動式終端機；遠端連線可執行 `ssh -t user@host`。
無頭環境儲存需要 systemd 256–259 的 `/usr/bin/systemd-creds`，
以及可運作的使用者憑證代理服務。

```sh
line login --headless
```

若要使用電子郵件與密碼，請改用 `line login --headless --email you@example.com`。
依提示同意 **Host key; no TPM**：此儲存方式無法防止整顆磁碟遭複製，也不提供 TPM 保護。
首次設定仍需終端機互動操作與手機核准。

等到出現 **Session saved securely** 後，執行 `line auth status --check`。
接著使用相同的 Unix 帳號執行下方指令，不必再加上 `--headless`。

</details>

### 2. 瀏覽聊天室並傳送訊息

```sh
line whoami     # 確認目前帳號
line chats      # 列出聊天室
line messages   # 選擇聊天室並讀取近期訊息
line send       # 選擇收件人並輸入訊息
```

在互動式終端機中，CLI 會提示你補上所需資料；按 Ctrl-C 可取消。
你也可以像下方範例那樣，直接指定聊天室名稱。

傳送成功後會顯示 `Sent to … · end-to-end encrypted`，或
`Sent to … · transport encrypted (no E2EE)`。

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

請將 `Alice` 換成沒有重複的完整聊天室名稱（不區分大小寫），或使用完整的聊天室 ID。
在終端機中，部分或重複的名稱會開啟選單；指令稿請使用 `line chats --search "Alice" --show-ids`
顯示的完整 ID。讀取不會傳送已讀回條，只有 `line read` 會。
選項請用 `line help COMMAND` 查看。回覆、表情回應與分頁請見
[文件](https://kongesque.github.io/line-cli/zh-tw/guides/)，文件中也有 [Shell 自動完成](https://kongesque.github.io/line-cli/zh-tw/reference/completion/)的說明。

<a id="automate-line-with-json-and-shell-scripts"></a>

## 使用 JSON 與 shell 指令稿自動化 LINE

加入 `--json` 可將結構化資料輸出至 stdout；診斷訊息則輸出至 stderr。
`--json` 與 `--stdin` 會停用互動式提示，請提供所有必要參數。
名稱可能變動，因此指令稿應使用完整的聊天室 ID。

```sh
line chats --search "Family" --json
line messages CHAT_ID --limit 20 --json
line send CHAT_ID --stdin --json < message.txt
line watch --json > events.ndjson
```

從 `line chats --json` 取得 `CHAT_ID`。`line watch` 輸出的是 NDJSON，接收端應依 revision 去除重複事件。
欄位與錯誤格式請參閱 [JSON 參考](docs/JSON.md)。

會變更遠端資料的操作只會嘗試一次。若傳送或其他操作送出後沒有收到回應，
請先到 LINE 確認結果，再決定要不要重做。如果只想讓指令稿或代理程式讀取資料，請在指令前加上
`--read-only`，或設定 `LINE_CLI_READ_ONLY=1`：

```sh
LINE_CLI_READ_ONLY=1 line messages CHAT_ID --json
```

唯讀模式會在連線 LINE 之前就拒絕下列操作：傳送、已讀回條、表情回應、收回、邀請變更、封鎖與解除封鎖聯絡人、登入、登出、移轉與安裝更新。
請參閱[唯讀模式](https://kongesque.github.io/line-cli/zh-tw/guides/scripts/#唯讀模式)。

## Letter Sealing 加密與工作階段安全性

只要聊天室與訊息類型支援，LINE CLI 就會使用 LINE 的端對端加密功能 Letter Sealing。
就算 LINE 明確回報不支援 Letter Sealing，傳輸中的訊息仍受 HTTPS/TLS 保護。
Letter Sealing 則進一步保護訊息內容，連 LINE 的伺服器也讀不到。
若每次傳送都要求端對端加密，請加上 `--require-e2ee`。

詳見[傳送與加密](https://kongesque.github.io/line-cli/zh-tw/guides/send/)及
[工作階段儲存](https://kongesque.github.io/line-cli/zh-tw/guides/account/#儲存位置與登出)。

## 使用限制

- Letter Sealing 的支援範圍會因聊天室與訊息類型而異。LINE 明確回報不支援時，
  訊息仍會透過 HTTPS/TLS 加密傳輸。
  詳見[LINE 2025 年加密報告（英文）](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)。
- 每頁最多 100 則訊息。使用 `--page --json` 與游標可讀取仍可取得的較舊歷史，
  但不保證完整歷史。讀取不會傳送已讀回條（請用 `line read`）；部分較舊的加密訊息可能無法讀取。
- 檔案傳送上限為 20 MiB；媒體下載預設上限也是 20 MiB，可用 `--max-size` 提高（最高 1 GiB）。`--file` 保留原始位元組，並顯示為一般檔案。
  `--image` 會將 JPEG 或靜態 PNG 轉成 JPEG，以直接顯示在聊天室中的圖片傳送。
  原生影音與貼圖也無法傳送。下載外部媒體 URL 時，一律啟用公開網路的 SSRF 防護與檔案大小限制，也不會附上 LINE 驗證資訊。
- LINE CLI 使用 LINE 的非官方用戶端協定（LEGY，或在 2027 年 1 月 26 日前使用 LINE for Chrome），
  伺服器端有變動時可能影響相容性；
  部分協定流程也還需要在更多實際環境中驗證。

## 更新 LINE CLI

升級前，請先停止執行中的指令與 watcher；不支援新舊版本同時執行。

```sh
line update --check   # 檢查最新版本，不進行安裝
line update           # 支援時更新，否則顯示升級指引
```

Homebrew 請使用 `brew upgrade line-cli`。其他安裝方式請參閱
[更新指南](https://kongesque.github.io/line-cli/zh-tw/guides/update/)。

## 文件與協助

請閱讀[文件](https://kongesque.github.io/line-cli/zh-tw/)，或瀏覽[文件索引](docs/README.md)（參考文件為英文）。
透過 [GitHub Issues](https://github.com/kongesque/line-cli/issues) 回報錯誤或提出功能需求。
回報時請附上 `line doctor` 的輸出（不含權杖、金鑰、ID、名稱或訊息）、指令及已遮蔽敏感內容的錯誤訊息。
請勿提供密碼、權杖、QR 碼登入值或私人訊息。

<a id="build-and-contribute"></a>

## 建置與參與開發

原始碼建置需要 **Go 1.27.5**；macOS 另需 Xcode Command Line Tools 與 CGO。
設定與開發檢查請參閱[原始碼建置](https://kongesque.github.io/line-cli/zh-tw/reference/build/)及
[參與開發指南](CONTRIBUTING.md)（英文）。

## 授權與來源

LINE CLI 與 LINE 無關，也未獲 LINE 背書。本專案衍生自
[beeper/line](https://github.com/beeper/line)；共用的協定與加密程式碼保留
上游著作權聲明與來源資訊。Matrix 連接器與 Beeper 部署環境不包含在本專案中。

以 [MIT 授權條款](LICENSE)發布。
