<script lang="ts">
	import type { Snippet } from 'svelte';
	import { ArrowLeft, Loader2, Save } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';

	let {
		title,
		subtitle = '',
		backHref,
		backLabel = 'Back',
		submitLabel = 'Save',
		saving = false,
		disabled = false,
		formId = 'entity-form',
		onsubmit,
		headerActions,
		main,
		sidebar
	}: {
		title: string;
		subtitle?: string;
		backHref: string;
		backLabel?: string;
		submitLabel?: string;
		saving?: boolean;
		disabled?: boolean;
		formId?: string;
		onsubmit?: (e: SubmitEvent) => void | Promise<void>;
		headerActions?: Snippet;
		main: Snippet;
		sidebar?: Snippet;
	} = $props();

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		onsubmit?.(e);
	}
</script>

<div class="mx-auto max-w-6xl space-y-6 pb-16">
	<!-- Sticky Top Header Bar -->
	<div
		class="sticky top-0 z-20 -mx-2 rounded-2xl border border-slate-200/90 bg-white/95 px-4 py-3.5 shadow-2xs backdrop-blur sm:mx-0 sm:px-5"
	>
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="min-w-0 space-y-1">
				<a
					href={backHref}
					class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 transition-colors hover:text-[#5B4DFF]"
				>
					<ArrowLeft class="h-3.5 w-3.5" />
					<span>{backLabel}</span>
				</a>
				<h1 class="truncate text-xl font-black tracking-tight text-slate-900 sm:text-2xl">
					{title}
				</h1>
				{#if subtitle}
					<p class="text-xs font-medium text-slate-500 sm:text-sm">{subtitle}</p>
				{/if}
			</div>

			<div class="flex flex-wrap items-center gap-2.5">
				{@render headerActions?.()}
				<a href={backHref}>
					<Button
						type="button"
						variant="outline"
						class="h-10 rounded-xl border-slate-200 bg-white px-4 text-xs font-bold text-slate-700 hover:bg-slate-50"
					>
						Cancel
					</Button>
				</a>
				<Button
					type="submit"
					form={formId}
					disabled={saving || disabled}
					class="h-10 cursor-pointer rounded-xl bg-[#5B4DFF] px-5 text-xs font-bold text-white shadow-sm shadow-[#5B4DFF]/25 transition-all hover:bg-[#4838F5] active:scale-95 disabled:opacity-60"
				>
					{#if saving}
						<Loader2 class="mr-2 h-4 w-4 animate-spin" />
					{:else}
						<Save class="mr-2 h-4 w-4" />
					{/if}
					<span>{submitLabel}</span>
				</Button>
			</div>
		</div>
	</div>

	<!-- Responsive 2-Column Form Body -->
	<form id={formId} novalidate onsubmit={handleSubmit} class="grid grid-cols-1 gap-6 lg:grid-cols-3">
		<div class={sidebar ? 'space-y-6 lg:col-span-2' : 'space-y-6 lg:col-span-3'}>
			{@render main()}
		</div>

		{#if sidebar}
			<div class="space-y-6 lg:col-span-1">
				{@render sidebar()}
			</div>
		{/if}
	</form>
</div>
