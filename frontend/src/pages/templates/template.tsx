import type { ReactNode } from 'react';

import { skipToken, useQuery } from '@apollo/client/react';
import { ChevronDown, Ellipsis, FileSymlink, FileText, LayoutTemplate, Pencil, Save, Trash } from 'lucide-react';
import { useCallback, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useParams } from 'react-router-dom';
import { toast } from 'sonner';
import { z } from 'zod';

import { AppHeader, AppHeaderAction, AppHeaderActions, AppHeaderContent } from '@/components/layouts/app/app-header';
import ConfirmationDialog from '@/components/shared/confirmation-dialog';
import {
    DetailNavigationButtons,
    DetailNavigationSheet,
    DetailNavigationToolbar,
} from '@/components/shared/detail-navigation';
import { DetailSplitLayout } from '@/components/shared/detail-split-layout';
import { ErrorState } from '@/components/shared/error-state';
import { InlineEditInput, useInlineEdit } from '@/components/shared/inline-edit';
import { type EditorViewMode, EditorViewModeToggle, MarkdownEditorField } from '@/components/shared/markdown-editor';
import { UnsavedChangesDialog, useUnsavedChangesGuard } from '@/components/shared/unsaved-changes';
import { Badge } from '@/components/ui/badge';
import { Breadcrumb, BreadcrumbItem, BreadcrumbList, BreadcrumbPage } from '@/components/ui/breadcrumb';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Spinner } from '@/components/ui/spinner';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { useTemplateDetailNavigation } from '@/features/templates/use-template-detail-navigation';
import { FlowTemplateDocument } from '@/graphql/types';
import { useAppForm } from '@/hooks/use-app-form';
import { useBreakpoint } from '@/hooks/use-breakpoint';
import { isNotFoundError } from '@/lib/errors';
import i18n from '@/lib/i18n';
import { routes } from '@/lib/routes';
import { cn } from '@/lib/utils';
import { type Template, useTemplates } from '@/providers/templates-provider';

// Mirrors the limits in backend/pkg/graph/context.go.
const MAX_TEMPLATE_TITLE_LENGTH = 255;
const MAX_TEMPLATE_TEXT_LENGTH = 65536;

export const formSchema = z.object({
    // The text is a document: it is sent as it was written, the line break it ends with included, and the
    // limit counts all of it, as the mutation does.
    text: z
        .string()
        .refine((value) => value.trim() !== '', { error: () => i18n.t('templates.form.textRequired') })
        .refine((value) => [...value].length <= MAX_TEMPLATE_TEXT_LENGTH, {
            error: () => i18n.t('templates.form.textTooLong', { count: MAX_TEMPLATE_TEXT_LENGTH }),
        }),
    title: z
        .string()
        .trim()
        .min(1, { error: () => i18n.t('templates.form.titleRequired') })
        .refine((value) => [...value].length <= MAX_TEMPLATE_TITLE_LENGTH, {
            error: () => i18n.t('templates.form.titleTooLong', { count: MAX_TEMPLATE_TITLE_LENGTH }),
        }),
});

type FormValues = z.infer<typeof formSchema>;

