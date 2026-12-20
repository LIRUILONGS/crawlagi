# CrawlAGI website (GitHub Pages)

Static, self-contained landing page for CrawlAGI — plain HTML, CSS and JS, no build step and no external CDN. The canonical repository is https://github.com/LIRUILONGS/crawlagi and the published site is https://liruilongs.github.io/crawlagi/.

- `index.html` — the page, with the Chinese copy kept inline as the no-JS fallback and the language switcher in the navigation
- `assets/css/style.css` — the theme, with the accent colour defined once as `--accent` (currently `#b2aeff`)
- `assets/js/i18n.js` — the i18n engine: locale detection, persistence, translation of text, HTML and attributes, and README link targets
- `assets/js/i18n/zh-CN.js`, `en.js`, `ja.js`, `ko.js`, `es.js` — one dictionary per locale; every visible string is a key in all five
- `assets/js/main.js` — nav, product-tour tabs, copy buttons, optional GitHub star/fork counts and localized UI labels
- `assets/screenshots/` — the flow screenshots used by the hero and the tour
- `assets/logo.svg` — the brand mark, copied from `frontend/public/brand/logo.svg`
- `assets/og-image.png` — the social preview image, copied from `frontend/public/brand/og-image.png`
- `preview/` — local verification screenshots (not linked from the page)

## Languages and i18n

The site ships one page for five locales: **简体中文 (zh-CN, the source language), English (en), 日本語 (ja), 한국어 (ko) and Español (es)**. The page loads with Chinese copy already in the HTML, then `i18n.js` applies the active locale to every element that carries an i18n key. This is the single-page approach: there are no per-locale HTML files to keep in sync, the URL stays stable, and a reader without JavaScript still gets a complete, readable Chinese page.

Copy lives in the five dictionaries under `assets/js/i18n/`. The HTML carries the same Chinese strings as the initial state, so JavaScript failure or a blocked script never leaves keys or blank sections on screen. When the page is served with JavaScript, the dictionaries are the source of truth and the inline Chinese is only the fallback. English, Japanese, Korean and Spanish are entirely dictionary-driven.

The engine walks three attributes:

- `data-i18n="key"` — replaces `textContent` with the translated plain text.
- `data-i18n-html="key"` — replaces `innerHTML`; used where a string contains inline `<code>`, `<strong>`, `<br>` or `<b>`.
- `data-i18n-attr="attribute:key;attribute:key"` — updates attributes such as `alt`, `aria-label` and the `content` of meta tags such as the description, Open Graph and Twitter cards.

Two further hooks are specific to this page:

- `[data-caption-key]` — the five product-tour captions are in the HTML and translated through `data-i18n-html`; `main.js` shows and hides them, so switching tabs never leaves untranslated text behind.
- `[data-readme-link]` — the footer README link is rebased at run time to the reader's language: `README.md` for zh-CN, `README.en.md` for en, `README.ja.md` for ja, `README.ko.md` for ko and `README.es.md` for es. The `docs/*.md` links intentionally stay unchanged because those documents are not localized.

On every load the engine chooses the locale in this order: a valid value in `localStorage` under `crawlagi.site.locale`, then the first matching tag from `navigator.languages` (falling back to `navigator.language`), then zh-CN. Any `zh`, `zh-*`, `en`, `en-*`, `ja`, `ja-*`, `ko`, `ko-*`, `es` or `es-*` tag maps to the matching dictionary; unsupported and unknown tags fall back to zh-CN. Choosing a language in the switcher stores it, updates `<html lang>`, `<title>`, the description and social meta tags, the selected option and the README target, then re-applies all of the above. The active state is the `<select>` value.

The switcher is a native `<select>` at the end of the navigation links, so it is visible in the desktop nav and inside the opened mobile menu without a second control to maintain. It is hidden in the no-JS fallback because the inline head script adds `html.js` only when JavaScript runs; changing a control that could not change the page would be misleading.

## Add a language

1. Copy `assets/js/i18n/en.js` to `assets/js/i18n/<code>.js`, register the new code with `window.CrawlAGII18n.register("<code>", { ... })`, and translate every key without leaving empty strings.
2. Add the locale to `LOCALES` in `assets/js/i18n.js`, with its label and README filename, and extend `normalizeLocale` so its language tags map to the new code.
3. Add an `<option>` to `#langSelect` in `index.html` with the native language name as its label, and add the dictionary script before `main.js`.
4. Add `README.<code>.md` to the repository if the footer README link should point at it.
5. Preview and check the new locale at both 390 px and 1440 px, including the tour tabs, the mobile menu and the persisted selection.

## Preview locally

```bash
python -m http.server 4173 --directory site
# open http://127.0.0.1:4173/
```

Use the switcher or set the stored value to preview a specific locale across reloads:

```javascript
localStorage.setItem("crawlagi.site.locale", "ja");
```

## Deploy

Pushed changes under `site/` on `main` are published by `.github/workflows/pages.yml` (`actions/upload-pages-artifact` + `actions/deploy-pages`).

One-time setup in the repository: **Settings → Pages → Build and deployment → Source = GitHub Actions**.

## Refreshing the assets

Screenshots in `assets/screenshots/` are real captures from the FPV parts-collection campaigns (flows 83–86 plus the FPV tutorial/shop crawl): `hero.webp` (the flows list filtered to FPV), `flow-collection.webp` (采集FPV零件实拍图URL), `flow-keywords.webp`, `flow-data.webp` (FPV教程步骤抽取, the Data tab with ECharts), `flow-report.webp` and `flow-roles-dark.png`. Keep replacements at about 1200 × 750.

Copy the brand files again from `frontend/public/brand/` when the brand changes: `logo.svg` over `assets/logo.svg` (the favicon uses the same file) and `og-image.png` over `assets/og-image.png`. The brand accent in the app is violet at hue 285: `#b2aeff` for highlights on dark, `#5d4fb9` for filled buttons, `#f7be2b` for the warm spark. Change `--accent`, `--accent-strong` and `--hot` at the top of `style.css` if the brand values move.

The star/fork fetch in `main.js` is optional: it calls the GitHub API for `LIRUILONGS/crawlagi`, and on failure, an offline preview or a rate limit the page keeps its static fallbacks (`—` in the hero, `GitHub` in the nav). This is independent of the locale; the README link target is the only GitHub URL the locale switcher changes.
