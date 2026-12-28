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

  function cycleMenuKey(e, items) {
    if (!items.length) return false;
    var i = items.indexOf(document.activeElement);
    if (e.key === "ArrowDown") { e.preventDefault(); items[(i + 1) % items.length].focus(); return true; }
    if (e.key === "ArrowUp") { e.preventDefault(); items[(i <= 0 ? items.length - 1 : i - 1)].focus(); return true; }
    if (e.key === "Home") { e.preventDefault(); items[0].focus(); return true; }
    if (e.key === "End") { e.preventDefault(); items[items.length - 1].focus(); return true; }
    return false;
  }

  function trapTab(e, focusables) {
    if (e.key !== "Tab" || !focusables.length) return;
    var first = focusables[0];
    var last = focusables[focusables.length - 1];
    if (e.shiftKey && (document.activeElement === first || focusables.indexOf(document.activeElement) === -1)) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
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

  // Dropdown menus registry for mutual exclusion & Escape priority
  var copyMenus = [];
  var langMenus = Array.prototype.slice.call(document.querySelectorAll("details.lang"));

  function closeLangMenus(except, restoreFocus) {
    var closed = false;
    langMenus.forEach(function (d) {
      if (d !== except && d.hasAttribute("open")) {
        d.removeAttribute("open");
        closed = true;
        if (restoreFocus) {
          var sum = d.querySelector("summary");
          if (sum) sum.focus();
        }
      }
    });
    return closed;
  }

  function closeCopyMenus(except, restoreFocus) {
    var closed = false;
    copyMenus.forEach(function (m) {
      if (m.box !== except && !m.menu.hidden) {
        m.close(restoreFocus);
        closed = true;
      }
    });
    return closed;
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
  function setNav(open, restoreFocus) {
    var wasOpen = document.body.classList.contains("nav-open");
    if (open === wasOpen) return false;
    if (open) {
      closeCopyMenus();
      closeLangMenus();
    }
    document.body.classList.toggle("nav-open", open);
    if (navBtn) {
      navBtn.setAttribute("aria-expanded", open ? "true" : "false");
      navBtn.setAttribute("aria-label", (open ? navBtn.dataset.labelClose : navBtn.dataset.labelOpen) || "");
    }
    if (open && sidebar) {
      centerActiveNav();
      var target = sidebar.querySelector('[aria-current="page"]') || sidebar.querySelector("a");
      if (target) target.focus();
    } else if (!open && restoreFocus && navBtn) {
      navBtn.focus();
    }
    return true;
  }
  if (navBtn) navBtn.addEventListener("click", function () { setNav(!document.body.classList.contains("nav-open"), true); });
  document.querySelectorAll("[data-close-nav]").forEach(function (el) { el.addEventListener("click", function () { setNav(false, true); }); });
  if (sidebar) {
    sidebar.addEventListener("click", function (e) { if (e.target.closest("a")) setNav(false, false); });
  }
  window.addEventListener("resize", function () { if (window.innerWidth > 960 && document.body.classList.contains("nav-open")) setNav(false, false); });

  // Language menu: keyboard navigation, focus restoration, outside/item click close
  langMenus.forEach(function (d) {
    var sum = d.querySelector("summary");
    var items = Array.prototype.slice.call(d.querySelectorAll("ul a"));
    d.addEventListener("toggle", function () {
      if (d.open) {
        closeLangMenus(d, false);
        closeCopyMenus(null, false);
      }
    });
    if (sum) {
      sum.addEventListener("keydown", function (e) {
        if (e.key === "ArrowDown") {
          e.preventDefault();
          d.open = true;
          var cur = d.querySelector("ul a[aria-current]") || items[0];
          if (cur) cur.focus();
        }
      });
    }
    d.addEventListener("keydown", function (e) {
      if (!d.open) return;
      if (document.activeElement !== sum) cycleMenuKey(e, items);
    });
    d.addEventListener("click", function (e) {
      if (e.target.closest("ul a")) d.removeAttribute("open");
    });
  });
  document.addEventListener("click", function (e) {
    langMenus.forEach(function (d) {
      if (d.hasAttribute("open") && !d.contains(e.target)) d.removeAttribute("open");
    });
  });

  // Keep short flag/token inline code intact across line breaks while preserving pure ASCII copy
  document.querySelectorAll(".prose :not(pre) > code").forEach(function (c) {
    var t = c.textContent || "";
    if (t.length <= 24 && !/\s/.test(t)) c.style.whiteSpace = "nowrap";
  });

  // Code block copy buttons
  document.querySelectorAll("[data-copy-code]").forEach(function (btn) {
    var label = btn.querySelector("[data-copy-label]") || btn;
    btn.addEventListener("click", function () {
      var block = btn.closest(".code");
      var code = block && (block.querySelector("pre code") || block.querySelector("pre"));
      if (!code) return;
      var text = code.textContent.replace(/\n$/, "");
      var report = function (state) {
        flash(label, btn.dataset[state]);
        btn.dataset.state = state;
        clearTimeout(btn._stateTimer);
        btn._stateTimer = setTimeout(function () { delete btn.dataset.state; }, 1600);
      };
      copyText(text).then(function () { report("copied"); }, function () { report("failed"); });
    });
  });

  // Install tabs on the home page
  document.querySelectorAll("[data-install]").forEach(function (box) {
    var tabs = Array.prototype.slice.call(box.querySelectorAll("[role=tab]"));
    var out = box.querySelector("[data-install-cmd]");
    function selectTab(tab, moveFocus) {
      tabs.forEach(function (t) {
        var on = t === tab;
        t.setAttribute("aria-selected", on ? "true" : "false");
        t.setAttribute("tabindex", on ? "0" : "-1");
      });
      if (out) out.textContent = tab.dataset.cmd;
      if (moveFocus) tab.focus();
    }
    tabs.forEach(function (tab, idx) {
      tab.addEventListener("click", function () { selectTab(tab, false); });
      tab.addEventListener("keydown", function (e) {
        if (e.key === "ArrowRight") { e.preventDefault(); selectTab(tabs[(idx + 1) % tabs.length], true); }
        else if (e.key === "ArrowLeft") { e.preventDefault(); selectTab(tabs[(idx - 1 + tabs.length) % tabs.length], true); }
        else if (e.key === "Home") { e.preventDefault(); selectTab(tabs[0], true); }
        else if (e.key === "End") { e.preventDefault(); selectTab(tabs[tabs.length - 1], true); }
      });
    });
  });

  // Copy page split button & menu
  document.querySelectorAll("[data-copy-page]").forEach(function (box) {
    var mainBtn = box.querySelector(".cp-main");
    var more = box.querySelector(".cp-more");
    var menu = box.querySelector(".cp-menu");
    var label = box.querySelector(".cp-label");
    var items = Array.prototype.slice.call(menu.querySelectorAll("[role=menuitem]"));
    var cache = null;

    function setMenu(open, restoreTrigger) {
      menu.classList.remove("align-left");
      menu.hidden = !open;
      more.setAttribute("aria-expanded", open ? "true" : "false");
      if (open) {
        closeCopyMenus(box, false);
        closeLangMenus(null, false);
        if (menu.getBoundingClientRect().left < 12) menu.classList.add("align-left");
        if (items[0]) items[0].focus();
      } else if (restoreTrigger) {
        more.focus();
      }
    }
    copyMenus.push({ box: box, menu: menu, close: function (restore) { setMenu(false, restore); } });

    function markdown() {
      if (cache) return Promise.resolve(cache);
      return fetch(box.dataset.md).then(function (r) {
        if (!r.ok) throw new Error(r.status);
        return r.text();
      }).then(function (t) { cache = t; return t; });
    }
    box.querySelectorAll("[data-act]").forEach(function (el) {
      el.addEventListener("click", function () {
        var fromMenu = menu.contains(el);
        setMenu(false, false);
        if (fromMenu && mainBtn) mainBtn.focus();
        var job = el.dataset.act === "link" ? Promise.resolve(location.href.split("#")[0]) : markdown();
        job.then(copyText).then(
          function () { flash(label, box.dataset.copied); },
          function () { flash(label, box.dataset.failed); }
        );
      });
    });
    menu.addEventListener("click", function (e) {
      if (e.target.closest("a[role=menuitem]")) setMenu(false, false);
    });
    more.addEventListener("click", function (e) { e.stopPropagation(); setMenu(menu.hidden, false); });
    more.addEventListener("keydown", function (e) {
      if (e.key === "ArrowDown" && menu.hidden) { e.preventDefault(); setMenu(true, false); }
    });
    document.addEventListener("click", function (e) { if (!menu.hidden && !box.contains(e.target)) setMenu(false, false); });
    menu.addEventListener("keydown", function (e) { cycleMenuKey(e, items); });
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
  var openSearch = null;
  var closeSearch = null;
  if (dialog) {
    var input = dialog.querySelector("[data-search-input]");
    var closeBtn = dialog.querySelector("[data-close-search]");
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
    openSearch = function () {
      if (!dialog.hidden) return;
      lastFocus = document.activeElement;
      closeCopyMenus(null, false);
      closeLangMenus(null, false);
      setNav(false, false);
      dialog.hidden = false;
      document.body.classList.add("search-open");
      input.focus();
      input.select();
      loadPagefind().catch(function () { status.textContent = dialog.dataset.failed; });
    };
    closeSearch = function (restore) {
      if (dialog.hidden) return false;
      dialog.hidden = true;
      document.body.classList.remove("search-open");
      if (restore !== false && lastFocus) lastFocus.focus();
      return true;
    };
    input.addEventListener("input", search);
    input.addEventListener("keydown", function (e) {
      if (e.key === "ArrowDown") { e.preventDefault(); setActive(active + 1); }
      else if (e.key === "ArrowUp") { e.preventDefault(); setActive(active - 1); }
      else if (e.key === "Enter") {
        var link = list.querySelector('[aria-selected="true"] a');
        if (link) { e.preventDefault(); closeSearch(false); location.href = link.href; }
      }
    });
    list.addEventListener("click", function (e) {
      if (e.target.closest("a")) closeSearch(false);
    });
    dialog.addEventListener("keydown", function (e) {
      if (dialog.hidden) return;
      var focusables = [input, closeBtn].concat(Array.prototype.slice.call(list.querySelectorAll("a"))).filter(Boolean);
      trapTab(e, focusables);
    });
    document.querySelectorAll("[data-open-search]").forEach(function (b) { b.addEventListener("click", openSearch); });
    if (closeBtn) closeBtn.addEventListener("click", function () { closeSearch(true); });
    dialog.addEventListener("click", function (e) { if (e.target === dialog) closeSearch(true); });
  }

  // Global keyboard shortcuts & modal/drawer Tab/Escape management
  document.addEventListener("keydown", function (e) {
    if (document.body.classList.contains("nav-open") && sidebar && navBtn && (!dialog || dialog.hidden)) {
      var navFocusables = [navBtn].concat(Array.prototype.slice.call(sidebar.querySelectorAll("a")));
      trapTab(e, navFocusables);
    }
    if (e.defaultPrevented) return;
    var el = e.target || document.activeElement;
    var typing = el && (/^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName || "") || el.isContentEditable);
    if ((e.key === "k" || e.key === "K") && (e.metaKey || e.ctrlKey) && !e.altKey && dialog) {
      e.preventDefault();
      dialog.hidden ? openSearch() : closeSearch(true);
    } else if (e.key === "/" && !typing && !e.metaKey && !e.ctrlKey && !e.altKey && dialog && dialog.hidden) {
      e.preventDefault();
      openSearch();
    } else if (e.key === "Escape") {
      if (closeSearch && closeSearch(true)) { e.preventDefault(); return; }
      if (closeCopyMenus(null, true)) { e.preventDefault(); return; }
      if (closeLangMenus(null, true)) { e.preventDefault(); return; }
      if (setNav(false, true)) { e.preventDefault(); }
    }
  });
})();
