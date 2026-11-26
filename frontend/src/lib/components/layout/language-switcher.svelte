<script lang="ts">
	import { i18n, t, type Locale } from '$lib/i18n/index.svelte.js';
	import { Globe } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

	let {
		variant = 'pill',
		class: customClass = ''
	}: {
		variant?: 'pill' | 'compact' | 'drawer';
		class?: string;
	} = $props();

	function handleToggle() {
		const next = i18n.toggleLocale();
		const msg =
			next === 'en'
				? 'Language switched to English'
				: next === 'bn'
					? 'ভাষা পরিবর্তন করা হয়েছে: বাংলা'
					: 'تم التبديل إلى العربية (RTL)';
		toast.success(msg, { duration: 1500 });
	}

	function selectLocale(loc: Locale) {
		if (i18n.locale !== loc) {
			i18n.setLocale(loc);
			const msg =
				loc === 'en'
					? 'Language switched to English'
					: loc === 'bn'
						? 'ভাষা পরিবর্তন করা হয়েছে: বাংলা'
						: 'تم التبديل إلى العربية (RTL)';
			toast.success(msg, { duration: 1500 });
		}
	}
</script>

{#if variant === 'drawer'}
	<div class="w-full flex items-center justify-between p-2 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700/80 text-xs font-bold text-slate-700 dark:text-slate-200 shadow-2xs {customClass}">
		<div class="flex items-center gap-2">
			<Globe class="w-4 h-4 text-[#00EB79]" />
			<span>ভাষা / Language / العربية</span>
		</div>
		<div class="flex items-center p-0.5 rounded-lg bg-slate-100 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
			<button type="button" onclick={() => selectLocale('en')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isEnglish ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">EN</button>
			<button type="button" onclick={() => selectLocale('bn')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isBangla ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">বাংলা</button>
			<button type="button" onclick={() => selectLocale('ar')} class="px-2 py-1 rounded-md text-[11px] font-bold cursor-pointer {i18n.isArabic ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs' : 'text-slate-500'}">عربي</button>
		</div>
	</div>
{:else if variant === 'compact'}
	<button
		type="button"
		onclick={handleToggle}
		class="inline-flex items-center justify-center h-8.5 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700/80 bg-white/90 dark:bg-slate-800/90 text-slate-700 dark:text-slate-200 transition-all text-xs font-extrabold gap-1 cursor-pointer shadow-2xs {customClass}"
		title={t('switch_to_english')}
		aria-label="Toggle language (EN / বাংলা / العربية)"
	>
		<Globe class="w-3.5 h-3.5 text-[#00EB79]" />
		<span class="tracking-tight">{i18n.locale.toUpperCase()}</span>
	</button>
{:else}
	<div class="inline-flex items-center p-0.5 rounded-xl bg-slate-100 dark:bg-slate-800/90 border border-slate-200/90 dark:border-slate-700/70 shadow-2xs {customClass}">
		<button type="button" onclick={() => selectLocale('en')} class="px-2 py-1 rounded-lg text-xs font-bold cursor-pointer {i18n.isEnglish ? 'bg-white dark:bg-slate-700 text-[#00EB79] dark:text-white shadow-2xs' : 'text-slate-500'}">EN</button>
		<button type="button" onclick={() => selectLocale('bn')} class="px-2 py-1 rounded-lg text-xs font-bold cursor-pointer {i18n.isBangla ? 'bg-white dark:bg-slate-700 text-[#00EB79] dark:text-white shadow-2xs' : 'text-slate-500'}">বাংলা</button>
		<button type="button" onclick={() => selectLocale('ar')} class="px-2 py-1 rounded-lg text-xs font-bold cursor-pointer {i18n.isArabic ? 'bg-white dark:bg-slate-700 text-[#00EB79] dark:text-white shadow-2xs' : 'text-slate-500'}">العربية</button>
	</div>
{/if}
