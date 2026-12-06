<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import AdminAdStepper from '$lib/components/ads/AdminAdStepper.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Target,
		Megaphone,
		Layers,
		CheckCircle2,
		Sliders,
		Users,
		Smartphone,
		MapPin,
		Clock,
		DollarSign,
		Sparkles,
		ShieldCheck,
		Globe
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let preselectedCampaignId = $derived(page.url.searchParams.get('campaign_id') || '');

	interface CampaignOption {
		id: string;
		name: string;
		merchant_name: string;
		merchant_id?: string;
	}

	interface ZoneOption {
		id: string;
		name: string;
	}

	interface CountryOption {
		code: string;
		name: string;
		currency?: string;
	}

	let campaigns = $state<CampaignOption[]>([]);
	let zones = $state<ZoneOption[]>([]);
	let countries = $state<CountryOption[]>([]);
	let loadingData = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		campaign_id: '',
		name: '',
		status: 'active',
		bid_model: 'cpc', // 'cpc' | 'cpm' | 'cpa'
		bid_amount_bdt: 12,
		budget_type: 'daily', // 'daily' | 'lifetime'
		budget_bdt: 1500,
		audience_type: 'core', // 'core' | 'behavioral' | 'retargeting' | 'lookalike'
		placements: ['sponsored_search', 'banner'],
		target_country_mode: 'all', // 'all' (Worldwide) | 'specific' (Specific Countries)
		selected_countries: ['BD'] as string[],
		selected_zones: [] as string[],
		devices: ['android', 'ios'],
		user_segment: 'all',
		starts_at: new Date().toISOString().slice(0, 10),
		ends_at: new Date(Date.now() + 14 * 24 * 3600 * 1000).toISOString().slice(0, 10)
	});

	const PLACEMENT_OPTIONS = [
		{ id: 'sponsored_search', label: 'সার্চের শীর্ষে (Sponsored Search)', desc: 'ইউজার যখন খাবার বা স্টোর সার্চ করবে তখন সবার উপরে আসবে।' },
		{ id: 'banner', label: 'হোমপেজ ব্যানার (Home Banner)', desc: 'অ্যাপের হোমস্ক্রিনের প্রধান ব্যানার স্লাইডারে শো করবে।' },
		{ id: 'featured', label: 'ফিচার্ড স্পট (Featured Listing)', desc: 'রেস্টুরেন্ট বা মার্থ লিস্টের শুরুর দিকে হাইলাইট ব্যাজ সহ।' },
		{ id: 'checkout', label: 'চেকআউট ক্রস-সেল (Checkout Suggestion)', desc: 'অর্ডার কনফার্ম করার সময় "এটাও নিন" সাজেশনে আসবে।' },
		{ id: 'notification_push', label: 'স্পনসর্ড পুশ নোটিফিকেশন (Push Ad)', desc: 'টার্গেটেড কাস্টমারের ফোনে সরাসরি নোটিফিকেশন যাবে।' },
		{ id: 'category_takeover', label: 'ক্যাটাগরি টেকওভার (Category Top)', desc: 'নির্দিষ্ট ক্যাটাগরি ব্রাউজ করার সময় সবার উপরে ব্যানার হিসেবে।' }
	];

	onMount(async () => {
		try {
			const [campRes, zoneRes, countryRes] = await Promise.all([
				api.get<any>('/admin/ads/campaigns?limit=50').catch(() => null),
				api.get<any>('/admin/zones').catch(() => null),
				api.get<any>('/config/countries').catch(() => null)
			]);

			const campData = campRes?.data || campRes;
			const campList = campData?.campaigns || (Array.isArray(campData) ? campData : []);
			if (Array.isArray(campList)) {
				campaigns = campList;
				if (preselectedCampaignId) {
					form.campaign_id = preselectedCampaignId;
				} else if (campaigns.length > 0) {
					form.campaign_id = campaigns[0].id;
				}
			}

			const zoneData = zoneRes?.data || zoneRes;
			const zoneList = Array.isArray(zoneData) ? zoneData : (zoneData?.zones || []);
			if (Array.isArray(zoneList)) {
				zones = zoneList;
			}

			const countryData = countryRes?.data || (Array.isArray(countryRes) ? countryRes : []);
			if (Array.isArray(countryData) && countryData.length > 0) {
				countries = countryData;
			} else {
				countries = [
					{ code: 'BD', name: 'Bangladesh', currency: 'BDT' },
					{ code: 'GB', name: 'United Kingdom', currency: 'GBP' },
					{ code: 'US', name: 'United States', currency: 'USD' }
				];
			}
		} catch (e) {
			// ignore fallback
		} finally {
			loadingData = false;
		}
	});

	function togglePlacement(id: string) {
		if (form.placements.includes(id)) {
			if (form.placements.length > 1) {
				form.placements = form.placements.filter((p) => p !== id);
			} else {
				toast.error(t('select_at_least_one_placement'));
			}
		} else {
			form.placements = [...form.placements, id];
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.campaign_id) {
			toast.error(t('please_select_a_campaign'));
			return;
		}
		if (!form.name.trim()) {
			toast.error(t('please_enter_ad_set_name'));
			return;
		}

		saving = true;
		try {
			const selCamp = campaigns.find((c) => c.id === form.campaign_id);
			const payload: any = {
				campaign_id: form.campaign_id,
				merchant_id: selCamp?.merchant_id,
				name: form.name.trim(),
				status: form.status,
				bid_model: form.bid_model,
				bid_amount: Math.round(form.bid_amount_bdt * 100),
				budget_type: form.budget_type,
				budget: Math.round(form.budget_bdt * 100),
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
			};

			const res = (await api.post<any>('/admin/ads/ad-sets', payload)) as any;
			const createdSetId = res?.data?.id || res?.id || '';
			toast.success(
				isBn
					? 'ধাপ ২ (Ad Set) সম্পন্ন! এখন ধাপ ৩ (Ad Creative) তৈরি করুন।'
					: 'Step 2 (Ad Set) saved! Moving to Step 3 (Ad Creative)...'
			);
			const nextParams = new URLSearchParams({
				campaign_id: form.campaign_id,
				wizard: '1'
			});
			if (createdSetId) nextParams.set('ad_set_id', createdSetId);
			goto(`/admin/ads/creatives/create?${nextParams.toString()}`);
		} catch (err: any) {
			toast.error(err.message || 'Failed to create ad set');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('create_ad_set_23')} — KAZI Admin</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6 pb-20">
	<!-- Back Header -->
	<div class="flex items-center gap-3">
		<a
			href="/admin/ads"
			class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Target class="w-6 h-6 text-indigo-600" />
				{t('create_new_ad_set_level_2')}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{t('set_target_audience_placements_bidding_model_and_s')}
			</p>
		</div>
	</div>

	<AdminAdStepper currentStep={2} />

	<!-- Form Layout with Right Sidebar Meter -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- Left Main Configuration Area (2 Cols) -->
		<div class="lg:col-span-2 space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-6">
				<!-- Campaign Picker -->
				<div class="space-y-1.5">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('parent_campaign')}
					</label>
					<select
						bind:value={form.campaign_id}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					>
						<option value="">{t('select_campaign')}</option>
						{#each campaigns as c}
							<option value={c.id}>{c.name} ({c.merchant_name})</option>
						{/each}
					</select>
				</div>

				<!-- Ad Set Name -->
				<div class="space-y-1.5 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('ad_set_name')}
					</label>
					<input
						type="text"
						bind:value={form.name}
						placeholder={t('eg_dhanmondi_foodies_android')}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					/>
				</div>

				<!-- Placements Grid -->
				<div class="space-y-3 pt-2 border-t border-slate-100">
					<div class="flex items-center justify-between">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{t('placements_delivery_locations')}
						</label>
						<span class="text-[11px] font-bold text-indigo-600 font-mono">{form.placements.length} selected</span>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
						{#each PLACEMENT_OPTIONS as p}
							{@const selected = form.placements.includes(p.id)}
							<button
								type="button"
								onclick={() => togglePlacement(p.id)}
								class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer flex items-start gap-3 {selected
									? 'border-indigo-600 bg-indigo-50/50 shadow-2xs ring-1 ring-indigo-500/20'
									: 'border-slate-200 hover:border-slate-300 bg-slate-50/40'}"
							>
								<div class="w-5 h-5 rounded-md border flex items-center justify-center shrink-0 mt-0.5 {selected ? 'bg-indigo-600 border-indigo-600 text-white' : 'border-slate-300 bg-white'}">
									{#if selected}
										<CheckCircle2 class="w-3.5 h-3.5" />
									{/if}
								</div>
								<div>
									<div class="text-xs font-bold text-slate-900">{p.label}</div>
									<div class="text-[11px] text-slate-500 mt-0.5 leading-snug">{p.desc}</div>
								</div>
							</button>
						{/each}
					</div>
				</div>

				<!-- Audience Targeting (Tabs) -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('audience_targeting')}
					</label>

					<div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
						{#each [
							{ id: 'core', label: 'কোর অডিয়েন্স', sub: 'এলাকা ও ডিভাইস' },
							{ id: 'behavioral', label: 'আচরণভিত্তিক', sub: 'পূর্ববর্তী অর্ডার' },
							{ id: 'retargeting', label: 'রিটার্গেটিং', sub: 'ভিজিট কিন্তু অর্ডার নেই' },
							{ id: 'lookalike', label: 'লুকঅ্যালাইক', sub: 'অনুরূপ ক্রেতা' }
						] as aud}
							<button
								type="button"
								onclick={() => (form.audience_type = aud.id)}
								class="p-3 rounded-2xl border text-center transition-all cursor-pointer {form.audience_type === aud.id
									? 'border-indigo-600 bg-indigo-50 text-indigo-700 font-bold'
									: 'border-slate-200 hover:bg-slate-50 text-slate-600'}"
							>
								<div class="text-xs font-bold">{aud.label}</div>
								<div class="text-[10px] text-slate-400 mt-0.5">{aud.sub}</div>
							</button>
						{/each}
					</div>

					<!-- Targeting Details Box -->
					<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-3">
						{#if form.audience_type === 'core'}
							<!-- Country Targeting -->
							<div class="space-y-2 pb-3 border-b border-slate-200/80">
								<div class="flex items-center justify-between">
									<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
										<Globe class="w-4 h-4 text-indigo-600" />
										<span>দেশভিত্তিক টার্গেটিং (Target Countries)</span>
									</div>
									<span class="text-[11px] font-semibold text-slate-500">
										{form.target_country_mode === 'all' ? 'সারা বিশ্বে (Worldwide)' : `${form.selected_countries.length} টি দেশ সিলেক্টেড`}
									</span>
								</div>

								<div class="grid grid-cols-2 gap-2">
									<button
										type="button"
										onclick={() => { form.target_country_mode = 'all'; }}
										class="p-2.5 rounded-xl border text-left cursor-pointer transition-all {form.target_country_mode === 'all'
											? 'border-indigo-600 bg-indigo-50/70 text-indigo-900 font-bold'
											: 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'}"
									>
										<div class="text-xs font-bold flex items-center gap-1.5">
											<Globe class="w-3.5 h-3.5 text-indigo-600 shrink-0" />
											<span>সব দেশ (Global / Worldwide)</span>
										</div>
										<div class="text-[10px] text-slate-500 mt-0.5">সব দেশের অ্যাপ ব্যবহারকারীদের দেখানো হবে</div>
									</button>
									<button
										type="button"
										onclick={() => { form.target_country_mode = 'specific'; }}
										class="p-2.5 rounded-xl border text-left cursor-pointer transition-all {form.target_country_mode === 'specific'
											? 'border-indigo-600 bg-indigo-50/70 text-indigo-900 font-bold'
											: 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'}"
									>
										<div class="text-xs font-bold flex items-center gap-1.5">
											<MapPin class="w-3.5 h-3.5 text-indigo-600 shrink-0" />
											<span>নির্দিষ্ট দেশসমূহ (Specific Countries)</span>
										</div>
										<div class="text-[10px] text-slate-500 mt-0.5">শুধু বাছাইকৃত দেশের ব্যবহারকারীদের দেখানো হবে</div>
									</button>
								</div>

								{#if form.target_country_mode === 'specific'}
									<div class="pt-2 flex flex-wrap gap-2">
										{#each countries as c}
											{@const checked = form.selected_countries.includes(c.code)}
											<button
												type="button"
												onclick={() => {
													if (checked) {
														if (form.selected_countries.length > 1) {
															form.selected_countries = form.selected_countries.filter((code) => code !== c.code);
														} else {
															toast.warning('অন্তত একটি দেশ সিলেক্ট রাখতে হবে');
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

							<!-- Service Zones -->
							<div class="space-y-2 pt-1">
								<div class="flex items-center justify-between">
									<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
										<MapPin class="w-4 h-4 text-indigo-600" />
										<span>{t('target_service_zones')}</span>
									</div>
									<span class="text-[11px] text-slate-500">
										{form.selected_zones.length > 0 ? `${form.selected_zones.length} জোন সিলেক্টেড` : 'সব জোনে সক্রিয় (All Zones)'}
									</span>
								</div>
								<div class="flex flex-wrap gap-2">
									{#each zones as z}
										{@const checked = form.selected_zones.includes(z.id)}
										<button
											type="button"
											onclick={() => {
												if (checked) form.selected_zones = form.selected_zones.filter((zid) => zid !== z.id);
												else form.selected_zones = [...form.selected_zones, z.id];
											}}
											class="px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {checked
												? 'bg-indigo-600 text-white border-indigo-600 shadow-2xs'
												: 'bg-white text-slate-700 border-slate-200 hover:bg-slate-100'}"
										>
											{z.name}
										</button>
									{/each}
									{#if zones.length === 0}
										<span class="text-xs text-slate-400">{t('active_across_all_zones')}</span>
									{/if}
								</div>
							</div>
						{:else if form.audience_type === 'behavioral'}
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Users class="w-4 h-4 text-indigo-600" />
								<span>{t('user_behavior_segment')}</span>
							</div>
							<select
								bind:value={form.user_segment}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-white text-xs font-medium text-slate-800"
							>
								<option value="all">{t('all_active_users')}</option>
								<option value="active_7d">{t('ordered_in_last_7_days')}</option>
								<option value="cart_abandoners">{t('cart_abandoners')}</option>
								<option value="high_value">{t('high_value_10_orders')}</option>
							</select>
						{:else if form.audience_type === 'retargeting'}
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Clock class="w-4 h-4 text-indigo-600" />
								<span>{t('retargeting_window')}</span>
							</div>
							<p class="text-xs text-slate-600">
								{t('reengage_users_who_viewed_this_storemenu_but_left')}
							</p>
						{:else}
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Sparkles class="w-4 h-4 text-indigo-600" />
								<span>{t('ai_lookalike_audience')}</span>
							</div>
							<p class="text-xs text-slate-600">
								{t('matches_top_25_highest_converting_customer_profile')}
							</p>
						{/if}
					</div>
				</div>

				<!-- Bidding & Budget -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('bidding_model_budget')}
					</label>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
						<!-- CPC -->
						<button
							type="button"
							onclick={() => (form.bid_model = 'cpc')}
							class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer {form.bid_model === 'cpc'
								? 'border-indigo-600 bg-indigo-50/60 shadow-2xs font-bold'
								: 'border-slate-200 hover:bg-slate-50 text-slate-700'}"
						>
							<div class="text-xs font-extrabold text-slate-900 uppercase">CPC (Cost Per Click)</div>
							<div class="text-[11px] text-slate-500 mt-0.5">{t('pay_per_link_click')}</div>
						</button>

						<!-- CPM -->
						<button
							type="button"
							onclick={() => (form.bid_model = 'cpm')}
							class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer {form.bid_model === 'cpm'
								? 'border-indigo-600 bg-indigo-50/60 shadow-2xs font-bold'
								: 'border-slate-200 hover:bg-slate-50 text-slate-700'}"
						>
							<div class="text-xs font-extrabold text-slate-900 uppercase">CPM (Cost Per 1,000)</div>
							<div class="text-[11px] text-slate-500 mt-0.5">{t('pay_per_1k_views')}</div>
						</button>

						<!-- CPA -->
						<button
							type="button"
							onclick={() => (form.bid_model = 'cpa')}
							class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer {form.bid_model === 'cpa'
								? 'border-indigo-600 bg-indigo-50/60 shadow-2xs font-bold'
								: 'border-slate-200 hover:bg-slate-50 text-slate-700'}"
						>
							<div class="text-xs font-extrabold text-slate-900 uppercase">CPA (Cost Per Action)</div>
							<div class="text-[11px] text-slate-500 mt-0.5">{t('pay_per_order')}</div>
						</button>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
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
								{t('daily_budget_bdt')}
							</label>
							<input
								type="number"
								min="100"
								step="100"
								bind:value={form.budget_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
							/>
						</div>
					</div>
				</div>

				<!-- Schedule -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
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
				</div>
			</Card>

			<!-- Submit Button Bar -->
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
					{saving ? (t('saving')) : (t('create_ad_set_23'))}
				</Button>
			</div>
		</div>

		<!-- Right Audience Reach Meter (Meta Style) -->
		<div class="space-y-4">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-5 sticky top-6">
				<div class="flex items-center gap-2 pb-3 border-b border-slate-100">
					<Users class="w-4 h-4 text-indigo-600" />
					<h3 class="text-xs font-bold text-slate-900 uppercase tracking-wider">
						{t('audience_definition')}
					</h3>
				</div>

				<div class="py-4 space-y-4">
					<!-- Gauge Meter -->
					<div class="space-y-1.5">
						<div class="flex items-center justify-between text-[11px] font-bold">
							<span class="text-slate-500">{t('reach_gauge')}</span>
							<span class="text-emerald-600 font-extrabold">{t('great_size')}</span>
						</div>
						<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden flex">
							<div class="w-1/4 h-full bg-amber-400"></div>
							<div class="w-2/4 h-full bg-emerald-500"></div>
							<div class="w-1/4 h-full bg-indigo-500"></div>
						</div>
						<div class="flex justify-between text-[9px] text-slate-400 font-semibold">
							<span>{t('specific')}</span>
							<span>{t('aigov_filter_balanced')}</span>
							<span>{t('broad')}</span>
						</div>
					</div>

					<!-- Estimated Daily Results -->
					<div class="p-3.5 rounded-2xl bg-indigo-50/60 border border-indigo-100/80 space-y-2">
						<div class="text-[11px] font-bold text-indigo-900 uppercase tracking-wider">
							{t('estimated_daily_results')}
						</div>
						<div class="flex items-center justify-between">
							<span class="text-xs text-slate-600">{t('daily_reach')}</span>
							<span class="text-xs font-bold font-mono text-slate-900">
								{formatNumber(Math.round(form.budget_bdt * 8.5))} - {formatNumber(Math.round(form.budget_bdt * 14.2))}
							</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-xs text-slate-600">{t('daily_link_clicks')}</span>
							<span class="text-xs font-bold font-mono text-indigo-600">
								{formatNumber(Math.round(form.budget_bdt / (form.bid_amount_bdt || 10)))} - {formatNumber(Math.round(form.budget_bdt * 1.5 / (form.bid_amount_bdt || 10)))}
							</span>
						</div>
					</div>

					<!-- Selected Summary Checklist -->
					<div class="space-y-2 pt-2 text-xs">
						<div class="flex items-center gap-2 text-slate-600">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>{t('bidding')} <strong class="text-slate-900 uppercase font-mono">{form.bid_model}</strong></span>
						</div>
						<div class="flex items-center gap-2 text-slate-600">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>{t('placements')} <strong class="text-slate-900 font-mono">{form.placements.length} active</strong></span>
						</div>
						<div class="flex items-center gap-2 text-slate-600">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>{t('daily')} <strong class="text-slate-900 font-mono">{formatPrice(form.budget_bdt)}</strong></span>
						</div>
					</div>
				</div>
			</Card>
		</div>
	</form>
</div>
