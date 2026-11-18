<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Globe, Check } from 'lucide-svelte';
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
		if (next === 'en') {
			toast.success('Language switched to English', { duration: 1500 });
		} else {
			toast.success('ভাষা পরিবর্তন করা হয়েছে: বাংলা', { duration: 1500 });
		}
	}

	function selectLocale(loc: 'bn' | 'en') {
		if (i18n.locale !== loc) {
			i18n.setLocale(loc);
			if (loc === 'en') {
				toast.success('Language switched to English', { duration: 1500 });
			} else {
				toast.success('ভাষা পরিবর্তন করা হয়েছে: বাংলা', { duration: 1500 });
			}
		}
	}
</script>

{#if variant === 'drawer'}
	<!-- Mobile Drawer Full-Width Pill -->
	<div class="w-full flex items-center justify-between p-2 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700/80 text-xs font-bold text-slate-700 dark:text-slate-200 shadow-2xs {customClass}">
		<div class="flex items-center gap-2">
			<Globe class="w-4 h-4 text-[#00EB79]" />
			<span>ভাষা / Language</span>
		</div>
		<div class="flex items-center p-0.5 rounded-lg bg-slate-100 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
			<button
				type="button"
				onclick={() => selectLocale('en')}
				class="px-2.5 py-1 rounded-md text-[11px] font-bold transition-all cursor-pointer {i18n.isEnglish
					? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs'
					: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
			>
				EN
			</button>
			<button
				type="button"
				onclick={() => selectLocale('bn')}
				class="px-2.5 py-1 rounded-md text-[11px] font-bold transition-all cursor-pointer {i18n.isBangla
					? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-2xs'
					: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
			>
				বাংলা
			</button>
		</div>
	</div>
{:else if variant === 'compact'}
	<!-- Compact circular or small button (for mobile headers or dense toolbars) -->
	<button
		type="button"
		onclick={handleToggle}
		class="inline-flex items-center justify-center h-8.5 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700/80 bg-white/90 dark:bg-slate-800/90 hover:bg-violet-50 dark:hover:bg-violet-950/40 text-slate-700 dark:text-slate-200 hover:text-[#00EB79] transition-all text-xs font-extrabold gap-1 cursor-pointer shadow-2xs active:scale-95 {customClass}"
		title={i18n.isBangla ? 'Switch to English' : 'বাংলায় পরিবর্তন করুন'}
		aria-label="Toggle language"
	>
		<Globe class="w-3.5 h-3.5 text-[#00EB79]" />
		<span class="tracking-tight">{i18n.isBangla ? 'EN' : 'বাং'}</span>
	</button>
{:else}
	<!-- Default Pill (Desktop / Header standard) -->
	<div class="inline-flex items-center p-0.5 rounded-xl bg-slate-100 dark:bg-slate-800/90 border border-slate-200/90 dark:border-slate-700/70 shadow-2xs {customClass}">
		<button
			type="button"
			onclick={() => selectLocale('en')}
			class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold transition-all cursor-pointer {i18n.isEnglish
				? 'bg-white dark:bg-slate-700 text-[#00EB79] dark:text-white shadow-2xs scale-100'
				: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
			title="Select English language"
		>
			{#if i18n.isEnglish}
				<span class="w-1.5 h-1.5 rounded-full bg-[#00EB79]"></span>
			{/if}
			<span>EN</span>
		</button>

		<button
			type="button"
			onclick={() => selectLocale('bn')}
			class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold transition-all cursor-pointer {i18n.isBangla
				? 'bg-white dark:bg-slate-700 text-[#00EB79] dark:text-white shadow-2xs scale-100'
				: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
			title="বাংলা ভাষা নির্বাচন করুন"
		>
			{#if i18n.isBangla}
				<span class="w-1.5 h-1.5 rounded-full bg-[#00EB79]"></span>
			{/if}
			<span>বাং</span>
		</button>
	</div>
{/if}
