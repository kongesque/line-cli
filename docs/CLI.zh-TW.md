# LINE CLI 使用指南

[English](CLI.md) | 繁體中文（台灣） | [日本語](CLI.ja.md) | [ภาษาไทย](CLI.th.md)

`main` 上的說明文件會隨開發進度更新。已安裝的版本請使用 `line version`、
`line COMMAND --help`，並參閱該發行標籤的指南。升級注意事項請見[變更紀錄](../CHANGELOG.md)。

[開始使用](#get-started) · [日常指令](#daily-commands) · [更新](#update) · [指令稿](#scripting) · [帳號](#account-and-session) · [Linux 伺服器](#linux-servers) · [疑難排解](#troubleshooting) · [參考資訊](#reference)

在終端機使用你的個人 LINE 帳號：讀取聊天內容、傳送訊息與檔案、下載附件，以及接收新事件。
在終端機中，指令會一步步引導你選擇；寫指令稿時則可改為輸出 JSON。

> [!IMPORTANT]
> LINE 同時只允許一個 Chrome 類型的工作階段。使用此 CLI 登入，可能會取代現有的
> LINE Chrome 擴充功能或其他 Chrome 類型用戶端的工作階段。

<a id="get-started"></a>

## 開始使用

<a id="install"></a>

### 安裝

<a id="macos-and-linux"></a>

#### macOS 與 Linux

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

安裝程式會選擇適合的發行版、驗證檢查碼，將 `line` 放在 `~/.local/bin`，
並為常見的 shell 將它加入 `PATH`。若安裝程式提示，請重新開啟終端機。

macOS 也可以改用 Homebrew：

```sh
brew install kongesque/tap/line-cli
```

<a id="windows"></a>

#### Windows

在 PowerShell 執行：

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

安裝程式會將 `line.exe` 安裝到 `%LOCALAPPDATA%\line-cli\bin`，並將該資料夾加入
使用者的 `PATH`。必要時請重新開啟 PowerShell。

<a id="check-the-install"></a>

#### 確認安裝結果

```sh
line version
line help
```

發行版執行檔目前尚未經過數位簽署。你可以到
[GitHub Releases](https://github.com/kongesque/line-cli/releases/latest) 查看或下載。

<a id="linux-desktop-keyring"></a>

#### Linux 桌面金鑰圈

在 Linux 桌面上，CLI 會將儲存金鑰保存在桌面金鑰圈中。Debian 或 Ubuntu 請安裝：

```sh
sudo apt install libsecret-tools gnome-keyring
```

金鑰圈必須已啟動、解鎖，且與 `line` 位於同一個 D-Bus 工作階段。沒有金鑰圈的伺服器與
SSH 主機請使用 `line login --headless`；詳見 [Linux 伺服器](#linux-servers)。

<a id="sign-in-and-send-your-first-message"></a>
<a id="sign-in"></a>

### 登入

依你的環境執行對應的登入指令：

| 環境 | 指令 |
| --- | --- |
| macOS、Windows，或已解鎖桌面金鑰圈的 Linux | `line login` |
| 沒有桌面金鑰圈的 Linux 伺服器或 SSH 環境 | `line login --headless` |

1. 用手機上的 LINE 掃描 QR 碼，並核准登入。
2. 若畫面顯示 PIN，請在手機上輸入，包括開頭的零。
3. 等待出現 **Session saved securely**。

QR 登入仍屬實驗性功能，需要可用的 Letter Sealing 金鑰。無頭環境的需求請見
[Linux 伺服器](#linux-servers)。

若要改用電子郵件地址與密碼登入，請見[登入選項](#login-options)。密碼會在不顯示輸入內容的
提示中輸入，且不會儲存。CLI 沒有密碼選項，也沒有密碼環境變數。

<a id="send-your-first-message"></a>

#### 傳送第一則訊息

先確認帳號，再選擇聊天室：

```sh
line whoami
line chats
line messages
line send
```

`line send` 會請你選擇收件人。輸入訊息後按 Enter 即可傳送。

<a id="login-options-and-qr-help"></a>
<a id="login-options"></a>

### 登入選項

| 指令 | 用途 |
| --- | --- |
| `line login --qr` | 明確選擇 QR 登入（這也是預設方式）。 |
| `line login --email ADDRESS` | 使用 LINE 帳號已設定的電子郵件地址與密碼登入，並透過手機驗證。 |
| `line login --email ADDRESS --require-pin` | 一律使用手機驗證，不傳送此裝置已儲存的憑證。 |
| `line login --headless --email ADDRESS` | 在 Linux 以電子郵件登入，並使用無頭環境儲存。 |
| `line login --qr-url` | 印出一次性的 QR 值，交給可信任的本機 QR 工具。 |
| `line login --force` | 取代已儲存的工作階段前不再詢問。 |

`--email` 不能與 `--qr` 或 `--qr-url` 併用，`--require-pin` 則必須搭配 `--email`。
兩種 QR 模式都需要互動式終端機來輸入，但 stdout 可以重新導向。進度、QR 碼、PIN 與警告
會寫入 stderr；最後的成功訊息則寫入 stdout。

<a id="qr-login-problems"></a>

#### QR 登入問題

- **QR 碼太寬。** CLI 會告知所需寬度並建議改用 `--qr-url`，但絕不會裁切 QR 碼。
  `NO_COLOR` 可關閉明確指定的色彩。
- **保護 QR 值的隱私。** `--qr-url` 只能搭配可信任的本機工具使用。請勿分享、上傳或儲存
  這個值；它會留在終端機的捲動紀錄中。QR 圖片一律不會存檔。請取消設定 `QRCODE_DEBUG`，
  它可能讓 QR 編碼器寫出資料。
- **QR 碼已過期。** LINE 確認 QR 碼過期後，CLI 可以顯示新的 QR 碼，每次登入最多三個。
  網路錯誤與 PIN 逾時不會重試。倒數時間僅為概略值；純文字終端機與重新導向的 stderr
  只會顯示狀態變化。
- **憑證錯誤。** 已儲存的 QR 憑證遭拒時不會改用 PIN，未知的憑證錯誤也會中止登入。
  若帳號有設定電子郵件，可改用電子郵件登入。`Diagnostic: verifyCertificate` 這一行只包含
  數字代碼，不含 QR 值、PIN、憑證、權杖或伺服器原始回應。
- **沒有 Letter Sealing 金鑰。** 若 LINE 核准登入卻未傳回可用的金鑰，CLI 不會儲存工作階段，
  也不會將帳號視為不支援 E2EE。LINE 可能已經取代你先前的 Chrome 類型工作階段，再試一次
  可能會再取代一次。若帳號有設定電子郵件，可改用電子郵件登入。
  `Diagnostic: qrCodeLoginV2 metadata` 這一行只包含固定的欄位狀態與一個計數，不含金鑰、
  權杖或伺服器原始回應。

<a id="signing-in-again-with-email"></a>

#### 再次以電子郵件登入

電子郵件登入會儲存 LINE 核發給此裝置的憑證。下次以相同地址執行
`line login --email` 時會傳送這份憑證，LINE 因此可能略過手機驗證。

這種情況下，LINE 不會傳送新的 Letter Sealing 金鑰。只有在已儲存的金鑰仍與帳號目前在
LINE 上的金鑰相符時，CLI 才會保留這些金鑰；否則不儲存任何內容，並建議使用
`--require-pin`。若 LINE 仍要求驗證，就會照常顯示 PIN。

QR 登入後、登出後或使用不同地址時，一律不會傳送這份憑證；`--require-pin` 也絕不會傳送。
帶著憑證登入失敗時，不會改為不帶憑證重新嘗試。

<a id="saved-sessions-and-cancellation"></a>
<a id="timeouts-and-cancellation"></a>

### 逾時與取消

<a id="timeouts"></a>

#### 逾時

以下指令接受 `--timeout DURATION`：

| 指令 | 預設值 |
| --- | --- |
| `download` | `2m` |
| `doctor` | `30s` |
| `logout` | `15s` |
| `whoami`、`contacts`、`chats`、`members`、`invites`、`messages`、`send`、`read`、`react`、`unsend` | `0`（無期限） |

```sh
line send "Alice" --text "Hello" --timeout 30s
```

期限從選項解析完成後開始計算，涵蓋提示與 stdin、名稱與訊息查找、登入狀態復原、
金鑰準備及傳輸。`--timeout 0` 會關閉期限，但個別 HTTP 逾時仍然有效。超過期限時，
通常以 1 結束。

<a id="ctrl-c-and-signals"></a>

#### Ctrl-C 與訊號

Ctrl-C 可取消提示、QR 輪詢與一般請求。SIGINT 以 130 結束，SIGTERM 以 143 結束。
CLI 結束前會恢復密碼回顯。舊版電子郵件登入請求沿用各自的 HTTP 逾時。本機加密與檔案寫入
會先完成目前的步驟，CLI 才檢查是否已取消。

你中斷的變更可能已經送達 LINE。重新執行前請先到 LINE 確認；CLI 絕不會自動重送。
即使之後的上傳或輸出失敗，已確認的傳送結果，以及已建立的非 E2EE 檔案訊息 ID 仍會保留，
因此成功輸出可能與訊號結束代碼同時出現。

<a id="replacing-a-saved-session"></a>

#### 取代已儲存的工作階段

登入會先檢查本機儲存，再連線至 LINE；若已儲存的工作階段仍可使用，取代前會先詢問。
回答 **no** 即可保留。`--force` 只略過這個問題；儲存檢查、無頭環境同意、工作階段被占用
與協定錯誤仍照常處理。

若在新工作階段儲存前取消，本機的舊工作階段會保留。不過 LINE 可能已經取代原本的
Chrome 類型工作階段，而且登入不會自動重試。若儲存結果不確定，請執行
`line auth status --check`。不要還原舊副本，也不要直接重新登入。若儲存完成後才收到訊號，
仍會回報儲存成功。

<a id="daily-commands"></a>

## 日常指令

<a id="let-the-cli-guide-you"></a>
<a id="interactive-mode"></a>

### 互動模式

在終端機中，可以省略聊天室或訊息，改從清單中選擇：

```sh
line messages
line send
line download
line read
line invites
line react
line unsend
```

輸入編號選擇項目，或輸入部分名稱搜尋。`n` 與 `p` 可切換頁面，`q` 可取消，Ctrl-C 可中止。
`--json`、`--error-format=json` 與 `--stdin` 會關閉提示，因此使用這些選項時，
請提供所有必要參數。

<a id="find-chats-and-people"></a>
<a id="chats-and-contacts"></a>

### 聊天室與聯絡人

```sh
line chats
line chats --search "Family"
line chats --unread
line chats --all --limit 50
line chats --show-ids
line contacts
line contacts --search "Alice"
```

`chats` 列出你的聊天室，`contacts` 列出你的好友。兩者都顯示 20 筆結果；`--limit N`
可調整筆數，`--limit 0` 則顯示全部。除非設定 `--limit`，否則 JSON 輸出會包含所有符合項目。
`chats --all` 會一併列出非活躍的聊天室。

`chats --unread` 只保留 LINE 回報未讀數大於零的聊天室，可搭配 `--search`、`--limit`、
`--all`、`--show-ids`、`--json` 與 `--details` 使用。LINE 未提供未讀數的聊天室會被略過，
因為缺少數字並不能證明有未讀訊息。列出未讀聊天室絕不會將任何內容標為已讀；
要標為已讀請用 [`line read`](#mark-as-read)。

<a id="naming-a-chat"></a>

#### 指定聊天室

凡是接受 `CHAT` 的指令，都可以使用完整的聯絡人、多人聊天室或群組 ID，或是只符合一個聊天室的
名稱（不區分大小寫）。含空白的名稱請加上引號。

在終端機中，若名稱沒有完全符合的聊天室，或同時符合多個，就會開啟選單，列出名稱包含該文字的
聊天室與聯絡人。在你選擇之前，不會傳送或變更任何內容。沒有終端機時（指令稿、`--json`、
`--stdin`），指令會直接失敗，並列出最多五個相似名稱及其完整 ID。除非由你親自選擇，
部分或相似的名稱絕不會用於傳送或其他變更。名稱可能會變，因此指令稿應使用 ID。

<a id="look-up-other-people"></a>

#### 查詢其他使用者

若要查詢不在好友名單中的人，請使用對方完整的使用者 MID、公開 LINE ID（`--userid`）
或國際格式電話號碼（`--phone`）：

```sh
line contacts --mid USER_MID
line contacts --mid FIRST_USER_MID --mid SECOND_USER_MID --json
line contacts --userid @alice --json
line contacts --phone "+81 9012345678" --json
line contacts --blocked --show-ids
line contacts block USER_MID
line contacts unblock USER_MID --json
```

- **`--mid`：** 每個人各指定一次。只會查詢這些 ID，依指定順序進行並移除完全相同的重複項目，
  每個要求查詢的 ID 都會列出。請使用完整的使用者 MID，不要使用群組或多人聊天室 ID、
  顯示名稱或公開 LINE ID。接受的格式為舊式的 `u` 加 32 個小寫十六進位字元，以及現行的
  `u` 或 `U` 加 43 個 base64url 字元。
- **`--userid`：** 會移除開頭的 `@`（若有），並將 ID 轉為小寫。
- **`--phone`：** 接受以 `+` 開頭的國際格式號碼，例如 `+819012345678` 或
  `"+81 9012345678"`。
- 以上選項都不會將對方加為好友。若 LINE 找不到符合的使用者，`--userid` 與 `--phone`
  會以 1 結束（搭配 `--error-format=json` 時為 `not_found`）。
- **`--blocked`：** 列出已封鎖的聯絡人與已封鎖的推薦對象，並在可取得時附上名稱。
  可在 `--read-only` 模式下使用。
- **`contacts block` 與 `contacts unblock`：** 需要完整的使用者 MID（不可為你自己的帳號，
  也不可為群組或多人聊天室 ID）。每次執行都會保留一個已儲存的請求序號、只嘗試一次，
  且在 `--read-only` 模式下會被拒絕。

`--mid`、`--userid`、`--phone` 與 `--blocked` 彼此不能併用，也不能與 `--search` 或
`--limit` 併用。指令稿的輸出格式請見[聯絡人查詢 JSON](#contact-lookup-json)。

<a id="how-names-are-shown"></a>

#### 名稱的顯示方式

每個 MID 都會與名稱一起顯示。你設定的自訂聯絡人名稱優先於個人檔案名稱。
`(unavailable)` 表示 LINE 沒有傳回該個人檔案；`(name unavailable)` 表示 LINE 傳回了
個人檔案，但沒有可用的名稱。兩者都無法說明帳號是否已刪除。

舊式多人聊天室（ID 以 `r` 開頭）會出現在 `chats` 中；沒有名稱的聊天室會以成員名稱組成名稱。
若 LINE 的一般聯絡人查詢遺漏了官方帳號或企業帳號，`chats`、`contacts`、
`messages --details --resolve-names` 與 `watch` 會改從該帳號的個人檔案查詢名稱。

<a id="read-messages"></a>

### 讀取訊息

```sh
line messages "Alice"
line messages "Alice" --limit 50
line messages "Alice" --show-ids
line messages CHAT_ID --json
```

`messages` 顯示最近 20 則訊息；`--limit` 可指定 1–100。一般輸出由舊到新排列，
單純的 `--json` 則保留 LINE 的順序。`--show-ids` 會加上回覆、表情回應、下載與收回所需的 ID。

讀取絕不會傳送已讀回條，也不會在本機儲存訊息文字。要將聊天室標為已讀，請用
[`line read`](#mark-as-read)。若 LINE 不再提供裝置金鑰，部分較舊的加密訊息可能無法讀取。

記事本與相簿（內容類型 16 及明文 `POSTNOTIFICATION` 封裝）會顯示為
`[Note: <first line>]`，後面接著其餘各行與一個白名單內的 LINE 連結；或顯示為
`[Album: <title>]` 並附上連結。這適用於 `messages` 與易讀格式的 `watch` 輸出。

<a id="check-message-ids-without-decrypting"></a>

#### 不解密即查看訊息 ID

若只想查看 LINE 傳回了哪些訊息 ID，而不取得訊息內容、也不查詢金鑰：

```sh
line --error-format=json messages "Chat name" --diagnostics --json --limit 50
```

`--diagnostics` 必須搭配 `--json`，且不能與 `--details`、`--resolve-names`、`--page`
或 `--cursor` 併用。缺少某個 ID 只表示它不在這次的回應中。請見[診斷欄位](JSON.md#history-diagnostics)。

<a id="history-pagination-json"></a>
<a id="older-history-json"></a>

### 較舊的歷史紀錄（JSON）

```sh
line messages CHAT_ID --page --json --limit 50
line messages CHAT_ID --page --json --limit 50 --cursor 'NEXT_CURSOR'
```

`--page` 必須搭配 `--json`，`--cursor` 則必須同時搭配兩者。每次呼叫傳回一頁，包含
`schema_version: 1`、`chat_id`、`order: "newest_first"`、`messages`、`exhausted`、
`stop_reason`，且在歷史尚未讀完時另含 `next_cursor`。訊息 ID 為字串，每頁依數值 ID
由新到舊排序。

請將 `next_cursor` 原封不動地傳回，且用於同一個聊天室。它記錄的是確切的送達時間與訊息 ID，
而不是建立時間。無效的游標，或來自其他聊天室的游標，會在取得任何歷史之前就失敗。
聊天室名稱會先行解析。

| `stop_reason` | 意義 |
| --- | --- |
| `count_limit` | 已傳回要求的訊息數量。 |
| `page_limit` | 這一頁較短，但不是空的。 |
| `end_of_available_history` | 移除游標本身的訊息後，已沒有剩餘訊息。只有這種情況會設定 `exhausted: true` 並省略 `next_cursor`。 |

較短的頁面不代表已經讀完。要求 100 則可能只傳回 99 則，因為游標本身的訊息會占用一個位置；
游標也可能帶出空白的頁面。你只能讀取 LINE 仍提供給此用戶端的歷史，既不保證完整歷史，
也不保證固定的保存期限。

缺少送達時間、格式錯誤的頁面，以及沒有往前推進的頁面，都會以錯誤結束。`--timeout`
涵蓋取得與解碼；逾時或取消一律視為錯誤，絕不會回報為已讀完。若部分訊息無法解密，
仍會傳回該頁與游標，但以非零代碼結束，因此繼續之前請檢查每則訊息的狀態。未加 `--page`
時，`--json` 仍傳回一般陣列。

<a id="detailed-content-and-chat-json"></a>
<a id="detailed-json"></a>

### 詳細 JSON

```sh
line chats --details --json
line messages CHAT_ID --details --json --resolve-names
line messages CHAT_ID --details --page --json --limit 50
```

`--details` 必須搭配 `--json`。它會傳回 `schema_version: 1` 外層物件，內含解碼後的內容與
明確標示的未知值。加上 `--resolve-names` 可查詢傳送者名稱。一般 JSON 與 `watch` 的格式不變。
若部分訊息無法解密，結果仍會寫出，但結束代碼為非零。欄位、狀態與限制請見
[詳細 JSON 參考](JSON.md#detailed-content)。

<a id="list-group-members-and-mention-someone"></a>
<a id="members-and-mentions"></a>

### 成員與提及

```sh
line members "Family group" --json
line members "Family group" --timeout 30s
line send "Family group" --text '😀 @Alex' --mentions '[{"start":3,"end":8,"mid":"USER_MID"}]'
line send "Family group" --text '@All hello' --mentions '[{"start":0,"end":4,"all":true}]'
```

`members` 會分別列出群組目前的 `members` 與 `invitees`，並依 MID 排序。凡是指令要求
`USER_MID` 的地方，都可以使用這裡列出的 MID。它支援 `--timeout` 與 `--error-format=json`，
且絕不會協商或註冊加密金鑰，也不會傳送已讀回條。

不支援一對一聊天。舊式多人聊天室（`r...`）則有支援，且一律回報 `invitees: []` 與
`invitees_complete: true`。

<a id="member-json"></a>

#### 成員 JSON

每筆資料包含 `mid`、用於顯示的 `name`（無法取得時為 `null`）、`name_status`
（`resolved` 或 `unavailable`）與 `self`。`schema_version: 1` 外層物件另外包含 `chat`、
`members_complete` 與 `invitees_complete`。

- 清單存在但為空時，代表完整；省略或為 `null` 的清單代表不完整。
- 完整性描述的是成員清單回應本身，與個人檔案能否取得或之後的成員變動無關。
- 個人檔案查詢失敗時，名稱會是無法取得，但成員仍會保留。
- 只有 LINE 傳回你本人時才會標記 `self`，且絕不會憑空補上任何成員。

<a id="mentions"></a>

#### 提及

`--mentions` 接受一個 JSON 陣列，最多包含 100 個範圍：

- `start` 包含在內，`end` 不包含在內，以實際文字的 UTF-16 碼元計算。`😀` 算兩個碼元。
- 每個範圍都需要完整的使用者 `mid` 或 `"all": true`。提及所有人只能用於群組或多人聊天室。
- 範圍不可重疊，也不可切開代理對。
- 只在文字中輸入 `@name` 不會建立提及。
- 提及可搭配 `--text`、`--stdin` 與 `--reply-to`，但不能搭配 `--file`、`--image`
  或透過提示輸入的訊息。

無效的提及會在開啟工作階段前就被拒絕。一般的單次嘗試與加密規則照常適用。
提及資料與 LINE for Chrome 一樣，保留在加密文字之外。

在指令稿中，請讓位移與未經修改的 stdin 文字保持一致：

```sh
printf '%s' '😀 @Alex' | line send "Family group" --stdin --reply-to MESSAGE_ID --mentions '[{"start":3,"end":8,"mid":"USER_MID"}]' --json
```

<a id="accept-or-reject-group-invitations"></a>
<a id="group-invitations"></a>

### 群組邀請

```sh
line invites
line invites --json
line invites accept GROUP_ID
line invites reject GROUP_ID --json
```

`line invites` 會列出待處理的群組邀請，並顯示每個群組的名稱與完整 ID。在終端機中，
接著可以逐一接受、拒絕或略過。

`accept` 與 `reject` 需要完整的群組 ID。受邀的群組還不算聊天室，所以無法使用名稱。
CLI 會先確認該 ID 在你目前的待處理清單中；若不在，會以 `invalid_arguments` 停止，
不傳送任何內容。

接受邀請即加入群組。這不會註冊或取得加密金鑰，也不會傳送已讀回條；你之後第一次在該群組
執行 `line send` 時，可能會照常註冊群組金鑰。每次變更都使用已儲存的請求序號，且只嘗試一次。
若結果不明，請先執行 `line invites` 確認再重試。`--read-only` 會阻擋 `accept` 與 `reject`，
但仍可列出邀請。

在 CLI 發出的所有請求中，LINE 都不會提供邀請人，因此不會顯示邀請人。若無法載入群組名稱，
邀請仍會列出，並標示 `name: null` 與 `name_status: "unavailable"`。

<a id="send-messages-and-files"></a>

### 傳送訊息與檔案

```sh
line send "Alice" --text "Hello!"
line send "Alice" --stdin < message.txt
line send "Alice" --text "Sounds good" --reply-to MESSAGE_ID
line send "Family group" --file ./report.pdf
line send "Family group" --file ./report.pdf --reply-to MESSAGE_ID
```

以下選項必須擇一使用：

| 選項 | 傳送內容 | 上限 |
| --- | --- | --- |
| `--text` | 文字訊息。 | 1 到 10,000 個 UTF-16 碼元。 |
| `--stdin` | 從標準輸入讀取的文字。 | 1 到 10,000 個 UTF-16 碼元。 |
| `--file` | 任何檔案。圖片、影片與音訊會以一般檔案送達，並保留原始位元組。 | 20 MiB。 |
| `--image` | 原生靜態圖片（JPEG 或 PNG）。請見[原生圖片](#native-images)。 | 20 MiB。 |

<a id="encryption"></a>

#### 加密

只要 LINE 支援該聊天室使用 Letter Sealing，傳送時就會使用。若 LINE 明確回報不支援 E2EE，
CLI 會直接透過 HTTPS/TLS 傳送，不另行詢問：傳輸過程有加密，但 LINE 可以讀取內容。
指令稿、`--json`、`--error-format=json` 與 `--stdin` 的行為相同，且絕不會詢問。

若只想透過 Letter Sealing 傳送：

```sh
line send CHAT_ID --file ./report.pdf --require-e2ee --json
```

若無法使用 E2EE，會在傳送任何內容前以 `encryption_required` 停止。

檔案的支援狀態與文字分開檢查。支援資訊缺漏或無效、缺少金鑰、成員清單不完整以及傳輸錯誤，
都絕不會導致在沒有 Letter Sealing 的情況下傳送。只有在你親自執行的傳送中，且取得目前成員的
完整清單時，才能註冊群組金鑰。
[LINE 2025 年加密報告（英文）](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)
說明了官方用戶端的 TLS、Letter Sealing 與媒體 E2EE；本 CLI 的媒體能否與官方用戶端
搭配運作，仍需另外驗證。

<a id="receipts"></a>

#### 傳送結果

終端機中的傳送結果會顯示 `end-to-end encrypted` 或
`transport encrypted (no E2EE)`。`--json` 會回報訊息 ID、聊天室 ID、加密狀態、
群組金鑰註冊與請求序號。在 JSON 中，`encrypted: false` 表示未使用 Letter Sealing；
傳輸過程仍受 HTTPS/TLS 保護。

> [!CAUTION]
> 每次傳送、上傳或其他遠端變更都只嘗試一次。非 E2EE 檔案訊息可能在上傳失敗前就已建立；
> 結構化錯誤會保留其已確認的 ID。若結果不明，請先到 LINE 確認再重試。

<a id="native-images"></a>

#### 原生圖片

加密的 `--image` 傳送目前已停用，因為現行的完整圖片與預覽格式會重複使用同一個加密串流。
這類傳送會在任何上傳、群組金鑰註冊或訊息建立之前停止，自動改用非 E2EE 傳送也無法繞過。
請改用 `--file` 將原始圖片當作檔案傳送，但仍須通過上述檔案檢查。

LINE 明確支援非 E2EE 圖片時，就可以傳送圖片。傳輸受 HTTPS/TLS 保護，但 LINE 可以讀取圖片：

```sh
line send CHAT_ID --image ./screenshot.png --json
```

`--image` 接受真正的 JPEG 或靜態 PNG 資料，上限為 20 MiB、解碼後 4,000 萬像素，
且每邊不超過 16384 像素。在開啟工作階段前，CLI 會套用 EXIF 方向、移除中繼資料、
以白色填滿透明區域，並在維持長寬比、總像素不超過 1280×1280 的前提下，轉為品質 60 的 JPEG。

不支援 GIF、動態 PNG、BMP、WebP、原生音訊與影片，以及圖片回覆。圖片不能與文字、stdin、
檔案或提及併用。原生圖片傳送尚未在實際的 LINE 環境中驗證；請見
[協定證據](protocol/endpoints/image-send.md)。

<a id="download-or-change-a-message"></a>
<a id="download-react-unsend"></a>

### 下載、回應與收回

使用 `line messages CHAT --show-ids` 或 `--json` 找出訊息 ID：

```sh
line download "Alice" --message MESSAGE_ID --output ./received.pdf
line download "Alice" --message IMAGE_MESSAGE_ID --output ./photo.jpg
line download "Weekend Trip" --message ALBUM_MESSAGE_ID --preview 2 --output ./thumb-2.jpg
line react "Alice" --message MESSAGE_ID --reaction love
line react "Alice" --message MESSAGE_ID --remove
line unsend "Alice" --message MY_MESSAGE_ID
```

表情回應可用 `like`、`love`、`laugh`、`surprise`、`sad` 與 `angry`。你只能收回自己的訊息，
且須符合 LINE 的規則。

<a id="how-the-message-is-found"></a>

#### 如何找到訊息

下載、表情回應、收回與 `send --reply-to` 只會搜尋你指定的聊天室，最多 10 頁（每頁 100 則）
或 30 秒，包含登入狀態復原。若 `--timeout` 較短，則以它為準。訊息必須屬於該聊天室，
收回時還會確認是你傳送的訊息。回覆必須先找到目標訊息，才會進行任何上傳、群組金鑰註冊或傳送。
這不是全域的 ID 搜尋。

| 結果 | 意義 |
| --- | --- |
| `message_not_found` | 較舊的一頁傳回空白。 |
| `lookup_incomplete` | 已達 10 頁上限。 |
| `deadline_exceeded` | 已達時間上限。 |

以上結果都無法證明訊息從未存在。互動選單只顯示最新的 100 則訊息；若要搜尋更早的訊息，
請直接指定訊息 ID。`messages --page` 能往前追溯得比這項查找更遠。

<a id="downloads"></a>

#### 下載

`download` 可儲存最大 20 MiB 的圖片、影片、音訊、檔案訊息，以及同一聊天室中的相簿預覽。
預設期限為兩分鐘（可用 `--timeout` 調整）。位元組會原封不動地儲存，因此輸出時改用其他副檔名
並不會轉換格式。下載會在儲存前驗證加密資料，絕不覆寫既有檔案，也絕不讓訊息決定輸出路徑。
讀取或下載絕不會註冊群組加密金鑰。

對於附有預覽縮圖的相簿貼文，可用 `--preview N` 選擇縮圖（從 1 起算，預設為 `1`）。
互動式 `line download` 會以 `(N previews)` 標示有多張預覽的相簿，並詢問要下載哪一張。
記事本、從其他聊天室分享的相簿，以及沒有可下載預覽的相簿，都會以 `unsupported_content` 失敗；
對其他附件使用 `--preview` 則會以 `invalid_arguments` 失敗。

透過 `DOWNLOAD_URL` 指向外部媒體的非加密訊息（例如官方帳號或 CDN 的媒體），會經由一條
獨立且受到嚴格限制的連線下載。這條連線會：

- 封鎖回送、私有、鏈路本機（link-local）、CGNAT、文件範例用、保留，以及 NAT64 對應的
  私有位址；
- 拒絕非標準連接埠、使用者資訊（user info）與 URL 片段；
- 最多跟隨 3 次重新導向，並強制執行 20 MiB 上限；
- 絕不將 LINE 登入標頭傳送給外部主機。

含 `DOWNLOAD_URL` 的加密訊息會被拒絕，絕不會在未加密的情況下下載。

<a id="album-previews-in-scripts"></a>

#### 在指令稿中處理相簿預覽

若要找出可下載的相簿預覽，請在 `messages --details --json` 中檢查
`content.post.preview_count > 0`。這同時涵蓋原生類型 `16` 與明文類型 0 的封裝：

```sh
line --error-format=json messages CHAT_ID --details --json --limit 100 |
  jq -c '.messages[] | select(.content.post.type == "album" and .content.post.preview_count > 0) |
         {chat_id, message_id: .id, title: .content.post.title, preview_count: .content.post.preview_count}'

line --error-format=json download CHAT_ID --message ALBUM_MESSAGE_ID \
  --preview 1 --output ./thumb-1.jpg --json
```

<a id="send-a-download-to-another-program"></a>

#### 將下載內容交給其他程式

請明確指定聊天室與訊息 ID：

```sh
# 在 Bash 或其他支援 pipefail 的 shell 中：
set -o pipefail
line download CHAT_ID --message MESSAGE_ID --output - | consumer
```

將 `consumer` 換成你的程式。此時 stdout 只會輸出附件的位元組，診斷訊息則寫入 stderr。
無法使用提示與 `--json`，CLI 也不會將二進位資料寫到終端機。若檔案名稱真的是 `-`，
請使用 `--output ./-`。

加密媒體會在寫出第一個位元組前完成驗證，因此下載或驗證失敗時不會有任何輸出。開始輸出後
若管線中斷或遭到取消，可能留下不完整的資料，因此請檢查結束代碼並使用 `pipefail`。
若要存成檔案，建議使用 `--output PATH`：shell 的 `>` 重新導向可能在 CLI 執行前就清空既有檔案。

<a id="mark-a-chat-as-read"></a>
<a id="mark-as-read"></a>

### 標為已讀

讀取、接收事件與下載都不會將訊息標為已讀。要傳送已讀回條，請執行 `line read`。
聊天室中的其他人會看到 **已讀**：

```sh
line read "Alice"
line read CHAT_ID --message MESSAGE_ID --json
```

未指定 `--message` 時，會將聊天室標為已讀，直到最新 50 則訊息中由他人傳送的最新一則。
若沒有這樣的訊息，則不傳送任何內容，並以 `message_not_found` 失敗。指定 `--message` 時，
該訊息必須在該聊天室中（查找方式與表情回應相同），且由他人傳送；你不能標記自己的訊息。

在終端機中執行 `line read` 而不指定聊天室，即可從清單中選擇。有未讀訊息的聊天室會排在前面，
且傳送前會請你確認。

與其他遠端變更一樣，已讀回條使用已儲存的請求序號，且只嘗試一次。若結果不明，請先到 LINE
確認再重新執行。`--read-only` 會阻擋此操作。JSON 結果包含 `action: "read"`、`chat_id`、
`message_id` 與 `request_sequence`。

<a id="watch-new-events"></a>
<a id="watch-events"></a>

### 接收事件

```sh
line watch
line watch --timeout 30s
line watch --limit 10
line watch --from-now
line watch --json | your-program
```

在終端機中，`watch` 會為每則訊息印出一行，包含時間、聊天室、傳送者，以及文字或附件類型：

```text
14:05  Alice: See you at 7 ↵ bring snacks
14:06  Family · Bob: Running late
14:07  You → Alice: On my way
```

名稱會依聊天室或人物各查詢一次並快取；查詢失敗時會顯示 ID。除非加上 `--verbose`，
否則其他事件不會顯示。隱藏的事件仍會推進已儲存的位置，但不計入 `--limit`。

stdout 不是終端機（管線或檔案）或使用 `--json` 時，`watch` 會以與先前版本相同的格式，
每行寫一個 JSON 事件到 stdout。狀態訊息寫入 stderr。在終端機中執行 `watch` 的指令稿
應加上 `--json`。

首次執行會從 LINE 目前的位置開始。之後的執行會從已儲存的檢查點繼續；`--from-now`
會捨棄檢查點，從新事件開始接收。

| 事件 | 意義 |
| --- | --- |
| `message` | 傳送或收到一則訊息。 |
| `operation` | 其他 LINE 通知。 |
| `resync_required` | LINE 回報事件有缺漏；請重新取得聊天室與訊息。 |

請用 `revision` 去除重複事件：若程序在寫出事件後、儲存檢查點前停止，該事件可能再次出現。
同一時間只能執行一個 watcher。

<a id="updating-line-cli"></a>
<a id="update"></a>

## 更新

```sh
line update --check
line update
line update --check --json
```

`update` 會顯示已安裝版本、GitHub 上最新的穩定發行版、LINE CLI 的安裝方式，以及它找到的
執行檔。不需登入即可使用。`--check` 只做檢查並告訴你下一步，絕不會安裝任何東西或取得
工作階段鎖定。其他指令都不會檢查更新。

| 安裝方式 | `line update` 的行為 |
| --- | --- |
| macOS 或 Linux 上的官方安裝程式 | 有較新的穩定版時，下載、驗證並取代執行檔。 |
| Homebrew | 印出 `brew upgrade line-cli`；執行檔繼續由 Homebrew 管理。 |
| Windows 上的官方安裝程式 | 印出一行 PowerShell 安裝指令，請在本指令結束後執行。 |
| 從原始碼建置 | 指向發行標籤與建置說明。 |
| 其他方式 | 顯示發行頁面，並請你以原本的安裝方式升級。 |

<a id="when-self-update-works"></a>

#### 自動更新的條件

只有旁邊附有 `.line-cli-install` 安裝紀錄的官方發行版執行檔才會被取代；這份紀錄由官方安裝程式
寫入。手動複製的執行檔、沒有這份紀錄的舊安裝，以及從原始碼建置的版本都不會被更動；請以原本的
安裝方式升級。重新執行官方安裝程式也會寫入這份紀錄。自訂安裝資料夾同樣適用。在 Windows 上，
印出的指令會將 `LINE_CLI_INSTALL_DIR` 設為偵測到的資料夾，因此會保留自訂位置。

<a id="before-you-update"></a>

#### 更新前

請先停止執行中的指令與 watcher，包括會自動重啟 watcher 的服務。取代執行檔時會取得 watcher
與工作階段鎖定，但不會讀取憑證；任一鎖定被占用時就不會繼續。請勿同時執行安裝程式。

<a id="how-the-update-is-installed"></a>

#### 更新的安裝流程

更新程式會從它檢查過的發行標籤下載資產，依該發行版的 SHA-256 檢查碼驗證封存檔，並在同一個
資料夾中準備好新的執行檔，再以不可分割（atomic）的重新命名將它換上。若下載、檢查碼或解壓縮
失敗，已安裝的執行檔不會受到影響。下載與解壓縮都有大小限制。更新程式絕不會使用 sudo、重試安裝、
將較新的版本降級，或自行推測開發版與預先發行版的先後順序。

<a id="json-output"></a>

#### JSON 輸出

`--json` 會將一筆結果寫入 stdout，診斷訊息寫入 stderr，安裝行為則與一般輸出完全相同。
若要執行不做任何變更的檢查，請**同時使用 `--check` 與 `--json`**。欄位包括
`current_version`、`latest_version`、`status`、`installation`、`executable`、
`can_self_update`、`release_url`，以及選填的 `instructions` 與 `upgrade_command`。

| `status` | 意義 |
| --- | --- |
| `update_available`、`up_to_date`、`ahead`、`unknown_version` | 檢查結果。 |
| `updated` | 已安裝。`latest_version` 現在即為已安裝的版本。 |
| `updated_unconfirmed` | 已取代，但無法將資料夾同步到磁碟。重試前請先執行 `line version`。 |
| `failed` | 未完成安裝。 |

`current_version` 一律是啟動本指令的版本。`can_self_update` 表示是否支援自動更新，
而不是是否有較新的版本。

檢查成功與印出說明時都以 0 結束，即使有可用的更新也是如此。檢查或安裝失敗時以非零代碼結束。
若第一次檢查就失敗，不會寫出 JSON；安裝失敗時，會先寫出結果，再以錯誤結束。取消時使用一般的
訊號結束代碼。

<a id="use-from-scripts"></a>
<a id="scripting"></a>

## 指令稿

<a id="json-output-and-exit-codes"></a>

### JSON 輸出與結束代碼

```sh
line whoami --json
line contacts --json
line contacts --mid USER_MID --json
line chats --search "Family" --json
line messages CHAT_ID --json
line send CHAT_ID --stdin --json < message.txt
```

- 請使用完整的聊天室 ID，並將訊息 ID 保留為字串。
- `--json`、`--error-format=json` 與 `--stdin` 會關閉提示，因此請提供所有必要參數。
- JSON 與說明輸出至 stdout；診斷訊息輸出至 stderr。
- 空的結果清單為 `[]`。

| 結束代碼 | 意義 |
| --- | --- |
| `0` | 成功，或已顯示說明。 |
| `1` | CLI 或網路錯誤。 |
| `65`–`78` | 儲存錯誤；請見[儲存錯誤的結束代碼](#storage-exit-codes)。 |
| `130`、`143` | 因 SIGINT 或 SIGTERM 而停止。 |

| 指令 | 常用 JSON 欄位 |
| --- | --- |
| `whoami` | 個人資料與帳號 ID。 |
| `contacts` | 好友名稱與 ID。 |
| `contacts --mid MID` | 每個不重複的查詢 MID 各一筆，附查詢狀態。 |
| `contacts --userid HANDLE`、`contacts --phone +CCNUMBER` | 單一已解析的聯絡人查詢物件（查無結果時以 1 結束並回報 `not_found`）。 |
| `contacts --blocked` | 已封鎖聯絡人與已封鎖推薦對象的陣列。 |
| `contacts block`、`contacts unblock` | 操作（`block_contact` 或 `unblock_contact`）、`chat_id` 與 `request_sequence`。 |
| `chats` | ID、類型、未讀數，以及選填的活動時間。 |
| `messages` | ID、傳送者、時間、內容、加密資訊與狀態。 |
| `send` | 訊息 ID、聊天室 ID、加密資訊、群組金鑰註冊與序號。 |
| `download` | 輸出路徑、位元組數與訊息 ID。 |
| `read`、`react`、`unsend` | 操作、聊天室 ID、訊息 ID 與序號。 |
| `invites` | `schema_version: 1` 與 `invitations`（`chat_id`、可為 null 的 `name`、`name_status`）。 |
| `invites accept`、`invites reject` | 操作（`accept_invitation` 或 `reject_invitation`）、聊天室 ID 與序號。 |
| `watch` | 每行一個 JSON 事件。 |
| `update` | 已安裝／最新版本、狀態、安裝方式與下一步。只想檢查時請用 `--check --json`。 |
| `doctor` | `schema_version: 1`、`checks`（`id`、`status`、`message`，以及選填的 `next_step` 與字串 `details`），以及各狀態數量的 `summary`。 |

若部分訊息無法解密，`messages --json` 仍會寫出完整陣列，並附上每則訊息的狀態，然後以 1 結束。
絕不會印出加密資料區塊或伺服器原始回應。

<a id="structured-errors"></a>

### 結構化錯誤

在指令前加上 `--error-format=json`，即可在 stderr 取得一筆結構化錯誤；成功與部分結果
仍會以 JSON 輸出至 stdout：

```sh
line --error-format=json send CHAT_ID --stdin --json < message.txt
```

此選項可以放在 `--read-only` 之前或之後，並會關閉提示。它適用於核心指令與 `auth status`。
登入、登出、移轉、watch 與 update 會在執行任何操作前拒絕此選項；這些指令請改看一般的診斷輸出。

每個錯誤都有固定的代碼與階段。訊息操作還會回報已知的聊天室與訊息 ID、請求序號、是否已嘗試執行、
結果，以及任何準備或上傳步驟。即使上傳失敗，檔案訊息仍可能已確認建立；即使寫出結果時失敗，
傳送仍維持已確認。

結果為 `unknown` 的操作絕不可自動重試，即使發生網路錯誤也一樣：請先到 LINE 確認。
儲存與訊號結束代碼不變。請見[錯誤欄位、代碼與範例](JSON.md#errors)。

<a id="read-only-mode"></a>

### 唯讀模式

若指令稿或代理程式只應讀取，請在指令前加上 `--read-only`，或設定 `LINE_CLI_READ_ONLY=1`：

```sh
line --read-only messages CHAT_ID --json
LINE_CLI_READ_ONLY=1 line chats --json
line --read-only --error-format=json send CHAT_ID --text "hi"   # 會被拒絕
```

**會被拒絕：** `send`、`read`、`react`、`unsend`、`invites accept`、`invites reject`、
`contacts block`、`contacts unblock`、`login`、`logout`、`auth migrate`，以及透過 `update`
安裝。這些指令會在提示、stdin、附件、工作階段鎖定、憑證儲存、網路或請求序號之前就停止。

**仍可使用：** 讀取（包括 `contacts --blocked`、`--userid` 與 `--phone`）、`watch`
（其續接位置儲存在本機）、`download`、`auth status`、`doctor`、`update --check`、`help`
與 `version`。讀取仍可能更新存取權杖。

`LINE_CLI_READ_ONLY` 接受 `1` 或 `true`（開啟），以及 `0`、`false` 或未設定（關閉）。
其他任何值都會讓每個指令以 `invalid_arguments` 失敗，因此打錯字也不會在不知不覺中關閉保護。
`--read-only=false` 無法覆寫環境變數。被拒絕的指令以 1 結束，JSON 錯誤代碼為 `read_only`
（階段為 `preparation`）；訊息操作會回報 `attempted: false` 與 `outcome: "not_attempted"`。
唯讀模式下仍可查看指令說明。

<a id="json-lookup-results"></a>
<a id="contact-lookup-json"></a>

### 聯絡人查詢 JSON

`contacts --mid MID --json` 即使只查詢一個 ID，也會傳回陣列。每筆紀錄除了一般的聯絡人欄位
`mid`、`displayName`、`displayNameOverridden`、`statusMessage` 與 `picturePath`，
還包含：

| 欄位 | 意義 |
| --- | --- |
| `effectiveDisplayName` | 你設定的自訂名稱；未設定時為個人檔案名稱。沒有可用名稱時為空。 |
| `status` | LINE 傳回個人檔案時為 `resolved`；LINE 遺漏該 MID 時為 `unavailable`。 |

缺少的個人檔案仍會有一筆紀錄，包含所要求的 `mid`，名稱與個人檔案欄位則為空。傳回的個人檔案
也可能沒有名稱，因此顯示時請改用 MID。請依 `mid` 對應各筆紀錄，因為重複輸入的 ID 只會出現一次。

若 LINE 傳回所有個人檔案，指令以 0 結束。若有任何個人檔案無法取得，會寫出完整陣列、在 stderr
回報數量，並以 1 結束；這個陣列仍可當作部分結果使用。若發生網路、登入或回應格式錯誤，
即使先前的批次已經成功，也不會輸出陣列。

<a id="account-and-session"></a>

## 帳號與工作階段

<a id="where-your-session-is-stored"></a>
<a id="storage-and-sign-out"></a>

### 儲存位置與登出

CLI 為每位作業系統使用者保存一個 LINE 帳號：

| 系統 | 工作階段的儲存位置 |
| --- | --- |
| macOS | 鑰匙圈（Keychain）。 |
| Linux | 加密的工作階段檔案，其金鑰存放在 Secret Service。 |
| Windows | 以你的 Windows 帳號保護（DPAPI）的加密工作階段檔案。 |

密碼只用於登入，絕不會儲存。指令在更新工作階段時會將它鎖定；若指令回報工作階段忙碌中，
請等其他指令完成後再試。

<a id="check-local-storage"></a>

#### 檢查本機儲存

```sh
line auth status
line auth status --check --json
```

`auth status` 會檢查本機儲存是否可讀取。它不會連線至 LINE、不會更新權杖，也無法證明已儲存的
登入仍然有效。無法讀取的儲存會回報為無法讀取，而不是已登出。

`--check` 還會在不需要解鎖提示的情況下，測試儲存是否可寫入。macOS 鑰匙圈與 Linux
Secret Service 可能回報 `interactive_check_required`；它們的完整寫入檢查會在互動式登入時執行。
重新開機後的無頭環境存取狀態，在你於自己的主機上測試之前，會維持 `expected_not_verified`。

<a id="sign-out"></a>

#### 登出

```sh
line logout
line logout --local-only
```

`line logout` 會撤銷此裝置在 LINE 伺服器上的工作階段（可用 `--timeout` 設定，預設 `15s`），
然後刪除已儲存的憑證。這不會讓你的手機或其他裝置登出，你的 LINE 帳號也仍維持有效。若 LINE
表示工作階段已經登出，仍會移除本機憑證。若撤銷失敗（例如離線時），本機憑證會保留；請在恢復
連線後再試，或使用 `--local-only` 在不連線至 LINE 的情況下刪除本機憑證。

<a id="token-refresh"></a>

### 權杖更新

何時必須更新存取權杖由 LINE 決定，可能在登入後幾天就需要，因此請勿假設權杖有固定的有效期限。
只要已儲存的更新權杖仍然有效，CLI 就會自動更新存取權限，重新啟動後也一樣。若 LINE 拒絕更新，
指令會說明此情況並請你執行 `line login`（JSON 代碼為 `authentication_failed`）；稍後重試也
無濟於事。缺少更新權杖時，同樣需要執行 `line login`。

唯讀請求可能會更新憑證並重試一次。傳送、表情回應、收回與上傳絕不會自動重做；結果不確定時，
請先到 LINE 確認再重複操作。watcher 會在需要時使用已儲存的憑證重新連線。

只有 LINE 伺服器明確發出的登出訊號，才會讓已儲存的工作階段失效。單純的權杖過期、一般的
HTTP 401 或 403、更新遭拒或網路失敗都不會。登出訊號也不一定能說明是否有其他用戶端取代了
工作階段。若權杖變更後儲存失敗，後續請求會停止，因為 CLI 無法確定新權杖已經儲存。

更新時機、重試規則及其依據，請見[權杖與工作階段稽核](SESSION.md#token-refresh)。

<a id="linux-servers-and-headless-storage"></a>
<a id="linux-servers"></a>

## Linux 伺服器

<a id="enroll-without-an-unlocked-keyring"></a>
<a id="headless-sign-in"></a>

### 無頭模式登入

適用於沒有已解鎖桌面金鑰圈的伺服器與 SSH 主機。你需要：

- 一般的 Unix 帳號與互動式終端機（透過 SSH 時，請以 `ssh -t user@host` 連線）；
- 來自 systemd 256–259 的可信任 `/usr/bin/systemd-creds`（較舊的版本，以及尚未審查的
  較新版本都會被拒絕）；
- 可正常運作的使用者憑證代理服務。

```sh
line login --headless
line auth status --check --json
```

第一個指令使用實驗性的 QR 登入。若要使用電子郵件與密碼，請改用
`line login --headless --email you@example.com`。請等到出現
**Session saved securely** 再檢查儲存。`--headless` 只決定儲存方式；登入仍需要終端機與你的手機。

連線至 LINE 前，CLI 會請你接受 **Host key; no TPM**，且 `--force` 不會略過此步驟。
這把金鑰能防止其他無特權使用者存取工作階段，但無法防範 root、以你的帳號執行的惡意程式
或整顆磁碟遭到複製，也沒有 TPM 保護。在工作階段儲存前取消，不會留下新的本機工作階段。

設定完成後，執行一般指令時不必加上 `--headless`。再次登入會沿用所選的儲存方式；
`login --headless` 絕不會轉換或覆寫既有的原生工作階段。指令、SSH、cron 與服務請使用
相同的 Unix 帳號與設定資料夾。

Debian 13（systemd 257）與 Ubuntu 26.04（systemd 259）已在拋棄式 VM 上驗證。
其他接受的版本仍需在你的主機上檢查成功。UniPi 與實體 TPM 的行為尚未驗證。

<a id="move-an-existing-linux-session"></a>
<a id="move-an-existing-session"></a>

### 移轉現有工作階段

將可正常運作的原生 Linux 工作階段移至無頭環境儲存：

```sh
line auth migrate --storage=headless
```

移轉需要終端機，也需要你同樣明確同意僅使用主機金鑰的保護方式。請先停止 watcher、
自動化作業與舊版 CLI。移轉會保留你的權杖、加密金鑰、請求序號與 watch 檢查點，
不會連線至 LINE，也不會詢問密碼。

若移轉中途停止，請再次執行相同指令。請勿刪除 `migration.pending` 或手動取代 `session.enc`。
清理完成前，`line auth status` 會回報 `migration_pending`。復原的運作方式請見
[無頭環境儲存內部機制](SESSION.md#headless-storage-engine)。

<a id="run-a-watcher-without-a-login-session"></a>
<a id="run-a-watcher-service"></a>

### 以服務執行 watcher

請以專用的無特權帳號互動式登入。重新開機後，以服務將使用的同一位使用者與相同環境執行
`line auth status --check`，並保持 `HOME` 與 `XDG_CONFIG_HOME` 一致。CLI 不會替你建立
服務或 cron 工作。

若使用 systemd 使用者服務，請將以下內容存為該帳號的
`~/.config/systemd/user/line-watch.service`。若 `line` 安裝在其他位置，請修改
`ExecStart`。`%h` 代表該帳號的家目錄。使用者服務請勿加上 `User=`。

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

這些設定在 [issue #3](https://github.com/kongesque/line-cli/issues/3) 回報的 Debian 13、
systemd 257.13、ARM64 主機上可正常運作。啟用服務前，請先在你自己的主機上確認。
`AF_UNIX` 讓憑證代理服務得以運作；`AF_INET` 與 `AF_INET6` 允許 LINE 連線與 DNS。

```sh
systemctl --user daemon-reload
systemctl --user start line-watch.service
systemctl --user status line-watch.service
# 確認儲存與 watcher 正常運作後再啟用：
systemctl --user enable line-watch.service
```

若要在沒有互動式登入的情況下啟動使用者服務，管理員可能需要啟用 lingering。若改用系統服務，
請加上 `User=linebot`，兩個環境變數都使用明確的 `/home/linebot` 路徑，並設定
`WantedBy=multi-user.target`。

watch 輸出包含私人訊息。請限制其 journal 與輸出檔案的存取權限。cron 工作應使用相同的帳號
與路徑，並設定 `umask 077`。

<a id="diagnose-a-headless-service"></a>
<a id="diagnose-a-service"></a>

### 診斷服務

以下 systemd 設定在 [issue #3](https://github.com/kongesque/line-cli/issues/3) 的使用者服務中
發生失敗：

| 設定 | 結果 |
| --- | --- |
| `PrivateTmp=true` | 無法使用無頭環境輔助程式；結束代碼 69。 |
| `ProtectSystem=strict` | 無法使用無頭環境輔助程式；結束代碼 69。 |
| `ProtectHome=read-only` | 以非零代碼結束，其中包含檔案寫入失敗。 |

起始的服務單元請先不要加入這些設定與 `PrivateUsers=`。只加上
`ReadWritePaths=%h/.config/line-cli` 並未解決這些失敗。這些結果來自單一使用者服務環境，
並非適用於所有系統服務的規則。

systemd 建立的使用者命名空間，可能讓個別使用者的服務看不到主機的 root 使用者：使用
`PrivateUsers=true` 時，root 擁有的輔助程式可能顯示為擁有者未對應
（[systemd 257 文件](https://github.com/systemd/systemd/blob/v257/man/systemd.exec.xml)）。
CLI 會拒絕無法驗證擁有者與權限的輔助程式。唯讀掛載也可能阻擋鎖定、路徑紀錄、更新後的權杖、
請求序號與 watch 檢查點。`$XDG_CONFIG_HOME/line-cli` 與 `$HOME/.config/line-cli`
都需要寫入權限，即使兩者是不同的資料夾。

以服務使用者的身分執行 `line auth status --check --json`，分別在互動式環境中，以及在使用相同
環境與強化設定的暫時服務單元中執行。必要時請修改執行檔路徑：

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

此檢查只在本機進行，不會連線至 LINE。每次只變更一項沙箱設定：

- `headless_helper_untrusted`（結束代碼 69）：輔助程式或其上層資料夾未通過擁有者或權限檢查。
  請查看錯誤訊息指出的沙箱設定，也一併檢查實際的安裝權限。
- `headless_unavailable`：尋找輔助程式、檢查其版本或以 root 執行時失敗。錯誤訊息會指出是哪個步驟。
- `storage_unavailable`：可能是憑證代理服務或解封失敗。不會顯示輔助程式的 stderr。

在考慮重新登入或刪除任何東西之前，請先讓服務環境恢復正常。若服務已停止，請修復儲存，執行
`systemctl --user reset-failed line-watch.service`，再重新啟動服務。結束代碼 69 會停止
watcher 自動重啟。這項重啟政策絕不適用於傳送或其他遠端變更。

<a id="linux-session-files-and-upgrades"></a>
<a id="session-files-and-upgrades"></a>

### 工作階段檔案與升級

在 Linux 上，加密的工作階段檔案與兩個程序鎖定都位於 `$XDG_CONFIG_HOME/line-cli`，
通常是 `~/.config/line-cli`。變更 `XDG_CACHE_HOME` 不會移動鎖定。請將該資料夾設為私有
（`0700`），其中的檔案也設為私有（`0600`）。CLI 會拒絕不安全的擁有者、錯誤的檔案類型、
資料夾本身或其中檔案為符號連結，以及硬連結的檔案。它不會變更既有上層資料夾的權限。

登入會先檢查儲存，才詢問你任何資訊；接著在連線至 LINE 前，再次檢查工作階段與儲存。
它會寫入獨立的暫存憑證項目或檔案，因此目前使用中的工作階段會維持原狀。若儲存無法讀取或已損毀，
請先恢復存取，或明確登出以移除本機工作階段。若在你輸入期間，另一個登入或登出變更了工作階段，
請重新執行指令。

Linux 也會將它看過的工作階段路徑記錄在 `$HOME/.config/line-cli` 下的 `native-paths.json`。
若舊版曾使用其他 `XDG_CONFIG_HOME` 位置，請在移轉或登出前，以每個舊位置各執行一次
`line auth status`，以免 CLI 刪除其他資料夾仍需要的金鑰。請勿為了省事而刪除路徑紀錄或鎖定檔案。

升級到這種鎖定配置前，請先停止舊的指令與 watcher；不支援新舊執行檔同時執行。登出後請保留
鎖定檔案。使用多個設定資料夾並不是支援多個帳號的方式，因為原生 Linux 儲存在每個
Secret Service 金鑰圈中只使用一把金鑰。

若出現無法確定資料是否已寫入磁碟的錯誤，檔案可能已經變更。請重複相同的本機操作，
不要還原舊副本。登出會保留一份私有的復原紀錄，可再次執行以完成中斷的清理。

<a id="storage-exit-codes"></a>

### 儲存錯誤的結束代碼

| 代碼 | 意義 |
| --- | --- |
| 65 | 格式無效、缺少金鑰、驗證失敗或保護方式不符。 |
| 69 | 儲存或輔助程式無法使用或逾時。 |
| 74 | 無法確定資料已寫入磁碟，或測試資料清理失敗。 |
| 75 | 本機資源爭用、登入期間儲存遭到變更，或輔助程式被取消。 |
| 78 | 需要設定、同意、移轉、修復或互動式檢查。 |

訊號優先：SIGINT 以 130 結束，SIGTERM 以 143 結束。其他 CLI 與網路錯誤以 1 結束。
儲存無法使用時，`auth status --json` 仍可能寫出狀態物件，再以對應的代碼結束。

<a id="troubleshooting"></a>

## 疑難排解

請先執行 `line doctor`。它不會變更任何內容，未登入或在 `--read-only` 模式下也能使用：

```sh
line doctor
line doctor --offline      # 不使用網路：略過發行版、登入與時鐘檢查
line doctor --json
```

它會檢查已安裝的版本與 `PATH` 上的其他副本、本機儲存、已儲存的工作階段、LINE 是否接受
該工作階段、你的 Letter Sealing 金鑰、時鐘誤差與 watcher，並針對有問題的項目建議下一步。

每項檢查都會以固定的 ID 回報 `pass`、`warn`、`fail` 或 `skipped`：`version`、`install`、
`storage`、`session`、`line_auth`、`e2ee_keys`、`clock` 與 `watch`。只有檢查失敗時，
指令才會以 1 結束。登入檢查只讀取一次個人資料：它可能像任何讀取一樣更新存取權杖，但絕不會
重新登入。watcher 檢查會短暫嘗試取得 watcher 鎖定，並立即釋放。

報告會將家目錄中的路徑顯示為 `~/…`，且絕不包含權杖、金鑰、使用者或聊天室 ID、名稱、
電子郵件地址、訊息或伺服器回應，因此可以直接貼到 GitHub issue。

| 症狀 | 下一步檢查 |
| --- | --- |
| 說明文件中的選項無法辨識 | 執行 `line version` 與 `line COMMAND --help`，並與該發行標籤的說明文件比對。用 `line update --check` 檢查更新。`PATH` 上有多個 `line` 副本時，`line doctor` 會發出警告。 |
| `encryption_required` | LINE 回報不支援 E2EE，且 `--require-e2ee` 阻擋了傳送。移除此選項即可透過 HTTPS/TLS 傳送；LINE 可以讀取該內容。 |
| `encrypted_image_unavailable` | 加密的原生圖片已停用。可嘗試用 `--file` 傳送原始位元組；檔案檢查仍然適用。 |
| 登入或 SSH 服務無法存取儲存 | 以相同的使用者與環境執行 `line auth status --check --json`。請依照[診斷服務](#diagnose-a-service)處理；不要為了排除錯誤而刪除工作階段檔案。 |
| 傳送失敗，或最近的歷史中找不到該訊息 | 重複操作前請先到 LINE 確認。使用[結構化錯誤](#structured-errors)區分已確認的操作與結果不明的操作。最近的歷史中沒有，不代表訊息未送達。 |
| 歷史頁面較短或部分無法讀取 | 除非 `exhausted` 為 true，否則請用該頁的游標繼續。檢查每則訊息的狀態與結束代碼；較舊的金鑰或歷史可能已無法取得。 |

回報錯誤時，請附上 `line doctor` 的輸出、執行的指令，以及已移除私人資訊的錯誤訊息。
切勿附上權杖、密碼、QR 或 PIN 值、金鑰或私人訊息。

<a id="reference"></a>

## 參考資訊

<a id="command-help"></a>
<a id="built-in-help"></a>

### 內建說明

`line help` 會依用途分組顯示所有選項，並附上範例：

```sh
line help
line help send
line send --help
```

說明會輸出至 stdout 並以 0 結束，因此 `line send --help | less` 可以正常使用。打錯指令或選項時，
會印出一行最接近的建議，例如 `unknown option --limt; did you mean --limit?`，並以 1 結束。
全域選項（`--read-only`、`--error-format`）須放在指令之前。

<a id="shell-completion"></a>

### 殼層自動完成

`line completion SHELL` 會印出一份指令稿，可自動完成指令、子指令、選項，以及表情回應等固定值。
它不會讀取工作階段，也不會發出網路請求。升級後請重新產生。

Bash（儲存一次，再從 `~/.bashrc` 載入）：

```sh
line completion bash > ~/.line-completion.bash
echo 'source ~/.line-completion.bash' >> ~/.bashrc
```

Zsh（在 `~/.zshrc` 執行 `compinit` 之前，將檔案放到 `fpath` 上）：

```sh
mkdir -p ~/.zfunc
line completion zsh > ~/.zfunc/_line
# 在 ~/.zshrc 中、compinit 之前加入：  fpath=(~/.zfunc $fpath)
```

Fish：

```sh
line completion fish > ~/.config/fish/completions/line.fish
```

PowerShell（加入你的 `$PROFILE`）：

```powershell
line completion powershell | Out-String | Invoke-Expression
```

聊天室名稱、訊息 ID 與其他帳號資料不會自動完成，因為那需要讀取你的工作階段。
Homebrew 目前尚未安裝這些指令稿。

<a id="build-from-source"></a>

### 從原始碼建置

需要 Git 與 Go 1.27.4。macOS 還需要 Xcode Command Line Tools 與 CGO，才能支援鑰匙圈（Keychain）。

macOS 或 Linux：

```sh
git clone https://github.com/kongesque/line-cli.git
cd line-cli
./install.sh
```

Windows 請在 PowerShell 中執行：

```powershell
git clone https://github.com/kongesque/line-cli.git
Set-Location line-cli
$env:CGO_ENABLED = "0"
go build -trimpath -o .\bin\line.exe ./cmd/line
.\bin\line.exe help
```

貢獻者檢查、測試資料、平台整合與發行步驟，請參閱[開發指南](DEVELOPMENT.md)。一般測試使用
合成資料與模擬 API；實際 LINE 測試需要明確授權。

<a id="current-limitations"></a>
<a id="limitations"></a>

### 限制

- LINE 回報不支援 E2EE 時，會透過 HTTPS/TLS 傳送，LINE 可以讀取內容。`--require-e2ee`
  會阻擋這類傳送。請見
  [LINE 2025 年加密報告（英文）](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)。
- 每位作業系統使用者只能保存一個 LINE 帳號。
- QR 登入仍屬實驗性功能，需要可用的 Letter Sealing 金鑰。
- 每頁歷史最多 100 則訊息；若要讀取仍可取得的較舊歷史，請使用 `--page --json` 與其游標。
  操作與回覆的訊息查找會在 10 頁或 30 秒後停止。
- 傳送檔案需要 LINE 回報支援媒體；非 E2EE 傳送使用 HTTPS/TLS。加密的原生圖片已停用，
  非 E2EE 的 JPEG 與 PNG 圖片則需要 LINE 明確支援。無法傳送原生音訊與影片、動態圖片、
  圖片回覆與貼圖。
- 下載支援最大 20 MiB 的圖片、影片、音訊與檔案。外部媒體網址只會在非加密訊息中下載。
- 讀取不會傳送已讀回條；請使用 `line read`。
- 發行版執行檔尚未經過數位簽署或公證。
- LINE 通訊協定的變更可能影響相容性。

LINE CLI 是衍生自 `beeper/line` 的獨立專案，並非 LINE 官方產品，
也不需要 Beeper 或 Matrix 家伺服器。
