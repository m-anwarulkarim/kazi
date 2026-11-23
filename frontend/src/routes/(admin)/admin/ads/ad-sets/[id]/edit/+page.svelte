<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Target,
		Pencil,
		CheckCircle2,
		Plus,
		DollarSign
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let setId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		name: '',
		campaign_name: '',
		campaign_id: '',
		merchant_name: '',
		status: 'active',
		bid_model: 'cpc',
		bid_amount_bdt: 12,
		budget_bdt: 1500,
		budget_type: 'daily',
		placements: ['sponsored_search', 'banner'],
		audience_type: 'core',
		starts_at: '',
		ends_at: ''
	});

	const PLACEMENT_OPTIONS = [
		{ id: 'sponsored_search', label: 'সার্চের শীর্ষে (Sponsored Search)' },
		{ id: 'banner', label: 'হোমপেজ ব্যানার (Home Banner)' },
		{ id: 'featured', label: 'ফিচার্ড স্পট (Featured Listing)' },
		{ id: 'checkout', label: 'চেকআউট ক্রস-সেল (Checkout Suggestion)' },
		{ id: 'notification_push', label: 'স্পনসর্ড পুশ নোটিফিকেশন (Push Ad)' },
		{ id: 'category_takeover', label: 'ক্যাটাগরি টেকওভার (Category Top)' }
	];

	onMount(async () => {
		try {
			const raw = await api.get<any>(`/admin/ads/ad-sets/${setId}`);
			const res = raw?.data || raw;
			if (res) {
				form.name = res.name || '';
				form.campaign_name = res.campaign_name || '';
				form.campaign_id = res.campaign_id || '';
				form.merchant_name = res.merchant_name || 'KAZI SuperApp';
				form.status = res.status || 'active';
				form.bid_model = res.bid_model || 'cpc';
				form.bid_amount_bdt = (res.bid_amount || 500) / 100;
				form.budget_bdt = (res.budget || 50000) / 100;
				form.budget_type = res.budget_type || 'daily';
				form.audience_type = res.audience_type || 'core';
				if (Array.isArray(res.placements)) form.placements = res.placements;
				if (res.starts_at) form.starts_at = new Date(res.starts_at).toISOString().slice(0, 10);
				if (res.ends_at) form.ends_at = new Date(res.ends_at).toISOString().slice(0, 10);
			}
		} catch (err: any) {
			toast.error(t('failed_to_load_ad_set'));
		} finally {
			loading = false;
		}
	});

	function togglePlacement(id: string) {
		if (form.placements.includes(id)) {
			if (form.placements.length > 1) {
				form.placements = form.placements.filter((p) => p !== id);
			} else {
				toast.error(t('at_least_one_placement_required'));
			}
		} else {
			form.placements = [...form.placements, id];
		}
	}

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(t('please_enter_ad_set_name'));
			return;
		}

		saving = true;
		try {
			await api.put(`/admin/ads/ad-sets/${setId}`, {
				name: form.name.trim(),
				status: form.status,
				bid_model: form.bid_model,
				bid_amount: Math.round(form.bid_amount_bdt * 100),
				budget: Math.round(form.budget_bdt * 100),
				budget_type: form.budget_type,
				placements: form.placements,
				audience_type: form.audience_type,
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			});
			toast.success(t('ad_set_updated_successfully'));
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update ad set');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('edit_ad_set')} — KAZI Admin</title>
</svelte:head>

<div class="max-w-4xl mx-auto space-y-6 pb-20">
	<!-- Top Navigation -->
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<a
				href="/admin/ads"
				class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Pencil class="w-6 h-6 text-indigo-600" />
					{t('edit_ad_set')}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">Campaign: {form.campaign_name} • {form.merchant_name}</p>
			</div>
		</div>

		<a
			href="/admin/ads/creatives/create?campaign_id={form.campaign_id}&ad_set_id={setId}"
			class="inline-flex items-center gap-2 px-4 py-2 bg-indigo-50 hover:bg-indigo-100 text-indigo-700 text-xs font-bold rounded-xl border border-indigo-200 transition-colors cursor-pointer"
		>
			<Plus class="w-4 h-4" />
			{t('add_creative')}
		</a>
	</div>

	{#if loading}
		<div class="p-12 text-center text-slate-400 font-medium">
			{t('loading')}
		</div>
	{:else}
		<form onsubmit={handleUpdate} class="space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-8 space-y-6">
				<!-- Ad Set Name -->
				<div class="space-y-1.5">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('ad_set_name')}
					</label>
					<input
						type="text"
						bind:value={form.name}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					/>
				</div>

				<!-- Placements -->
				<div class="space-y-3 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('placements_24')}
					</label>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
						{#each PLACEMENT_OPTIONS as p}
							{@const selected = form.placements.includes(p.id)}
							<button
								type="button"
								onclick={() => togglePlacement(p.id)}
								class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer flex items-center gap-3 {selected
									? 'border-indigo-600 bg-indigo-50/50 shadow-2xs font-bold text-indigo-900'
									: 'border-slate-200 hover:bg-slate-50 text-slate-700'}"
							>
								<div class="w-5 h-5 rounded-md border flex items-center justify-center shrink-0 {selected ? 'bg-indigo-600 border-indigo-600 text-white' : 'border-slate-300 bg-white'}">
									{#if selected}
										<CheckCircle2 class="w-3.5 h-3.5" />
									{/if}
								</div>
								<div class="text-xs">{p.label}</div>
							</button>
						{/each}
					</div>
				</div>

				<!-- Bidding & Budget -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('bidding_budget')}
					</label>
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
						{#each ['cpc', 'cpm', 'cpa'] as b}
							<button
								type="button"
								onclick={() => (form.bid_model = b)}
								class="p-3 rounded-2xl border text-center transition-all cursor-pointer font-bold uppercase text-xs {form.bid_model === b
									? 'border-indigo-600 bg-indigo-50 text-indigo-700'
									: 'border-slate-200 hover:bg-slate-50 text-slate-600'}"
							>
								{b}
							</button>
						{/each}
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">
								{isBn ? `বিড রেট (${form.bid_model.toUpperCase()} BDT)` : `Bid Rate (${form.bid_model.toUpperCase()})`}
							</label>
							<input
								type="number"
								min="1"
								step="1"
								bind:value={form.bid_amount_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">
								{t('budget_bdt')}
							</label>
							<input
								type="number"
								min="50"
								step="50"
								bind:value={form.budget_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
							/>
						</div>
					</div>
				</div>

				<!-- Status & Dates -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-2 border-t border-slate-100">
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('mads_field_starts')}</label>
						<input
							type="date"
							bind:value={form.starts_at}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('mads_field_ends')}</label>
						<input
							type="date"
							bind:value={form.ends_at}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('admin_col_status')}</label>
						<select
							bind:value={form.status}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
						>
							<option value="active">{t('active')}</option>
							<option value="paused">{t('mads_status_paused')}</option>
							<option value="completed">{t('ref_tab_completed')}</option>
							<option value="archived">{t('archived')}</option>
						</select>
					</div>
				</div>
			</Card>

			<!-- Bottom Buttons -->
			<div class="flex items-center justify-end gap-3">
				<a
					href="/admin/ads"
					class="px-5 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-bold transition-colors cursor-pointer"
				>
					{t('cancel')}
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="px-6 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer"
				>
					{saving ? (t('saving')) : (t('save_changes'))}
				</Button>
			</div>
		</form>
	{/if}
</div>
