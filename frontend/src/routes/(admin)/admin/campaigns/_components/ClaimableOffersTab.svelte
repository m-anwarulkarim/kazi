<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { Gift, PlusCircle, RefreshCw, Pencil, Trash2, X } from 'lucide-svelte';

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
	interface VerticalOption {
		id: string;
		slug: string;
		name: string;
	}

	let offers = $state<ClaimableOffer[]>([]);
	let verticals = $state<VerticalOption[]>([]);
	let loading = $state(false);
	let showModal = $state(false);
	let editingId = $state<string | null>(null);
	let saving = $state(false);

	const OFFER_TYPES = ['mystery_box', 'coupon', 'free_delivery', 'cashback', 'bundle'];
	const THEMES = ['emerald', 'amber', 'violet', 'rose'];

	function blankForm() {
		return {
			title: '',
			subtitle: '',
			badge_text: '',
			cta_label: 'CLAIM NOW',
			offer_type: 'mystery_box',
			banner_theme: 'emerald',
			vertical_id: '',
			max_claims_total: '' as string | number,
			max_claims_per_user: 1,
			ends_at: '',
			is_active: true,
			sort_order: 0
		};
	}
	let form = $state(blankForm());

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

	async function loadVerticals() {
		try {
			const res = await api.get<{ id: string; slug: string; name: string }[]>('/admin/verticals-tree');
			verticals = (res.data ?? []).map((v) => ({ id: v.id, slug: v.slug, name: v.name }));
		} catch {
			verticals = [];
		}
	}

	onMount(() => {
		loadOffers();
		loadVerticals();
	});

	$effect(() => {
		void country.code;
		loadOffers();
	});

	function openCreate() {
		editingId = null;
		form = blankForm();
		showModal = true;
	}

	function openEdit(o: ClaimableOffer) {
		editingId = o.id;
		form = {
			title: o.title,
			subtitle: o.subtitle ?? '',
			badge_text: o.badge_text ?? '',
			cta_label: o.cta_label,
			offer_type: o.offer_type,
			banner_theme: o.banner_theme,
			vertical_id: o.vertical_id ?? '',
			max_claims_total: o.max_claims_total ?? '',
			max_claims_per_user: o.max_claims_per_user,
			ends_at: o.ends_at ? o.ends_at.slice(0, 16) : '',
			is_active: o.is_active,
			sort_order: o.sort_order
		};
		showModal = true;
	}

	async function save() {
		if (!form.title.trim() || !form.ends_at) {
			toast.error('Title and end date are required');
			return;
		}
		saving = true;
		try {
			const payload = {
				title: form.title.trim(),
				subtitle: form.subtitle || null,
				badge_text: form.badge_text || null,
				cta_label: form.cta_label || 'CLAIM NOW',
				offer_type: form.offer_type,
				banner_theme: form.banner_theme,
				vertical_id: form.vertical_id || null,
				max_claims_total: form.max_claims_total === '' ? null : Number(form.max_claims_total),
				max_claims_per_user: Number(form.max_claims_per_user) || 1,
				ends_at: new Date(form.ends_at).toISOString(),
				is_active: form.is_active,
				sort_order: Number(form.sort_order) || 0
			};
			if (editingId) {
				await api.put(`/admin/claimable-offers/${editingId}`, payload);
				toast.success('Offer updated');
			} else {
				await api.post('/admin/claimable-offers', payload);
				toast.success('Offer created');
			}
			showModal = false;
			await loadOffers();
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not save offer');
		} finally {
			saving = false;
		}
	}

	async function toggleOffer(o: ClaimableOffer) {
		try {
			await api.patch(`/admin/claimable-offers/${o.id}/toggle`, {});
			offers = offers.map((x) => (x.id === o.id ? { ...x, is_active: !x.is_active } : x));
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not toggle offer');
		}
	}

	async function deleteOffer(o: ClaimableOffer) {
		if (!confirm(`Delete "${o.title}"?`)) return;
		try {
			await api.delete(`/admin/claimable-offers/${o.id}`);
			offers = offers.filter((x) => x.id !== o.id);
			toast.success('Offer deleted');
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not delete offer');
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
			<Button size="sm" class="h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer" onclick={openCreate}>
				<PlusCircle class="w-4 h-4 mr-1.5" />
				New Offer
			</Button>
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
							<span class="font-bold text-slate-900 dark:text-white">{o.title}</span>
							<span class="text-[10px] font-bold uppercase tracking-wide px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
								{o.offer_type}
							</span>
							<span class="text-[10px] font-bold uppercase tracking-wide px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300">
								{o.banner_theme}
							</span>
						</div>
						{#if o.subtitle}
							<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{o.subtitle}</p>
						{/if}
						<p class="text-[11px] text-slate-400 mt-1">
							{o.claimed_count}{o.max_claims_total ? ` / ${o.max_claims_total}` : ''} claimed
							{#if o.claim_rate}· {o.claim_rate.toFixed(0)}%{/if}
							· ends {new Date(o.ends_at).toLocaleDateString()}
						</p>
					</div>
					<div class="flex items-center gap-2 shrink-0">
						<Switch checked={o.is_active} onCheckedChange={() => toggleOffer(o)} />
						<button type="button" onclick={() => openEdit(o)} class="w-8 h-8 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 cursor-pointer">
							<Pencil class="w-3.5 h-3.5" />
						</button>
						<button type="button" onclick={() => deleteOffer(o)} class="w-8 h-8 rounded-lg bg-rose-50 dark:bg-rose-950/30 flex items-center justify-center text-rose-600 hover:bg-rose-100 dark:hover:bg-rose-900/40 cursor-pointer">
							<Trash2 class="w-3.5 h-3.5" />
						</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

{#if showModal}
	<div class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4" role="dialog" aria-modal="true">
		<div class="bg-white dark:bg-slate-900 rounded-2xl max-w-lg w-full max-h-[90vh] overflow-y-auto p-5 space-y-4">
			<div class="flex items-center justify-between">
				<h3 class="text-base font-black text-slate-900 dark:text-white">
					{editingId ? 'Edit Offer' : 'New Claimable Offer'}
				</h3>
				<button type="button" onclick={() => (showModal = false)} class="cursor-pointer text-slate-400 hover:text-slate-700 dark:hover:text-white">
					<X class="w-5 h-5" />
				</button>
			</div>

			<div class="space-y-3">
				<div>
					<label for="of-title" class="text-xs font-bold text-slate-600 dark:text-slate-300">Title</label>
					<input id="of-title" bind:value={form.title} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" placeholder="Mystery Reward Box" />
				</div>
				<div>
					<label for="of-subtitle" class="text-xs font-bold text-slate-600 dark:text-slate-300">Subtitle</label>
					<input id="of-subtitle" bind:value={form.subtitle} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" placeholder="Open it to reveal a surprise discount" />
				</div>
				<div class="grid grid-cols-2 gap-3">
					<div>
						<label for="of-badge" class="text-xs font-bold text-slate-600 dark:text-slate-300">Badge text</label>
						<input id="of-badge" bind:value={form.badge_text} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" placeholder="MYSTERY GIFT" />
					</div>
					<div>
						<label for="of-cta" class="text-xs font-bold text-slate-600 dark:text-slate-300">CTA label</label>
						<input id="of-cta" bind:value={form.cta_label} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" />
					</div>
				</div>
				<div class="grid grid-cols-2 gap-3">
					<div>
						<label for="of-type" class="text-xs font-bold text-slate-600 dark:text-slate-300">Offer type</label>
						<select id="of-type" bind:value={form.offer_type} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm">
							{#each OFFER_TYPES as ot}<option value={ot}>{ot}</option>{/each}
						</select>
					</div>
					<div>
						<label for="of-theme" class="text-xs font-bold text-slate-600 dark:text-slate-300">Banner theme</label>
						<select id="of-theme" bind:value={form.banner_theme} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm">
							{#each THEMES as th}<option value={th}>{th}</option>{/each}
						</select>
					</div>
				</div>
				<div>
					<label for="of-vertical" class="text-xs font-bold text-slate-600 dark:text-slate-300">Vertical</label>
					<select id="of-vertical" bind:value={form.vertical_id} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm">
						<option value="">All verticals</option>
						{#each verticals as v}<option value={v.id}>{v.name}</option>{/each}
					</select>
				</div>
				<div class="grid grid-cols-2 gap-3">
					<div>
						<label for="of-max-total" class="text-xs font-bold text-slate-600 dark:text-slate-300">Max claims total</label>
						<input id="of-max-total" type="number" bind:value={form.max_claims_total} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" placeholder="Unlimited" />
					</div>
					<div>
						<label for="of-max-user" class="text-xs font-bold text-slate-600 dark:text-slate-300">Max claims / user</label>
						<input id="of-max-user" type="number" min="1" bind:value={form.max_claims_per_user} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" />
					</div>
				</div>
				<div>
					<label for="of-ends" class="text-xs font-bold text-slate-600 dark:text-slate-300">Ends at</label>
					<input id="of-ends" type="datetime-local" bind:value={form.ends_at} class="w-full mt-1 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm" />
				</div>
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-600 dark:text-slate-300">Active</span>
					<Switch checked={form.is_active} onCheckedChange={(v) => (form.is_active = v)} />
				</div>
			</div>

			<div class="flex items-center justify-end gap-2 pt-2">
				<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer" onclick={() => (showModal = false)}>Cancel</Button>
				<Button size="sm" class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer" onclick={save} disabled={saving}>
					{saving ? 'Saving...' : editingId ? 'Save Changes' : 'Create Offer'}
				</Button>
			</div>
		</div>
	</div>
{/if}
