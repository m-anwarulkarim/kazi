<script lang="ts">
    import { Search, Sparkles, X, Globe, Tag, ChevronDown, ChevronUp } from '@lucide/svelte';

    let {
        slug = $bindable(''),
        metaTitle = $bindable(''),
        metaDescription = $bindable(''),
        metaKeywords = $bindable<string[]>([]),
        sourceName = '',
        sourceDescription = '',
        showSlug = true,
        urlPrefix = 'https://kazi.com.bd/',
        defaultOpen = false,
    }: {
        slug?: string;
        metaTitle?: string;
        metaDescription?: string;
        metaKeywords?: string[];
        sourceName?: string;
        sourceDescription?: string;
        showSlug?: boolean;
        urlPrefix?: string;
        defaultOpen?: boolean;
    } = $props();

    let expanded = $state(defaultOpen);
    let keywordInput = $state('');

    function slugify(raw: string): string {
        return raw
            .toLowerCase()
            .trim()
            .replace(/[^a-z0-9]+/g, '-')
            .replace(/^-+|-+$/g, '');
    }

    function autoFillFromSource() {
        const cleanName = (sourceName || '').trim();
        const cleanDesc = (sourceDescription || '')
            .replace(/<[^>]+>/g, ' ')
            .replace(/\s+/g, ' ')
            .trim();

        if (showSlug && cleanName) {
            slug = slugify(cleanName);
        }
        if (cleanName) {
            metaTitle = cleanName.length > 60 ? cleanName.slice(0, 57).trimEnd() + '...' : cleanName;
        }
        const descSource = cleanDesc || cleanName;
        if (descSource) {
            metaDescription =
                descSource.length > 160
                    ? descSource.slice(0, 157).trimEnd() + '...'
                    : descSource;
        }
        if (cleanName) {
            const stopWords = new Set(['the', 'and', 'for', 'with', 'from', 'of', 'in', 'to', 'a', 'an', 'by', 'on', 'at']);
            const words = cleanName
                .toLowerCase()
                .replace(/[^a-z0-9\s-]/g, ' ')
                .split(/\s+/)
                .filter((w) => w.length >= 3 && !stopWords.has(w));
            const existing = new Set((metaKeywords || []).map((k) => k.toLowerCase()));
            const next = [...(metaKeywords || [])];
            if (cleanName.length <= 40 && !existing.has(cleanName.toLowerCase())) {
                next.push(cleanName);
                existing.add(cleanName.toLowerCase());
            }
            for (const w of words) {
                if (next.length >= 8) break;
                if (!existing.has(w)) {
                    next.push(w);
                    existing.add(w);
                }
            }
            metaKeywords = next;
        }
        expanded = true;
    }

    function addKeywordsFromRaw(raw: string) {
        const parts = raw
            .split(',')
            .map((p) => p.trim())
            .filter(Boolean);
        if (parts.length === 0) return;
        const existing = new Set((metaKeywords || []).map((k) => k.toLowerCase()));
        const next = [...(metaKeywords || [])];
        for (const p of parts) {
            if (!existing.has(p.toLowerCase())) {
                next.push(p);
                existing.add(p.toLowerCase());
            }
        }
        metaKeywords = next;
        keywordInput = '';
    }

    function handleKeywordKeydown(e: KeyboardEvent) {
        if (e.key === 'Enter' || e.key === ',') {
            e.preventDefault();
            addKeywordsFromRaw(keywordInput);
        } else if (e.key === 'Backspace' && !keywordInput && metaKeywords.length > 0) {
            metaKeywords = metaKeywords.slice(0, -1);
        }
    }

    function removeKeyword(idx: number) {
        metaKeywords = metaKeywords.filter((_, i) => i !== idx);
    }

    let titleLen = $derived((metaTitle || '').length);
    let descLen = $derived((metaDescription || '').length);
    let previewTitle = $derived((metaTitle || sourceName || 'Page Title').slice(0, 65));
    let previewDesc = $derived(
        (metaDescription || sourceDescription || 'Add a compelling meta description to improve click-through rates from Google Search.').slice(0, 165)
    );
    let previewSlug = $derived(slug || slugify(sourceName || 'item-slug'));
    let hasAnySeo = $derived(Boolean(metaTitle || metaDescription || (metaKeywords && metaKeywords.length > 0)));
</script>

