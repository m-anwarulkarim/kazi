<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import AdminAdEditTabs from '$lib/components/ads/AdminAdEditTabs.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Target,
		Pencil,
		CheckCircle2,
		Plus,
		DollarSign,
		Layers,
		ArrowRight,
		Users,
		MapPin,
		Smartphone,
		Eye,
		Globe
	} from 'lucide-svelte';

	interface CountryOption {
		code: string;
		name: string;
		currency?: string;
	}

	let isBn = $derived(i18n.isBangla);
	let setId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);
	let zones = $state<Array<{ id: string; name: string }>>([]);
	let countries = $state<CountryOption[]>([]);
	let childCreatives = $state<Array<{ id: string; name: string; status: string; format: string; headline?: string }>>([]);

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
		target_country_mode: 'all' as 'all' | 'specific',
		selected_countries: ['BD'] as string[],
		selected_zones: [] as string[],
		devices: ['android', 'ios'],
		user_segment: 'all',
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

	function parseJsonField<T>(val: unknown, fallback: T): T {
		if (!val) return fallback;
		if (typeof val === 'string') {
			try {
				return JSON.parse(val) as T;
			} catch {
				return fallback;
			}
		}
		return val as T;
	}

	onMount(async () => {
		try {
			const [raw, crRaw, zoneRaw, countryRaw] = await Promise.all([
				api.get<any>(`/admin/ads/ad-sets/${setId}`),
				api.get<any>(`/admin/ads/creatives?ad_set_id=${setId}&limit=50`).catch(() => null),
				api.get<any>('/admin/zones').catch(() => null),
				api.get<any>('/config/countries').catch(() => null)
			]);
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
				const parsedPlacements = parseJsonField<string[]>(res.placements, []);
				if (Array.isArray(parsedPlacements) && parsedPlacements.length > 0) form.placements = parsedPlacements;
				const tgt = parseJsonField<Record<string, any>>(res.targeting, {});
				if (Array.isArray(tgt.countries)) {
					if (tgt.countries.includes('ALL') || tgt.countries.includes('GLOBAL')) {
						form.target_country_mode = 'all';
					} else if (tgt.countries.length > 0) {
						form.target_country_mode = 'specific';
						form.selected_countries = tgt.countries;
					}
				}
				if (Array.isArray(tgt.zones)) form.selected_zones = tgt.zones;
				if (Array.isArray(tgt.devices) && tgt.devices.length > 0) form.devices = tgt.devices;
				if (typeof tgt.segment === 'string' && tgt.segment) form.user_segment = tgt.segment;
				if (res.starts_at) form.starts_at = new Date(res.starts_at).toISOString().slice(0, 10);
				if (res.ends_at) form.ends_at = new Date(res.ends_at).toISOString().slice(0, 10);
			}
			const crData = crRaw?.data || crRaw;
			const crList = crData?.ads || (Array.isArray(crData) ? crData : []);
			if (Array.isArray(crList)) childCreatives = crList;

			const zData = zoneRaw?.data || zoneRaw;
			const zList = Array.isArray(zData) ? zData : (zData?.zones || []);
			if (Array.isArray(zList)) zones = zList;

			const countryData = countryRaw?.data || (Array.isArray(countryRaw) ? countryRaw : []);
			if (Array.isArray(countryData) && countryData.length > 0) {
				countries = countryData;
			} else {
				countries = [
					{ code: 'BD', name: 'Bangladesh', currency: 'BDT' },
					{ code: 'GB', name: 'United Kingdom', currency: 'GBP' },
					{ code: 'US', name: 'United States', currency: 'USD' }
				];
			}
		} catch (err: any) {
			toast.error(t('failed_to_load_ad_set'));
		} finally {
			loading = false;
		}
	});

	function toggleZone(id: string) {
		if (form.selected_zones.includes(id)) {
			form.selected_zones = form.selected_zones.filter((z) => z !== id);
		} else {
			form.selected_zones = [...form.selected_zones, id];
		}
	}

	function toggleDevice(dev: string) {
		if (form.devices.includes(dev)) {
			if (form.devices.length > 1) form.devices = form.devices.filter((d) => d !== dev);
		} else {
			form.devices = [...form.devices, dev];
		}
	}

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

	async function saveAdSet(nextAction: 'list' | 'creative' = 'list') {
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
				targeting: {
					countries: form.target_country_mode === 'all' ? ['ALL'] : form.selected_countries,
					zones: form.selected_zones,
					devices: form.devices,
					segment: form.user_segment
				},
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			});
			toast.success(t('ad_set_updated_successfully'));
			if (nextAction === 'creative') {
				if (childCreatives.length > 0) {
					goto(`/admin/ads/creatives/${childCreatives[0].id}/edit`);
				} else {
					goto(`/admin/ads/creatives/create?campaign_id=${form.campaign_id}&ad_set_id=${setId}`);
				}
			} else {
				goto('/admin/ads');
			}
		} catch (err: any) {
			toast.error(err.message || 'Failed to update ad set');
		} finally {
			saving = false;
		}
	}

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		await saveAdSet('list');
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

		<div class="flex flex-wrap items-center gap-2">
			{#if form.campaign_id}
				<a
					href="/admin/ads/campaigns/{form.campaign_id}/edit"
					class="inline-flex items-center gap-1.5 px-3 py-2 bg-white hover:bg-slate-50 text-slate-700 text-xs font-bold rounded-xl border border-slate-200 transition-colors"
				>
					← {isBn ? 'ক্যাম্পেইন এডিট' : 'Edit Campaign'}
				</a>
			{/if}
			{#if childCreatives.length > 0}
				<a
					href="/admin/ads/creatives/{childCreatives[0].id}/edit"
					class="inline-flex items-center gap-1.5 px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-xs transition-colors"
				>
					<Layers class="w-3.5 h-3.5" />
					{isBn ? `ক্রিয়েটিভ এডিট (${childCreatives.length})` : `Edit Creative (${childCreatives.length})`}
				</a>
			{/if}
			<a
				href="/admin/ads/creatives/create?campaign_id={form.campaign_id}&ad_set_id={setId}"
				class="inline-flex items-center gap-2 px-4 py-2 bg-indigo-50 hover:bg-indigo-100 text-indigo-700 text-xs font-bold rounded-xl border border-indigo-200 transition-colors cursor-pointer"
			>
				<Plus class="w-4 h-4" />
				{t('add_creative')}
			</a>
		</div>
	</div>

	<AdminAdEditTabs
		activeLevel={2}
		campaignId={form.campaign_id}
		adSetId={setId}
		creativeId={childCreatives[0]?.id || ''}
	/>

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

				<!-- Audience & Targeting -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider flex items-center gap-1.5">
						<Users class="w-3.5 h-3.5 text-indigo-600" />
						{isBn ? 'অডিয়েন্স ও টার্গেটিং' : 'Audience & Targeting'}
					</label>

					<div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
						{#each [
							{ id: 'core', label: 'Core (All)' },
							{ id: 'behavioral', label: 'Behavioral' },
							{ id: 'retargeting', label: 'Retargeting' },
							{ id: 'lookalike', label: 'Lookalike' }
						] as aud}
							<button
								type="button"
								onclick={() => (form.audience_type = aud.id)}
								class="p-2.5 rounded-xl border text-center text-xs font-bold transition-all cursor-pointer {form.audience_type === aud.id
									? 'border-indigo-600 bg-indigo-50 text-indigo-700'
									: 'border-slate-200 hover:bg-slate-50 text-slate-600'}"
							>
								{aud.label}
							</button>
						{/each}
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1 flex items-center gap-1">
								<Smartphone class="w-3.5 h-3.5 text-slate-500" />
								{isBn ? 'ডিভাইস টার্গেটিং' : 'Target Devices'}
							</label>
							<div class="flex gap-2">
								{#each ['android', 'ios', 'web'] as dev}
									<button
										type="button"
										onclick={() => toggleDevice(dev)}
										class="px-3 py-1.5 rounded-xl border text-xs font-bold uppercase cursor-pointer {form.devices.includes(dev)
											? 'border-indigo-600 bg-indigo-50 text-indigo-700'
											: 'border-slate-200 text-slate-500'}"
									>
										{dev}
									</button>
								{/each}
							</div>
						</div>

						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">
								{isBn ? 'ইউজার সেগমেন্ট' : 'User Segment'}
							</label>
							<select
								bind:value={form.user_segment}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							>
								<option value="all">All Users</option>
								<option value="new_users">New Users Only</option>
								<option value="returning">Returning Customers</option>
								<option value="vip">VIP / High Order Value</option>
							</select>
						</div>
					</div>

					<!-- Country & Zone Targeting -->
					<div class="space-y-3 p-3.5 rounded-2xl bg-slate-50 border border-slate-200/80">
						<div class="flex items-center justify-between">
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Globe class="w-4 h-4 text-indigo-600" />
								<span>{isBn ? 'দেশ ভিত্তিক টার্গেটিং (Country Targeting)' : 'Country Targeting'}</span>
							</div>
							<span class="text-[11px] text-slate-500">
								{form.target_country_mode === 'all'
									? (isBn ? 'সব দেশে সক্রিয় (Global / Worldwide)' : 'Worldwide')
									: `${form.selected_countries.join(', ')}`}
							</span>
						</div>

						<div class="grid grid-cols-2 gap-2">
							<button
								type="button"
								onclick={() => (form.target_country_mode = 'all')}
								class="p-2.5 rounded-xl border text-left transition-all cursor-pointer {form.target_country_mode === 'all'
									? 'bg-indigo-600 text-white border-indigo-600 font-bold shadow-2xs'
									: 'bg-white text-slate-700 border-slate-200 hover:bg-slate-100'}"
							>
								<div class="text-xs flex items-center gap-1.5">
									<Globe class="w-3.5 h-3.5 shrink-0" />
									<span>{isBn ? 'সব দেশ (Global)' : 'All Countries'}</span>
								</div>
								<div class="text-[10px] opacity-80 mt-0.5">{isBn ? 'সারা বিশ্বে যেকোনো ইউজার দেখতে পাবে' : 'Visible everywhere worldwide'}</div>
							</button>

							<button
								type="button"
								onclick={() => (form.target_country_mode = 'specific')}
								class="p-2.5 rounded-xl border text-left transition-all cursor-pointer {form.target_country_mode === 'specific'
									? 'bg-indigo-600 text-white border-indigo-600 font-bold shadow-2xs'
									: 'bg-white text-slate-700 border-slate-200 hover:bg-slate-100'}"
							>
								<div class="text-xs flex items-center gap-1.5">
									<Target class="w-3.5 h-3.5 shrink-0" />
									<span>{isBn ? 'নির্দিষ্ট দেশসমূহ' : 'Specific Countries'}</span>
								</div>
								<div class="text-[10px] opacity-80 mt-0.5">{isBn ? 'শুধু বাছাইকৃত দেশের ইউজারদের দেখানো হবে' : 'Target select markets'}</div>
							</button>
						</div>

						{#if form.target_country_mode === 'specific'}
							<div class="pt-1 flex flex-wrap gap-2">
								{#each countries as c}
									{@const checked = form.selected_countries.includes(c.code)}
									<button
										type="button"
										onclick={() => {
											if (checked) {
												if (form.selected_countries.length > 1) {
													form.selected_countries = form.selected_countries.filter((code) => code !== c.code);
												} else {
													toast.warning(isBn ? 'অন্তত একটি দেশ সিলেক্ট রাখতে হবে' : 'Keep at least one country');
												}
											} else {
												form.selected_countries = [...form.selected_countries, c.code];
											}
										}}
										class="px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer flex items-center gap-1.5 {checked
											? 'bg-indigo-600 text-white border-indigo-600 shadow-2xs'
											: 'bg-white text-slate-700 border-slate-200 hover:bg-slate-100'}"
									>
										<Globe class="w-3.5 h-3.5 shrink-0 opacity-80" />
										<span class="px-1.5 py-0.5 rounded text-[10px] font-mono font-bold {checked ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'}">{c.code}</span>
										<span>{c.name}</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>

					{#if zones.length > 0}
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1.5 flex items-center gap-1">
								<MapPin class="w-3.5 h-3.5 text-slate-500" />
								{isBn ? 'টার্গেট ডেলিভারি জোন (ঐচ্ছিক)' : 'Target Zones (optional)'}
							</label>
							<div class="flex flex-wrap gap-2">
								{#each zones as z}
									<button
										type="button"
										onclick={() => toggleZone(z.id)}
										class="px-3 py-1 rounded-full border text-[11px] font-semibold cursor-pointer {form.selected_zones.includes(z.id)
											? 'border-indigo-600 bg-indigo-50 text-indigo-700'
											: 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
									>
										{z.name}
									</button>
								{/each}
							</div>
						</div>
					{/if}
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
								min="0.01"
								step="0.01"
								inputmode="decimal"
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
			<div class="flex flex-wrap items-center justify-end gap-3">
				<a
					href="/admin/ads"
					class="px-5 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-bold transition-colors cursor-pointer"
				>
					{t('cancel')}
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="px-5 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold shadow-xs transition-all cursor-pointer"
				>
					{saving ? (t('saving')) : (t('save_changes'))}
				</Button>
				<Button
					type="button"
					disabled={saving}
					onclick={() => saveAdSet('creative')}
					class="px-5 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer inline-flex items-center gap-1.5"
				>
					<span>{childCreatives.length > 0 ? (isBn ? 'সেভ করে ক্রিয়েটিভে যান' : 'Save & Edit Creative') : (isBn ? 'সেভ করে ক্রিয়েটিভ বানান' : 'Save & Add Creative')}</span>
					<ArrowRight class="w-3.5 h-3.5" />
				</Button>
			</div>
		</form>

		<!-- Existing Creatives inside this Ad Set -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<Layers class="w-4 h-4 text-indigo-600" />
					<span>{isBn ? 'এই অ্যাড সেটের অধীনে থাকা ক্রিয়েটিভসমূহ' : 'Creatives in This Ad Set'} ({childCreatives.length})</span>
				</h2>
				<a
					href="/admin/ads/creatives/create?campaign_id={form.campaign_id}&ad_set_id={setId}"
					class="text-xs font-bold text-indigo-600 hover:underline flex items-center gap-1"
				>
					<Plus class="w-3.5 h-3.5" />
					{t('add_creative')}
				</a>
			</div>

			{#if childCreatives.length === 0}
				<p class="text-xs text-slate-500">
					{isBn ? 'এই অ্যাড সেটে এখনো কোনো ক্রিয়েটিভ নেই। উপরের "Save & Add Creative" বাটনে ক্লিক করে বানান।' : 'No creatives yet in this ad set.'}
				</p>
			{:else}
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					{#each childCreatives as cr}
						<div class="p-3.5 rounded-2xl border border-slate-200 bg-slate-50/70 flex items-center justify-between gap-3">
							<div class="min-w-0">
								<div class="text-xs font-bold text-slate-900 truncate">{cr.name}</div>
								<div class="text-[11px] text-slate-500 truncate mt-0.5">{cr.headline || cr.format} • <span class="uppercase font-mono">{cr.status}</span></div>
							</div>
							<div class="flex items-center gap-1.5 shrink-0">
								<a
									href="/admin/ads/creatives/{cr.id}"
									class="p-1.5 rounded-lg bg-white border border-slate-200 text-slate-600 hover:text-indigo-600"
									title={t('preview_ad')}
								>
									<Eye class="w-3.5 h-3.5" />
								</a>
								<a
									href="/admin/ads/creatives/{cr.id}/edit"
									class="px-3 py-1.5 rounded-xl bg-white border border-slate-200 hover:border-indigo-500 text-indigo-600 text-[11px] font-bold"
								>
									{isBn ? 'এডিট' : 'Edit'}
								</a>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</Card>
	{/if}
</div>
