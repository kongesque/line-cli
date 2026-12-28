// Search over the section index that cmd/docsync writes to assets/search.
// This file has no DOM access, so testdata/search.test.mjs can run it in Node.
//
// A result must contain every word of the query, as written or in another form
// ("running" finds "run"). Sections are ranked, not pages, so a result opens
// where the match is and quotes the paragraph, table row, or command that has it.
(function (global) {
  "use strict";

  // The same thing under other names, in every docs language. The first
  // alternative that fits wins, so longer ones come first.
  var CONCEPTS = [
    /\b(?:log(?:s|ged|ging)?|sign(?:s|ed|ing)?)[\s-]?in\b|ログイン|サインイン|เข้าสู่ระบบ|ลงชื่อเข้าใช้|ล็อกอิน|登入|登錄|登录/,
    /\b(?:log(?:s|ged|ging)?|sign(?:s|ed|ing)?)[\s-]?(?:out|off)\b|ログアウト|サインアウト|ออกจากระบบ|ล็อกเอาท์|登出/,
    /\bunsen(?:d|ds|t|ding)\b|\bdelet(?:e|ing) (?:a |my )?messages?\b|送信を?取り?消[しすせさ]?|ยกเลิก(?:การส่ง|ข้อความ)|收回|撤回/,
    /\bmark(?:s|ed|ing)? (?:\w+ )?(?:as )?read\b|既読|(?:ทำเครื่องหมายว่า)?อ่านแล้ว|(?:標記?為)?已讀/,
    /\b(?:image|picture|photo|pic)s?\b|画像|写真|รูปภาพ|รูป(?!แบบ)|圖片|照片|相片|圖像/,
    /\b(?:send(?:s|ing|er)?|sent)\b|送信|送[るりっ]|ส่ง|傳送|發送|发送/,
    /\binstall(?:s|ed|er|ers|ing|ation)?\b|(?<!アン)インストール|(?<!ถอนการ)ติดตั้ง|(?<!解除)(?:安裝|安装)/,
    /\bencrypt(?:s|ed|ion|ing)?\b|暗号化|เข้ารหัส|加密/
  ];

  // Words that say nothing about the subject. LINE and CLI are on every page.
  var STOP = {};
  ("a an the to of for in on at by with my me i you your we is are am be do does did how what when where why which " +
   "can can't cannot could should would will it its this that there and or if from into about not don't doesn't isn't please line cli " +
   "を に の は が で と へ も や か から まで する した して し た て だ です ます ない でき できる できない 方法 仕方 たい ください こと " +
   "วิธี การ ที่ ใน ของ และ หรือ จะ ได้ ให้ กับ ไป มา อย่างไร ยังไง ไม่ ครับ ค่ะ ความ ฉัน ทำ " +
   "如何 怎麼 怎么 怎樣 的 了 在 我 要 是 和 與 或 嗎 把 為 請 可以 什麼").split(" ").forEach(function (w) { STOP[w] = true; });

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
  // that starts with it, which also covers words still being typed).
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
    var prefix = base.length > 3 ? base : w;
    return term(forms, prefix.length > 1 ? "\\b" + prefix + "[a-z0-9]*" : null);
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

  function segments(run, lang) {
    if (typeof Intl === "undefined" || !Intl.Segmenter) return [run];
    var out = [];
    var joinNext = false;
    Array.from(new Intl.Segmenter(lang, { granularity: "word" }).segment(run)).forEach(function (x) {
      var s = x.segment;
      if (STOP[s]) { joinNext = out.open = false; return; }
      // A single character is a fragment of the word beside it.
      var single = s.length === 1;
      if (out.length && (joinNext || single && out.open)) out[out.length - 1] += s;
      else out.push(s);
      joinNext = single;
      out.open = true;
    });
    return out;
  }

  // Japanese, Thai, and Chinese don't put spaces between words. Use the text as
  // typed if a heading contains it, and split it into words otherwise. The split
  // is a guess, so parts that the docs never use are dropped.
  function runTerms(run, lang, docs) {
    if (STOP[run]) return [];
    if (docs.inHeading(run)) return [term(escape(run))];
    var parts = segments(run, lang).map(function (w) {
      var root = /[\u4e00-\u9fff]/.test(w) ? w.replace(/[\u3041-\u309f]+$/, "") : w; // drop a verb's ending
      return root || w;
    }).filter(docs.inText);
    return (parts.length ? parts : [run]).map(function (w) { return term(escape(w)); });
  }

  function parse(query, lang, docs) {
    var q = fold(query).replace(/\s+/g, " ").trim();
    var terms = [];
    var stopped = [];
    var rest = q;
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
        var w = part.replace(/^[^a-z0-9@-]+|[^a-z0-9]+$/g, "").replace(/^-+(?![a-z0-9-])/, "");
        if (!w) return;
        var t = /^[a-z0-9]+$/.test(w) ? wordTerm(w) : literalTerm(w);
        (STOP[w] ? stopped : terms).push(t);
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
    return count(t.strong, s) ? 1 : count(t.weak, s) ? 0.5 : 0;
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
      p.all = p.title + "\n" + p.sections.map(function (s) { return s.heading + "\n" + s.body; }).join("\n");
    });
    var docs = {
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
        var title = s.top ? 0 : strength(t, p.title);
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

    function excerpt(s, terms) {
      var best = -1;
      var bestScore = 0;
      s.folded.forEach(function (b, i) {
        var n = 0;
        terms.forEach(function (t) { n += strength(t, b); });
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
      var need = q.terms.length;
      var hits = function (f) { return f.filter(Boolean).length; };
      // With three or more words, one may be missing if no page has them all.
      if (need > 2 && !found.some(function (f) { return hits(f) === need; })) need--;
      var weights = q.terms.map(function (_, i) {
        var df = found.filter(function (f) { return f[i]; }).length;
        return Math.log(1 + pages.length / (df + 0.5));
      });
      var results = [];
      pages.forEach(function (p, n) {
        if (hits(found[n]) < need) return;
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
          excerpt: excerpt(r.s, q.terms)
        };
      });
    };
  }

  global.lineSearch = { create: create };
})(typeof window === "undefined" ? globalThis : window);
