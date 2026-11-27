<script lang="ts">
	import { i18n, t, type Locale } from '$lib/i18n/index.svelte.js';
	import { Globe, ChevronDown, Check } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

	let {
		variant = 'pill',
		class: customClass = ''
	}: {
		variant?: 'pill' | 'compact' | 'drawer';
		class?: string;
	} = $props();

	const LOCALE_MESSAGES: Record<Locale, string> = {
		en: 'Language switched to English',
		bn: 'ভাষা পরিবর্তন করা হয়েছে: বাংলা',
		ar: 'تم التبديل إلى العربية (RTL)',
		zh: '语言已切换为简体中文'
	};

	// Adding a language is just appending a row here — the dropdown below
	// scrolls once the list grows past a handful of entries (built for a
	// future 50-60 language catalog, not just today's 4).
	const LOCALES: { code: Locale; native: string; short: string }[] = [
		{ code: 'en', native: 'English', short: 'EN' },
		{ code: 'bn', native: 'বাংলা', short: 'বাং' },
		{ code: 'ar', native: 'العربية', short: 'AR' },
		{ code: 'zh', native: '中文', short: '中文' }
	];

	const currentLocale = $derived(LOCALES.find((l) => l.code === i18n.locale) ?? LOCALES[0]);

	let open = $state(false);
	let wrapperEl = $state<HTMLDivElement | null>(null);

	function selectLocale(loc: Locale) {
		open = false;
		if (i18n.locale !== loc) {
			i18n.setLocale(loc);
			toast.success(LOCALE_MESSAGES[loc], { duration: 1500 });
		}
	}

	function handleOutsideClick(e: MouseEvent) {
		if (open && wrapperEl && !wrapperEl.contains(e.target as Node)) open = false;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') open = false;
	}
</script>

<svelte:window onclick={handleOutsideClick} onkeydown={handleKeydown} />

{#snippet localeDropdown()}
	{#if open}
		<div
			role="listbox"
			aria-label={t('switch_to_english')}
			class="absolute z-50 mt-1.5 top-full right-0 min-w-36 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 shadow-lg overflow-hidden animate-in fade-in zoom-in-95 duration-100"
		>
			<div class="max-h-60 overflow-y-auto py-1">
				{#each LOCALES as loc (loc.code)}
					<button
						type="button"
						role="option"
						aria-selected={i18n.locale === loc.code}
						onclick={() => selectLocale(loc.code)}
						class="w-full flex items-center justify-between gap-3 px-3 py-2 text-xs font-semibold text-left cursor-pointer transition-colors {i18n.locale ===
						loc.code
							? 'bg-[#00EB79]/10 text-[#04110D] dark:text-[#00EB79]'
							: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700/60'}"
					>
						<span>{loc.native}</span>
						{#if i18n.locale === loc.code}
							<Check class="w-3.5 h-3.5 text-[#00EB79] shrink-0" />
						{/if}
					</button>
				{/each}
			</div>
		</div>
	{/if}
{/snippet}

{#if variant === 'drawer'}
	<div class="w-full flex items-center justify-between p-2 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700/80 text-xs font-bold text-slate-700 dark:text-slate-200 shadow-2xs {customClass}">
		<div class="flex items-center gap-2">
			<Globe class="w-4 h-4 text-[#00EB79]" />
			<span>ভাষা / Language / العربية / 中文</span>
		</div>
		<div class="flex items-center p-0.5 rounded-lg bg-slate-100 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
			<button type="button" onclick={() => selectLocale('en')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isEnglish ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">EN</button>
			<button type="button" onclick={() => selectLocale('bn')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isBangla ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">বাংলা</button>
			<button type="button" onclick={() => selectLocale('ar')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isArabic ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">عربي</button>
			<button type="button" onclick={() => selectLocale('zh')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isChinese ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">中文</button>
		</div>
	</div>
{:else if variant === 'compact'}
	<div bind:this={wrapperEl} class="relative inline-block {customClass}">
		<button
			type="button"
			onclick={() => (open = !open)}
			class="inline-flex items-center justify-center h-8.5 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700/80 bg-white/90 dark:bg-slate-800/90 text-slate-700 dark:text-slate-200 transition-all text-xs font-extrabold gap-1 cursor-pointer shadow-2xs hover:border-[#00EB79]/50"
			title={t('switch_to_english')}
			aria-haspopup="listbox"
			aria-expanded={open}
		>
			<Globe class="w-3.5 h-3.5 text-[#00EB79]" />
			<span class="tracking-tight">{currentLocale.short}</span>
			<ChevronDown class="w-3 h-3 opacity-60 transition-transform {open ? 'rotate-180' : ''}" />
		</button>
		{@render localeDropdown()}
	</div>
{:else}
	<div bind:this={wrapperEl} class="relative inline-block {customClass}">
		<button
			type="button"
			onclick={() => (open = !open)}
			class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800/90 border border-slate-200/90 dark:border-slate-700/70 shadow-2xs text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer transition-colors hover:border-[#00EB79]/50"
			aria-haspopup="listbox"
			aria-expanded={open}
		>
			<Globe class="w-3.5 h-3.5 text-[#00EB79]" />
			<span>{currentLocale.native}</span>
			<ChevronDown class="w-3 h-3 opacity-60 transition-transform {open ? 'rotate-180' : ''}" />
		</button>
		{@render localeDropdown()}
	</div>
{/if}