<div class="rounded-xl border border-slate-200 bg-white overflow-hidden">
    <div class="flex items-center justify-between gap-3 px-4 py-3 bg-slate-50/70 border-b border-slate-100">
        <button
            type="button"
            onclick={() => (expanded = !expanded)}
            class="flex items-center gap-2.5 text-left min-w-0 flex-1"
        >
            <div class="w-8 h-8 rounded-lg bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0">
                <Search class="w-4 h-4" />
            </div>
            <div class="min-w-0">
                <div class="flex items-center gap-2">
                    <span class="text-sm font-semibold text-slate-900">SEO & Search Metadata</span>
                    {#if hasAnySeo}
                        <span class="text-[10px] font-semibold uppercase tracking-wide px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200">
                            Configured
                        </span>
                    {/if}
                </div>
                <p class="text-xs text-slate-500 truncate">
                    Custom URL slug, meta title, description & keywords for search engines
                </p>
            </div>
            {#if expanded}
                <ChevronUp class="w-4 h-4 text-slate-400 shrink-0" />
            {:else}
                <ChevronDown class="w-4 h-4 text-slate-400 shrink-0" />
            {/if}
        </button>

        <button
            type="button"
            onclick={autoFillFromSource}
            disabled={!sourceName?.trim()}
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-medium bg-indigo-50 text-indigo-700 hover:bg-indigo-100 border border-indigo-200 transition-colors disabled:opacity-40 disabled:cursor-not-allowed shrink-0"
            title="Auto-fill SEO fields from Name & Description"
        >
            <Sparkles class="w-3.5 h-3.5" />
            Auto-fill from Name & Description
        </button>
    </div>

    {#if expanded}
        <div class="p-4 space-y-4">
            <!-- Live Google SERP Preview -->
            <div class="rounded-lg border border-slate-200 bg-slate-50/60 p-3.5">
                <div class="flex items-center gap-1.5 text-[11px] font-medium text-slate-500 mb-1.5">
                    <Globe class="w-3.5 h-3.5 text-slate-400" />
                    <span>Search Engine Preview</span>
                </div>
                <div class="space-y-0.5 font-sans">
                    <p class="text-xs text-emerald-700 truncate">
                        {urlPrefix}{previewSlug}
                    </p>
                    <p class="text-base font-medium text-blue-700 leading-snug truncate">
                        {previewTitle}
                    </p>
                    <p class="text-xs text-slate-600 line-clamp-2 leading-relaxed">
                        {previewDesc}
                    </p>
                </div>
            </div>

            {#if showSlug}
                <div>
                    <label class="block text-xs font-medium text-slate-700 mb-1">
                        URL Slug
                    </label>
                    <div class="flex items-center rounded-lg border border-slate-200 bg-white focus-within:border-indigo-500 focus-within:ring-1 focus-within:ring-indigo-500 overflow-hidden">
                        <span class="px-2.5 py-2 text-xs text-slate-400 bg-slate-50 border-r border-slate-200 select-none truncate max-w-[180px]">
                            {urlPrefix}
                        </span>
                        <input
                            type="text"
                            bind:value={slug}
                            onblur={() => {
                                if (slug) slug = slugify(slug);
                            }}
                            placeholder="auto-generated-from-name"
                            class="w-full px-3 py-2 text-sm text-slate-900 focus:outline-none font-mono"
                        />
                    </div>
                </div>
            {/if}

            <div>
                <div class="flex items-center justify-between mb-1">
                    <label class="text-xs font-medium text-slate-700">Meta Title</label>
                    <span
                        class="text-[11px] font-medium tabular-nums {titleLen > 60
                            ? 'text-rose-600'
                            : titleLen >= 45
                              ? 'text-emerald-600'
                              : 'text-slate-400'}"
                    >
                        {titleLen} / 60
                    </span>
                </div>
                <input
                    type="text"
                    bind:value={metaTitle}
                    maxlength={160}
                    placeholder="Concise, keyword-rich title (ideal 50–60 chars)"
                    class="w-full px-3 py-2 text-sm rounded-lg border border-slate-200 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                />
            </div>

            <div>
                <div class="flex items-center justify-between mb-1">
                    <label class="text-xs font-medium text-slate-700">Meta Description</label>
                    <span
                        class="text-[11px] font-medium tabular-nums {descLen > 160
                            ? 'text-rose-600'
                            : descLen >= 110
                              ? 'text-emerald-600'
                              : 'text-slate-400'}"
                    >
                        {descLen} / 160
                    </span>
                </div>
                <textarea
                    bind:value={metaDescription}
                    rows={3}
                    maxlength={320}
                    placeholder="Clear summary shown under the title in search results (ideal 120–160 chars)"
                    class="w-full px-3 py-2 text-sm rounded-lg border border-slate-200 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 resize-y"
                ></textarea>
            </div>

            <div>
                <label class="block text-xs font-medium text-slate-700 mb-1">
                    Meta Keywords
                    <span class="font-normal text-slate-400 ml-1">(press Enter or comma to add)</span>
                </label>
                <div class="flex flex-wrap items-center gap-1.5 p-2 rounded-lg border border-slate-200 bg-white focus-within:border-indigo-500 focus-within:ring-1 focus-within:ring-indigo-500 min-h-[42px]">
                    {#each metaKeywords || [] as kw, idx (kw)}
                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-xs font-medium bg-indigo-50 text-indigo-700 border border-indigo-200">
                            <Tag class="w-3 h-3 opacity-60" />
                            {kw}
                            <button
                                type="button"
                                onclick={() => removeKeyword(idx)}
                                class="text-indigo-400 hover:text-indigo-700 transition-colors"
                                aria-label="Remove keyword {kw}"
                            >
                                <X class="w-3 h-3" />
                            </button>
                        </span>
                    {/each}
                    <input
                        type="text"
                        bind:value={keywordInput}
                        onkeydown={handleKeywordKeydown}
                        onblur={() => addKeywordsFromRaw(keywordInput)}
                        placeholder={(metaKeywords || []).length === 0 ? 'e.g. organic, fresh, dhaka delivery' : 'Add keyword...'}
                        class="flex-1 min-w-[140px] text-sm text-slate-900 focus:outline-none px-1 py-0.5"
                    />
                </div>
            </div>
        </div>
    {/if}
</div>
