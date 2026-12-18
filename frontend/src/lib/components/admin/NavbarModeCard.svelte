<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { getPublicSettings, invalidatePublicSettingsCache } from '$lib/utils/public-settings';
	import { navbarIntent } from '$lib/stores/navbar-intent.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { cn } from '$lib/utils.js';
	import { CheckCircle2, LayoutTemplate, Loader2, Sparkles } from 'lucide-svelte';

	let mode = $state<'ai_dynamic' | 'classic'>('ai_dynamic');
	let saving = $state(false);
	let loaded = $state(false);

	onMount(async () => {
		try {
			const data = await getPublicSettings(true);
			const ui = data?.['ui'] as Record<string, unknown> | undefined;
			if (ui && ui.navbar_mode === 'classic') {
				mode = 'classic';
			} else {
				mode = 'ai_dynamic';
			}
		} catch {
			// default ai_dynamic
		} finally {
			loaded = true;
		}
	});

	async function selectMode(next: 'ai_dynamic' | 'classic') {
		if (saving || next === mode) return;
		const prev = mode;
		mode = next;
		saving = true;
		try {
			const res = await api.put('/admin/system-settings/ui', { navbar_mode: next });
			if (res.success) {
				invalidatePublicSettingsCache();
				navbarIntent.setNavbarMode(next);
				if (typeof window !== 'undefined') {
					window.dispatchEvent(new CustomEvent('kazi:navbar-mode-changed', { detail: { mode: next } }));
				}
				toast.success(
					next === 'ai_dynamic'
						? 'Navbar set to AI Dynamic (Clean Hero — Intent CTA Only)'
						: 'Navbar set to Classic (Always Show Top Service Links)'
				);
			} else {
				mode = prev;
				toast.error(res.error || 'Could not update navbar mode');
			}
		} catch (e: any) {
			mode = prev;
			toast.error(e?.message || 'Could not update navbar mode');
		} finally {
			saving = false;
		}
	}
</script>

<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-2.5">
			<LayoutTemplate class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
			<div>
				<h2 class="text-base font-bold text-slate-900 dark:text-white">Public Navbar Mode</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Switch between the minimalist AI-driven header or always-visible top category links.
				</p>
			</div>
		</div>
		{#if saving || !loaded}
			<span class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500">
				<Loader2 class="w-3.5 h-3.5 animate-spin" /> {saving ? 'Saving...' : 'Loading...'}
			</span>
		{/if}
	</div>

	<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
		<Button
			type="button"
			variant="outline"
			disabled={saving}
			onclick={() => selectMode('ai_dynamic')}
			class={cn(
				'h-auto w-full flex-col items-start justify-start text-left whitespace-normal p-4 rounded-xl border transition-all cursor-pointer',
				mode === 'ai_dynamic'
					? 'border-emerald-500 bg-emerald-50/70 dark:bg-emerald-950/40 ring-2 ring-emerald-500/20 hover:bg-emerald-50/80'
					: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'
			)}
		>
			<div class="flex w-full items-center justify-between gap-2 mb-1">
				<span class="inline-flex items-center gap-1.5 text-sm font-bold text-slate-900 dark:text-white">
					<Sparkles class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
					AI Dynamic (Clean Hero — Intent CTA Only)
				</span>
				{#if mode === 'ai_dynamic'}
					<CheckCircle2 class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
				{/if}
			</div>
			<p class="text-xs font-normal text-slate-500 dark:text-slate-400 leading-relaxed">
				Hides static Food / Rides / All Services on the homepage until the customer types, speaks, drops a photo, or asks for all services.
			</p>
		</Button>

		<Button
			type="button"
			variant="outline"
			disabled={saving}
			onclick={() => selectMode('classic')}
			class={cn(
				'h-auto w-full flex-col items-start justify-start text-left whitespace-normal p-4 rounded-xl border transition-all cursor-pointer',
				mode === 'classic'
					? 'border-indigo-500 bg-indigo-50/70 dark:bg-indigo-950/40 ring-2 ring-indigo-500/20 hover:bg-indigo-50/80'
					: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'
			)}
		>
			<div class="flex w-full items-center justify-between gap-2 mb-1">
				<span class="inline-flex items-center gap-1.5 text-sm font-bold text-slate-900 dark:text-white">
					<LayoutTemplate class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
					Classic (Always Show Top Service Links)
				</span>
				{#if mode === 'classic'}
					<CheckCircle2 class="w-4 h-4 text-indigo-600 dark:text-indigo-400 shrink-0" />
				{/if}
			</div>
			<p class="text-xs font-normal text-slate-500 dark:text-slate-400 leading-relaxed">
				Always displays Food, Rides, and All Services in the desktop header while still showing live intent CTA pills on the right.
			</p>
		</Button>
	</div>
</section>