const PRESET_TEMPLATES: { text: string; title: string }[] = [
    {
        text: `Collect keywords from a site: {{SEED_URL}}

Action plan:
1. Scope: confirm the registrable host, the start paths, and the maximum page budget
2. Crawl: walk the site breadth-first with same_host enabled, respect_robots enabled, and a delay between requests
3. Read: fetch the markdown body of every page the crawl keeps and drop navigation and boilerplate
4. Extract: pull candidate terms from titles, leads and body text, and record the pages they came from
5. Weigh: give every term a 0..1 weight from where it appears and how often
6. Report: a keyword table with weights, the source mix per term, evidence links, and the pages the crawl skipped`,
        title: 'Site Keyword Collection',
    },
    {
        text: `Track which terms are trending across a news site this campaign: {{SEED_URL}}

Action plan:
1. Scope: the site's section or tag paths to crawl, and the publication window to keep
2. Crawl: walk recent articles within the page and depth budget, staying on the registrable host
3. Read: capture the title, lead, published_at and language of each article
4. Extract: pull the terms that recur across today's and this week's stories
5. Weigh: rank terms by how many recent articles carry them and how close to the title they appear
6. Report: a keyword table with weights, the articles behind each term, evidence links, and the gaps where the crawl was cut short`,
        title: 'News Trend Watch',
    },
    {
        text: `Collect product and price signals from a store: {{SEED_URL}}

Action plan:
1. Scope: the category and product paths to crawl, and the currency the store quotes
2. Crawl: walk the catalogue within the page and depth budget, staying on the registrable host
3. Read: capture the product name, price, availability and last-updated marker on each page
4. Extract: pull the terms that name products, brands and price bands
5. Weigh: rank terms by how many listings carry them and how central they are in the title
6. Report: a keyword table with weights, the source mix of category and product pages, evidence links, and the pages the budget skipped`,
        title: 'Product & Pricing Watch',
    },
    {
        text: `Harvest the content of a documentation site: {{SEED_URL}}

Action plan:
1. Scope: the version and language paths to keep, and the page budget
2. Crawl: walk the table of contents breadth-first, staying on the registrable host and respecting robots.txt
3. Read: capture the page title, section trail, language and content hash of each page
4. Extract: pull the terms that name features, commands and configuration keys
5. Weigh: rank terms by how many sections carry them and whether the page is a reference page
6. Report: a coverage table of sections crawled, a keyword table with weights, evidence links, and the sections left out of budget`,
        title: 'Documentation Harvest',
    },
    {
        text: `Collect announcements and release notes from a competitor site: {{SEED_URL}}

Action plan:
1. Scope: the news, blog and changelog paths to crawl, and the window of interest
2. Crawl: walk those paths within the page and depth budget, staying on the registrable host
3. Read: capture the title, published_at and excerpt of each announcement
4. Extract: pull the terms that recur in announcements but are absent from the baseline set
5. Weigh: rank terms by novelty, recency and prominence in the title
6. Report: a keyword table with weights, the source mix of blog and changelog pages, evidence links, and the announcements left out of budget`,
        title: 'Competitor Announcement Monitor',
    },
    {
        text: `Collect recurring terms from a community or forum: {{SEED_URL}}

Action plan:
1. Scope: the boards or tags to crawl, and the time window of posts to keep
2. Crawl: walk threads within the page and depth budget, staying on the registrable host
3. Read: capture the thread title, post date, reply count and language
4. Extract: pull the terms that recur across threads and the vocabulary specific to this community
5. Weigh: rank terms by thread count, reply volume and title prominence
6. Report: a keyword table with weights, the source mix across boards, evidence links, and the threads the budget skipped`,
        title: 'Community Discussion Signals',
    },
    {
        text: `Collect demand signals from job listings: {{SEED_URL}}

Action plan:
1. Scope: the search paths or categories to crawl, and the posting window
2. Crawl: walk the listings within the page and depth budget, staying on the registrable host
3. Read: capture the job title, company, location, posted_at and language of each listing
4. Extract: pull the skills and terms that recur in the listings
5. Weigh: rank terms by how many listings carry them and whether they sit in the title
6. Report: a keyword table with weights, the source mix across categories, evidence links, and the listings left out of budget`,
        title: 'Job Demand Signals',
    },
    {
        text: `Compare term frequency across regional sources: {{SEED_URLS}}

Action plan:
1. Scope: two to five seed sites, each pinned to its own registrable host
2. Crawl: walk every seed within one shared page budget, keeping same_host per site
3. Read: capture the title, language and published_at of each page
4. Extract: pull the terms that appear in more than one region and the terms unique to one
5. Weigh: rank terms by cross-region frequency and by how early they appear on the page
6. Report: a keyword table with weights per region, the source mix per term, evidence links, and the gaps where a site was under budget`,
        title: 'Regional Source Comparison',
    },
    {
        text: `Review how current a site's content is: {{SEED_URL}}

Action plan:
1. Scope: the sections to crawl, and the expected refresh cadence for each
2. Crawl: walk the site within the page and depth budget, staying on the registrable host
3. Read: capture the published_at, updated_at and content hash of every page
4. Identify: group the pages that look stale for their section, and the pages that changed since the last campaign
5. Weigh: rank sections by the share of stale pages and the age of the newest update
6. Report: a coverage table of sections crawled, a keyword table with weights, evidence links, and the sections left out of budget`,
        title: 'Content Freshness Review',
    },
    {
        text: `Consolidate collected pages into one ranked keyword report: {{CAMPAIGN_NAME}}

Action plan:
1. Scope: the pages already collected in this campaign, and the terms to rank
2. Deduplicate: merge terms that differ only by case, spacing or plural form, and keep the strongest weight
3. Weigh: combine title, lead and body signals into one 0..1 weight per term
4. Group: attribute every term to the section and source it came from
5. Verify: check each term against the pages that carry it, and drop the ones with no evidence
6. Report: a keyword table with weights, the source mix, evidence links, and the gaps where the collection stopped short`,
        title: 'Keyword Ranking & Report',
    },
];


