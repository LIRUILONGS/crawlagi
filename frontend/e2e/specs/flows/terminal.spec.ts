import { expect, test } from '../../fixtures/test.ts';
import { expectCleanPage } from '../../helpers/errors.ts';
import { readTerminalBuffer } from '../../helpers/terminal.ts';
import { flowsCassette, TERMINAL_OUTPUT } from '../../mocks/cassettes/flows.ts';

test.describe('flow collection sandbox output', { tag: '@flows' }, () => {
    test.use({ cassette: flowsCassette() });

    test('renders the sandbox output readable through the xterm buffer', async ({ page, pageErrorLog }) => {
        await page.goto('/flows');
        await page.getByRole('row', { name: /E2E Alpha/ }).click();

        // Collection is the default side tab; its terminal output sits in a collapsed section.
        await page.getByRole('button', { name: 'Sandbox output' }).click();

        await expect(page.locator('.xterm')).toBeVisible();
        await expect(async () => {
            expect(await readTerminalBuffer(page)).toContain(TERMINAL_OUTPUT);
        }).toPass();
        expect(await readTerminalBuffer(page)).toContain('uname -a');
        expectCleanPage(pageErrorLog);
    });
});
