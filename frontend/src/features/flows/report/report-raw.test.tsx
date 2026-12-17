import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/shared/markdown', () => ({
    default: ({ children }: { children: string }) => <div data-slot="probe-markdown">{children}</div>,
}));

import ReportRaw from './report-raw';

describe('ReportRaw', () => {
    it('shows the reporter markdown immediately, without a toggle to open', () => {
        render(<ReportRaw content={'## Collected pages\n\nBody paragraph from the reporter.'} />);

        expect(screen.getByRole('heading', { name: 'Report' })).toBeInTheDocument();
        expect(screen.getByText(/Body paragraph from the reporter/)).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'Raw report' })).not.toBeInTheDocument();
    });

    it('drops the backend-appended computed coverage section from the narrative', () => {
        render(
            <ReportRaw
                content={
                    '## Scope\n\nScope paragraph.\n\n## Coverage (computed)\n\nDuplicate computed table.\n\n## Gaps\n\nGap paragraph.'
                }
            />,
        );

        expect(screen.getByText(/Scope paragraph/)).toBeInTheDocument();
        expect(screen.getByText(/Gap paragraph/)).toBeInTheDocument();
        expect(screen.queryByText(/Duplicate computed table/)).not.toBeInTheDocument();
    });
});
