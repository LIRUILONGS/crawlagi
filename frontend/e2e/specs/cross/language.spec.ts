import { expect, test } from '../../fixtures/test.ts';
import { expectCleanPage } from '../../helpers/errors.ts';
import { flowsCassette } from '../../mocks/cassettes/flows.ts';

test.describe('interface language', { tag: '@cross' }, () => {
    test.use({ cassette: flowsCassette() });

    test('switches to Chinese from the account menu and keeps the pick after a reload', async ({
        page,
        pageErrorLog,
    }) => {
        await page.goto('/flows');
        await expect(page.locator('html')).toHaveAttribute('lang', 'en');

        await page.getByRole('button', { name: /admin@crawlagi\.com/ }).click();
        await page.getByRole('menuitem', { name: /Language/ }).click();
        await page.getByRole('menuitem', { name: '简体中文' }).click();

        await expect(page.locator('html')).toHaveAttribute('lang', 'zh-CN');
        expect(await page.evaluate(() => window.localStorage.getItem('crawlagi.locale'))).toBe('zh-CN');

        await page.getByRole('button', { name: /admin@crawlagi\.com/ }).click();
        await page.getByRole('menuitem', { name: '个人资料' }).click();
        await expect(page.getByRole('heading', { name: '界面语言' })).toBeVisible();

        await page.reload();
        await expect(page.locator('html')).toHaveAttribute('lang', 'zh-CN');
        await expect(page.getByRole('heading', { name: '界面语言' })).toBeVisible();

        expectCleanPage(pageErrorLog);
    });
});
