(function () {
  "use strict";

  var DEFAULT_LOCALE = "zh-CN";
  var STORAGE_KEY = "crawlagi.site.locale";
  var LOCALES = {
    "zh-CN": { label: "简体中文", readme: "README.md" },
    en: { label: "English", readme: "README.en.md" },
    ja: { label: "日本語", readme: "README.ja.md" },
    ko: { label: "한국어", readme: "README.ko.md" },
    es: { label: "Español", readme: "README.es.md" }
  };

  var messages = {};
  var currentLocale = DEFAULT_LOCALE;
  var initialized = false;

  function normalizeLocale(value) {
    if (!value) return null;
    var tag = String(value).toLowerCase().replace(/_/g, "-");
    if (tag === "zh" || tag.indexOf("zh-") === 0) return "zh-CN";
    if (tag === "en" || tag.indexOf("en-") === 0) return "en";
    if (tag === "ja" || tag.indexOf("ja-") === 0) return "ja";
    if (tag === "ko" || tag.indexOf("ko-") === 0) return "ko";
    if (tag === "es" || tag.indexOf("es-") === 0) return "es";
    return null;
  }

  function hasMessages(code) {
    return Object.prototype.hasOwnProperty.call(messages, code);
  }

  function readStoredLocale() {
    try {
      return normalizeLocale(window.localStorage.getItem(STORAGE_KEY));
    } catch (error) {
      return null;
    }
  }

  function rememberLocale(code) {
    try {
      window.localStorage.setItem(STORAGE_KEY, code);
    } catch (error) {
      /* storage can be unavailable in private or file contexts */
    }
  }

  function detectLocale() {
    var stored = readStoredLocale();
    if (stored && hasMessages(stored)) return stored;

    var candidates = [];
    if (navigator.languages && navigator.languages.length) {
      candidates = candidates.concat(navigator.languages);
    }
    if (navigator.language) candidates.push(navigator.language);
    for (var i = 0; i < candidates.length; i++) {
      var code = normalizeLocale(candidates[i]);
      if (code && hasMessages(code)) return code;
    }
    return DEFAULT_LOCALE;
  }

  function translate(key) {
    var dictionary = messages[currentLocale];
    if (dictionary && Object.prototype.hasOwnProperty.call(dictionary, key)) {
      return dictionary[key];
    }
    var fallback = messages[DEFAULT_LOCALE];
    if (fallback && Object.prototype.hasOwnProperty.call(fallback, key)) {
      return fallback[key];
    }
    return "";
  }

  function applyAttributes() {
    document.querySelectorAll("[data-i18n-attr]").forEach(function (element) {
      element.getAttribute("data-i18n-attr").split(";").forEach(function (pair) {
        var separator = pair.indexOf(":");
        if (separator < 1) return;
        var attribute = pair.slice(0, separator).trim();
        var key = pair.slice(separator + 1).trim();
        var value = translate(key);
        if (attribute && value) element.setAttribute(attribute, value);
      });
    });
  }

  function applyReadmeLinks() {
    var locale = LOCALES[currentLocale] || LOCALES[DEFAULT_LOCALE];
    document.querySelectorAll("[data-readme-link]").forEach(function (element) {
      element.setAttribute("href", element.getAttribute("data-readme-link") + locale.readme);
    });
  }

  function applyLocale() {
    document.documentElement.lang = currentLocale;

    document.querySelectorAll("[data-i18n]").forEach(function (element) {
      var value = translate(element.getAttribute("data-i18n"));
      if (value) element.textContent = value;
    });
    document.querySelectorAll("[data-i18n-html]").forEach(function (element) {
      var value = translate(element.getAttribute("data-i18n-html"));
      if (value) element.innerHTML = value;
    });
    applyAttributes();
    applyReadmeLinks();

    var select = document.getElementById("langSelect");
    if (select) select.value = currentLocale;
  }

  function emitLocaleChange() {
    var detail = { locale: currentLocale };
    try {
      document.dispatchEvent(new CustomEvent("crawlagi:localechange", { detail: detail }));
    } catch (error) {
      /* older browsers without CustomEvent still get the applied translation */
    }
  }

  function setLocale(code, persist) {
    var next = normalizeLocale(code);
    if (!next || !hasMessages(next)) next = DEFAULT_LOCALE;
    var changed = next !== currentLocale;
    currentLocale = next;
    if (persist !== false) rememberLocale(currentLocale);
    applyLocale();
    if (changed) emitLocaleChange();
  }

  function bindSwitcher() {
    var select = document.getElementById("langSelect");
    if (!select) return;
    select.value = currentLocale;
    select.addEventListener("change", function () {
      setLocale(select.value, true);
    });
  }

  function init() {
    if (initialized) return;
    initialized = true;
    currentLocale = detectLocale();
    bindSwitcher();
    applyLocale();
    emitLocaleChange();
  }

  function register(code, dictionary) {
    if (!LOCALES[code] || !dictionary) return;
    messages[code] = Object.assign(messages[code] || {}, dictionary);
  }

  window.CrawlAGII18n = {
    register: register,
    init: init,
    setLocale: function (code) {
      setLocale(code, true);
    },
    getLocale: function () {
      return currentLocale;
    },
    t: translate,
    locales: Object.keys(LOCALES)
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  }
})();
