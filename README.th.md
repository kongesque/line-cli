# LINE CLI: ไคลเอนต์บรรทัดคำสั่งสำหรับบัญชี LINE ส่วนตัว

[English](README.md) | [繁體中文（台灣）](README.zh-TW.md) | [日本語](README.ja.md) | ภาษาไทย

**LINE CLI** เป็น CLI ที่เขียนด้วย Go (ไม่เป็นทางการ) สำหรับใช้บัญชี LINE ส่วนตัวผ่านเทอร์มินัล อ่านแชท ส่งข้อความและไฟล์ ดาวน์โหลดไฟล์แนบ และรับเหตุการณ์แบบเรียลไทม์ได้
รองรับ **macOS, Linux และ Windows** ใช้ได้ทั้งแบบโต้ตอบและแบบผลลัพธ์ JSON
ไม่ต้องมีบัญชีบอตหรือตั้งค่า LINE Messaging API

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/kongesque/line-cli)](https://github.com/kongesque/line-cli/blob/main/go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[เอกสาร](https://kongesque.github.io/line-cli/th/) · [ติดตั้ง](#install-line-cli) · [เริ่มใช้งาน](#quick-start-send-your-first-line-message) · [คำสั่ง](#line-messaging-commands) · [ระบบอัตโนมัติ](#automate-line-with-json-and-shell-scripts)

![LINE CLI: ส่งข้อความ LINE ส่วนตัว แชร์ไฟล์ และทำงานอัตโนมัติผ่านเทอร์มินัล](banner.png)

README นี้อธิบายสาขาที่กำลังพัฒนา ถ้าใช้เวอร์ชันที่เผยแพร่แล้ว ให้ดู README ในแท็กของเวอร์ชันนั้นและ `line COMMAND --help` แทน
ส่วนข้อควรรู้ตอนอัปเกรดดูได้ใน[บันทึกการเปลี่ยนแปลง](CHANGELOG.md)

<a id="install-line-cli"></a>

## ติดตั้ง LINE CLI

### macOS: Homebrew

```sh
brew install kongesque/tap/line-cli
```

### macOS และ Linux: ตัวติดตั้งไบนารีแบบ standalone

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

ตัวติดตั้งจะตรวจระบบปฏิบัติการและสถาปัตยกรรม CPU ตรวจ checksum ของรีลีส แล้วติดตั้ง `line` ลงใน `~/.local/bin`
ถ้ามีข้อความแนะนำให้เปิดเทอร์มินัลใหม่ ให้เปิดใหม่เพื่อให้ `PATH` มีผล
หรือรัน `export PATH="$HOME/.local/bin:$PATH"` เพื่อใช้ใน shell ปัจจุบันทันที

**Linux เดสก์ท็อป:** บน Debian หรือ Ubuntu ให้ติดตั้งแพ็กเกจเก็บข้อมูลรับรองก่อนเข้าสู่ระบบ:

```sh
sudo apt install libsecret-tools gnome-keyring
```

ต้องรัน `line` จากเซสชันเดสก์ท็อปที่ Secret Service keyring ทำงานและปลดล็อกอยู่ใน D-Bus เซสชันเดียวกัน
ถ้าใช้บนเซิร์ฟเวอร์หรือ SSH ที่ไม่มี keyring ของเดสก์ท็อป ให้ใช้วิธีเข้าสู่ระบบแบบ headless ด้านล่าง

### Windows: PowerShell

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

ตัวติดตั้งจะตรวจ checksum ติดตั้ง `line.exe` ลงใน `%LOCALAPPDATA%\line-cli\bin` และเพิ่มโฟลเดอร์นั้นลงใน `PATH` ของผู้ใช้
หลังติดตั้งให้เปิดหน้าต่าง PowerShell ใหม่ เพื่อให้เรียกคำสั่ง `line` ได้
Windows ไม่ต้องติดตั้งแพ็กเกจ keyring เพิ่ม

จะ[ดาวน์โหลดรีลีส](https://github.com/kongesque/line-cli/releases/latest)
หรือ[บิลด์จากซอร์สโค้ด](#build-and-contribute)เองก็ได้ ไบนารีของรีลีสยังไม่มีลายเซ็นดิจิทัล
และยังไม่ผ่าน notarization

ถ้า Windows ขึ้นข้อความ "An Application Control policy has blocked this file"
น่าจะเป็นเพราะ Smart App Control บล็อก `line.exe` เนื่องจากไฟล์ไม่มีลายเซ็นดิจิทัล
Smart App Control ไม่มีการยกเว้นให้เฉพาะบางแอป และไฟล์ที่คุณบิลด์เองก็ไม่มีลายเซ็นเช่นกัน
จึงอาจถูกบล็อกด้วย วิธีเดียวที่เราทราบว่าจะรัน LINE CLI บนเครื่องนั้นได้คือปิด Smart App Control
ซึ่งจะทำให้ทุกแอปไม่ได้รับการป้องกันนี้อีก ถ้าคุณรับความเสี่ยงนี้ไม่ได้ ก็ไม่ควรติดตั้ง LINE CLI บนเครื่องนั้น
ดูรายละเอียดได้ที่[คำถามที่พบบ่อยเกี่ยวกับ Smart App Control ของ Microsoft](https://support.microsoft.com/th-th/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)

ตรวจสอบการติดตั้ง:

```sh
line version
```

<a id="quick-start-send-your-first-line-message"></a>

## เริ่มใช้งาน: ส่งข้อความ LINE ข้อความแรก

> [!IMPORTANT]
> LINE จะถือว่า LINE CLI เป็นอุปกรณ์ Android อีกเครื่อง เมื่อเข้าสู่ระบบผ่าน LINE CLI เซสชัน LINE อื่นที่ใช้อุปกรณ์ประเภทเดียวกันอาจสิ้นสุดลง
> ส่วน LINE บนโทรศัพท์ของคุณจะยังอยู่ในระบบ LINE CLI บันทึกบัญชีไว้หนึ่งบัญชีต่อผู้ใช้ระบบปฏิบัติการ
>
> **อัปเกรดจาก v0.8.0 หรือเวอร์ชันก่อนหน้า?** เซสชันที่บันทึกไว้จะยังใช้ได้จนกว่า LINE จะยุติบริการ LINE สำหรับ Chrome ในวันที่ 26 มกราคม ค.ศ. 2027
> ให้รัน `line logout` แล้วตามด้วย `line login` เพื่อเข้าสู่ระบบใหม่ก่อนวันดังกล่าว ดู[ประกาศของ LINE](https://help.line.me/line/smartphone?contentId=200001456) และ [issue #46](https://github.com/kongesque/line-cli/issues/46)

### 1. ลงชื่อเข้าใช้ด้วย LINE บนโทรศัพท์

```sh
line login
```

ใช้ตัวสแกนในแอป LINE บนโทรศัพท์สแกน QR code ที่แสดงในเทอร์มินัล แล้วอนุมัติการเข้าสู่ระบบ
ถ้ามี PIN แสดงขึ้นมา ให้กรอกบนโทรศัพท์ จากนั้นรอจนเห็นข้อความ **Session saved securely**
การเข้าสู่ระบบด้วย QR จะสำเร็จก็ต่อเมื่อ LINE ส่งคีย์ Letter Sealing กลับมา ถ้าไม่ได้คีย์ CLI จะไม่บันทึกเซสชัน

ถ้าบัญชี LINE ตั้งอีเมลและรหัสผ่านไว้ จะใช้วิธีนี้แทนก็ได้ รวมถึงตอนที่เข้าสู่ระบบด้วย QR ไม่สำเร็จ:

```sh
line login --email you@example.com
```

พิมพ์รหัสผ่านในช่องที่ไม่แสดงตัวอักษร แล้วยืนยันบนโทรศัพท์ถ้าระบบขอ CLI ไม่บันทึกรหัสผ่าน

<details>
<summary>เซิร์ฟเวอร์ Linux หรือ SSH: เข้าสู่ระบบโดยไม่ใช้ keyring ของเดสก์ท็อป</summary>

ต้องใช้บัญชี Unix ปกติและเทอร์มินัลแบบโต้ตอบ (ถ้าเชื่อมต่อจากระยะไกล ให้ใช้ `ssh -t user@host`)
ส่วนที่เก็บข้อมูลแบบ headless ต้องมี `/usr/bin/systemd-creds` จาก systemd 256–259
และ user credential broker ที่ทำงานอยู่

```sh
line login --headless
```

ถ้าจะใช้อีเมลและรหัสผ่าน ให้รัน `line login --headless --email you@example.com` แทน
และเลือกยอมรับ **Host key; no TPM** เมื่อระบบถาม ที่เก็บแบบนี้ไม่มี TPM ป้องกัน และไม่กันการคัดลอกดิสก์ทั้งลูก
การตั้งค่าครั้งแรกยังต้องทำในเทอร์มินัลแบบโต้ตอบและอนุมัติบนโทรศัพท์

รอจนเห็น **Session saved securely** แล้วรัน `line auth status --check`
จากนั้นใช้คำสั่งด้านล่างด้วยบัญชี Unix เดิมได้เลย ไม่ต้องใส่ `--headless`

</details>

### 2. ดูห้องแชทและส่งข้อความ

```sh
line whoami     # ตรวจสอบบัญชีที่ลงชื่อเข้าใช้
line chats      # แสดงรายการห้องแชท
line messages   # เลือกห้องแชทและอ่านข้อความล่าสุด
line send       # เลือกผู้รับและพิมพ์ข้อความ
```

ในเทอร์มินัลแบบโต้ตอบ CLI จะถามสิ่งที่ยังไม่ได้ระบุ กด Ctrl-C เพื่อยกเลิก
หรือจะระบุชื่อห้องแชทเองตามตัวอย่างด้านล่างก็ได้

เมื่อส่งสำเร็จจะแสดง `Sent to … · end-to-end encrypted` หรือ
`Sent to … · transport encrypted (no E2EE)`

<a id="line-messaging-commands"></a>

## คำสั่งสำหรับข้อความ LINE

| สิ่งที่ต้องการทำ | คำสั่ง |
| --- | --- |
| ค้นหาเพื่อน | `line contacts --search "Alice"` |
| อ่านข้อความล่าสุด | `line messages "Alice" --limit 20` |
| ส่งข้อความ | `line send "Alice" --text "Hello!"` |
| ส่งไฟล์ | `line send "Alice" --file ./report.pdf` |
| ดาวน์โหลดรูปภาพ วิดีโอ เสียง หรือไฟล์ | `line download` |
| ดูห้องแชทที่มีข้อความยังไม่อ่าน | `line chats --unread` |
| ทำเครื่องหมายว่าอ่านแล้ว | `line read "Alice"` |
| ยอมรับหรือปฏิเสธคำเชิญเข้ากลุ่ม | `line invites` |
| รับเหตุการณ์แบบเรียลไทม์ | `line watch` |
| ตรวจการตั้งค่า | `line doctor` |

แทน `Alice` ด้วยชื่อแชทแบบเต็มที่ไม่ซ้ำกับแชทอื่น (ไม่สนตัวพิมพ์เล็กใหญ่) หรือใช้ chat ID เต็มก็ได้
ในเทอร์มินัล ถ้าพิมพ์ชื่อบางส่วนหรือชื่อซ้ำ CLI จะแสดงรายการให้เลือก
ส่วนในสคริปต์ให้ใช้ ID เต็มจาก `line chats --search "Alice" --show-ids`
การอ่านข้อความไม่ได้ส่งสถานะอ่านแล้ว มีแค่ `line read` ที่ส่ง
ดูตัวเลือกของแต่ละคำสั่งด้วย `line help COMMAND`
ส่วนการตอบกลับ รีแอคชัน และการแบ่งหน้าประวัติอยู่ใน[เอกสาร](https://kongesque.github.io/line-cli/th/guides/)
ซึ่งมี[การเติมคำสั่งอัตโนมัติใน shell](https://kongesque.github.io/line-cli/th/reference/completion/) อยู่ด้วย

<a id="automate-line-with-json-and-shell-scripts"></a>

## ทำงานอัตโนมัติบน LINE ด้วย JSON และ shell script

ใส่ `--json` เพื่อให้ส่งข้อมูลแบบมีโครงสร้างออกทาง stdout ส่วนข้อความวินิจฉัยจะออกทาง stderr
`--json` และ `--stdin` จะไม่ถามอะไรแบบโต้ตอบ จึงต้องระบุอาร์กิวเมนต์ที่จำเป็นให้ครบ
ในสคริปต์ควรใช้ chat ID เต็ม เพราะชื่อแชทเปลี่ยนได้

```sh
line chats --search "Family" --json
line messages CHAT_ID --limit 20 --json
line send CHAT_ID --stdin --json < message.txt
line watch --json > events.ndjson
```

ดู `CHAT_ID` ได้จาก `line chats --json` ผลลัพธ์ของเหตุการณ์เป็น NDJSON โปรแกรมที่รับข้อมูลต่อควรตัดรายการซ้ำด้วย revision
ดูฟิลด์และรูปแบบข้อผิดพลาดได้ใน[ข้อมูลอ้างอิง JSON](docs/JSON.md)

คำสั่งที่เปลี่ยนแปลงข้อมูลฝั่งเซิร์ฟเวอร์จะลองส่งเพียงครั้งเดียว ถ้าส่งหรือทำรายการอื่นแล้วไม่ได้รับคำตอบกลับ
ให้เช็กผลใน LINE ก่อนสั่งซ้ำ หากต้องการให้สคริปต์หรือเอเจนต์อ่านได้อย่างเดียว ให้ใส่ `--read-only`
ไว้หน้าคำสั่ง หรือตั้ง `LINE_CLI_READ_ONLY=1`:

```sh
LINE_CLI_READ_ONLY=1 line messages CHAT_ID --json
```

โหมดอ่านอย่างเดียวจะปฏิเสธคำสั่งต่อไปนี้ก่อนติดต่อ LINE: การส่ง สถานะอ่านแล้ว รีแอคชัน การยกเลิกการส่ง
การตอบรับหรือปฏิเสธคำเชิญ การบล็อกหรือเลิกบล็อกผู้ติดต่อ การเข้าและออกจากระบบ การย้ายที่เก็บ และการติดตั้งอัปเดต
ดู[โหมดอ่านอย่างเดียว](https://kongesque.github.io/line-cli/th/guides/scripts/#โหมดอ่านอย่างเดียว)

## การเข้ารหัส Letter Sealing และความปลอดภัยของเซสชัน

ถ้าแชทและประเภทข้อความรองรับ LINE CLI จะใช้ Letter Sealing ซึ่งเป็นการเข้ารหัสจากต้นทางถึงปลายทาง (end-to-end) ของ LINE
และแม้แต่เซิร์ฟเวอร์ของ LINE ก็อ่านเนื้อหาข้อความไม่ได้
ส่วน HTTPS/TLS ปกป้องข้อความระหว่างรับส่ง แม้ในกรณีที่ LINE ระบุชัดเจนว่าไม่รองรับ Letter Sealing
ถ้าต้องการให้ส่งเฉพาะแบบเข้ารหัสจากต้นทางถึงปลายทางทุกครั้ง ให้ใส่ `--require-e2ee`

ดู[การส่งและการเข้ารหัส](https://kongesque.github.io/line-cli/th/guides/send/) และ
[ที่เก็บเซสชัน](https://kongesque.github.io/line-cli/th/guides/account/#ที่เก็บเซสชันและการออกจากระบบ)

## ข้อจำกัด

- Letter Sealing ใช้ได้หรือไม่ขึ้นอยู่กับแชทและประเภทข้อความ ถ้า LINE ระบุชัดเจนว่าไม่รองรับ
  ข้อความจะถูกปกป้องระหว่างรับส่งด้วย HTTPS/TLS แทน
  ดู[รายงานการเข้ารหัสของ LINE ปี 2025 (ภาษาอังกฤษ)](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)
- ประวัติได้สูงสุด 100 ข้อความต่อหน้า ใช้ `--page --json` กับ cursor เพื่ออ่านประวัติเก่าที่ยังเหลืออยู่
  แต่ไม่รับประกันว่าจะได้ครบทั้งหมด การอ่านไม่ส่งสถานะอ่านแล้ว (ใช้ `line read`) และข้อความเก่าที่เข้ารหัสบางข้อความอาจถอดรหัสไม่ได้
- ส่งไฟล์ได้ไม่เกิน 20 MiB และดาวน์โหลดสื่อได้ไม่เกิน 20 MiB เว้นแต่จะเพิ่มขีดจำกัดด้วย `--max-size` (สูงสุด 1 GiB) `--file` จะเก็บไบต์ต้นฉบับและส่งเป็นไฟล์ทั่วไป
  ส่วน `--image` จะแปลงภาพ JPEG หรือ PNG แบบภาพนิ่งเป็น JPEG แล้วส่งเป็นรูปที่แสดงในแชท
  ยังส่งวิดีโอหรือเสียงแบบสื่อโดยตรงและสติกเกอร์ไม่ได้ ส่วนการดาวน์โหลดจาก URL สื่อภายนอกมีกฎป้องกัน SSRF (ไปได้เฉพาะเครือข่ายสาธารณะ) จำกัดขนาดไฟล์ และไม่ส่งข้อมูลรับรองของ LINE ออกไป
- LINE CLI ใช้โปรโตคอลไคลเอนต์ที่ไม่เป็นทางการของ LINE (LEGY หรือ LINE สำหรับ Chrome จนถึงวันที่ 26 มกราคม ค.ศ. 2027)
  ถ้าฝั่งเซิร์ฟเวอร์เปลี่ยน
  อาจกระทบความเข้ากันได้ และบางส่วนของการทำงานยังต้องทดสอบกับระบบจริงเพิ่ม

## อัปเดต LINE CLI

ก่อนอัปเกรด ให้หยุดคำสั่งและ watcher ที่กำลังรันอยู่ก่อน
เพราะไม่รองรับการรันเวอร์ชันเก่าและใหม่พร้อมกัน

```sh
line update --check   # ตรวจสอบรีลีสล่าสุดโดยไม่ติดตั้ง
line update           # อัปเดตเมื่อรองรับ หรือแสดงวิธีอัปเกรด
```

ถ้าติดตั้งด้วย Homebrew ให้ใช้ `brew upgrade line-cli` ส่วนวิธีติดตั้งแบบอื่นดูที่
[คู่มือการอัปเดต](https://kongesque.github.io/line-cli/th/guides/update/)

## เอกสารและความช่วยเหลือ

อ่าน[เอกสาร](https://kongesque.github.io/line-cli/th/) หรือดู[ดัชนีเอกสาร](docs/README.md) (เอกสารอ้างอิงเป็นภาษาอังกฤษ) ได้
ถ้าเจอบั๊กหรืออยากขอฟีเจอร์ ให้แจ้งที่ [GitHub Issues](https://github.com/kongesque/line-cli/issues)
พร้อมแนบผลของ `line doctor` (ไม่มีโทเค็น คีย์ ID ชื่อ หรือข้อความ) คำสั่งที่รัน และข้อความผิดพลาดที่ลบข้อมูลอ่อนไหวออกแล้ว
อย่าแนบรหัสผ่าน โทเค็น ค่าสำหรับเข้าสู่ระบบด้วย QR หรือข้อความส่วนตัว

<a id="build-and-contribute"></a>

## บิลด์และร่วมพัฒนา

การบิลด์จากซอร์สโค้ดต้องใช้ **Go 1.27.5** และบน macOS ต้องมี Xcode Command Line Tools กับ CGO ด้วย
วิธีตั้งค่าและตรวจสอบดูได้ใน[คู่มือบิลด์จากซอร์สโค้ด](https://kongesque.github.io/line-cli/th/reference/build/) และ
[คู่มือร่วมพัฒนา](CONTRIBUTING.md) (ภาษาอังกฤษ)

## สัญญาอนุญาตและที่มา

LINE CLI ไม่เกี่ยวข้องและไม่ได้รับการรับรองจาก LINE โปรเจกต์นี้พัฒนาต่อจาก
[beeper/line](https://github.com/beeper/line) โดยโค้ดโปรโตคอลและการเข้ารหัสส่วนที่ใช้ร่วมกัน
ยังคงประกาศลิขสิทธิ์และที่มาของโปรเจกต์ต้นทางไว้ ส่วน Matrix connector และชุดระบบ
สำหรับ deploy Beeper ไม่ได้รวมอยู่ในโปรเจกต์นี้

เผยแพร่ภายใต้ [สัญญาอนุญาต MIT](LICENSE)
