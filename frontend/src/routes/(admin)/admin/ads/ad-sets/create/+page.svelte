<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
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
		ShieldCheck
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

	let campaigns = $state<CampaignOption[]>([]);
	let zones = $state<ZoneOption[]>([]);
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
			const [campRes, zoneRes] = await Promise.all([
				api.get<any>('/admin/ads/campaigns?status=active&limit=50').catch(() => null),
				api.get<any>('/admin/zones').catch(() => null)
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
				toast.error(isBn ? 'কমপক্ষে একটি প্লেসমেন্ট সিলেক্ট করতে হবে' : 'Select at least one placement');
			}
		} else {
			form.placements = [...form.placements, id];
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.campaign_id) {
			toast.error(isBn ? 'একটি ক্যাম্পেইন নির্বাচন করুন' : 'Please select a campaign');
			return;
		}
		if (!form.name.trim()) {
			toast.error(isBn ? 'অ্যাড সেটের নাম দিন' : 'Please enter ad set name');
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
					zones: form.selected_zones,
					devices: form.devices,
					segment: form.user_segment
				},
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			};

			await api.post('/admin/ads/ad-sets', payload);
			toast.success(isBn ? 'অ্যাড সেট তৈরি সম্পন্ন হয়েছে!' : 'Ad Set created successfully!');
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to create ad set');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'নতুন অ্যাড সেট তৈরি' : 'Create Ad Set'} — KAZI Admin</title>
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
				{isBn ? 'নতুন অ্যাড সেট তৈরি করুন (Level 2: Targeting & Delivery)' : 'Create New Ad Set (Level 2)'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn ? 'টার্গেটিং অডিয়েন্স, বিজ্ঞাপনের প্লেসমেন্ট, এবং CPC/CPM বিডিং ও বাজেট নির্ধারণ করুন।' : 'Set target audience, placements, bidding model, and schedule'}
			</p>
		</div>
	</div>

	<!-- Form Layout with Right Sidebar Meter -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- Left Main Configuration Area (2 Cols) -->
		<div class="lg:col-span-2 space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-6">
				<!-- Campaign Picker -->
				<div class="space-y-1.5">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? 'মূল ক্যাম্পেইন বেছে নিন' : 'Parent Campaign'}
					</label>
					<select
						bind:value={form.campaign_id}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					>
						<option value="">{isBn ? '-- ক্যাম্পেইন নির্বাচন করুন --' : '-- Select Campaign --'}</option>
						{#each campaigns as c}
							<option value={c.id}>{c.name} ({c.merchant_name})</option>
						{/each}
					</select>
				</div>

				<!-- Ad Set Name -->
				<div class="space-y-1.5 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? 'অ্যাড সেটের নাম' : 'Ad Set Name'}
					</label>
					<input
						type="text"
						bind:value={form.name}
						placeholder={isBn ? 'যেমন: ধানমন্ডি ফুড লাভার্স (অ্যান্ড্রয়েড)' : 'e.g. Dhanmondi Foodies - Android'}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					/>
				</div>

				<!-- Placements Grid -->
				<div class="space-y-3 pt-2 border-t border-slate-100">
					<div class="flex items-center justify-between">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'প্লেসমেন্টসমূহ (কোথায় দেখাবে)' : 'Placements (Delivery Locations)'}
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
						{isBn ? 'অডিয়েন্স টার্গেটিং ধরন (Audience Type)' : 'Audience Targeting'}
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
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<MapPin class="w-4 h-4 text-indigo-600" />
								<span>{isBn ? 'টার্গেট সার্ভিস জোন / এলাকা' : 'Target Service Zones'}</span>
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
									<span class="text-xs text-slate-400">{isBn ? 'সমস্ত এলাকায় স্বয়ংক্রিয়ভাবে সক্রিয়' : 'Active across all zones'}</span>
								{/if}
							</div>
						{:else if form.audience_type === 'behavioral'}
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Users class="w-4 h-4 text-indigo-600" />
								<span>{isBn ? 'ব্যবহারকারীর আচরণভিত্তিক সেগমেন্ট' : 'User Behavior Segment'}</span>
							</div>
							<select
								bind:value={form.user_segment}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-white text-xs font-medium text-slate-800"
							>
								<option value="all">{isBn ? 'সকল সক্রিয় ইউজার' : 'All active users'}</option>
								<option value="active_7d">{isBn ? 'বিগত ৭ দিনে অর্ডার দেওয়া কাস্টমার' : 'Ordered in last 7 days'}</option>
								<option value="cart_abandoners">{isBn ? 'কার্টে খাবার রেখে অর্ডার না করা ইউজার' : 'Cart abandoners'}</option>
								<option value="high_value">{isBn ? 'হাই-ভ্যালু কাস্টমার (১০+ অর্ডার)' : 'High value (10+ orders)'}</option>
							</select>
						{:else if form.audience_type === 'retargeting'}
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Clock class="w-4 h-4 text-indigo-600" />
								<span>{isBn ? 'রিটার্গেটিং উইন্ডো' : 'Retargeting Window'}</span>
							</div>
							<p class="text-xs text-slate-600">
								{isBn
									? 'যারা পূর্বে এই রেস্টুরেন্ট/প্রোডাক্ট পেজ ভিজিট করেছে কিন্তু অর্ডার দেয়নি, তাদেরকে পুনরায় আকর্ষণ করুন।'
									: 'Re-engage users who viewed this store/menu but left without checking out.'}
							</p>
						{:else}
							<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<Sparkles class="w-4 h-4 text-indigo-600" />
								<span>{isBn ? 'AI লুকঅ্যালাইক অডিয়েন্স' : 'AI Lookalike Audience'}</span>
							</div>
							<p class="text-xs text-slate-600">
								{isBn
									? 'এই মার্চেন্টের সেরা ২৫% কাস্টমারের সাথে আচরণগত মিল থাকা শীর্ষ নতুন ইউজারদের চিহ্নিত করা হয়েছে।'
									: 'Matches top 25% highest converting customer profiles.'}
							</p>
						{/if}
					</div>
				</div>

				<!-- Bidding & Budget -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? 'বিডিং মডেল ও বাজেট' : 'Bidding Model & Budget'}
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
							<div class="text-[11px] text-slate-500 mt-0.5">{isBn ? 'প্রতি ক্লিকে টাকা কাটবে' : 'Pay per link click'}</div>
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
							<div class="text-[11px] text-slate-500 mt-0.5">{isBn ? 'প্রতি ১০০০ ভিউতে টাকা কাটবে' : 'Pay per 1k views'}</div>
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
							<div class="text-[11px] text-slate-500 mt-0.5">{isBn ? 'সরাসরি অর্ডার হলে কাটবে' : 'Pay per order'}</div>
						</button>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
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
								{isBn ? 'দৈনিক বাজেট (Daily Budget BDT)' : 'Daily Budget (BDT)'}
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
						<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'শুরুর তারিখ' : 'Start Date'}</label>
						<input
							type="date"
							bind:value={form.starts_at}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'শেষের তারিখ' : 'End Date'}</label>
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
					{isBn ? 'বাতিল' : 'Cancel'}
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="px-6 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer"
				>
					{saving ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'অ্যাড সেট তৈরি করুন' : 'Create Ad Set')}
				</Button>
			</div>
		</div>

		<!-- Right Audience Reach Meter (Meta Style) -->
		<div class="space-y-4">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-5 sticky top-6">
				<div class="flex items-center gap-2 pb-3 border-b border-slate-100">
					<Users class="w-4 h-4 text-indigo-600" />
					<h3 class="text-xs font-bold text-slate-900 uppercase tracking-wider">
						{isBn ? 'আনুমানিক অডিয়েন্স সাইজ' : 'Audience Definition'}
					</h3>
				</div>

				<div class="py-4 space-y-4">
					<!-- Gauge Meter -->
					<div class="space-y-1.5">
						<div class="flex items-center justify-between text-[11px] font-bold">
							<span class="text-slate-500">{isBn ? 'অডিয়েন্স পরিধি' : 'Reach Gauge'}</span>
							<span class="text-emerald-600 font-extrabold">{isBn ? 'উপযুক্ত (Broad)' : 'Great Size'}</span>
						</div>
						<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden flex">
							<div class="w-1/4 h-full bg-amber-400"></div>
							<div class="w-2/4 h-full bg-emerald-500"></div>
							<div class="w-1/4 h-full bg-indigo-500"></div>
						</div>
						<div class="flex justify-between text-[9px] text-slate-400 font-semibold">
							<span>{isBn ? 'সীমিত' : 'Specific'}</span>
							<span>{isBn ? 'উপযুক্ত' : 'Balanced'}</span>
							<span>{isBn ? 'বিস্তৃত' : 'Broad'}</span>
						</div>
					</div>

					<!-- Estimated Daily Results -->
					<div class="p-3.5 rounded-2xl bg-indigo-50/60 border border-indigo-100/80 space-y-2">
						<div class="text-[11px] font-bold text-indigo-900 uppercase tracking-wider">
							{isBn ? 'দৈনিক আনুমানিক ফলাফল' : 'Estimated Daily Results'}
						</div>
						<div class="flex items-center justify-between">
							<span class="text-xs text-slate-600">{isBn ? 'দৈনিক ইমপ্রেশন:' : 'Daily Reach:'}</span>
							<span class="text-xs font-bold font-mono text-slate-900">
								{formatNumber(Math.round(form.budget_bdt * 8.5))} - {formatNumber(Math.round(form.budget_bdt * 14.2))}
							</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-xs text-slate-600">{isBn ? 'দৈনিক লিংক ক্লিক:' : 'Daily Link Clicks:'}</span>
							<span class="text-xs font-bold font-mono text-indigo-600">
								{formatNumber(Math.round(form.budget_bdt / (form.bid_amount_bdt || 10)))} - {formatNumber(Math.round(form.budget_bdt * 1.5 / (form.bid_amount_bdt || 10)))}
							</span>
						</div>
					</div>

					<!-- Selected Summary Checklist -->
					<div class="space-y-2 pt-2 text-xs">
						<div class="flex items-center gap-2 text-slate-600">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>{isBn ? 'বিডিং:' : 'Bidding:'} <strong class="text-slate-900 uppercase font-mono">{form.bid_model}</strong></span>
						</div>
						<div class="flex items-center gap-2 text-slate-600">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>{isBn ? 'প্লেসমেন্ট:' : 'Placements:'} <strong class="text-slate-900 font-mono">{form.placements.length} active</strong></span>
						</div>
						<div class="flex items-center gap-2 text-slate-600">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>{isBn ? 'দৈনিক বাজেট:' : 'Daily:'} <strong class="text-slate-900 font-mono">{formatPrice(form.budget_bdt)}</strong></span>
						</div>
					</div>
				</div>
			</Card>
		</div>
	</form>
</div>
