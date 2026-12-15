<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import ConfirmDialog from '../../dispatch/_components/ConfirmDialog.svelte';
	import { cleanMojibake } from '$lib/utils/clean-mojibake';
	import { toast } from 'svelte-sonner';
	import { Gift, PlusCircle, RefreshCw, Pencil, Trash2 } from 'lucide-svelte';

	interface ClaimableOffer {
		id: string;
		title: string;
		subtitle?: string;
		badge_text?: string;
		cta_label: string;
		offer_type: string;
		banner_theme: string;
		zone_id?: string;
		vertical_id?: string;
		max_claims_total?: number;
		max_claims_per_user: number;
		claimed_count: number;
		starts_at: string;
		ends_at: string;
		is_active: boolean;
		sort_order: number;
		claim_rate?: number;
	}

	let offers = $state<ClaimableOffer[]>([]);
	let loading = $state(false);
	let pendingDelete = $state<ClaimableOffer | null>(null);
	let deleting = $state(false);

	async function loadOffers() {
		loading = true;
		try {
			const res = await api.get<ClaimableOffer[]>('/admin/claimable-offers');
			offers = res.data ?? [];
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not load claimable offers');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadOffers();
	});

	$effect(() => {
		void country.code;
		void loadOffers();
	});

	async function toggleOffer(o: ClaimableOffer) {
		try {
			await api.patch(`/admin/claimable-offers/${o.id}/toggle`, {});
			offers = offers.map((x) => (x.id === o.id ? { ...x, is_active: !x.is_active } : x));
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not toggle offer');
		}
	}

	async function confirmDeleteOffer() {
		const o = pendingDelete;
		if (!o || deleting) return;
		deleting = true;
		try {
			await api.delete(`/admin/claimable-offers/${o.id}`);
			offers = offers.filter((x) => x.id !== o.id);
			pendingDelete = null;
			toast.success('Offer deleted');
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not delete offer');
		} finally {
			deleting = false;
		}
	}
</script>

<div class="space-y-5">
	<div class="flex items-center justify-between gap-3">
		<div class="flex items-center gap-2.5">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white flex items-center justify-center shadow-md">
				<Gift class="w-5 h-5" />
			</div>
			<div>
				<h2 class="text-lg font-black text-slate-900 dark:text-white">Claimable Offers & Mystery Banners</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Scoped to {country.current.name} ({country.current.code}) — the active country above
				</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" class="h-9 rounded-xl text-xs font-bold cursor-pointer" onclick={loadOffers} disabled={loading}>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				Refresh
			</Button>
			<a href="/admin/campaigns/offers/new">
				<Button size="sm" class="h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
					<PlusCircle class="w-4 h-4 mr-1.5" />
					New Offer
				</Button>
			</a>
		</div>
	</div>

	{#if loading}
		<p class="text-sm text-slate-400 text-center py-10">Loading...</p>
	{:else if offers.length === 0}
		<p class="text-sm text-slate-400 text-center py-10">No claimable offers for this country yet.</p>
	{:else}
		<div class="space-y-2.5">
			{#each offers as o (o.id)}
				<div class="flex items-center justify-between gap-3 p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900">
					<div class="min-w-0 flex-1">
						<div class="flex items-center gap-2 flex-wrap">
							<span class="font-bold text-slate-900 dark:text-white">{cleanMojibake(o.title)}</span>
							<span class="text-[10px] font-bold uppercase tracking-wide px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
								{o.offer_type}
							</span>
							<span class="text-[10px] font-bold uppercase tracking-wide px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300">
								{o.banner_theme}
							</span>
						</div>
						{#if o.subtitle}
							<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{cleanMojibake(o.subtitle)}</p>
						{/if}
						<p class="text-[11px] text-slate-400 mt-1">
							{o.claimed_count}{o.max_claims_total ? ` / ${o.max_claims_total}` : ''} claimed
							{#if o.claim_rate}· {o.claim_rate.toFixed(0)}%{/if}
							· ends {new Date(o.ends_at).toLocaleDateString()}
						</p>
					</div>
					<div class="flex items-center gap-2 shrink-0">
						<Switch checked={o.is_active} onCheckedChange={() => toggleOffer(o)} />
						<a
							href={`/admin/campaigns/offers/${encodeURIComponent(o.id)}/edit`}
							class="w-8 h-8 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 cursor-pointer"
							title="Edit offer"
						>
							<Pencil class="w-3.5 h-3.5" />
						</a>
						<button type="button" onclick={() => (pendingDelete = o)} class="w-8 h-8 rounded-lg bg-rose-50 dark:bg-rose-950/30 flex items-center justify-center text-rose-600 hover:bg-rose-100 dark:hover:bg-rose-900/40 cursor-pointer" title="Delete offer">
							<Trash2 class="w-3.5 h-3.5" />
						</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<ConfirmDialog
	open={pendingDelete !== null}
	title="Delete claimable offer?"
	tone="danger"
	confirmLabel="Yes, delete"
	busy={deleting}
	onconfirm={confirmDeleteOffer}
	oncancel={() => (pendingDelete = null)}
>
	<p>
		Deleting "{cleanMojibake(pendingDelete?.title)}" will immediately remove this banner from the storefront.
	</p>
</ConfirmDialog>
