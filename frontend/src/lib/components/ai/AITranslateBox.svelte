<script lang="ts">
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Languages } from 'lucide-svelte';

	let {
		text,
		compact = false
	}: {
		text: string;
		compact?: boolean;
	} = $props();

	let translated = $state('');
	let loading = $state(false);
	let targetLang = $derived(i18n.locale === 'ar' ? 'ar' : i18n.locale === 'bn' ? 'bn' : 'en');

	async function translateNow(lang = targetLang) {
		if (!text.trim()) return;
		loading = true;
		try {
			const res = await api.post<{ translated_text: string }>('/ai/translate', {
				text,
				source_lang: 'auto',
				target_lang: lang
			});
			if (res.success && res.data?.translated_text) {
				translated = res.data.translated_text;
			}
		} finally {
			loading = false;
		}
	}
</script>

<div class="inline-flex flex-col gap-1">
	<div class="flex flex-wrap items-center gap-1.5">
		<button
			type="button"
			onclick={() => translateNow()}
			disabled={loading}
			aria-label="AI Translate message"
			class="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-indigo-200 bg-indigo-50 px-2 py-0.5 text-[11px] font-bold text-indigo-700 transition hover:bg-indigo-100 dark:border-indigo-800 dark:bg-indigo-950/40 dark:text-indigo-300"
		>
			<Languages class="h-3 w-3" />
			{#if loading}
				...
			{:else if compact}
				Translate
			{:else}
				AI Translate ({targetLang.toUpperCase()})
			{/if}
		</button>
		{#if !compact}
			<button type="button" onclick={() => translateNow('ar')} class="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 hover:bg-slate-100">AR</button>
			<button type="button" onclick={() => translateNow('bn')} class="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 hover:bg-slate-100">BN</button>
			<button type="button" onclick={() => translateNow('en')} class="rounded border border-slate-200 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 hover:bg-slate-100">EN</button>
		{/if}
	</div>
	{#if translated}
		<p class="rounded-lg bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-800 dark:bg-slate-800 dark:text-slate-100" dir="auto">
			{translated}
		</p>
	{/if}
</div>
