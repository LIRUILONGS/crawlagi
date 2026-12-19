(function () {
  "use strict";

  var REPO = "LIRUILONGS/crawlagi";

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
    toggle.setAttribute("aria-label", "打开菜单");
    toggle.textContent = "☰";
  };
  if (toggle && header) {
    toggle.addEventListener("click", function () {
      var open = header.classList.toggle("open");
      toggle.setAttribute("aria-expanded", open ? "true" : "false");
      toggle.setAttribute("aria-label", open ? "关闭菜单" : "打开菜单");
      toggle.textContent = open ? "✕" : "☰";
    });
    document.querySelectorAll("#navLinks a").forEach(function (a) {
      a.addEventListener("click", closeNav);
    });
    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && header.classList.contains("open")) closeNav();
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
  var captions = {
    collection: "<b>采集记录。</b>每次 crawl 的抓取数、跳过数、页数预算与耗时都逐条列出；robots、重复、离站、二进制等跳过原因逐条标出，不用猜它为什么少采了。",
    keywords: "<b>关键词。</b>跨子任务聚合的关键词、权重、来源数与最佳来源放在一张表里，可筛选、可复制为 CSV。",
    data: "<b>数据。</b>Data 页用 ECharts 画出抓取量、跳过原因、关键词权重与条目分组；下方是数据集字段、条目与原始记录，可下载 JSON / CSV。",
    report: "<b>报告。</b>报告页呈现 reporter 的成稿，附带覆盖情况、证据与关键词视图；支持复制、下载 Markdown 与 PDF。",
    roles: "<b>角色与协作。</b>十六个角色各有自己的提示词、模型配置与工具表；Agents 页按时间留下每一次委派与回复。"
  };

  var tabs = Array.prototype.slice.call(document.querySelectorAll(".tour-tab"));
  var shots = Array.prototype.slice.call(document.querySelectorAll(".tour-stage img"));
  var captionEl = document.getElementById("tourCaption");

  function activateShot(key) {
    tabs.forEach(function (t) {
      var active = t.getAttribute("data-shot") === key;
      t.classList.toggle("active", active);
      t.setAttribute("aria-selected", active ? "true" : "false");
    });
    shots.forEach(function (img) {
      img.classList.toggle("active", img.getAttribute("data-key") === key);
    });
    if (captionEl && captions[key]) captionEl.innerHTML = captions[key];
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
        var old = btn.textContent;
        btn.textContent = "已复制";
        btn.classList.add("copied");
        setTimeout(function () {
          btn.textContent = old;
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
