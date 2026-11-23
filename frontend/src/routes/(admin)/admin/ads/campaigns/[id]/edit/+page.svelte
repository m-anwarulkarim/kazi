<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Eye,
		MousePointerClick,
		ShoppingBag,
		CheckCircle2,
		Pencil,
		Plus,
		Target,
		Calendar
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let campId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		name: '',
		merchant_name: '',
		objective: 'traffic',
		status: 'active',
		starts_at: '',
		ends_at: ''
	});

	onMount(async () => {
		try {
			const raw = await api.get<any>(`/admin/ads/campaigns/${campId}`);
			const res = raw?.data || raw;
			if (res) {
				form.name = res.name || '';
				form.merchant_name = res.merchant_name || 'KAZI SuperApp';
				form.objective = res.objective || 'traffic';
				form.status = res.status || 'active';
				if (res.starts_at) form.starts_at = new Date(res.starts_at).toISOString().slice(0, 10);
				if (res.ends_at) form.ends_at = new Date(res.ends_at).toISOString().slice(0, 10);
			}
		} catch (err: any) {
			toast.error(t('failed_to_load_campaign'));
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(t('please_enter_campaign_name'));
			return;
		}

		saving = true;
		try {
			await api.put(`/admin/ads/campaigns/${campId}`, {
				name: form.name.trim(),
				objective: form.objective,
				status: form.status,
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			});
			toast.success(t('campaign_updated_successfully'));
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update campaign');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('edit_campaign')} — KAZI Admin</title>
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
					{t('edit_campaign')}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">ID: {campId} • {form.merchant_name}</p>
			</div>
		</div>

		<a
			href="/admin/ads/ad-sets/create?campaign_id={campId}"
			class="inline-flex items-center gap-2 px-4 py-2 bg-indigo-50 hover:bg-indigo-100 text-indigo-700 text-xs font-bold rounded-xl border border-indigo-200 transition-colors cursor-pointer"
		>
			<Plus class="w-4 h-4" />
			{t('add_ad_set')}
		</a>
	</div>

	{#if loading}
		<div class="p-12 text-center text-slate-400 font-medium">
			{t('loading')}
		</div>
	{:else}
		<form onsubmit={handleUpdate} class="space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-8 space-y-6">
				<!-- Campaign Name -->
				<div class="space-y-1.5">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('mads_field_name')}
					</label>
					<input
						type="text"
						bind:value={form.name}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					/>
				</div>

				<!-- Objective Selection -->
				<div class="space-y-3 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('campaign_objective')}
					</label>
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
						<!-- Awareness -->
						<button
							type="button"
							onclick={() => (form.objective = 'awareness')}
							class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex flex-col justify-between {form.objective === 'awareness'
								? 'border-purple-600 bg-purple-50/60 shadow-xs ring-2 ring-purple-500/20'
								: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
						>
							<div class="flex items-center justify-between w-full mb-3">
								<div class="w-9 h-9 rounded-xl bg-purple-100 text-purple-700 flex items-center justify-center">
									<Eye class="w-5 h-5" />
								</div>
								{#if form.objective === 'awareness'}
									<CheckCircle2 class="w-5 h-5 text-purple-600" />
								{/if}
							</div>
							<div>
								<div class="text-sm font-bold text-slate-900">{t('awareness')}</div>
								<p class="text-xs text-slate-500 mt-1">
									{t('maximize_reach_and_impressions')}
								</p>
							</div>
						</button>

						<!-- Traffic -->
						<button
							type="button"
							onclick={() => (form.objective = 'traffic')}
							class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex flex-col justify-between {form.objective === 'traffic'
								? 'border-indigo-600 bg-indigo-50/60 shadow-xs ring-2 ring-indigo-500/20'
								: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
						>
							<div class="flex items-center justify-between w-full mb-3">
								<div class="w-9 h-9 rounded-xl bg-indigo-100 text-indigo-700 flex items-center justify-center">
									<MousePointerClick class="w-5 h-5" />
								</div>
								{#if form.objective === 'traffic'}
									<CheckCircle2 class="w-5 h-5 text-indigo-600" />
								{/if}
							</div>
							<div>
								<div class="text-sm font-bold text-slate-900">{t('traffic')}</div>
								<p class="text-xs text-slate-500 mt-1">
									{t('maximize_clicks_to_storemenu')}
								</p>
							</div>
						</button>

						<!-- Conversion -->
						<button
							type="button"
							onclick={() => (form.objective = 'conversion')}
							class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex flex-col justify-between {form.objective === 'conversion'
								? 'border-emerald-600 bg-emerald-50/60 shadow-xs ring-2 ring-emerald-500/20'
								: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
						>
							<div class="flex items-center justify-between w-full mb-3">
								<div class="w-9 h-9 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center">
									<ShoppingBag class="w-5 h-5" />
								</div>
								{#if form.objective === 'conversion'}
									<CheckCircle2 class="w-5 h-5 text-emerald-600" />
								{/if}
							</div>
							<div>
								<div class="text-sm font-bold text-slate-900">{t('conversion')}</div>
								<p class="text-xs text-slate-500 mt-1">
									{t('optimize_for_direct_orders_and_sales')}
								</p>
							</div>
						</button>
					</div>
				</div>

				<!-- Dates & Status -->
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
