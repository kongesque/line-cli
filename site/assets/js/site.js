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

  // Tab moves through focusables in the order given, which can differ from the
  // page's, and wraps around.
  function trapTab(e, focusables) {
    if (e.key !== "Tab" || !focusables.length) return;
    e.preventDefault();
    var i = focusables.indexOf(document.activeElement);
    var next = i === -1 ? (e.shiftKey ? -1 : 0) : i + (e.shiftKey ? -1 : 1);
    focusables[(next + focusables.length) % focusables.length].focus();
  }

  // The button shows the matching icon while data-state is set.
  function showState(btn, state) {
    btn.dataset.state = state;
    clearTimeout(btn._stateTimer);
    btn._stateTimer = setTimeout(function () { delete btn.dataset.state; }, 1600);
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

  // Keep short options and values whole across line breaks. As inline-blocks they
  // still allow a break beside them, which "、--json" otherwise forbids.
  document.querySelectorAll(":is(.prose, .callout) :not(pre) > code").forEach(function (c) {
    var t = c.textContent || "";
    if (t.length <= (/\s/.test(t) ? 16 : 24)) c.classList.add("whole");
    else keepOptions(c);
  });
  document.querySelectorAll(".code-wrap pre code").forEach(keepOptions);
  // Browsers break after a hyphen, which would split an option such as --qr-url.
  function keepOptions(code) {
    var walker = document.createTreeWalker(code, NodeFilter.SHOW_TEXT);
    var texts = [];
    while (walker.nextNode()) texts.push(walker.currentNode);
    texts.forEach(function (node) {
      var parts = node.data.split(/((?:^|\s)-{1,2}[A-Za-z][\w-]{0,28})(?![\w-])/);
      if (parts.length < 2) return;
      var out = document.createDocumentFragment();
      parts.forEach(function (part, i) {
        var lead = i % 2 ? /^\s?/.exec(part)[0] : part;
        out.appendChild(document.createTextNode(lead));
        if (i % 2) {
          var span = document.createElement("span");
          span.className = "nobr";
          span.textContent = part.slice(lead.length);
          out.appendChild(span);
        }
      });
      node.parentNode.replaceChild(out, node);
    });
  }

  // Code block copy buttons
  document.querySelectorAll("[data-copy-code]").forEach(function (btn) {
    var label = btn.querySelector("[data-copy-label]") || btn;
    btn.addEventListener("click", function () {
      var block = btn.closest(".code-body");
      var code = block && (block.querySelector("pre code") || block.querySelector("pre"));
      if (!code) return;
      var text = code.textContent.replace(/\n$/, "");
      var report = function (state) {
        flash(label, btn.dataset[state]);
        showState(btn, state);
      };
      copyText(text).then(function () { report("copied"); }, function () { report("failed"); });
    });
  });

  // Install tabs on the home page
  document.querySelectorAll("[data-install]").forEach(function (box) {
    var tabs = Array.prototype.slice.call(box.querySelectorAll("[role=tab]"));
    function selectTab(tab, moveFocus) {
      tabs.forEach(function (t) {
        var on = t === tab;
        t.setAttribute("aria-selected", on ? "true" : "false");
        t.setAttribute("tabindex", on ? "0" : "-1");
        document.getElementById(t.getAttribute("aria-controls")).classList.toggle("selected", on);
      });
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
          function () { flash(label, box.dataset.copied); showState(mainBtn, "copied"); },
          function () { flash(label, box.dataset.failed); showState(mainBtn, "failed"); }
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
  var tocLinks = Array.prototype.slice.call(document.querySelectorAll(".toc:not(.toc-flat) a, .toc-flat > nav > ul > li > a"));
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

  // Search dialog. search.js ranks the sections; the index loads on first open.
  var dialog = document.querySelector("[data-search]");
  var openSearch = null;
  var closeSearch = null;
  if (dialog) {
    var input = dialog.querySelector("[data-search-input]");
    var closeBtn = dialog.querySelector("[data-close-search]");
    var list = dialog.querySelector("[data-search-results]");
    var status = dialog.querySelector("[data-search-status]");
    var lastFocus = null;
    var find = null;
    var loading = false;
    var active = -1;

    var setActive = function (i) {
      var items = list.querySelectorAll("[role=option]");
      if (!items.length) { active = -1; input.removeAttribute("aria-activedescendant"); return; }
      active = (i + items.length) % items.length;
      items.forEach(function (a, n) { a.setAttribute("aria-selected", n === active ? "true" : "false"); });
      input.setAttribute("aria-activedescendant", items[active].id);
      items[active].scrollIntoView({ block: "nearest" });
    };
    var element = function (parent, tag, text) {
      var el = document.createElement(tag);
      if (text) el.textContent = text;
      parent.appendChild(el);
      return el;
    };
    var highlight = function (el, parts) {
      parts.forEach(function (p) {
        if (p.m) element(el, "mark", p.t);
        else el.appendChild(document.createTextNode(p.t));
      });
    };
    var render = function () {
      var q = input.value.trim();
      list.textContent = ""; // first, so a failure can't leave an old result to open
      setActive(-1);
      var results = q && find ? find(q, 10) : [];
      results.forEach(function (r, n) {
        var li = element(list, "li");
        li.setAttribute("role", "presentation");
        var a = element(li, "a");
        a.id = "search-result-" + n;
        a.setAttribute("role", "option");
        a.href = dialog.dataset.base + r.url;
        a.tabIndex = -1; // focus stays in the field, which names the active result
        element(a, "b", r.title);
        element(a, "small", r.trail.concat(r.english && document.documentElement.lang !== "en" ? dialog.dataset.english : []).join(" / "));
        if (r.excerpt.code.length) highlight(element(a, "code"), r.excerpt.code);
        if (r.excerpt.text.length) highlight(element(a, "p"), r.excerpt.text);
        keepOptions(a);
      });
      list.scrollTop = 0;
      status.textContent = q && find && !results.length ? dialog.dataset.empty.replace("%s", function () { return q.length > 60 ? q.slice(0, 60) + "…" : q; }) : "";
      input.setAttribute("aria-expanded", results.length ? "true" : "false");
      setActive(0);
    };
    // A failed load is tried again when the reader types or reopens the dialog.
    var load = function () {
      if (find || loading) return;
      loading = true;
      fetch(dialog.dataset.index).then(function (r) {
        if (!r.ok) throw new Error(r.status);
        return r.json();
      }).then(function (index) {
        find = window.lineSearch.create(index, dialog.dataset.lang);
        render();
      }).catch(function () { status.textContent = dialog.dataset.failed; }).then(function () { loading = false; });
    };
    // Opening the dialog closes the menu or drawer that has focus, so focus must
    // return to the control that opened that.
    var visibleTrigger = function (el) {
      if (document.body.classList.contains("nav-open")) return navBtn;
      var copy = el && el.closest(".copy-page");
      var lang = el && el.closest("details.lang");
      return copy && el.closest(".cp-menu") ? copy.querySelector(".cp-more") : lang ? lang.querySelector("summary") : el;
    };
    openSearch = function () {
      if (!dialog.hidden) return;
      lastFocus = visibleTrigger(document.activeElement);
      closeCopyMenus(null, false);
      closeLangMenus(null, false);
      setNav(false, false);
      dialog.hidden = false;
      document.body.classList.add("search-open");
      input.focus();
      input.select();
      load();
    };
    closeSearch = function (restore) {
      if (dialog.hidden) return false;
      dialog.hidden = true;
      document.body.classList.remove("search-open");
      if (restore !== false && lastFocus) lastFocus.focus();
      return true;
    };
    // Results follow the field at once, so Enter never opens an earlier match.
    input.addEventListener("input", function () { load(); render(); });
    input.addEventListener("keydown", function (e) {
      if (isComposing(e)) return;
      if (e.key === "ArrowDown") { e.preventDefault(); setActive(active + 1); }
      else if (e.key === "ArrowUp") { e.preventDefault(); setActive(active - 1); }
      else if (e.key === "Enter") {
        var link = list.querySelector('[aria-selected="true"]');
        if (link) { e.preventDefault(); closeSearch(false); location.href = link.href; }
      }
    });
    list.addEventListener("click", function (e) {
      if (e.target.closest("a")) closeSearch(false);
    });
    dialog.addEventListener("keydown", function (e) { trapTab(e, [input, closeBtn]); });
    document.querySelectorAll("[data-open-search]").forEach(function (b) { b.addEventListener("click", openSearch); });
    if (closeBtn) closeBtn.addEventListener("click", function () { closeSearch(true); });
    dialog.addEventListener("click", function (e) { if (e.target === dialog) closeSearch(true); });
  }

  // While a Japanese, Chinese, or Thai input method is open, Enter, Escape, and
  // the arrows belong to it.
  function isComposing(e) { return e.isComposing || e.keyCode === 229; }

  // Global keyboard shortcuts & modal/drawer Tab/Escape management
  document.addEventListener("keydown", function (e) {
    if (document.body.classList.contains("nav-open") && sidebar && navBtn && (!dialog || dialog.hidden)) {
      var navFocusables = [navBtn].concat(Array.prototype.slice.call(sidebar.querySelectorAll("a")));
      trapTab(e, navFocusables);
    }
    if (e.defaultPrevented || isComposing(e)) return;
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
