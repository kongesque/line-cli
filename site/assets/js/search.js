// Search over the section index that cmd/docsync writes to assets/search.
// This file has no DOM access, so testdata/search.test.mjs can run it in Node.
//
// A result must contain every word of the query, as written or in another form
// ("running" finds "run"). Sections are ranked, not pages, so a result opens
// where the match is and quotes the paragraph, table row, or command that has it.
(function (global) {
  "use strict";

  // A longer query is pasted text rather than a search.
  var MAX_QUERY = 200;
  var MAX_WORD = 60;

  // The same thing under other names, in every docs language. Each one is taken
  // out of the query before the next is tried, so phrases come before the words
  // in them.
  var CONCEPTS = [
    // sign in, sign out
    /\b(?:log(?:s|ged|ging)?|sign(?:s|ed|ing)?)[\s-]?in\b|ログイン|サインイン|เข้าสู่ระบบ|ลงชื่อเข้าใช้|ล็อกอิน|登入|登錄|登录/,
    /\b(?:log(?:s|ged|ging)?|sign(?:s|ed|ing)?)[\s-]?(?:out|off)\b|ログアウト|サインアウト|ออกจากระบบ|ล็อกเอา[ทต]์|登出/,
    // unsend
    /\bunsen(?:d|ds|t|ding)\b|\bdelet(?:e|ing) (?:a |my )?messages?\b|送信を?取り?消[しすせさ]?|(?:メッセージを?)?削除|ยกเลิก(?:การส่ง|ข้อความ)|ลบข้อความ|收回|撤回|刪除訊息/,
    // unread, mark as read
    /\bunread\b|未読|ยังไม่(?:ได้)?อ่าน|未讀/,
    /\bmark(?:s|ed|ing)? (?:\w+ )?(?:as )?read\b|既読|(?:ทำเครื่องหมายว่า)?อ่านแล้ว|(?:標記?為|標成|設為|設成)?已讀/,
    // image, install, download, send
    /\b(?:image|picture|photo|pic)s?\b|画像|写真|รูปภาพ|รูป(?!แบบ)|圖片|照片|相片|圖像/,
    /\binstall(?:s|ed|er|ers|ing|ation)?\b|(?<!アン)インストール|(?<!ถอนการ)ติดตั้ง|(?<!解除)(?:安裝|安装)/,
    /\bdownload(?:s|ed|ing|er)?\b|ダウンロード|ดาวน์โหลด|下載|下载/,
    /\b(?:send(?:s|ing|er)?|sent)\b|送信|送[るりっれ]|ส่ง(?!ออก)|傳送|發送|发送|傳(?=訊|檔|圖|照|相|影|給)|寄(?:送|出)/,
    // reply, mention, update, encryption
    /\brepl(?:y|ies|ied|ying)\b|返信|ตอบกลับ|回覆|回复/,
    /\bmention(?:s|ed|ing)?\b|メンション|(?:การ)?กล่าวถึง|เมนชัน|提及/,
    /\b(?:updat|upgrad)(?:e|es|ed|er|ing)\b|アップデート|アップグレード|อั[ปพ]เดต|อัปเกรด|更新|升級/,
    /\bencrypt(?:s|ed|ion|ing)?\b|暗号化|เข้ารหัส|加密/,
    // message, file, group, contact, command
    /\bmessages?\b|メッセージ|ข้อความ|訊息/,
    /\bfiles?\b|ファイル|ไฟล์|檔案/,
    /\bgroups?\b|グループ|กลุ่ม|群組/,
    /\b(?:friend|contact)s?\b|友だち|友達|連絡先|เพื่อน|รายชื่อติดต่อ|好友|聯絡人/,
    /\bcommands?\b|コマンド|คำสั่ง|指令(?!稿)|命令/
  ];

  // Words that say nothing about the subject. LINE and CLI are on every page.
  var STOP = {};
  ("a an all the to of for in on at by with my me i you your we is are am be do does did how what when where why which " +
   "can can't cannot could should would will it its this that there and or if from into about not don't doesn't isn't please line cli " +
   "を に の は が で と へ も や か から まで には では への での とは する した して し た て だ です ます ない でき できる できない " +
   "つける つけ 付ける なる 方 どう どうやって 方法 仕方 やり方 たい ください こと 一覧 すべて 全て " +
   "วิธี การ ที่ ใน ของ และ หรือ จะ ได้ ให้ กับ ไป มา อย่างไร ยังไง ไม่ ครับ ค่ะ ความ ฉัน ทำ เป็น ด้วย ทั้งหมด รายการ " +
   "如何 怎麼 怎么 怎樣 的 了 在 我 要 是 和 與 或 嗎 把 為 請 可以 什麼 所有 全部 列表").split(" ").forEach(function (w) { STOP[w] = true; });

  // fold makes text comparable without changing its length, so match positions
  // also hold in the original.
  function fold(s) {
    var low = s.toLowerCase();
    if (low.length !== s.length) low = s.replace(/[A-Z]/g, function (c) { return c.toLowerCase(); });
    return low.replace(/[\uff01-\uff5e]/g, function (c) { return String.fromCharCode(c.charCodeAt(0) - 0xfee0); })
      .replace(/\u3000/g, " ").replace(/[\u2018\u2019]/g, "'").replace(/[\u201c\u201d]/g, '"');
  }

  function escape(s) { return s.replace(/[.*+?^${}()|[\]\\\/]/g, "\\$&"); }

  // A term matches strongly (the word, in any form) or weakly (a longer word
  // that starts with it, because the reader may still be typing).
  function term(strong, weak) {
    return { strong: new RegExp(strong, "g"), weak: weak ? new RegExp(weak, "g") : null };
  }

  function stem(w) {
    var keep = function (s, min) { return s.length >= min ? s : null; };
    var m;
    if (/(?:ss|us|is)$/.test(w)) return w;
    if ((m = /^(.+)(?:ies|ied)$/.exec(w)) && keep(m[1], 3)) return m[1];
    if ((m = /^(.+[^s])s$/.exec(w)) && keep(m[1], 3)) w = m[1];
    if ((m = /^(.+?)(?:ation|ion)$/.exec(w)) && keep(m[1], 4)) return m[1];
    if ((m = /^(.+)(?:ing|ed|er)$/.exec(w)) && keep(m[1], 3)) {
      return m[1].replace(/([^aeiouylsz])\1$/, "$1"); // "running", not "installing"
    }
    if ((m = /^(.+)[ey]$/.exec(w)) && keep(m[1], 4)) return m[1];
    return w;
  }

  function wordTerm(w) {
    if (!/[a-z]/.test(w)) return term("(?<![a-z0-9.])" + w + "(?![a-z0-9])", w.length > 1 ? "(?<![a-z0-9.])" + w : null);
    var base = stem(w);
    var last = base.charAt(base.length - 1);
    var forms = "\\b" + base + "(?:" + last + "?(?:ing|ed|er|ers))?(?:e|s|es|d|r|rs|y|ies|ied|ion|ions|ation|ations|able|ment)?\\b";
    return term(forms, w.length > 1 ? "\\b" + w + "[a-z0-9]*" : null);
  }

  // Options, versions, file names, and other words with punctuation match as
  // written, except that a hyphen between words may be a space.
  function literalTerm(w) {
    var m = /^v?(\d+(?:\.\d+)+)$/.exec(w);
    if (m) return term("(?<![\\d.])v?" + escape(m[1]) + "(?!\\d)");
    var body = /^-/.test(w) ? escape(w) : escape(w).replace(/([a-z0-9])-(?=[a-z0-9])/g, "$1[-\\s]?");
    var start = "(?<![a-z0-9" + (/^-/.test(w) ? "-" : "") + "])";
    return term(start + body + "(?![a-z0-9-])", start + body);
  }

  // words splits a run of Japanese, Thai, or Chinese text, which has no spaces,
  // and leaves out the words that only join others.
  function words(run, lang) {
    var parts = typeof Intl === "undefined" || !Intl.Segmenter ? [run]
      : Array.from(new Intl.Segmenter(lang, { granularity: "word" }).segment(run), function (x) { return x.segment; });
    while (parts.length && STOP[parts[0]]) parts.shift();
    while (parts.length && STOP[parts[parts.length - 1]]) parts.pop();
    var out = [];
    var open = false; // the last word can take a fragment
    var short = false; // the last word is itself a fragment
    parts.forEach(function (s) {
      if (STOP[s]) { open = false; return; }
      // The splitter leaves pieces of names and rare words that mean nothing alone.
      var fragment = s.length === 1 || /^[\u0e00-\u0e7f]{1,2}$/.test(s);
      if (open && (fragment || short)) out[out.length - 1] += s;
      else out.push(s);
      short = fragment && !(open && !short);
      open = true;
    });
    return { whole: parts.join(""), list: out };
  }

  // A run that a heading contains is one term. Otherwise each word is.
  function runTerms(run, lang, docs) {
    var w = words(run, lang);
    if (!w.list.length) return [];
    if (docs.inHeading(w.whole)) return [term(escape(w.whole))];
    return w.list.map(function (word) {
      var root = /[\u4e00-\u9fff]/.test(word) ? word.replace(/[\u3041-\u309f]+$/, "") : word; // drop a verb's ending
      return term(escape(root || word));
    });
  }

  function parse(query, lang, docs) {
    var q = fold(query).replace(/\s+/g, " ").trim();
    if (q.length > MAX_QUERY) return { text: "", terms: [] };
    var terms = [];
    var stopped = [];
    var literal = function (w) {
      var t = literalTerm(w);
      if (docs.matches(t.strong)) t.weak = null;
      return t;
    };
    // Options come first: --image is the option, not the word "image". Phones
    // turn "--" into a dash. A value after "=" is the reader's own unless the
    // docs mention it.
    var rest = q.replace(/(^|\s)[\u2013\u2014](?=[a-z])/g, "$1--")
      .replace(/(^|\s)(--?[a-z][a-z0-9-]*)(?:=(\S*))?(?=\s|$)/g, function (_, space, option, value) {
        if (option.length > MAX_WORD) option = option.slice(0, MAX_WORD);
        terms.push(literal(option));
        return value && docs.inText(value) ? " " + value + " " : " ";
      });
    CONCEPTS.forEach(function (re) {
      var hit = false;
      rest = rest.replace(new RegExp(re.source, "g"), function () { hit = true; return " "; });
      if (hit) terms.push(term(re.source));
    });
    rest.split(" ").forEach(function (chunk) {
      (chunk.match(/[\x21-\x7e]+|[^\x00-\x7f]+/g) || []).forEach(function (part) {
        if (!/^[\x21-\x7e]/.test(part)) {
          (part.match(/[\p{L}\p{M}\p{N}ー]+/gu) || []).forEach(function (run) {
            terms = terms.concat(runTerms(run, lang, docs));
          });
          return;
        }
        var w = part.replace(/^[^a-z0-9@-]+|[^a-z0-9]+$/g, "").replace(/^-+(?![a-z0-9-])/, "").slice(0, MAX_WORD);
        if (!w) return;
        (STOP[w] ? stopped : terms).push(/^[a-z0-9]+$/.test(w) ? wordTerm(w) : literal(w));
      });
    });
    return { text: q, terms: terms.length ? terms : stopped };
  }

  function count(re, s) {
    if (!re) return 0;
    re.lastIndex = 0;
    var n = 0;
    while (re.exec(s) && n < 20) n++;
    return n;
  }

  function strength(t, s) {
    return count(t.strong, s) ? 1 : count(t.weak, s) ? 0.3 : 0;
  }

  // ranges returns the matched [start, end) spans of s, merged.
  function ranges(terms, s) {
    var spans = [];
    terms.forEach(function (t) {
      var re = count(t.strong, s) ? t.strong : t.weak;
      if (!re) return;
      re.lastIndex = 0;
      for (var m; (m = re.exec(s));) {
        if (!m[0]) { re.lastIndex++; continue; }
        spans.push([m.index, m.index + m[0].length]);
      }
    });
    spans.sort(function (a, b) { return a[0] - b[0]; });
    return spans.reduce(function (out, r) {
      var prev = out[out.length - 1];
      if (prev && r[0] <= prev[1]) prev[1] = Math.max(prev[1], r[1]);
      else out.push(r);
      return out;
    }, []);
  }

  // clip cuts text to about max characters around its matches and returns
  // [{ t: text, m: matched }].
  function clip(text, terms, max) {
    var spans = ranges(terms, fold(text));
    var from = 0;
    var to = text.length;
    if (to > max) {
      if (spans.length && spans[0][1] > max * 0.7) from = Math.max(0, spans[0][0] - Math.round(max * 0.3));
      to = Math.min(text.length, from + max);
      var space;
      if (from > 0 && (space = text.slice(from, spans[0][0]).search(/[\s、。]/)) !== -1) from += space + 1;
      if (to < text.length && (space = text.slice(to - 20, to).search(/\s\S*$/)) !== -1) to = to - 20 + space;
    }
    var out = [];
    var push = function (t, m) { if (t) out.push({ t: t, m: m }); };
    var at = from;
    if (from > 0) push("… ", false);
    spans.forEach(function (r) {
      if (r[1] <= from || r[0] >= to) return;
      push(text.slice(at, r[0]), false);
      push(text.slice(Math.max(r[0], at), Math.min(r[1], to)), true);
      at = Math.min(r[1], to);
    });
    push(text.slice(at, to), false);
    if (to < text.length) push(" …", false);
    return out;
  }

  function create(index, lang) {
    var wide = /^(?:ja|zh)/.test(lang); // full-width text needs half the characters
    var pages = index.map(function (p) {
      return {
        page: p,
        title: fold(p.t),
        group: fold(p.g),
        sections: p.s.map(function (s) {
          return {
            heading: fold(s.h || p.t), top: !s.h, id: s.i || "", name: s.h || "", blocks: s.b || [],
            folded: (s.b || []).map(function (b) { return fold((b.c || "") + "\n" + (b.x || "")); })
          };
        })
      };
    });
    pages.forEach(function (p) {
      p.sections.forEach(function (s) { s.body = s.folded.join("\n"); });
      p.all = p.title + "\n" + p.group + "\n" + p.sections.map(function (s) { return s.heading + "\n" + s.body; }).join("\n");
    });
    var docs = {
      matches: function (re) { return pages.some(function (p) { return count(re, p.all); }); },
      inText: function (s) { return pages.some(function (p) { return p.all.indexOf(s) !== -1; }); },
      inHeading: function (s) {
        return pages.some(function (p) { return p.sections.some(function (x) { return x.heading.indexOf(s) !== -1; }); });
      }
    };

    function score(p, s, q, weights) {
      var terms = q.terms;
      var total = 0;
      var covered = 0;
      var inHeading = 0;
      terms.forEach(function (t, i) {
        var h = strength(t, s.heading);
        var title = (s.top ? 0 : strength(t, p.title)) || 0.5 * strength(t, p.group);
        var tf = count(t.strong, s.body) || 0.4 * count(t.weak, s.body);
        var body = 3 * tf / (tf + 0.6 + s.body.length / 900);
        if (h || title || tf) covered++;
        if (h) inHeading++;
        total += weights[i] * (6 * h + 2 * title + body);
      });
      if (!covered) return null;
      if (inHeading) {
        // A heading about just this beats one that mentions it.
        var marked = ranges(terms, s.heading).reduce(function (n, r) { return n + r[1] - r[0]; }, 0);
        var share = marked / s.heading.length;
        total += (8 * share * share + (share === 1 ? 6 : 0)) * (inHeading / terms.length);
      }
      if (terms.length > 1) {
        if (s.folded.some(function (b) { return terms.every(function (t) { return strength(t, b); }); })) total += 4;
        if (s.heading.indexOf(q.text) !== -1) total += 6;
        else if (s.body.indexOf(q.text) !== -1) total += 3;
      }
      var coverage = covered / terms.length;
      total *= coverage * coverage;
      if (p.page.k === "changelog") total *= 0.3;
      if (p.page.k === "command") total *= 0.85;
      if (p.page.e) total *= 0.5;
      if (s.top) {
        if (p.title === q.text) total += 40;
        else if (p.title === "line " + q.text) total += p.page.e ? 2 : 6;
      }
      return { score: total, coverage: coverage };
    }

    // The excerpt is the block that matches most. A word already in the heading
    // says little about a block; a rare one, such as an exit code, says a lot.
    function excerpt(s, terms, weights) {
      var best = -1;
      var bestScore = 0;
      s.folded.forEach(function (b, i) {
        var n = 0;
        terms.forEach(function (t, k) { n += strength(t, b) * weights[k] * (strength(t, s.heading) ? 0.4 : 1); });
        if (!s.blocks[i].x) n *= 0.7;
        if (n > bestScore) { bestScore = n; best = i; }
      });
      if (best < 0) best = s.blocks.findIndex(function (b) { return b.x; });
      var block = s.blocks[Math.max(best, 0)];
      if (!block) return { code: [], text: [] };
      return {
        code: block.c ? clip(block.c, terms, 90) : [],
        text: block.x ? clip(block.x, terms, wide ? 90 : 170) : []
      };
    }

    return function (query, limit) {
      var q = parse(query, lang, docs);
      if (!q.terms.length) return [];
      var found = pages.map(function (p) {
        return q.terms.map(function (t) { return strength(t, p.all) > 0; });
      });
      var weights = q.terms.map(function (_, i) {
        var df = found.filter(function (f) { return f[i]; }).length;
        return Math.log(1 + pages.length / (df + 0.5));
      });
      var results = [];
      pages.forEach(function (p, n) {
        if (!found[n].every(Boolean)) return;
        var own = [];
        p.sections.forEach(function (s, at) {
          var r = score(p, s, q, weights);
          if (r) own.push({ p: p, s: s, score: r.score, coverage: r.coverage, at: at });
        });
        own.sort(function (a, b) { return b.score - a.score || a.at - b.at; });
        // One result per page, and a second only for a section that is as relevant.
        // A command page's sections have generic names, so it appears once.
        results = results.concat(own.slice(0, p.page.k === "command" ? 1 : 2).filter(function (r, i) {
          return !i || r.coverage === 1 && r.score > own[0].score * 0.6;
        }));
      });
      results.sort(function (a, b) { return b.score - a.score; });
      return results.slice(0, limit || 10).map(function (r) {
        var page = r.p.page;
        var own = page.k === "command" || !r.s.name;
        return {
          url: page.u + (r.s.id ? "#" + r.s.id : ""),
          title: own ? page.t : r.s.name,
          trail: own ? [page.g] : [page.g, page.t],
          english: !!page.e,
          excerpt: excerpt(r.s, q.terms, weights)
        };
      });
    };
  }

  global.lineSearch = { create: create };
})(typeof window === "undefined" ? globalThis : window);
