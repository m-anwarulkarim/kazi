<script lang="ts">
	import { api, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { Save, Loader2, Sliders, ShieldCheck, Coins } from 'lucide-svelte';

	export interface ReelsPolicySettings {
		public_feed_mode: 'approved_and_ads_only' | 'random_mix_ads_first' | 'all_active' | 'pinned_only';
		require_admin_approval: boolean;
		store_fee_minor: number;
		free_store_quota: number;
	}

	let {
		settings = $bindable()
	}: {
		settings: ReelsPolicySettings;
	} = $props();

	let saving = $state(false);
	let feeMajor = $derived(Number(((settings.store_fee_minor || 0) / 100).toFixed(2)));

	const FEED_MODES = [
		{
			value: 'approved_and_ads_only',
			title: 'Approved & Paid Ads Only',
			desc: 'Strict curation: only Admin-approved reels and Promoted Video Ads appear on /reels.'
		},
		{
			value: 'random_mix_ads_first',
			title: 'Random Mix — Ads Boosted First',
			desc: 'Promoted & pinned reels lead the feed, followed by randomized active public reels.'
		},
		{
			value: 'all_active',
			title: 'All Active Public Reels',
			desc: 'Every published public reel appears newest-first (pinned & promoted boosted on top).'
		},
		{
			value: 'pinned_only',
			title: 'Pinned Reels Only',
			desc: 'Campaign takeover: only reels with Pin Order > 0 are shown on the public /reels feed.'
		}
	] as const;

	async function savePolicy() {
		saving = true;
		try {
			const res = await api.put<ReelsPolicySettings>('/admin/reels/settings', settings);
			if (res.success && res.data) {
				settings = res.data;
				toast.success('Public Reels Feed & Fee Policy saved.');
			} else {
				toast.error(res.error || res.message || 'Failed to save policy');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to save policy'));
		} finally {
			saving = false;
		}
	}
</script>

<div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
	<div class="lg:col-span-2 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-xs space-y-4">
		<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
			<Sliders class="h-4 w-4 text-[#5B4DFF]" />
			<div>
				<h2 class="text-sm font-black text-slate-900 dark:text-white">Public /reels Main Feed Display Mode</h2>
				<p class="text-[11px] text-slate-500">Storefront per-store reels always stay live on their own store page regardless of main feed mode.</p>
			</div>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
			{#each FEED_MODES as m (m.value)}
				{@const active = settings.public_feed_mode === m.value}
				<button
					type="button"
					onclick={() => (settings = { ...settings, public_feed_mode: m.value })}
					class="rounded-2xl border p-4 text-left transition cursor-pointer {active
						? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-2 ring-[#5B4DFF]/20'
						: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
				>
					<p class="text-xs font-extrabold {active ? 'text-[#5B4DFF]' : 'text-slate-900 dark:text-white'}">{m.title}</p>
					<p class="mt-1 text-[11px] leading-relaxed text-slate-500 dark:text-slate-400">{m.desc}</p>
				</button>
			{/each}
		</div>
	</div>

	<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-xs space-y-5">
		<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
			<Coins class="h-4 w-4 text-amber-500" />
			<h2 class="text-sm font-black text-slate-900 dark:text-white">Approval & Future Store Fee</h2>
		</div>

		<div class="flex items-center justify-between gap-3">
			<div>
				<p class="text-xs font-bold text-slate-800 dark:text-white flex items-center gap-1">
					<ShieldCheck class="h-3.5 w-3.5 text-emerald-500" /> Require Admin Approval
				</p>
				<p class="text-[11px] text-slate-500">Merchant reels wait for Admin approval before main /reels feed</p>
			</div>
			<Switch
				checked={settings.require_admin_approval}
				onCheckedChange={(v) => (settings = { ...settings, require_admin_approval: v })}
			/>
		</div>

		<div class="space-y-1.5">
			<label for="store-reel-fee" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
				Store Reel Fee (Major Units — 0 = Free)
			</label>
			<input
				id="store-reel-fee"
				type="number"
				min="0"
				step="0.01"
				value={feeMajor}
				oninput={(e) => {
					const val = Math.max(0, Number((e.currentTarget as HTMLInputElement).value) || 0);
					settings = { ...settings, store_fee_minor: Math.round(val * 100) };
				}}
				class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white"
			/>
		</div>

		<div class="space-y-1.5">
			<label for="free-store-quota" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
				Free Monthly Store Quota (0 = Unlimited)
			</label>
			<input
				id="free-store-quota"
				type="number"
				min="0"
				value={settings.free_store_quota}
				oninput={(e) => {
					const val = Math.max(0, Number((e.currentTarget as HTMLInputElement).value) || 0);
					settings = { ...settings, free_store_quota: Math.floor(val) };
				}}
				class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white"
			/>
		</div>

		<Button
			type="button"
			disabled={saving}
			onclick={savePolicy}
			class="w-full h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
		>
			{#if saving}
				<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
			{:else}
				<Save class="mr-1.5 h-4 w-4" />
			{/if}
			Save Feed & Fee Policy
		</Button>
	</div>
</div>
