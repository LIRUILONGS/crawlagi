import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/shared/markdown', () => ({
    default: ({ children }: { children: string }) => <div data-slot="probe-markdown">{children}</div>,
}));

import ReportRaw from './report-raw';

describe('ReportRaw', () => {
    it('reveals the raw markdown only after the toggle is opened', async () => {
        const user = userEvent.setup({ delay: null });

        render(<ReportRaw content={'## Collected pages\n\nBody paragraph from the reporter.'} />);

        expect(screen.queryByText(/Body paragraph from the reporter/)).not.toBeInTheDocument();

        await user.click(screen.getByRole('button', { name: 'Raw report' }));

        expect(await screen.findByText(/Body paragraph from the reporter/)).toBeInTheDocument();
    });
});
