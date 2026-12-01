// LINE CLI docs: small progressive enhancements. The site works without JS.
(function () {
  "use strict";
  var root = document.documentElement;

  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
      return navigator.clipboard.writeText(text);
    }
    return new Promise(function (resolve, reject) {
      var ta = document.createElement("textarea");
      ta.value = text;
      ta.setAttribute("readonly", "");
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      var ok = false;
      try { ok = document.execCommand("copy"); } catch (e) {}
      document.body.removeChild(ta);
      ok ? resolve() : reject(new Error("copy failed"));
    });
  }

  function flash(el, text, ms) {
    if (el._origText === undefined) el._origText = el.textContent;
    clearTimeout(el._flashTimer);
    el.textContent = text;
    el._flashTimer = setTimeout(function () { el.textContent = el._origText; }, ms || 1600);
  }

  // Theme
  var themeBtn = document.querySelector("[data-toggle-theme]");
  var themeColor = document.querySelector("[data-theme-color]");
  function syncTheme() {
    var dark = root.dataset.theme === "dark";
    if (themeBtn) themeBtn.setAttribute("aria-label", dark ? themeBtn.dataset.labelLight : themeBtn.dataset.labelDark);
    if (themeColor) themeColor.content = dark ? "#111413" : "#ffffff";
  }
  if (themeBtn) {
    syncTheme();
    themeBtn.addEventListener("click", function () {
      root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
      try { localStorage.setItem("theme", root.dataset.theme); } catch (e) {}
      syncTheme();
    });
  }

  // Search shortcut hint
  var shortcutKey = document.querySelector("[data-shortcut-key]");
  if (shortcutKey && !/Mac|iPhone|iPad|iPod/i.test(navigator.platform || navigator.userAgent || "")) {
    shortcutKey.textContent = "Ctrl K";
  }

  // Mobile navigation & sidebar active scroll
  var sidebar = document.querySelector(".sidebar");
  function centerActiveNav() {
    if (!sidebar) return;
    var cur = sidebar.querySelector('[aria-current="page"]');
    if (!cur) return;
    var sRect = sidebar.getBoundingClientRect();
    if (!sRect.height) return;
    var cRect = cur.getBoundingClientRect();
    var relTop = cRect.top - sRect.top;
    var relBot = cRect.bottom - sRect.top;
    var pad = 48;
    if (relTop < pad || relBot > sRect.height - pad) {
      sidebar.scrollTop += relTop - (sRect.height - cRect.height) / 2;
    }
  }
  centerActiveNav();

  var navBtn = document.querySelector("[data-toggle-nav]");
  function setNav(open) {
    document.body.classList.toggle("nav-open", open);
    if (navBtn) {
      navBtn.setAttribute("aria-expanded", open ? "true" : "false");
      navBtn.setAttribute("aria-label", (open ? navBtn.dataset.labelClose : navBtn.dataset.labelOpen) || "");
    }
    if (open) centerActiveNav();
  }
  if (navBtn) navBtn.addEventListener("click", function () { setNav(!document.body.classList.contains("nav-open")); });
  document.querySelectorAll("[data-close-nav]").forEach(function (el) { el.addEventListener("click", function () { setNav(false); }); });
  if (sidebar) {
    sidebar.addEventListener("click", function (e) { if (e.target.closest("a")) setNav(false); });
  }
  window.addEventListener("resize", function () { if (window.innerWidth > 960 && document.body.classList.contains("nav-open")) setNav(false); });

  // Language menu: close when clicking elsewhere or pressing Escape
  document.addEventListener("click", function (e) {
    document.querySelectorAll("details.lang[open]").forEach(function (d) {
      if (!d.contains(e.target)) d.removeAttribute("open");
    });
  });
  document.querySelectorAll("details.lang").forEach(function (d) {
    d.addEventListener("keydown", function (e) {
      if (e.key === "Escape" && d.hasAttribute("open")) {
        e.stopPropagation();
        d.removeAttribute("open");
        var sum = d.querySelector("summary");
        if (sum) sum.focus();
      }
    });
  });

  // Keep short flag/token inline code intact across line breaks while preserving pure ASCII copy
  document.querySelectorAll(".prose :not(pre) > code").forEach(function (c) {
    var t = c.textContent || "";
    if (t.length <= 24 && !/\s/.test(t) && !c.closest("td")) c.style.whiteSpace = "nowrap";
  });

  // Code block copy buttons
  document.querySelectorAll("[data-copy-code]").forEach(function (btn) {
    var label = btn.querySelector("[data-copy-label]") || btn;
    btn.addEventListener("click", function () {
      var block = btn.closest(".code");
      var code = block && (block.querySelector("pre code") || block.querySelector("pre"));
      if (!code) return;
      var text = code.textContent.replace(/\n$/, "");
      copyText(text).then(
        function () { flash(label, btn.dataset.copied || "✓"); },
        function () { flash(label, btn.dataset.failed || "×"); }
      );
    });
  });

  // Install tabs on the home page
  document.querySelectorAll("[data-install]").forEach(function (box) {
    var tabs = box.querySelectorAll("[role=tab]");
    var out = box.querySelector("[data-install-cmd]");
    tabs.forEach(function (tab) {
      tab.addEventListener("click", function () {
        tabs.forEach(function (t) { t.setAttribute("aria-selected", t === tab ? "true" : "false"); });
        out.textContent = tab.dataset.cmd;
      });
    });
  });

  // Copy page
  document.querySelectorAll("[data-copy-page]").forEach(function (box) {
    var more = box.querySelector(".cp-more");
    var menu = box.querySelector(".cp-menu");
    var label = box.querySelector(".cp-label");
    var cache = null;
    function setMenu(open) {
      menu.classList.remove("align-left");
      menu.hidden = !open;
      more.setAttribute("aria-expanded", open ? "true" : "false");
      if (open) {
        if (menu.getBoundingClientRect().left < 12) menu.classList.add("align-left");
        var first = menu.querySelector("[role=menuitem]");
        if (first) first.focus();
      }
    }
    function markdown() {
      if (cache) return Promise.resolve(cache);
      return fetch(box.dataset.md).then(function (r) {
        if (!r.ok) throw new Error(r.status);
        return r.text();
      }).then(function (t) { cache = t; return t; });
    }
    box.querySelectorAll("[data-act]").forEach(function (el) {
      el.addEventListener("click", function () {
        setMenu(false);
        var job = el.dataset.act === "link" ? Promise.resolve(location.href.split("#")[0]) : markdown();
        job.then(copyText).then(
          function () { flash(label, box.dataset.copied); },
          function () { flash(label, box.dataset.failed); }
        );
      });
    });
    more.addEventListener("click", function (e) { e.stopPropagation(); setMenu(menu.hidden); });
    document.addEventListener("click", function (e) { if (!box.contains(e.target)) setMenu(false); });
    menu.addEventListener("keydown", function (e) {
      var items = Array.prototype.slice.call(menu.querySelectorAll("[role=menuitem]"));
      var i = items.indexOf(document.activeElement);
      if (e.key === "ArrowDown") { e.preventDefault(); items[(i + 1) % items.length].focus(); }
      if (e.key === "ArrowUp") { e.preventDefault(); items[(i - 1 + items.length) % items.length].focus(); }
      if (e.key === "Escape") { setMenu(false); more.focus(); }
    });
  });

  // "On this page" highlighting
  var tocLinks = Array.prototype.slice.call(document.querySelectorAll(".toc a[href^='#']"));
  if (tocLinks.length) {
    var heads = [];
    tocLinks.forEach(function (a) {
      var id = decodeURIComponent(a.hash.slice(1));
      var h = document.getElementById(id);
      if (h) heads.push({ el: h, link: a, id: id });
    });
    var ticking = false;
    var updateToc = function () {
      ticking = false;
      if (!heads.length) return;
      var cur = null;
      var hashId = location.hash ? decodeURIComponent(location.hash.slice(1)) : "";
      var atBottom = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 8;
      for (var i = 0; i < heads.length; i++) {
        if (heads[i].el.getBoundingClientRect().top <= 104) cur = heads[i];
      }
      if (atBottom && hashId) {
        for (var j = 0; j < heads.length; j++) {
          if (heads[j].id === hashId && heads[j].el.getBoundingClientRect().top < window.innerHeight) cur = heads[j];
        }
      } else if (atBottom && heads.length) {
        var last = heads[heads.length - 1];
        if (last.el.getBoundingClientRect().top < window.innerHeight * 0.75) cur = last;
      }
      if (!cur) cur = heads[0];
      tocLinks.forEach(function (a) { a.classList.toggle("active", a === cur.link); });
    };
    window.addEventListener("scroll", function () {
      if (!ticking) { ticking = true; requestAnimationFrame(updateToc); }
    }, { passive: true });
    window.addEventListener("hashchange", updateToc);
    updateToc();
  }

  // Search: Pagefind's JS API with our own results list, loaded on first open.
  var dialog = document.querySelector("[data-search]");
  if (dialog) {
    var input = dialog.querySelector("[data-search-input]");
    var list = dialog.querySelector("[data-search-results]");
    var status = dialog.querySelector("[data-search-status]");
    var lastFocus = null;
    var pagefind = null;
    var active = -1;
    var seq = 0;

    var loadPagefind = function () {
      if (!pagefind) {
        pagefind = import(dialog.dataset.bundle + "pagefind.js").then(function (pf) {
          return pf.options({ excerptLength: 22, baseUrl: dialog.dataset.base }).then(function () { return pf; });
        });
      }
      return pagefind;
    };
    var setActive = function (i) {
      var items = list.querySelectorAll("li");
      if (!items.length) { active = -1; input.removeAttribute("aria-activedescendant"); return; }
      active = (i + items.length) % items.length;
      items.forEach(function (li, n) { li.setAttribute("aria-selected", n === active ? "true" : "false"); });
      input.setAttribute("aria-activedescendant", items[active].id);
      items[active].scrollIntoView({ block: "nearest" });
    };
    var render = function (results, q) {
      list.textContent = "";
      results.forEach(function (r, n) {
        var li = document.createElement("li");
        li.id = "search-result-" + n;
        li.setAttribute("role", "option");
        var a = document.createElement("a");
        a.href = r.url;
        var b = document.createElement("b");
        b.textContent = (r.meta && r.meta.title) || r.url;
        var small = document.createElement("small");
        var rawPath = decodeURI(r.url.replace(/^https?:\/\/[^/]+/, "")).replace(/index\.html$/, "");
        var basePrefix = (dialog.dataset.base || "").replace(/\/$/, "");
        if (basePrefix && rawPath.indexOf(basePrefix + "/") === 0) rawPath = rawPath.slice(basePrefix.length);
        small.textContent = rawPath || "/";
        var p = document.createElement("p");
        p.innerHTML = r.excerpt; // Pagefind escapes page text and adds only <mark>.
        a.appendChild(b); a.appendChild(small); a.appendChild(p);
        li.appendChild(a);
        list.appendChild(li);
      });
      status.textContent = results.length ? "" : (q ? dialog.dataset.empty.replace("%s", q) : "");
      input.setAttribute("aria-expanded", results.length ? "true" : "false");
      setActive(0);
    };
    var search = function () {
      var q = input.value.trim();
      var mine = ++seq;
      if (!q) { render([], ""); return; }
      loadPagefind().then(function (pf) { return pf.debouncedSearch(q, {}, 120); }).then(function (res) {
        if (!res || mine !== seq) return null;
        return Promise.all(res.results.slice(0, 10).map(function (x) { return x.data(); }));
      }).then(function (data) {
        if (data && mine === seq) render(data, q);
      }).catch(function () { status.textContent = dialog.dataset.failed; });
    };
    var openSearch = function () {
      if (!dialog.hidden) return;
      lastFocus = document.activeElement;
      dialog.hidden = false;
      document.body.style.overflow = "hidden";
      input.focus();
      input.select();
      loadPagefind().catch(function () { status.textContent = dialog.dataset.failed; });
    };
    var closeSearch = function () {
      if (dialog.hidden) return;
      dialog.hidden = true;
      document.body.style.overflow = "";
      if (lastFocus) lastFocus.focus();
    };
    input.addEventListener("input", search);
    input.addEventListener("keydown", function (e) {
      if (e.key === "ArrowDown") { e.preventDefault(); setActive(active + 1); }
      else if (e.key === "ArrowUp") { e.preventDefault(); setActive(active - 1); }
      else if (e.key === "Enter") {
        var link = list.querySelector('[aria-selected="true"] a');
        if (link) { e.preventDefault(); location.href = link.href; }
      }
    });
    document.querySelectorAll("[data-open-search]").forEach(function (b) { b.addEventListener("click", openSearch); });
    dialog.querySelectorAll("[data-close-search]").forEach(function (b) { b.addEventListener("click", closeSearch); });
    dialog.addEventListener("click", function (e) { if (e.target === dialog) closeSearch(); });
    document.addEventListener("keydown", function (e) {
      var typing = /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName || "") || e.target.isContentEditable;
      if ((e.key === "k" || e.key === "K") && (e.metaKey || e.ctrlKey)) { e.preventDefault(); dialog.hidden ? openSearch() : closeSearch(); }
      else if (e.key === "/" && !typing && dialog.hidden) { e.preventDefault(); openSearch(); }
      else if (e.key === "Escape") { closeSearch(); setNav(false); }
    });
  }
})();
