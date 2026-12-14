import { ChevronDown } from 'lucide-react';
import { useState } from 'react';

import Markdown from '@/components/shared/markdown';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { cn } from '@/lib/utils';

interface ReportRawProps {
    content: string;
}

function ReportRaw({ content }: ReportRawProps) {
    const [isOpen, setIsOpen] = useState(false);

    return (
        <section aria-labelledby="report-raw-heading">
            <h2
                className="sr-only"
                id="report-raw-heading"
            >
                Raw report
            </h2>
            <Collapsible
                onOpenChange={setIsOpen}
                open={isOpen}
            >
                <CollapsibleTrigger asChild>
                    <Button
                        aria-expanded={isOpen}
                        className="w-full justify-between"
                        type="button"
                        variant="outline"
                    >
                        <span>Raw report</span>
                        <ChevronDown className={cn('size-4 transition-transform', isOpen && 'rotate-180')} />
                    </Button>
                </CollapsibleTrigger>
                <CollapsibleContent>
                    <div className="prose prose-slate dark:prose-invert mt-4 max-w-none">
                        <Markdown>{content}</Markdown>
                    </div>
                </CollapsibleContent>
            </Collapsible>
        </section>
    );
}

export default ReportRaw;
