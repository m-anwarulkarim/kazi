<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { CheckCircle2, Loader2, X, ShieldCheck } from 'lucide-svelte';

	interface Props {
		open: boolean;
		title?: string;
		description?: string;
		confirmLabel?: string;
		cancelLabel?: string;
		loading?: boolean;
		onConfirm: () => void;
		onCancel: () => void;
	}

	let {
		open,
		title,
		description,
		confirmLabel,
		cancelLabel,
		loading = false,
		onConfirm,
		onCancel
	}: Props = $props();

	const bn = $derived(i18n.isBangla);

	const resolvedTitle = $derived(
		title ?? (bn ? 'আবেদনটি এখন জমা দেবেন?' : 'Submit your application?')
	);
	const resolvedDesc = $derived(
		description ??
			(bn
				? 'জমা দিলে আবেদন অ্যাডমিনের রিভিউতে যাবে। তারপরেও দরকার হলে ছবি বদলাতে পারবেন।'
				: 'It will go to the admin team for review. You can still replace a photo afterwards if needed.')
	);
	const resolvedConfirm = $derived(confirmLabel ?? (bn ? 'হ্যাঁ, জমা দিন' : 'Yes, submit'));
	const resolvedCancel = $derived(cancelLabel ?? (bn ? 'আরেকবার দেখি' : 'Not yet'));

	function handleKeydown(e: KeyboardEvent) {
		if (open && e.key === 'Escape' && !loading) onCancel();
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-labelledby="confirm-modal-title"
	>
		<!-- Backdrop -->
		<button
			type="button"
			class="absolute inset-0 cursor-default bg-slate-900/50 backdrop-blur-sm"
			aria-label={bn ? 'বন্ধ করুন' : 'Close'}
			onclick={onCancel}
			tabindex="-1"
			disabled={loading}
		></button>

		<!-- Panel -->
		<div class="relative w-full max-w-sm rounded-3xl border border-slate-200 bg-white p-6 shadow-2xl">
			<button
				type="button"
				onclick={onCancel}
				disabled={loading}
				class="absolute right-4 top-4 flex h-8 w-8 items-center justify-center rounded-xl text-slate-400 hover:bg-slate-100 hover:text-slate-700 disabled:opacity-50"
				aria-label={bn ? 'বন্ধ করুন' : 'Close'}
			>
				<X class="h-4 w-4" />
			</button>

			<div class="flex flex-col items-center text-center">
				<div class="mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
					<ShieldCheck class="h-7 w-7" aria-hidden="true" />
				</div>
				<h2 id="confirm-modal-title" class="text-base font-black text-slate-900">
					{resolvedTitle}
				</h2>
				<p class="mt-2 text-sm leading-relaxed text-slate-500">
					{resolvedDesc}
				</p>
			</div>

			<div class="mt-6 flex flex-col gap-2.5 sm:flex-row-reverse">
				<button
					type="button"
					onclick={onConfirm}
					disabled={loading}
					class="inline-flex h-11 flex-1 cursor-pointer items-center justify-center gap-2 rounded-xl bg-[#5B4DFF] px-5 text-sm font-bold text-white shadow-lg shadow-[#5B4DFF]/25 transition hover:bg-[#4838F5] disabled:cursor-not-allowed disabled:opacity-60"
				>
					{#if loading}
						<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />
						{bn ? 'জমা হচ্ছে…' : 'Submitting…'}
					{:else}
						<CheckCircle2 class="h-4 w-4" aria-hidden="true" />
						{resolvedConfirm}
					{/if}
				</button>
				<button
					type="button"
					onclick={onCancel}
					disabled={loading}
					class="inline-flex h-11 flex-1 cursor-pointer items-center justify-center rounded-xl border border-slate-200 bg-white px-5 text-sm font-bold text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
				>
					{resolvedCancel}
				</button>
			</div>
		</div>
	</div>
{/if}
