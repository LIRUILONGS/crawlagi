// Renders the tech blog markdown into a WeChat-friendly HTML file: the editor strips
// <style> and classes, so every rule is written inline on the element it styles.
const fs = require('fs');
const path = require('path');
const { pathToFileURL } = require('url');

const HERE = __dirname;
const SRC = path.join(HERE, 'crawlagi-tech-blog.md');
const OUT = path.join(HERE, 'crawlagi-tech-blog-wechat.html');

const styles = {
    h1: 'font-size:24px;font-weight:700;line-height:1.4;color:#1f1f1f;margin:0 0 18px;',
    h2: 'font-size:20px;font-weight:700;color:#1f1f1f;margin:30px 0 14px;padding-left:12px;border-left:4px solid #5d4fb9;line-height:1.4;',
    h3: 'font-size:17px;font-weight:700;color:#5d4fb9;margin:22px 0 10px;line-height:1.5;',
    p: 'font-size:15px;line-height:1.85;color:#333;margin:12px 0;letter-spacing:0.3px;',
    li: 'font-size:15px;line-height:1.85;color:#333;margin:5px 0;',
    ul: 'padding-left:22px;margin:10px 0;',
    ol: 'padding-left:22px;margin:10px 0;',
    pre: 'background:#f6f5fb;color:#2b2b3d;padding:14px 16px;border-radius:8px;font-size:13px;line-height:1.65;white-space:pre-wrap;word-break:break-all;margin:14px 0;font-family:Menlo,Consolas,Monaco,monospace;overflow-x:auto;',
    code: 'background:#f3f0ff;color:#5d4fb9;padding:2px 6px;border-radius:4px;font-size:13px;font-family:Menlo,Consolas,Monaco,monospace;',
    table: 'width:100%;border-collapse:collapse;font-size:13px;margin:14px 0;',
    th: 'border:1px solid #e4e1f5;padding:7px 9px;text-align:left;background:#f6f5fb;color:#333;',
    td: 'border:1px solid #e4e1f5;padding:7px 9px;text-align:left;color:#333;vertical-align:top;',
    blockquote: 'border-left:3px solid #b2aeff;background:#f8f7ff;padding:10px 14px;margin:14px 0;color:#555;font-size:14px;line-height:1.7;',
    img: 'max-width:100%;height:auto;display:block;margin:14px auto;border-radius:8px;',
    a: 'color:#5d4fb9;word-break:break-all;',
    hr: 'border:none;border-top:1px dashed #ddd;margin:26px 0;',
    strong: 'color:#1f1f1f;',
};

const style = (tag, base) => `${base} style="${styles[tag]}">`;

function inline(md) {
    return md
        .replace(/<h1>/g, style('h1', '<h1'))
        .replace(/<h2>/g, style('h2', '<h2'))
        .replace(/<h3>/g, style('h3', '<h3'))
        .replace(/<p>/g, style('p', '<p'))
        .replace(/<li>/g, style('li', '<li>'))
        .replace(/<ul>/g, style('ul', '<ul'))
        .replace(/<ol>/g, style('ol', '<ol'))
        .replace(/<pre>/g, style('pre', '<pre'))
        .replace(/<code>/g, style('code', '<code'))
        .replace(/<table>/g, style('table', '<table'))
        .replace(/<th>/g, style('th', '<th'))
        .replace(/<td>/g, style('td', '<td'))
        .replace(/<blockquote>/g, style('blockquote', '<blockquote'))
        .replace(/<img /g, '<img style="' + styles.img + '" ')
        .replace(/<a /g, '<a style="' + styles.a + '" ')
        .replace(/<hr\s*\/?>/g, '<hr style="' + styles.hr + '" />')
        .replace(/<strong>/g, '<strong style="' + styles.strong + '">')
        .replace(/<pre style="([^"]*)"><code[^>]*>/g, '<pre style="$1"><code style="background:transparent;color:inherit;padding:0;font-size:inherit;">');
}

(async () => {
    const { marked } = await import(pathToFileURL(path.join(HERE, '..', '..', 'frontend', 'node_modules', 'marked', 'lib', 'marked.esm.js')).href);
    const md = fs.readFileSync(SRC, 'utf-8');
    const html = inline(marked.parse(md, { gfm: true }));
    const doc = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>让 16 个 AI 替我爬数据：我开源了多 Agent 爬虫 CrawlAGI</title>
</head>
<body style="margin:0;padding:0;background:#ffffff;">
<section style="max-width:680px;margin:0 auto;padding:24px 18px 40px;font-family:-apple-system,BlinkMacSystemFont,'PingFang SC','Microsoft YaHei',sans-serif;color:#333;word-break:break-word;">
${html}
</section>
</body>
</html>
`;
    fs.writeFileSync(OUT, doc, 'utf-8');
    console.log('wrote', OUT, doc.length, 'bytes');
})().catch((error) => {
    console.error(error);
    process.exit(1);
});
