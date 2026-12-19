# CrawlAGI website (GitHub Pages)

Static, self-contained landing page for CrawlAGI — plain HTML, CSS and JS, no build step and no external CDN. The canonical repository is https://github.com/LIRUILONGS/crawlagi and the published site is https://liruilongs.github.io/crawlagi/.

- `index.html` — the page
- `assets/css/style.css` — the theme, with the accent colour defined once as `--accent` (currently `#b2aeff`)
- `assets/js/main.js` — nav, product-tour tabs, copy buttons, optional GitHub star/fork counts
- `assets/screenshots/` — the flow screenshots used by the hero and the tour
- `assets/logo.svg` — the brand mark, copied from `frontend/public/brand/logo.svg`
- `assets/og-image.png` — the social preview image, copied from `frontend/public/brand/og-image.png`
- `preview/` — local verification screenshots (not linked from the page)

## Preview locally

```bash
python -m http.server 4173 --directory site
# open http://127.0.0.1:4173/
```

## Deploy

Pushed changes under `site/` on `main` are published by `.github/workflows/pages.yml` (`actions/upload-pages-artifact` + `actions/deploy-pages`).

One-time setup in the repository: **Settings → Pages → Build and deployment → Source = GitHub Actions**.

## Refreshing the assets

Screenshots in `assets/screenshots/` are placeholders right now. Replace them with real captures from the rebuilt app at about 1200 × 750: `hero.webp` (flows list), `flow-collection.webp`, `flow-keywords.webp`, `flow-data.webp` (the Data tab with ECharts), `flow-report.webp` and `flow-roles-dark.png`.

Copy the brand files again from `frontend/public/brand/` when the brand changes: `logo.svg` over `assets/logo.svg` (the favicon uses the same file) and `og-image.png` over `assets/og-image.png`. The brand accent in the app is violet at hue 285: `#b2aeff` for highlights on dark, `#5d4fb9` for filled buttons, `#f7be2b` for the warm spark. Change `--accent`, `--accent-strong` and `--hot` at the top of `style.css` if the brand values move.

The star/fork fetch in `main.js` is optional: it calls the GitHub API for `LIRUILONGS/crawlagi`, and on failure, an offline preview or a rate limit the page keeps its static fallbacks (`—` in the hero, `GitHub` in the nav).
