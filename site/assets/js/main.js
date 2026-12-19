(function () {
  "use strict";

  var REPO = "LIRUILONGS/crawlagi";
  var i18n = window.CrawlAGII18n;
  if (i18n && i18n.init) i18n.init();

  function translated(key, fallback) {
    var value = i18n && i18n.t ? i18n.t(key) : "";
    return value || fallback;
  }

  /* current year */
  var yearEl = document.getElementById("year");
  if (yearEl) yearEl.textContent = String(new Date().getFullYear());

  /* header shadow on scroll */
  var header = document.querySelector(".site-header");
  var onScroll = function () {
    if (!header) return;
    header.classList.toggle("scrolled", window.scrollY > 8);
  };
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  /* mobile nav */
  var toggle = document.getElementById("navToggle");
  var closeNav = function () {
    if (!header || !toggle) return;
    header.classList.remove("open");
    toggle.setAttribute("aria-expanded", "false");
    toggle.setAttribute("aria-label", translated("nav.menuOpen", "打开菜单"));
    toggle.textContent = "☰";
  };
  if (toggle && header) {
    toggle.addEventListener("click", function () {
      var open = header.classList.toggle("open");
      toggle.setAttribute("aria-expanded", open ? "true" : "false");
      toggle.setAttribute("aria-label", translated(open ? "nav.menuClose" : "nav.menuOpen", open ? "关闭菜单" : "打开菜单"));
      toggle.textContent = open ? "✕" : "☰";
    });
    document.querySelectorAll("#navLinks a").forEach(function (a) {
      a.addEventListener("click", closeNav);
    });
    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && header.classList.contains("open")) closeNav();
    });
    document.addEventListener("crawlagi:localechange", function () {
      if (header.classList.contains("open")) {
        toggle.setAttribute("aria-label", translated("nav.menuClose", "关闭菜单"));
      }
    });
  }

  /* GitHub stats: optional, never blocks the page and always falls back */
  function formatCount(n) {
    if (typeof n !== "number" || !isFinite(n)) return null;
    if (n >= 1000) {
      var k = n / 1000;
      return (k >= 10 ? Math.round(k) : Math.round(k * 10) / 10) + "k";
    }
    return String(n);
  }

  function paintStats(stars, forks) {
    document.querySelectorAll("[data-stars]").forEach(function (el) {
      var value = formatCount(stars);
      if (value === null) return;
      el.textContent = value;
    });
    document.querySelectorAll("[data-forks]").forEach(function (el) {
      var value = formatCount(forks);
      if (value === null) return;
      el.textContent = value;
    });
  }

  if (window.fetch && navigator.onLine !== false && document.querySelector("[data-stars], [data-forks]")) {
    fetch("https://api.github.com/repos/" + REPO, {
      headers: { Accept: "application/vnd.github+json" }
    })
      .then(function (response) {
        return response.ok ? response.json() : null;
      })
      .then(function (data) {
        if (!data) return;
        paintStats(data.stargazers_count, data.forks_count);
      })
      .catch(function () {
        /* offline, rate-limited or blocked: keep the static fallbacks */
      });
  }

  /* product tour tabs */
  var tabs = Array.prototype.slice.call(document.querySelectorAll(".tour-tab"));
  var shots = Array.prototype.slice.call(document.querySelectorAll(".tour-stage img"));
  var captionEl = document.getElementById("tourCaption");
  var captionNodes = captionEl
    ? Array.prototype.slice.call(captionEl.querySelectorAll("[data-caption-key]"))
    : [];

  function activateShot(key) {
    tabs.forEach(function (t) {
      var active = t.getAttribute("data-shot") === key;
      t.classList.toggle("active", active);
      t.setAttribute("aria-selected", active ? "true" : "false");
    });
    shots.forEach(function (img) {
      img.classList.toggle("active", img.getAttribute("data-key") === key);
    });
    captionNodes.forEach(function (caption) {
      caption.hidden = caption.getAttribute("data-caption-key") !== key;
    });
  }

  tabs.forEach(function (tab, index) {
    tab.addEventListener("click", function () {
      activateShot(tab.getAttribute("data-shot"));
    });
    tab.addEventListener("keydown", function (event) {
      if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") return;
      event.preventDefault();
      var next = (index + (event.key === "ArrowRight" ? 1 : -1) + tabs.length) % tabs.length;
      tabs[next].focus();
      activateShot(tabs[next].getAttribute("data-shot"));
    });
  });

  /* copy buttons */
  document.querySelectorAll(".copy-btn").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var target = document.getElementById(btn.getAttribute("data-copy"));
      if (!target) return;
      var text = target.innerText;
      var done = function () {
        btn.textContent = translated("install.copied", "已复制");
        btn.classList.add("copied");
        setTimeout(function () {
          btn.textContent = translated("install.copy", "复制");
          btn.classList.remove("copied");
        }, 1600);
      };
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(done).catch(function () {
          fallbackCopy(text);
          done();
        });
      } else {
        fallbackCopy(text);
        done();
      }
    });
  });

  function fallbackCopy(text) {
    var ta = document.createElement("textarea");
    ta.value = text;
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand("copy");
    } catch (e) {
      /* clipboard unavailable: the selection is still visible to the user */
    }
    document.body.removeChild(ta);
  }

  /* scroll reveal */
  if ("IntersectionObserver" in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add("in");
          io.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12, rootMargin: "0px 0px -40px 0px" });
    document.querySelectorAll(".reveal").forEach(function (el) { io.observe(el); });
  } else {
    document.querySelectorAll(".reveal").forEach(function (el) { el.classList.add("in"); });
  }
})();
