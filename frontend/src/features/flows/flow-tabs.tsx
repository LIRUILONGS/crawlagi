import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';

import { ScrollArea, ScrollBar } from '@/components/ui/scroll-area';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import FlowAgents from '@/features/flows/agents/flow-agents';
import FlowCollection from '@/features/flows/collection/flow-collection';
import FlowKeywords from '@/features/flows/collection/flow-keywords';
import FlowDashboard from '@/features/flows/dashboard/flow-dashboard';
import FlowDataset from '@/features/flows/dataset/flow-dataset';
import FlowFiles from '@/features/flows/files/flow-files';
import FlowAssistantMessages from '@/features/flows/messages/flow-assistant-messages';
import FlowAutomationMessages from '@/features/flows/messages/flow-automation-messages';
import FlowScreenshots from '@/features/flows/screenshots/flow-screenshots';
import FlowTasks from '@/features/flows/tasks/flow-tasks';
import FlowTools from '@/features/flows/tools/flow-tools';
import { useBreakpoint } from '@/hooks/use-breakpoint';

interface FlowTabsProps {
    activeTab: string;
    onTabChange: (tab: string) => void;
}

function FlowTabs({ activeTab, onTabChange }: FlowTabsProps) {
    const { t } = useTranslation();
    const { isDesktop } = useBreakpoint();

    const previousActiveTabRef = useRef<string>(activeTab);

    useEffect(() => {
        if (activeTab === previousActiveTabRef.current) {
            return;
        }

        previousActiveTabRef.current = activeTab;
    }, [activeTab]);

    return (
        <Tabs
            className="flex size-full flex-col"
            onValueChange={onTabChange}
            value={activeTab}
        >
            <div className="max-w-full pr-4">
                <ScrollArea className="w-full pb-3">
                    <TabsList className="flex w-fit">
                        {!isDesktop && <TabsTrigger value="automation">{t('flows.tabs.automation')}</TabsTrigger>}
                        {!isDesktop && <TabsTrigger value="assistant">{t('flows.tabs.assistant')}</TabsTrigger>}
                        {!isDesktop && <TabsTrigger value="dashboard">{t('flows.tabs.overview')}</TabsTrigger>}
                        <TabsTrigger value="collection">{t('flows.tabs.collection')}</TabsTrigger>
                        <TabsTrigger value="keywords">{t('flows.tabs.keywords')}</TabsTrigger>
                        <TabsTrigger value="tasks">{t('flows.tabs.tasks')}</TabsTrigger>
                        <TabsTrigger value="agents">{t('flows.tabs.agents')}</TabsTrigger>
                        <TabsTrigger value="tools">{t('flows.tabs.searches')}</TabsTrigger>
                        <TabsTrigger value="dataset">{t('flows.tabs.data')}</TabsTrigger>
                        <TabsTrigger value="files">{t('flows.tabs.files')}</TabsTrigger>
                        <TabsTrigger value="screenshots">{t('flows.tabs.screenshots')}</TabsTrigger>
                    </TabsList>
                    <ScrollBar orientation="horizontal" />
                </ScrollArea>
            </div>

            {!isDesktop && (
                <TabsContent
                    className="mt-1 flex-1 overflow-auto"
                    value="automation"
                >
                    <FlowAutomationMessages className="pr-4" />
                </TabsContent>
            )}
            {!isDesktop && (
                <TabsContent
                    className="mt-1 flex-1 overflow-auto"
                    value="assistant"
                >
                    <FlowAssistantMessages className="pr-4" />
                </TabsContent>
            )}
            {!isDesktop && (
                <TabsContent
                    className="mt-1 flex-1 overflow-auto pr-4"
                    value="dashboard"
                >
                    <FlowDashboard />
                </TabsContent>
            )}

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="collection"
            >
                <FlowCollection />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="keywords"
            >
                <FlowKeywords />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="tasks"
            >
                <FlowTasks />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="agents"
            >
                <FlowAgents />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="tools"
            >
                <FlowTools />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="dataset"
            >
                <FlowDataset />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="files"
            >
                <FlowFiles />
            </TabsContent>

            <TabsContent
                className="mt-1 flex-1 overflow-auto pr-4"
                value="screenshots"
            >
                <FlowScreenshots />
            </TabsContent>
        </Tabs>
    );
}

export default FlowTabs;
