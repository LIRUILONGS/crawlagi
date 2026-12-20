# Promo cards

Social cards for Xiaohongshu (小红书) and Douyin (抖音), built from the live-app FPV screenshots in `site/assets/screenshots/`.

- `cards.html` — the source. Eight cards (cover, how it works, capture tools, records, keywords, report, dataset, call to action): markup, CSS layout and the copy in one `CARDS` array. It loads the bundled Noto Sans SC and the site screenshots by relative path.
- `render.cjs` — Playwright renderer. `node promo/render.cjs` writes `xiaohongshu/*.png` (1080×1440) and `douyin/*.png` (1080×1920), prints per-card layout metrics and fails loudly on overflow.
- `小红书文案.md` / `抖音文案.md` — post titles, body copy, hashtags and posting notes.
- `xiaohongshu/`, `douyin/` — the rendered cards, numbered in posting order (the `01-cover.png` is the cover).
- `xiaohongshu.zip`, `douyin.zip` — the same directories zipped for upload.

To change the copy or swap a screenshot, edit `CARDS` in `cards.html` — or replace the file under `site/assets/screenshots/` — and run `node promo/render.cjs`. Playwright comes from the frontend `node_modules`.
