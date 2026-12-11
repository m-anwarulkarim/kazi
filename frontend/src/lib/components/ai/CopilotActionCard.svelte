<script lang="ts">
	import { mediaUrl } from '$lib/utils/media-url';
	import { safeHref } from '$lib/utils/safe-href';
	import type { CopilotConfirmationCard } from '$lib/stores/copilot.svelte';
	import {
		ShieldAlert,
		CheckCircle2,
		XCircle,
		Loader2,
		ExternalLink,
		Pencil,
		AlertTriangle,
		Sparkles
	} from 'lucide-svelte';

	let {
		card,
		busy = false,
		onConfirm,
		onCancel,
		onNavigate
	}: {
		card: CopilotConfirmationCard;
		busy?: boolean;
		onConfirm: (card: CopilotConfirmationCard) => void | Promise<void>;
		onCancel: (actionId: string) => void | Promise<void>;
		onNavigate?: (href: string) => void;
	} = $props();

	const status = $derived(card.status ?? 'pending');
	const isPending = $derived(status === 'pending' || status === 'error');
	const isConfirming = $derived(status === 'confirming' || busy);

	const previewImage = $derived.by(() => {
		const raw = card.client_data?.image ?? card.client_data?.image_url;
		return typeof raw === 'string' && raw.trim() ? raw.trim() : '';
	});

	const borderClass = $derived.by(() => {
		if (status === 'confirmed') return 'border-emerald-300 dark:border-emerald-700/70 bg-emerald-50/40 dark:bg-emerald-950/20';
		if (status === 'cancelled') return 'border-slate-200 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-900/60 opacity-75';
		if (card.danger_level === 'high') return 'border-rose-300 dark:border-rose-800 bg-rose-50/40 dark:bg-rose-950/20';
		if (card.danger_level === 'medium') return 'border-amber-300 dark:border-amber-800 bg-amber-50/40 dark:bg-amber-950/20';
		return 'border-indigo-200 dark:border-indigo-800 bg-indigo-50/30 dark:bg-indigo-950/20';
	});
</script>

<div class="rounded-2xl border p-3.5 space-y-3 transition-all {borderClass}">
	<!-- Header -->
	<div class="flex items-start justify-between gap-2">
		<div class="flex items-start gap-2 min-w-0">
			<div
				class="w-7 h-7 rounded-xl flex items-center justify-center shrink-0 mt-0.5 {card.danger_level === 'high'
					? 'bg-rose-100 text-rose-600 dark:bg-rose-500/20 dark:text-rose-300'
					: card.danger_level === 'medium'
						? 'bg-amber-100 text-amber-600 dark:bg-amber-500/20 dark:text-amber-300'
						: 'bg-indigo-100 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'}"
			>
				{#if card.danger_level === 'high'}
					<ShieldAlert class="w-4 h-4" />
				{:else if card.danger_level === 'medium'}
					<AlertTriangle class="w-4 h-4" />
				{:else}
					<Sparkles class="w-4 h-4" />
				{/if}
			</div>
			<div class="min-w-0">
				<h4 class="text-xs font-black text-slate-900 dark:text-white leading-tight">{card.title}</h4>
				<p class="text-[11px] text-slate-600 dark:text-slate-300 mt-0.5 leading-snug">{card.summary}</p>
			</div>
		</div>

		{#if status === 'confirmed'}
			<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-emerald-100 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300 shrink-0">
				<CheckCircle2 class="w-3 h-3" />
				Confirmed
			</span>
		{:else if status === 'cancelled'}
			<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-slate-200 text-slate-600 dark:bg-slate-800 dark:text-slate-400 shrink-0">
				<XCircle class="w-3 h-3" />
				Cancelled
			</span>
		{/if}
	</div>

	{#if previewImage}
		<div class="rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700 h-28 bg-slate-100 dark:bg-slate-800">
			<img src={mediaUrl(previewImage)} alt={card.title} class="w-full h-full object-cover" />
		</div>
	{/if}

	<!-- Key Fields -->
	{#if card.fields && card.fields.length > 0}
		<div class="rounded-xl bg-white/85 dark:bg-slate-900/80 border border-slate-200/70 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800">
			{#each card.fields as field (field.label)}
				<div class="px-3 py-1.5 flex items-start justify-between gap-3 text-[11px]">
					<span class="font-semibold text-slate-500 dark:text-slate-400 shrink-0">{field.label}</span>
					<span class="font-bold text-slate-900 dark:text-white text-right break-words min-w-0">
						{field.value}
					</span>
				</div>
			{/each}
		</div>
	{/if}

	<!-- Side effects warning -->
	{#if card.side_effects && card.side_effects.length > 0 && isPending}
		<ul class="space-y-1 text-[10px] text-slate-500 dark:text-slate-400">
			{#each card.side_effects as eff}
				<li class="flex items-start gap-1.5">
					<AlertTriangle class="w-3 h-3 shrink-0 mt-0.5 text-amber-500" />
					<span>{eff}</span>
				</li>
			{/each}
		</ul>
	{/if}

	<!-- Result feedback -->
	{#if card.result_message}
		<div
			class="rounded-xl px-2.5 py-1.5 text-[11px] font-semibold flex items-center justify-between gap-2 {status === 'confirmed'
				? 'bg-emerald-100/80 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300'
				: 'bg-rose-100/80 text-rose-700 dark:bg-rose-500/15 dark:text-rose-300'}"
		>
			<span>{card.result_message}</span>
			{#if safeHref(card.result_link) && status === 'confirmed'}
				<a
					href={safeHref(card.result_link)}
					onclick={() => onNavigate?.(safeHref(card.result_link)!)}
					class="inline-flex items-center gap-1 underline font-bold shrink-0"
				>
					Open
					<ExternalLink class="w-3 h-3" />
				</a>
			{/if}
		</div>
	{/if}

	<!-- Action Buttons -->
	{#if isPending || isConfirming}
		<div class="flex flex-wrap items-center gap-2 pt-1">
			<button
				type="button"
				disabled={isConfirming}
				onclick={() => void onConfirm(card)}
				class="flex-1 min-w-[110px] h-8.5 px-3 rounded-xl text-xs font-bold text-white flex items-center justify-center gap-1.5 transition-colors cursor-pointer disabled:opacity-60 {card.danger_level === 'high'
					? 'bg-rose-600 hover:bg-rose-700'
					: 'bg-[#5B4DFF] hover:bg-[#493CE8]'}"
			>
				{#if isConfirming}
					<Loader2 class="w-3.5 h-3.5 animate-spin" />
					<span>Applying...</span>
				{:else}
					<CheckCircle2 class="w-3.5 h-3.5" />
					<span>Confirm</span>
				{/if}
			</button>

			{#if safeHref(card.edit_href)}
				<a
					href={safeHref(card.edit_href)}
					onclick={() => onNavigate?.(safeHref(card.edit_href)!)}
					class="h-8.5 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 inline-flex items-center gap-1 transition-colors"
				>
					<Pencil class="w-3 h-3" />
					<span>Edit in Form</span>
				</a>
			{/if}

			<button
				type="button"
				disabled={isConfirming}
				onclick={() => void onCancel(card.action_id)}
				class="h-8.5 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-semibold text-slate-500 hover:text-rose-600 hover:border-rose-200 transition-colors cursor-pointer disabled:opacity-50"
			>
				Cancel
			</button>
		</div>
	{/if}
</div>
