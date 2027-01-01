# LINE CLI: ไคลเอนต์บรรทัดคำสั่งสำหรับบัญชี LINE ส่วนตัว

[English](../../README.md) | [繁體中文（台灣）](README.zh-TW.md) | [日本語](README.ja.md) | ภาษาไทย

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](../../LICENSE)

**LINE CLI** เป็น CLI ที่เขียนด้วย Go (ไม่เป็นทางการ) สำหรับใช้บัญชี LINE ส่วนตัว อ่านแชท ส่งข้อความและไฟล์ ดาวน์โหลดไฟล์แนบ และรับเหตุการณ์แบบเรียลไทม์ได้จากเทอร์มินัลหรือสคริปต์
รองรับ **macOS, Linux และ Windows** ไม่ต้องมีบัญชีบอตหรือ LINE Messaging API
[อ่านเอกสาร](https://kongesque.github.io/line-cli/th/)

![LINE CLI: ส่งข้อความ LINE ส่วนตัว แชร์ไฟล์ และทำงานอัตโนมัติผ่านเทอร์มินัล](../assets/banner.png)

<a id="install-line-cli"></a>

## ติดตั้ง LINE CLI

**macOS ด้วย Homebrew**

```sh
brew install kongesque/tap/line-cli
```

**macOS หรือ Linux ด้วยตัวติดตั้ง**

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

บน Linux เดสก์ท็อป `line` จะเก็บคีย์ไว้ใน keyring ของเดสก์ท็อป ถ้าใช้ Debian หรือ Ubuntu
ให้รัน `sudo apt install libsecret-tools gnome-keyring` ก่อนเข้าสู่ระบบ

**Windows ใน PowerShell**

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

เปิดเทอร์มินัลใหม่แล้วรัน `line version` เพื่อตรวจสอบการติดตั้ง ไบนารีของรีลีสยังไม่มีลายเซ็นดิจิทัล
ถ้า Windows ขึ้นข้อความ "An Application Control policy has blocked this file"
ให้อ่าน[เรื่อง Smart App Control](https://kongesque.github.io/line-cli/th/start/install/#windows)
ก่อนเปลี่ยนการตั้งค่าความปลอดภัยใด ๆ การปิด Smart App Control จะทำให้ทุกแอปไม่ได้รับการป้องกันนี้อีก
ส่วนการดาวน์โหลดเอง การเลือกโฟลเดอร์ติดตั้ง และการถอนการติดตั้ง ดูได้ใน[คู่มือติดตั้ง](https://kongesque.github.io/line-cli/th/start/install/)

<a id="quick-start-send-your-first-line-message"></a>

## เริ่มใช้งาน: ส่งข้อความ LINE ข้อความแรก

> [!IMPORTANT]
> LINE จะถือว่า LINE CLI เป็นอุปกรณ์ Android อีกเครื่อง เมื่อเข้าสู่ระบบผ่าน LINE CLI เซสชัน LINE บนอุปกรณ์อื่นที่เป็นประเภทเดียวกันอาจถูกออกจากระบบ
> ส่วน LINE บนโทรศัพท์ของคุณจะยังอยู่ในระบบ
>
> **อัปเกรดจาก v0.8.0 หรือเวอร์ชันก่อนหน้า?** เซสชันที่บันทึกไว้จะใช้ไม่ได้เมื่อ LINE ยุติบริการ LINE สำหรับ Chrome ในวันที่ 26 มกราคม ค.ศ. 2027
> ให้รัน `line logout` แล้วตามด้วย `line login` เพื่อเข้าสู่ระบบใหม่ก่อนวันดังกล่าว ดู[ประกาศของ LINE](https://help.line.me/line/smartphone?contentId=200001456)

เข้าสู่ระบบ:

```sh
line login
```

ใช้ LINE บนโทรศัพท์สแกน QR code แล้วอนุมัติการเข้าสู่ระบบ ถ้าระบบขอ PIN ให้กรอก
จากนั้นรอจนเห็นข้อความ **Session saved securely**

- **เข้าสู่ระบบด้วย QR ไม่สำเร็จ?** ใช้[อีเมลและรหัสผ่าน](https://kongesque.github.io/line-cli/th/start/login-options/)
  ด้วยคำสั่ง `line login --email you@example.com` CLI ไม่บันทึกรหัสผ่าน
- **ใช้บนเซิร์ฟเวอร์หรือผ่าน SSH?** ดู[การเข้าสู่ระบบแบบ headless](https://kongesque.github.io/line-cli/th/guides/linux-servers/)

ถ้า LINE รองรับในแชทนั้น ข้อความจะใช้ Letter Sealing ซึ่งเป็นการเข้ารหัสจากต้นทางถึงปลายทาง (end-to-end) ของ LINE
ถ้า LINE ระบุว่าไม่รองรับ ข้อความจะถูกส่งผ่าน HTTPS/TLS และ **LINE อ่านเนื้อหาได้**
ใส่ `--require-e2ee` ถ้าต้องการบล็อกการส่งแบบนี้

จากนั้นลองดูห้องแชทและส่งข้อความ:

```sh
line whoami     # ตรวจสอบบัญชีที่เข้าสู่ระบบอยู่
line chats      # แสดงรายการห้องแชท
line messages   # เลือกห้องแชทและอ่านข้อความล่าสุด
line send       # เลือกผู้รับและพิมพ์ข้อความ
```

คำสั่งจะถามสิ่งที่ยังไม่ได้ระบุ กด Ctrl-C เพื่อยกเลิก ถ้ามีปัญหาให้รัน `line doctor`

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

การอ่านข้อความไม่ส่งสถานะอ่านแล้ว มีแค่ `line read` ที่ส่ง ดูตัวเลือกของแต่ละคำสั่งด้วย `line help COMMAND`
ส่วนการตอบกลับ รีแอคชัน ประวัติข้อความเก่า และเรื่องอื่น ๆ ดูได้ใน[คู่มือการใช้งาน](https://kongesque.github.io/line-cli/th/guides/)

<a id="automate-line-with-json-and-shell-scripts"></a>

## ทำงานอัตโนมัติบน LINE ด้วย JSON และ shell script

ใส่ `--json` เพื่อรับผลลัพธ์แบบมีโครงสร้าง ตัวเลือกนี้จะไม่ถามอะไรแบบโต้ตอบ จึงต้องระบุอาร์กิวเมนต์ให้ครบ
และควรใช้ chat ID เพราะชื่อแชทเปลี่ยนได้:

```sh
line chats --search "Family" --json
line --read-only messages CHAT_ID --json
```

`--read-only` จะบล็อกการส่งและการเปลี่ยนแปลงอื่น ๆ เหมาะกับการให้เอเจนต์ใช้ คำสั่งส่งจะไม่ถูกลองซ้ำอัตโนมัติ
ถ้าส่งแล้วไม่ทราบผลแน่ชัด ให้เช็กใน LINE ก่อนส่งซ้ำ ดู[การใช้ในสคริปต์](https://kongesque.github.io/line-cli/th/guides/scripts/)
และ[ข้อมูลอ้างอิง JSON](../JSON.md)

## การเข้ารหัสและข้อจำกัด

- **การเข้ารหัส:** ผลการส่งจะบอกว่าใช้ Letter Sealing หรือไม่ ถ้าคีย์ขาดหายหรือเครือข่ายมีปัญหา
  CLI จะหยุดการส่งแทนที่จะลดระดับการเข้ารหัส ดู[การส่งและการเข้ารหัส](https://kongesque.github.io/line-cli/th/guides/send/)
- **เซสชัน:** บันทึกบัญชี LINE ได้หนึ่งบัญชีต่อผู้ใช้ระบบปฏิบัติการ
  โดย[เก็บไว้](https://kongesque.github.io/line-cli/th/guides/account/#ที่เก็บเซสชันและการออกจากระบบ)ในที่เก็บข้อมูลรับรองของระบบหรือในไฟล์ที่เข้ารหัส
  และ `line logout` จะเพิกถอนเซสชัน
- **ความเข้ากันได้:** LINE CLI ใช้โปรโตคอลไคลเอนต์ที่ไม่เป็นทางการของ LINE การเปลี่ยนแปลงจากฝั่ง LINE จึงอาจทำให้ใช้งานไม่ได้
- **สิ่งที่ยังไม่รองรับ:** ไม่รับประกันว่าจะได้ประวัติครบทั้งหมด ส่งไฟล์ได้ไม่เกิน 20 MiB และยังส่งสติกเกอร์
  หรือส่งเสียงและวิดีโอแบบ native ไม่ได้ ดู[ข้อจำกัดทั้งหมด](https://kongesque.github.io/line-cli/th/reference/limitations/)

## อัปเดต ความช่วยเหลือ และการร่วมพัฒนา

- **อัปเดต:** หยุดคำสั่ง `line` และ watcher ที่กำลังรันอยู่ก่อน แล้วรัน `line update`
  หรือ `brew upgrade line-cli` ถ้าติดตั้งด้วย Homebrew ดู[บันทึกการเปลี่ยนแปลง](../../CHANGELOG.md)
- **แจ้งบั๊ก:** [เปิด issue](https://github.com/kongesque/line-cli/issues) พร้อมแนบผลของ `line doctor`
  อย่าแนบรหัสผ่าน โทเค็น QR code หรือข้อความส่วนตัว ส่วนปัญหาด้านความปลอดภัยให้[แจ้งเป็นการส่วนตัว](../../SECURITY.md)
- **ร่วมพัฒนา:** ดู[คู่มือร่วมพัฒนา](../../CONTRIBUTING.md) (ภาษาอังกฤษ)
  และ[การบิลด์จากซอร์สโค้ด](https://kongesque.github.io/line-cli/th/reference/build/)

## สัญญาอนุญาตและที่มา

LINE CLI ไม่มีส่วนเกี่ยวข้องกับ LINE และไม่ได้รับการรับรองจาก LINE โปรเจกต์นี้พัฒนาต่อจาก
[beeper/line](https://github.com/beeper/line) โดยโค้ดโปรโตคอลและการเข้ารหัสส่วนที่ใช้ร่วมกัน
ยังคงประกาศลิขสิทธิ์และที่มาของโปรเจกต์ต้นทางไว้

เผยแพร่ภายใต้ [สัญญาอนุญาต MIT](../../LICENSE)
