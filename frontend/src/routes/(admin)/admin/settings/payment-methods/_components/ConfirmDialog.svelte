<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '$lib/i18n/index.svelte.js';

	let {
		open,
		title,
		message = '',
		confirmLabel,
		cancelLabel,
		danger = false,
		requireText = '',
		confirmDisabled = false,
		busy = false,
		onconfirm,
		oncancel,
		children
	}: {
		open: boolean;
		title: string;
		message?: string;
		confirmLabel?: string;
		cancelLabel?: string;
		danger?: boolean;
		requireText?: string;
		confirmDisabled?: boolean;
		busy?: boolean;
		onconfirm: () => void;
		oncancel: () => void;
		children?: Snippet;
	} = $props();

	let typed = $state('');
	$effect(() => {
		if (!open) typed = '';
	});

	const blocked = $derived(
		confirmDisabled || busy || (requireText !== '' && typed.trim() !== requireText)
	);
</script>

<svelte:window onkeydown={(e) => open && e.key === 'Escape' && oncancel()} />

{#if open}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-sm">
		<div
			role="dialog"
			aria-modal="true"
			aria-label={title}
			class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-xl p-6 space-y-4"
		>
			<h3 class="text-base font-bold text-slate-900 dark:text-white">{title}</h3>
			{#if message}
				<p class="text-sm text-slate-600 dark:text-slate-400">{message}</p>
			{/if}
			{@render children?.()}
			{#if requireText}
				<div>
					<label for="pm-confirm-text" class="block text-xs font-medium text-slate-600 dark:text-slate-400 mb-1">
						{t('pm_type_live')}
					</label>
					<input
						id="pm-confirm-text"
						type="text"
						bind:value={typed}
						autocomplete="off"
						class="w-full px-3.5 py-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-mono"
					/>
				</div>
			{/if}
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={oncancel}
					class="px-4 py-2 rounded-lg border border-slate-200 dark:border-slate-700 text-sm font-medium text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
				>
					{cancelLabel ?? t('pm_cancel')}
				</button>
				<button
					type="button"
					disabled={blocked}
					onclick={onconfirm}
					class="px-4 py-2 rounded-lg text-sm font-semibold text-white disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer {danger
						? 'bg-rose-600 hover:bg-rose-700'
						: 'bg-[#7C3AED] hover:bg-[#6D28D9]'}"
				>
					{confirmLabel ?? t('pm_confirm')}
				</button>
			</div>
		</div>
	</div>
{/if}