const renderTemplateItem = (item: Template, isCurrent: boolean): ReactNode => (
    <span className={cn('min-w-0 flex-1 truncate', isCurrent && 'font-medium')}>{item.title}</span>
);

// One React element serves every `/templates/:templateId`, so without a key the form instance — which sets
// `keepDirtyValues` so a subscription resync cannot wipe an unsaved body — carried one template's edited text
// onto the next template and Save wrote it to the wrong row. Keying by id gives each entity its own form, the
// way knowledge.tsx already keys <KnowledgeForm>. It also stops `/templates/new` inheriting an abandoned draft.
function Template() {
    const { templateId } = useParams<{ templateId?: string }>();

    return (
        <TemplateForm
            key={templateId ?? 'new'}
            templateId={templateId}
        />
    );
}

function TemplateForm({ templateId }: { templateId?: string }) {
    const navigate = useNavigate();
    const { createTemplate, deleteTemplate, updateTemplate } = useTemplates();
    const { t } = useTranslation();

    const { isDesktop, isMobile } = useBreakpoint();
    const isNew = templateId === 'new';

    const templateNav = useTemplateDetailNavigation(isNew ? null : templateId);

    const [expandedPresetIndex, setExpandedPresetIndex] = useState<null | number>(null);
    const [isPresetsOpen, setIsPresetsOpen] = useState(false);
    const [isReplaceConfirmOpen, setIsReplaceConfirmOpen] = useState(false);
    const [isSaving, setIsSaving] = useState(false);
    const [pendingPreset, setPendingPreset] = useState<null | { text: string; title: string }>(null);
    const [isRenaming, setIsRenaming] = useState(false);
    const [isDeleting, setIsDeleting] = useState(false);
    const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);
    const [viewMode, setViewMode] = useState<EditorViewMode>('rich');

    const {
        handleDropdownCloseAutoFocus,
        inputRef: editingInputRef,
        isEditing: isEditingTitle,
        startEdit: handleTemplateRenameStart,
        stopEdit: handleTemplateRenameCancel,
    } = useInlineEdit({ resetKey: templateId });

    const {
        data: templateData,
        error: templateError,
        loading: isLoadingTemplate,
        refetch: refetchTemplate,
    } = useQuery(FlowTemplateDocument, templateId && !isNew ? { variables: { templateId } } : skipToken);

    const template = templateData?.flowTemplate;
    // A real load failure that left nothing to show, as opposed to a genuine not-found: the page
    // renders it as an in-page ErrorState + Retry instead of the "not found" card. Mirrors flow.
    const templateLoadError = templateError && !template && !isNotFoundError(templateError) ? templateError : undefined;

    // `values` re-syncs the form whenever the cache refreshes (an inline rename, a refetch), while
    // `keepDirtyValues` preserves the user's in-flight edits — without it an external re-emit would
    // silently wipe an unsaved body. Mirrors knowledge-form.
    const initialValues = useMemo<FormValues>(
        () => ({
            text: templateData?.flowTemplate?.text ?? '',
            title: templateData?.flowTemplate?.title ?? '',
        }),
        [templateData?.flowTemplate],
    );

    const form = useAppForm<FormValues>({
        defaultValues: initialValues,
        resetOptions: { keepDirtyValues: true },
        schema: formSchema,
        values: initialValues,
    });

    const { control, formState, getValues, handleSubmit: handleFormSubmit, reset, setValue } = form;
    const { isDirty, isValid } = formState;

    const hasUnsavedChanges = isDirty;
    const templateName = templateData?.flowTemplate?.title ?? null;

    const handleTemplateRenameSave = useCallback(async () => {
        const newTitle = editingInputRef.current?.value.trim();
        const template = templateData?.flowTemplate;

        if (!templateId || !newTitle || !template) {
            return;
        }

        if (newTitle === template.title) {
            handleTemplateRenameCancel();

            return;
        }

        setIsRenaming(true);

        try {
            // Send the server's current `text`, not the form's, so renaming the title never persists the
            // user's unsaved body edits — those stay dirty in the form (kept by `keepDirtyValues`) until they save.
            await updateTemplate(templateId, { text: template.text, title: newTitle });
            toast.success(t('templates.toast.renamed'));
            handleTemplateRenameCancel();
        } catch {
            // Error already handled in provider with toast
        } finally {
            setIsRenaming(false);
        }
    }, [editingInputRef, handleTemplateRenameCancel, t, templateId, templateData?.flowTemplate, updateTemplate]);

    const handleTemplateDelete = useCallback(async () => {
        if (!templateId) {
            return;
        }

        setIsDeleting(true);

        try {
            await deleteTemplate(templateId);
            navigate(routes.templates, { replace: true });
        } catch {
            // Error already handled in provider with toast
        } finally {
            setIsDeleting(false);
        }
    }, [templateId, deleteTemplate, navigate]);

    const performSave = useCallback(
        async (values: FormValues): Promise<boolean> => {
            setIsSaving(true);

            try {
                if (isNew) {
                    await createTemplate(values.title, values.text);
                } else if (templateId) {
                    await updateTemplate(templateId, { text: values.text, title: values.title });
                    // See knowledge-form.tsx: the form-level `resetOptions` are merged into every manual
                    // reset, so a post-save reset inherits `keepDirtyValues` unless it opts out.
                    reset(values, { keepDefaultValues: false, keepDirtyValues: false });
                }

                return true;
            } catch {
                // Error already handled in provider with toast
                return false;
            } finally {
                setIsSaving(false);
            }
        },
        [isNew, templateId, createTemplate, updateTemplate, reset],
    );

    const handleSaveFromGuard = useCallback(async (): Promise<boolean> => {
        if (isSaving || !isValid) {
            return false;
        }

        const parsed = formSchema.safeParse(getValues());

        return parsed.success ? performSave(parsed.data) : false;
    }, [getValues, isSaving, isValid, performSave]);

    const guard = useUnsavedChangesGuard({
        isDirty,
        isFormValid: isValid,
        onSave: handleSaveFromGuard,
    });

    const handleSubmit = async (values: FormValues) => {
        if (isSaving) {
            return;
        }

        if ((await performSave(values)) && isNew) {
            // A fresh template stays dirty until we leave; skip the guard's blocker so this post-save
            // navigation doesn't trap the user in the unsaved-changes dialog.
            guard.skipNextBlock();
            navigate(routes.templates);
        }
    };

    const handleApplyPreset = useCallback(
        (preset: { text: string; title: string }) => {
            const current = getValues();
            const hasContent = (current.title?.trim().length ?? 0) > 0 || (current.text?.trim().length ?? 0) > 0;

            if (hasContent) {
                setPendingPreset(preset);
                setIsReplaceConfirmOpen(true);
            } else {
                setValue('title', preset.title, { shouldDirty: true, shouldValidate: true });
                setValue('text', preset.text, { shouldDirty: true, shouldValidate: true });
            }
        },
        [getValues, setValue],
    );

    const handleConfirmReplacePreset = useCallback(() => {
        if (pendingPreset) {
            setValue('title', pendingPreset.title, { shouldDirty: true, shouldValidate: true });
            setValue('text', pendingPreset.text, { shouldDirty: true, shouldValidate: true });
            setPendingPreset(null);
        }
    }, [pendingPreset, setValue]);

    const hasTemplate = !!templateData?.flowTemplate;
    const isTemplatePending = !isNew && !hasTemplate;
    const isTemplateMissing = !isNew && !isLoadingTemplate && !hasTemplate;

    const pageHeader = (
        <>
            <AppHeader>
                <AppHeaderContent>
                    <Breadcrumb className="min-w-0 flex-1">
                        <BreadcrumbList className="min-w-0 flex-nowrap">
                            <BreadcrumbItem className="min-w-0 gap-2">
                                {isEditingTitle && hasTemplate ? (
                                    <InlineEditInput
                                        busy={isRenaming}
                                        className="w-64 max-w-full min-w-0 flex-1"
                                        defaultValue={templateName ?? ''}
                                        inputRef={editingInputRef}
                                        onCancel={handleTemplateRenameCancel}
                                        onSave={handleTemplateRenameSave}
                                        placeholder={t('templates.titlePlaceholder')}
                                    />
                                ) : hasTemplate ? (
                                    <Tooltip>
                                        <TooltipTrigger asChild>
                                            <BreadcrumbPage
                                                className="max-w-64 min-w-0 cursor-text truncate select-none"
                                                onDoubleClick={handleTemplateRenameStart}
                                            >
                                                {templateName ?? t('templates.title')}
                                            </BreadcrumbPage>
                                        </TooltipTrigger>
                                        <TooltipContent>{t('templates.renameTooltip')}</TooltipContent>
                                    </Tooltip>
                                ) : (
                                    <BreadcrumbPage className="min-w-0 truncate">
                                        {isNew ? t('templates.newTemplate') : (templateName ?? t('templates.title'))}
                                    </BreadcrumbPage>
                                )}
                            </BreadcrumbItem>
                        </BreadcrumbList>
                    </Breadcrumb>
                </AppHeaderContent>
                {!isTemplateMissing && (
                    <AppHeaderActions>
                        {!isNew && !isMobile && (
                            <DetailNavigationToolbar<Template>
                                controller={templateNav}
                                renderItem={renderTemplateItem}
                                sheetIcon={<FileText className="size-4" />}
                                sheetTitle={t('templates.titlePlural')}
                            />
                        )}
                        <AppHeaderAction
                            disabled={isTemplatePending || (!isNew && !hasUnsavedChanges)}
                            form="template-form"
                            icon={<Save />}
                            label={isNew ? t('templates.action.create') : t('templates.action.save')}
                            loading={isSaving}
                            type="submit"
                        />
                        <DropdownMenu>
                            <DropdownMenuTrigger asChild>
                                <Button
                                    aria-label={t('templates.templateActions')}
                                    className="size-8 p-0"
                                    variant="ghost"
                                >
                                    <Ellipsis />
                                </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent
                                align="end"
                                className="min-w-24"
                                onCloseAutoFocus={handleDropdownCloseAutoFocus}
                            >
                                {!isNew && (
                                    <>
                                        {isMobile && (
                                            <>
                                                <DropdownMenuItem
                                                    className="cursor-default hover:bg-transparent focus:bg-transparent"
                                                    onSelect={(event) => event.preventDefault()}
                                                >
                                                    <FileText />
                                                    {t('templates.titlePlural')}
                                                    <div className="-my-1.5 -mr-2 ml-auto flex items-center">
                                                        <DetailNavigationButtons<Template>
                                                            controller={templateNav}
                                                            sheetTitle={t('templates.titlePlural')}
                                                            size="sm"
                                                        />
                                                    </div>
                                                </DropdownMenuItem>
                                                <DropdownMenuSeparator />
                                            </>
                                        )}
                                        <DropdownMenuItem
                                            disabled={isTemplatePending}
                                            onClick={handleTemplateRenameStart}
                                        >
                                            <Pencil />
                                            {t('templates.action.rename')}
                                        </DropdownMenuItem>
                                        <DropdownMenuSeparator />
                                    </>
                                )}
                                <DropdownMenuItem
                                    className="cursor-default gap-4 hover:bg-transparent focus:bg-transparent"
                                    onSelect={(event) => event.preventDefault()}
                                >
                                    {t('templates.action.view')}
                                    <EditorViewModeToggle
                                        className="-my-1.5 -mr-2 ml-auto"
                                        mode={viewMode}
                                        onModeChange={setViewMode}
                                        rawTooltip={t('templates.editor.sourceTooltip')}
                                    />
                                </DropdownMenuItem>
                                {!isNew && (
                                    <>
                                        <DropdownMenuSeparator />
                                        <DropdownMenuItem
                                            disabled={isDeleting || isTemplatePending}
                                            onClick={() => setIsDeleteDialogOpen(true)}
                                        >
                                            {isDeleting ? (
                                                <>
                                                    <Spinner variant="circle" />
                                                    {t('templates.action.deleting')}
                                                </>
                                            ) : (
                                                <>
                                                    <Trash />
                                                    {t('templates.action.delete')}
                                                </>
                                            )}
                                        </DropdownMenuItem>
                                    </>
                                )}
                            </DropdownMenuContent>
                        </DropdownMenu>
                    </AppHeaderActions>
                )}
            </AppHeader>
            {isMobile && !isNew && (
                <DetailNavigationSheet<Template>
                    controller={templateNav}
                    renderItem={renderTemplateItem}
                    sheetIcon={<FileText className="size-4" />}
                    sheetTitle={t('templates.titlePlural')}
                />
            )}
        </>
    );

    const presetsList = (onApplied?: () => void) => (
        <div className="flex w-full min-w-0 flex-col gap-2 p-2">
            {PRESET_TEMPLATES.map((preset, index) => (
                <Collapsible
                    className="w-full min-w-0"
                    key={index}
                    onOpenChange={(open) => setExpandedPresetIndex(open ? index : null)}
                    open={expandedPresetIndex === index}
                >
                    <Card className="w-full min-w-0">
                        <div className="flex w-full min-w-0">
                            <Button
                                className={cn(
                                    'h-auto min-w-0 flex-1 justify-start rounded-none rounded-tl-[0.6875rem] px-3 py-2 text-left text-start',
                                    expandedPresetIndex !== index ? 'rounded-bl-[0.6875rem]' : 'whitespace-normal',
                                )}
                                onClick={() => {
                                    handleApplyPreset(preset);
                                    onApplied?.();
                                }}
                                variant="ghost"
                            >
                                <span className={cn('min-w-0', expandedPresetIndex !== index && 'truncate')}>
                                    {preset.title}
                                </span>
                            </Button>
                            <CollapsibleTrigger asChild>
                                <Button
                                    className={cn(
                                        'h-auto shrink-0 rounded-none rounded-tr-[0.6875rem] border-l px-2 py-2',
                                        expandedPresetIndex !== index && 'rounded-br-[0.6875rem]',
                                    )}
                                    variant="ghost"
                                >
                                    <ChevronDown
                                        className={cn(
                                            'transition-transform',
                                            expandedPresetIndex === index && 'rotate-180',
                                        )}
                                    />
                                </Button>
                            </CollapsibleTrigger>
                        </div>
                        <CollapsibleContent>
                            <CardContent className="border-t px-3 py-2">
                                <p className="text-muted-foreground text-sm break-words whitespace-pre-wrap">
                                    {preset.text}
                                </p>
                            </CardContent>
                        </CollapsibleContent>
                    </Card>
                </Collapsible>
            ))}
        </div>
    );

    const presetsPanel = isDesktop ? (
        <div className="bg-card overflow-hidden rounded-lg border">
            <div className="border-b px-4 py-3">
                <h4 className="flex items-center gap-2 text-sm font-medium">
                    {t('templates.presets.title')}
                    <Badge
                        className="ml-auto font-normal tabular-nums"
                        variant="secondary"
                    >
                        {PRESET_TEMPLATES.length}
                    </Badge>
                </h4>
                <p className="text-muted-foreground mt-1 text-xs">{t('templates.presets.description')}</p>
            </div>
            {presetsList()}
        </div>
    ) : (
        <Popover
            onOpenChange={setIsPresetsOpen}
            open={isPresetsOpen}
        >
            <PopoverTrigger asChild>
                <Button
                    className="w-full justify-start"
                    size="sm"
                    variant="secondary"
                >
                    <LayoutTemplate />
                    {t('templates.presets.title')}
                    <Badge
                        className="ml-auto h-5 font-normal tabular-nums"
                        variant="outline"
                    >
                        {PRESET_TEMPLATES.length}
                    </Badge>
                </Button>
            </PopoverTrigger>
            <PopoverContent
                align="start"
                className="max-h-(--radix-popover-content-available-height) w-(--radix-popover-trigger-width) overflow-y-auto overscroll-contain p-0"
            >
                {presetsList(() => setIsPresetsOpen(false))}
            </PopoverContent>
        </Popover>
    );

    const introBlock = (
        <div className="flex flex-col gap-2 text-center">
            <h2 className="text-2xl font-semibold">
                {isNew ? t('templates.intro.newTitle') : t('templates.editTemplate')}
            </h2>
            <p className="text-muted-foreground">{t('templates.intro.description')}</p>
        </div>
    );

    const titleField = (
        <FormField
            control={control}
            name="title"
            render={({ field }) => (
                <FormItem>
                    <FormLabel>{t('templates.field.title')}</FormLabel>
                    <FormControl>
                        <Input
                            autoFocus={isNew}
                            disabled={isSaving}
                            placeholder={t('templates.field.titlePlaceholder')}
                            {...field}
                        />
                    </FormControl>
                    <FormMessage />
                </FormItem>
            )}
        />
    );

    const textEditor = (
        <FormField
            control={control}
            name="text"
            render={({ field }) => (
                <FormItem className="flex min-h-0 flex-1 flex-col">
                    <FormControl>
                        <MarkdownEditorField
                            aria-label={t('templates.editor.ariaLabel')}
                            disabled={isSaving}
                            mode={viewMode}
                            onBlur={field.onBlur}
                            onChange={field.onChange}
                            placeholder={t('templates.editor.placeholder')}
                            ref={field.ref}
                            value={field.value}
                        />
                    </FormControl>
                    {/* Full-height field: the invalid state shows as the editor's red border (via aria-invalid),
                        not text below it (no room in the flex layout). Kept sr-only for screen readers. */}
                    <FormMessage className="sr-only" />
                </FormItem>
            )}
        />
    );

    if (!isNew && isLoadingTemplate && !template) {
        return (
            <div className={isDesktop ? 'flex h-[100dvh] min-h-0 flex-col' : 'flex min-h-[100dvh] flex-col'}>
                {pageHeader}
                <div className="flex flex-1 items-center justify-center">
                    <Spinner variant="circle" />
                </div>
            </div>
        );
    }

    if (templateLoadError) {
        return (
            <div className={isDesktop ? 'flex h-[100dvh] min-h-0 flex-col' : 'flex min-h-[100dvh] flex-col'}>
                {pageHeader}
                <div className="flex flex-1 flex-col gap-4 p-4">
                    <ErrorState
                        message={templateLoadError.message}
                        onRetry={() => refetchTemplate()}
                        title={t('templates.loadTemplateFailed')}
                    />
                </div>
            </div>
        );
    }

    if (!isNew && !isLoadingTemplate && !template) {
        return (
            <div className={isDesktop ? 'flex h-[100dvh] min-h-0 flex-col' : 'flex min-h-[100dvh] flex-col'}>
                {pageHeader}
                <div className="flex flex-1 items-center justify-center p-4">
                    <Card className="w-full max-w-2xl">
                        <CardContent className="flex flex-col items-center gap-4 pt-6 text-center">
                            <h2 className="text-xl font-semibold">{t('templates.notFound.title')}</h2>
                            <p className="text-muted-foreground">{t('templates.notFound.description')}</p>
                            <Button onClick={() => navigate(routes.templates)}>
                                {t('templates.notFound.backToList')}
                            </Button>
                        </CardContent>
                    </Card>
                </div>
            </div>
        );
    }

    return (
        <div className={isDesktop ? 'flex h-[100dvh] min-h-0 flex-col' : 'flex min-h-[100dvh] flex-col'}>
            {pageHeader}
            <Form {...form}>
                <form
                    className="flex min-h-0 flex-1 flex-col"
                    id="template-form"
                    noValidate
                    onSubmit={handleFormSubmit(handleSubmit)}
                >
                    {isDesktop ? (
                        <DetailSplitLayout
                            content={textEditor}
                            panel={
                                <>
                                    {introBlock}
                                    {titleField}
                                    {presetsPanel}
                                </>
                            }
                        />
                    ) : (
                        <div className="flex min-h-0 flex-1 flex-col gap-4 p-4">
                            {introBlock}
                            {titleField}
                            {presetsPanel}
                            {textEditor}
                        </div>
                    )}
                </form>
            </Form>
            <ConfirmationDialog
                confirmIcon={<FileSymlink />}
                confirmText={t('templates.action.replace')}
                confirmVariant="default"
                description={t('templates.dialog.replaceDescription')}
                handleConfirm={handleConfirmReplacePreset}
                handleOpenChange={(open) => {
                    if (!open) {
                        setPendingPreset(null);
                    }

                    setIsReplaceConfirmOpen(open);
                }}
                isOpen={isReplaceConfirmOpen}
                title={t('templates.dialog.replaceTitle')}
            />
            <ConfirmationDialog
                cancelText={t('templates.action.cancel')}
                confirmText={t('templates.action.delete')}
                handleConfirm={handleTemplateDelete}
                handleOpenChange={setIsDeleteDialogOpen}
                isOpen={isDeleteDialogOpen}
                itemName={templateName ?? undefined}
                itemType={t('templates.itemType')}
            />
            <UnsavedChangesDialog
                canSave={isValid}
                handleCancel={guard.handleCancel}
                handleDiscard={guard.handleDiscard}
                handleOpenChange={guard.handleOpenChange}
                handleSaveAndLeave={guard.handleSaveAndLeave}
                isOpen={guard.isOpen}
                isSavingFromDialog={guard.isSavingFromDialog}
            />
        </div>
    );
}

export default Template;
