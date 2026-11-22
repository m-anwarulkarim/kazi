<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Eye,
		MousePointerClick,
		ShoppingBag,
		Store,
		Calendar,
		DollarSign,
		Sparkles,
		CheckCircle2
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface StoreItem {
		id: string;
		name: string;
		business_name?: string;
		slug?: string;
	}

	let stores = $state<StoreItem[]>([]);
	let loadingStores = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		merchant_id: '',
		is_platform_wide: false,
		name: '',
		objective: 'traffic',
		buying_type: 'auction',
		budget_type: 'adset',
		budget_total_bdt: 5000,
		budget_daily_bdt: 1000,
		status: 'active',
		starts_at: new Date().toISOString().slice(0, 10),
		ends_at: new Date(Date.now() + 14 * 24 * 3600 * 1000).toISOString().slice(0, 10)
	});

	onMount(async () => {
		try {
			const res = await api.get<any>('/admin/stores');
			const list = res?.data || res?.stores || res?.merchants || (Array.isArray(res) ? res : []);
			if (Array.isArray(list)) {
				stores = list;
				if (stores.length > 0 && !form.merchant_id && !form.is_platform_wide) {
					form.merchant_id = stores[0].id;
				}
			}
		} catch (e) {
			// ignore fallback
		} finally {
			loadingStores = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(isBn ? 'ক্যাম্পেইনের নাম দিন' : 'Please enter campaign name');
			return;
		}
		if (!form.is_platform_wide && !form.merchant_id) {
			toast.error(isBn ? 'একটি মার্চেন্ট নির্বাচন করুন অথবা প্ল্যাটফর্ম-ওয়াইড বেছে নিন' : 'Select a merchant or platform-wide');
			return;
		}

		saving = true;
		try {
			const payload: any = {
				name: form.name.trim(),
				objective: form.objective,
				buying_type: form.buying_type,
				budget_type: form.budget_type,
				status: form.status,
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			};

			if (!form.is_platform_wide && form.merchant_id) {
				payload.merchant_id = form.merchant_id;
			}

			if (form.budget_type === 'campaign') {
				payload.budget_total = Math.round(form.budget_total_bdt * 100);
				payload.budget_daily = Math.round(form.budget_daily_bdt * 100);
			}

			await api.post('/admin/ads/campaigns', payload);
			toast.success(isBn ? 'ক্যাম্পেইন সফলভাবে তৈরি হয়েছে!' : 'Campaign created successfully!');
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to create campaign');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'নতুন ক্যাম্পেইন তৈরি' : 'Create Campaign'} — KAZI Admin</title>
</svelte:head>

<div class="max-w-4xl mx-auto space-y-6 pb-20">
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
				<Megaphone class="w-6 h-6 text-indigo-600" />
				{isBn ? 'নতুন ক্যাম্পেইন তৈরি করুন (Level 1: Campaign)' : 'Create New Campaign (Level 1)'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn ? 'ক্যাম্পেইনের মূল লক্ষ্য (Objective) এবং স্পনসর নির্বাচন করুন' : 'Define campaign objective, entity, and overall goal'}
			</p>
		</div>
	</div>

	<!-- Form Card -->
	<form onsubmit={handleSubmit} class="space-y-6">
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-8 space-y-6">
			<!-- Merchant Selection -->
			<div class="space-y-3">
				<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
					{isBn ? 'বিজ্ঞাপনের স্পনসর / মার্চেন্ট' : 'Ad Sponsor / Merchant'}
				</label>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<button
						type="button"
						onclick={() => {
							form.is_platform_wide = true;
							form.merchant_id = '';
						}}
						class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex items-center gap-3 {form.is_platform_wide
							? 'border-indigo-600 bg-indigo-50/50 shadow-xs'
							: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
					>
						<div class="w-10 h-10 rounded-xl bg-indigo-600 text-white flex items-center justify-center shrink-0">
							<Sparkles class="w-5 h-5" />
						</div>
						<div>
							<div class="text-sm font-bold text-slate-900">{isBn ? 'প্ল্যাটফর্ম-ওয়াইড (KAZI SuperApp)' : 'Platform-Wide (KAZI SuperApp)'}</div>
							<div class="text-xs text-slate-500">{isBn ? 'সুপারঅ্যাপ ব্র্যান্ডিং বা জেনেরিক প্রোমো' : 'SuperApp brand promotion'}</div>
						</div>
					</button>

					<button
						type="button"
						onclick={() => {
							form.is_platform_wide = false;
							if (!form.merchant_id && stores.length > 0) {
								form.merchant_id = stores[0].id;
							}
						}}
						class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex items-center gap-3 {!form.is_platform_wide
							? 'border-indigo-600 bg-indigo-50/50 shadow-xs'
							: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
					>
						<div class="w-10 h-10 rounded-xl bg-purple-600 text-white flex items-center justify-center shrink-0">
							<Store class="w-5 h-5" />
						</div>
						<div>
							<div class="text-sm font-bold text-slate-900">{isBn ? 'নির্দিষ্ট মার্চেন্ট / রেস্টুরেন্ট' : 'Specific Merchant / Store'}</div>
							<div class="text-xs text-slate-500">{isBn ? 'কোনো স্টোর বা পার্টনারের জন্য স্পনসর্ড' : 'Sponsored by merchant'}</div>
						</div>
					</button>
				</div>

				{#if !form.is_platform_wide}
					<div class="pt-2">
						<label class="block text-xs font-semibold text-slate-700 mb-1">
							{isBn ? 'মার্চেন্ট বেছে নিন' : 'Select Merchant'}
						</label>
						<select
							bind:value={form.merchant_id}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						>
							<option value="">{isBn ? '-- মার্চেন্ট সিলেক্ট করুন --' : '-- Select a Merchant --'}</option>
							{#each stores as st}
								<option value={st.id}>{st.business_name || st.name || 'Store'} ({st.slug || st.id.slice(0, 8)})</option>
							{/each}
						</select>
						{#if stores.length === 0 && !loadingStores}
							<p class="text-xs text-amber-600 mt-1.5">
								{isBn ? 'কোনো মার্চেন্ট পাওয়া যায়নি। আপনি প্ল্যাটফর্ম-ওয়াইড (KAZI SuperApp) বেছে নিতে পারেন।' : 'No merchants found. You can choose Platform-Wide (KAZI SuperApp).'}
							</p>
						{/if}
					</div>
				{/if}
			</div>

			<!-- Campaign Name -->
			<div class="space-y-1.5 pt-2 border-t border-slate-100">
				<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
					{isBn ? 'ক্যাম্পেইনের নাম' : 'Campaign Name'}
				</label>
				<input
					type="text"
					bind:value={form.name}
					placeholder={isBn ? 'যেমন: উইকেন্ড ধামাকা বিরিয়ানি ফেস্ট' : 'e.g. Weekend Foodie Mega Fest'}
					class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
				/>
			</div>

			<!-- Campaign Objective (Meta-Style 3 Cards) -->
			<div class="space-y-3 pt-2 border-t border-slate-100">
				<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
					{isBn ? 'ক্যাম্পেইনের মূল লক্ষ্য (Campaign Objective)' : 'Campaign Objective'}
				</label>
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
					<!-- Awareness Card -->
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
							<div class="text-sm font-bold text-slate-900">{isBn ? 'পরিচিতি (Awareness)' : 'Awareness'}</div>
							<p class="text-xs text-slate-500 mt-1">
								{isBn ? 'সর্বোচ্চ সংখ্যক মানুষের কাছে বিজ্ঞাপনটি প্রদর্শন করুন (Reach & Impressions)।' : 'Maximize reach and impressions to build brand awareness.'}
							</p>
						</div>
					</button>

					<!-- Traffic Card -->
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
							<div class="text-sm font-bold text-slate-900">{isBn ? 'ট্রাফিক (Traffic)' : 'Traffic'}</div>
							<p class="text-xs text-slate-500 mt-1">
								{isBn ? 'স্টোর বা প্রোডাক্ট পেজে সবচেয়ে বেশি ইউজার ক্লিক আনুন।' : 'Send more people to your store page or product menu.'}
							</p>
						</div>
					</button>

					<!-- Conversion Card -->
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
							<div class="text-sm font-bold text-slate-900">{isBn ? 'কনভার্সন (Conversion)' : 'Conversion'}</div>
							<p class="text-xs text-slate-500 mt-1">
								{isBn ? 'সরাসরি খাবার বা পণ্য অর্ডার করাতে অ্যালগরিদম অপটিমাইজ করুন।' : 'Optimize delivery for direct purchases and orders.'}
							</p>
						</div>
					</button>
				</div>
			</div>

			<!-- Dates & Status -->
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-2 border-t border-slate-100">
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
				<div>
					<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'প্রাথমিক স্ট্যাটাস' : 'Initial Status'}</label>
					<select
						bind:value={form.status}
						class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
					>
						<option value="active">{isBn ? 'সরাসরি চালু (Active)' : 'Active'}</option>
						<option value="paused">{isBn ? 'পজ করে রাখা (Paused)' : 'Paused'}</option>
						<option value="draft">{isBn ? 'ড্রাফট (Draft)' : 'Draft'}</option>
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
				{isBn ? 'বাতিল' : 'Cancel'}
			</a>
			<Button
				type="submit"
				disabled={saving}
				class="px-6 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer"
			>
				{saving ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'ক্যাম্পেইন তৈরি করুন' : 'Create Campaign')}
			</Button>
		</div>
	</form>
</div>
