const path = require('path');
const fs = require('fs');
const { chromium } = require(path.join(__dirname, '..', 'frontend', 'node_modules', '@playwright', 'test'));

const ROOT = path.resolve(__dirname, '..');
const PAGE = 'file:///' + path.join(ROOT, 'promo', 'cards.html').replace(/\\/g, '/');

const FORMATS = [
    { key: 'xhs', dir: 'xiaohongshu', width: 1080, height: 1440 },
    { key: 'dy', dir: 'douyin', width: 1080, height: 1920 },
];

(async () => {
    const browser = await chromium.launch();
    const context = await browser.newContext({ viewport: { width: 1080, height: 1440 }, deviceScaleFactor: 1 });
    const page = await context.newPage();
    await page.goto(PAGE, { waitUntil: 'load' });

    let total = 0;
    for (const format of FORMATS) {
        const outDir = path.join(ROOT, 'promo', format.dir);
        fs.mkdirSync(outDir, { recursive: true });
        const info = await page.evaluate((f) => window.renderCards(f), format.key);
        await page.evaluate(() => document.fonts.ready);
        console.log(format.key, 'cards', info.count, 'font-loaded', info.font);

        const cards = await page.locator('.card').all();
        for (let i = 0; i < cards.length; i += 1) {
            const card = cards[i];
            const id = await card.getAttribute('data-id');
            const metrics = await card.evaluate((el) => {
                const shot = el.querySelector('.shot img');
                const h1 = el.querySelector('h1');
                return {
                    overflowX: el.scrollWidth - el.clientWidth,
                    overflowY: el.scrollHeight - el.clientHeight,
                    h1Height: Math.round(h1.getBoundingClientRect().height),
                    shotHeight: shot ? Math.round(shot.getBoundingClientRect().height) : 0,
                    imageNatural: shot ? shot.naturalWidth : 0,
                };
            });
            await card.screenshot({ path: path.join(outDir, `${id}.png`) });
            total += 1;
            console.log(`  ${format.key} ${id}`, JSON.stringify(metrics));
            if (metrics.overflowX > 0 || metrics.overflowY > 0) {
                console.log('  !! overflow', id);
            }
        }
    }
    await browser.close();
    console.log('total', total);
})().catch((error) => {
    console.error(error);
    process.exit(1);
});
