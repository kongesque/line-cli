// Runs the site's search on the real docs. TestSearchQueries passes the path of
// search.js and the folder that holds the generated index.
import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const [script, dir] = process.argv.slice(2);
await import(pathToFileURL(script));
const engine = (lang) => lineSearch.create(JSON.parse(readFileSync(`${dir}/${lang}.json`)), lang);

// [query, URL prefix the first result must have, or null for no results]
const cases = {
  en: [
    ["logging in", "start/sign-in/"],
    ["logged in", "start/sign-in/"],
    ["how do I sign in", "start/sign-in/"],
    ["running", "guides/linux-servers/#run-a-watcher-service"],
    ["watcher service", "guides/linux-servers/#run-a-watcher-service"],
    ["send picture", "guides/send/#native-images"],
    ["send image", "guides/send/#native-images"],
    ["line send", "reference/commands/send/"],
    ["LINE SEND", "reference/commands/send/"],
    ["mark as read", "guides/mark-read/"],
    ["install windows", "start/install/#windows"],
    ["encryption", "guides/send/#encryption"],
    ["require-e2ee", "reference/commands/send/#delivery"],
    ["--qr-url", "start/login-options/"],
    ["v0.9.1", "changelog/#091"],
    ["exit codes", "guides/linux-servers/#storage-exit-codes"],
    ["exit code 69", "guides/linux-servers/#storage-exit-codes"],
    ["reply", "reference/commands/send/#target"],
    ["replies", "reference/commands/send/#target"],
    ["--image", "guides/send/#native-images"],
    ["\u2014json", "reference/json/"],
    ["--transport=chrome", "start/login-options/"],
    ["--timeout=45s", "start/timeouts/"],
    ["all commands", "reference/commands/"],
    ["command reference", "reference/commands/"],
    ["message commands", "reference/commands/#message-commands"],
    // Every word counts, so these must not fall back to pages about the rest.
    ["line send --text --schedule", null],
    ["send voice message", null],
    ["send image foobar", null],
    ["line foobar", null],
    ["foobar", null],
    ["asdfqwer", null],
    ["send foobar", null],
    ["--", null],
    ["(", null],
    [" ", null],
  ],
  ja: [
    ["送信を取り消す", "ja/guides/download/"],
    ["line send", "reference/commands/send/"],
    ["ログイン", "ja/start/sign-in/"],
    ["ログインできない", "ja/start/sign-in/"],
    ["install", "ja/start/install/"],
    ["メッセージの送信", "ja/start/sign-in/#最初のメッセージを送る"],
    ["既読をつける", "ja/guides/mark-read/"],
    ["コマンド一覧", "reference/commands/"],
    ["画像を送る", "ja/guides/send/#"],
    ["既読にする", "ja/guides/mark-read/"],
    ["暗号化", "ja/guides/send/#"],
  ],
  th: [
    ["เข้าสู่ระบบ", "th/start/sign-in/"],
    ["line send", "reference/commands/send/"],
    ["วิธีส่งรูปภาพ", "th/guides/send/#"],
    ["การกล่าวถึง", "th/guides/members/"],
    ["ล็อกเอาต์", "th/guides/account/"],
    ["รายการคำสั่ง", "reference/commands/"],
    ["ยกเลิกข้อความ", "th/guides/download/"],
  ],
  "zh-tw": [
    ["如何登入", "zh-tw/start/sign-in/"],
    ["line send", "reference/commands/send/"],
    ["傳送圖片", "zh-tw/guides/send/#"],
    ["傳檔案", "zh-tw/guides/send/"],
    ["傳訊息", "zh-tw/start/sign-in/#傳送第一則訊息"],
    ["設為已讀", "zh-tw/guides/mark-read/"],
    ["標記為已讀", "zh-tw/guides/mark-read/"],
    ["怎麼下載檔案", "zh-tw/guides/download/"],
  ],
};

let failed = 0;
const check = (ok, message) => { if (!ok) { failed++; console.log(message); } };
const plain = (parts) => parts.map((p) => p.t).join("");

for (const [lang, list] of Object.entries(cases)) {
  const search = engine(lang);
  for (const [query, want] of list) {
    const urls = search(query).map((r) => r.url);
    const ok = want === null ? !urls.length : urls.length > 0 && urls[0].startsWith(want);
    check(ok, `${lang} ${JSON.stringify(query)}: want ${want}, got ${urls.slice(0, 3).join(", ") || "nothing"}`);
  }
}

const search = engine("en");
// An option is quoted with its own description, not with its neighbours'.
const option = search("--qr-url").find((r) => r.url.startsWith("reference/commands/login/"));
check(option && plain(option.excerpt.code) === "--qr-url" && /^Show the sensitive one-time URL/.test(plain(option.excerpt.text)),
  `--qr-url excerpt: ${JSON.stringify(option)}`);
check(option && option.excerpt.code.some((p) => p.m), "--qr-url isn't highlighted");
// The quoted row is the one with the code, not another that mentions exit codes.
const exit = search("exit code 69")[0];
check(exit && plain(exit.excerpt.text).startsWith("69 "), `exit code excerpt: ${JSON.stringify(exit)}`);
// An option finds pages with that option only.
for (const r of search("--image")) {
  check(!/^(guides\/download|start\/login)/.test(r.url), `--image: unrelated ${r.url}`);
}
// The Japanese and Chinese guides are on the first screen for their main task.
for (const [lang, query, url] of [["ja", "メッセージの送信", "ja/guides/send/"], ["zh-tw", "傳訊息", "zh-tw/guides/send/"]]) {
  check(engine(lang)(query).slice(0, 3).some((r) => r.url.startsWith(url)), `${lang} ${query}: ${url} isn't in the top three`);
}
// Pasted text must not throw or take long.
for (const text of ["a".repeat(65000), "a-".repeat(16000), "a-".repeat(99), "ログ".repeat(9000), "-".repeat(5000), "ก".repeat(150), "x ".repeat(100)]) {
  const start = performance.now();
  check(search(text).length === 0 || text.startsWith("x "), `pasted ${text.slice(0, 6)}… has results`);
  check(performance.now() - start < 500, `pasted ${text.slice(0, 6)}… is slow`);
}
// A page may appear twice at most, and a command page once.
for (const query of ["message", "send", "--json"]) {
  const counts = {};
  for (const r of search(query)) {
    const page = r.url.split("#")[0];
    counts[page] = (counts[page] || 0) + 1;
    check(counts[page] <= (page.startsWith("reference/commands/") ? 1 : 2), `${query}: ${page} repeats`);
  }
}
// Translated sites mark pages that exist only in English.
check(engine("ja")("line send")[0].english === true, "ja: line send isn't marked as English");

process.exit(failed ? 1 : 0);
