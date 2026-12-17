import type { TaskFragmentFragment } from '@/graphql/types';

const COMPUTED_COVERAGE_HEADING = /^##\s+Coverage \(computed\)\s*$/;
const SECTION_BOUNDARY = /^(?:#{1,6}\s+|---+\s*$)/;

// The reporter's result is the campaign markdown plus a backend-appended computed coverage
// section. The page renders its own computed table, so that appended section is dropped.
export const stripComputedCoverage = (markdown: string): string => {
    const kept: Array<string> = [];
    let skipping = false;

    for (const line of markdown.split('\n')) {
        if (COMPUTED_COVERAGE_HEADING.test(line)) {
            skipping = true;

            continue;
        }

        if (skipping) {
            if (!SECTION_BOUNDARY.test(line)) {
                continue;
            }

            skipping = false;
        }

        kept.push(line);
    }

    return kept.join('\n').trim();
};

export const taskResultsMarkdown = (tasks: Array<TaskFragmentFragment> | null): string =>
    [...(tasks ?? [])]
        .sort((left, right) => Number(left.id) - Number(right.id))
        .map((task) => task.result?.trim() ?? '')
        .filter((result) => result !== '')
        .join('\n\n---\n\n');
