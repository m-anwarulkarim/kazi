<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Image as ImageIcon,
		Smartphone,
		ExternalLink,
		Sparkles,
		CheckCircle2,
		Eye,
		MousePointerClick,
		Store
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let preselectedCampId = $derived(page.url.searchParams.get('campaign_id') || '');
	let preselectedSetId = $derived(page.url.searchParams.get('ad_set_id') || '');

	interface CampaignOption {
		id: string;
		name: string;
		merchant_id?: string;
		merchant_name: string;
	}

	interface AdSetOption {
		id: string;
		campaign_id: string;
		name: string;
	}

	let campaigns = $state<CampaignOption[]>([]);
	let adSets = $state<AdSetOption[]>([]);
	let loadingData = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		campaign_id: '',
		ad_set_id: '',
		name: '',
		status: 'active',
		format: 'single_image', // 'single_image' | 'carousel' | 'text_banner'
		headline: 'স্পেশাল উইকেন্ড ধামাকা ২৫% অফ!',
		body: 'সেরা স্বাদের গরম গরম কাচ্চি বিরিয়ানি ও স্পেশাল বোরহানি কম্বো অর্ডার করুন এখনই।',
		media_url: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80',
		cta_text: 'অর্ডার করুন (Order Now)',
		cta_link: '/food'
	});

	let filteredSets = $derived(adSets.filter((s) => s.campaign_id === form.campaign_id));

	onMount(async () => {
		try {
			const [campRes, setRes] = await Promise.all([
				api.get<any>('/admin/ads/campaigns?status=active&limit=50').catch(() => null),
				api.get<any>('/admin/ads/ad-sets?status=active&limit=100').catch(() => null)
			]);

			const campData = campRes?.data || campRes;
			const campList = campData?.campaigns || (Array.isArray(campData) ? campData : []);
			if (Array.isArray(campList)) {
				campaigns = campList;
				if (preselectedCampId) form.campaign_id = preselectedCampId;
				else if (campaigns.length > 0) form.campaign_id = campaigns[0].id;
			}

			const setData = setRes?.data || setRes;
			const setList = setData?.ad_sets || (Array.isArray(setData) ? setData : []);
			if (Array.isArray(setList)) {
				adSets = setList;
				if (preselectedSetId) form.ad_set_id = preselectedSetId;
				else if (filteredSets.length > 0) form.ad_set_id = filteredSets[0].id;
			}
		} catch (e) {
			// ignore fallback
		} finally {
			loadingData = false;
		}
	});

	function handleCampaignChange() {
		if (filteredSets.length > 0) {
			form.ad_set_id = filteredSets[0].id;
		} else {
			form.ad_set_id = '';
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.campaign_id) {
			toast.error(isBn ? 'ক্যাম্পেইন নির্বাচন করুন' : 'Select a campaign');
			return;
		}
		if (!form.ad_set_id) {
			toast.error(isBn ? 'অ্যাড সেট নির্বাচন করুন' : 'Select an ad set');
			return;
		}
		if (!form.name.trim()) {
			toast.error(isBn ? 'বিজ্ঞাপনের নাম দিন' : 'Enter ad name');
			return;
		}

		saving = true;
		try {
			const selCamp = campaigns.find((c) => c.id === form.campaign_id);
			const payload: any = {
				campaign_id: form.campaign_id,
				ad_set_id: form.ad_set_id,
				merchant_id: selCamp?.merchant_id,
				name: form.name.trim(),
				status: form.status,
				format: form.format,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.media_url.trim() || undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined
			};

			await api.post('/admin/ads/creatives', payload);
			toast.success(isBn ? 'বিজ্ঞাপন সফলভাবে তৈরি হয়েছে!' : 'Ad Creative created successfully!');
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to create ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'নতুন বিজ্ঞাপন তৈরি (Creative Studio)' : 'Create Ad Creative'} — KAZI Admin</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-6 pb-20">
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
				<Layers class="w-6 h-6 text-indigo-600" />
				{isBn ? 'বিজ্ঞাপন ও ক্রিয়েটিভ তৈরি (Level 3: Creative Studio)' : 'Create Ad Creative (Level 3)'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn ? 'ব্যানার, শিরোনাম, কপিরাইট টেক্সট এবং ডানপাশে লাইভ মোবাইল প্রিভিউ দেখুন।' : 'Visual creative, copy, call-to-action button, and live preview'}
			</p>
		</div>
	</div>

	<!-- 2-Column Layout: Form on Left (7 cols), Mobile Preview on Right (5 cols) -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
		<!-- Left: Form Controls (7 cols) -->
		<div class="lg:col-span-7 space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
				<!-- Campaign & Ad Set Link -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'ক্যাম্পেইন' : 'Campaign'}
						</label>
						<select
							bind:value={form.campaign_id}
							onchange={handleCampaignChange}
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						>
							{#each campaigns as c}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'অ্যাড সেট' : 'Ad Set'}
						</label>
						<select
							bind:value={form.ad_set_id}
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						>
							{#if filteredSets.length === 0}
								<option value="">{isBn ? '-- কোনো অ্যাড সেট নেই --' : '-- No Ad Sets in this Campaign --'}</option>
							{:else}
								{#each filteredSets as s}
									<option value={s.id}>{s.name}</option>
								{/each}
							{/if}
						</select>
					</div>
				</div>

				<!-- Ad Name -->
				<div class="space-y-1.5 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? 'বিজ্ঞাপনের নাম' : 'Ad Name'}
					</label>
					<input
						type="text"
						bind:value={form.name}
						placeholder={isBn ? 'যেমন: কাচ্চি কম্বো হিরো ব্যানার' : 'e.g. Biryani Hero Banner #1'}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
					/>
				</div>

				<!-- Creative Format Selector -->
				<div class="space-y-2 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? 'বিজ্ঞাপনের ফরম্যাট' : 'Ad Format'}
					</label>
					<div class="grid grid-cols-3 gap-2.5">
						{#each [
							{ id: 'single_image', label: 'সিঙ্গেল ইমেজ (Banner)' },
							{ id: 'carousel', label: 'ক্যারোসেল (Carousel)' },
							{ id: 'text_banner', label: 'টেক্সট ব্যানার (Text)' }
						] as fmt}
							<button
								type="button"
								onclick={() => (form.format = fmt.id)}
								class="p-3 rounded-2xl border text-center transition-all cursor-pointer font-bold text-xs {form.format === fmt.id
									? 'border-indigo-600 bg-indigo-50 text-indigo-700 shadow-2xs'
									: 'border-slate-200 hover:bg-slate-50 text-slate-600'}"
							>
								{fmt.label}
							</button>
						{/each}
					</div>
				</div>

				<!-- Media Image URL -->
				<div class="space-y-1.5 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? 'ব্যানার ইমেজ লিংক (Media URL)' : 'Banner Image URL'}
					</label>
					<input
						type="url"
						bind:value={form.media_url}
						placeholder="https://example.com/banner.jpg"
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
					/>
					<p class="text-[11px] text-slate-400">
						{isBn ? 'সুপারিশকৃত সাইজ: ১২০০x৬২৮ পিক্সেল (১৬:৯ ব্যানার) অথবা স্কয়ার ১০৮০x১০৮০।' : 'Recommended: 1200x628 banner or 1080x1080 square'}
					</p>
				</div>

				<!-- Headline & Copywriting -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'প্রধান শিরোনাম (Primary Headline)' : 'Headline'}
						</label>
						<input
							type="text"
							bind:value={form.headline}
							placeholder={isBn ? 'যেমন: উইকেন্ড ধামাকা ২৫% অফ!' : 'e.g. 25% Off This Weekend!'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-bold text-slate-900 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'বিস্তারিত অফার টেক্সট (Body Copy)' : 'Body Description'}
						</label>
						<textarea
							rows="3"
							bind:value={form.body}
							placeholder={isBn ? 'অফারের আকর্ষণীয় বিবরণ লিখুন...' : 'Describe your tempting offer...'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all resize-none"
						></textarea>
					</div>
				</div>

				<!-- CTA & Destination Link -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'কল-টু-অ্যাকশন (CTA)' : 'Call To Action'}
						</label>
						<select
							bind:value={form.cta_text}
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						>
							<option value="অর্ডার করুন (Order Now)">অর্ডার করুন (Order Now)</option>
							<option value="মেনু দেখুন (View Menu)">মেনু দেখুন (View Menu)</option>
							<option value="অফার নিন (Claim Offer)">অফার নিন (Claim Offer)</option>
							<option value="রেস্টুরেন্ট দেখুন (Visit Store)">রেস্টুরেন্ট দেখুন (Visit Store)</option>
						</select>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'ল্যান্ডিং লিংক (Target URL)' : 'Destination URL'}
						</label>
						<input
							type="text"
							bind:value={form.cta_link}
							placeholder="/food বা /stores/slug"
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						/>
					</div>
				</div>
			</Card>

			<!-- Submit Bar -->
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
					{saving ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'বিজ্ঞাপন প্রকাশ করুন' : 'Publish Ad')}
				</Button>
			</div>
		</div>

		<!-- Right: Realtime Mobile Phone Simulator (5 cols) -->
		<div class="lg:col-span-5 sticky top-6">
			<div class="text-center mb-3">
				<span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-slate-100 text-slate-700 text-[11px] font-bold">
					<Smartphone class="w-3.5 h-3.5 text-indigo-600" />
					<span>{isBn ? 'কাস্টমার অ্যাপ লাইভ প্রিভিউ' : 'Live Customer App Mockup'}</span>
				</span>
			</div>

			<!-- Smartphone Frame Mockup -->
			<div class="mx-auto w-[310px] h-[580px] bg-slate-900 rounded-[44px] p-3 shadow-2xl border-4 border-slate-700/80 relative flex flex-col justify-between overflow-hidden">
				<!-- Speaker & Camera Notch -->
				<div class="absolute top-4 left-1/2 -translate-x-1/2 w-24 h-4 bg-slate-900 rounded-full z-20 flex items-center justify-center">
					<div class="w-3 h-3 rounded-full bg-slate-800"></div>
				</div>

				<!-- Screen Inside -->
				<div class="w-full h-full bg-slate-50 rounded-[34px] overflow-hidden flex flex-col relative z-10 pt-7">
					<!-- App Header Bar -->
					<div class="px-3.5 py-2 bg-white border-b border-slate-100 flex items-center justify-between">
						<div class="flex items-center gap-1.5">
							<div class="w-2.5 h-2.5 rounded-full bg-indigo-600"></div>
							<span class="font-extrabold text-[11px] text-slate-900">KAZI FOOD</span>
						</div>
						<span class="text-[9px] font-bold text-slate-400 font-mono">10:45 AM</span>
					</div>

					<!-- Screen Body Content with Ad Banner -->
					<div class="flex-1 p-3 space-y-3 overflow-y-auto">
						<!-- Simulated App Feed Item -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
							{isBn ? 'আজকের বিশেষ আয়োজন' : 'Sponsored Feed'}
						</div>

						<!-- THE LIVE AD CARD IN SIMULATOR -->
						<div class="bg-white rounded-2xl border border-slate-200/90 shadow-sm overflow-hidden transition-all">
							<!-- Sponsored Label -->
							<div class="px-3 pt-2.5 pb-1.5 flex items-center justify-between">
								<div class="flex items-center gap-1.5">
									<div class="w-5 h-5 rounded-full bg-indigo-100 text-indigo-700 flex items-center justify-center text-[9px] font-black">
										K
									</div>
									<span class="text-[11px] font-bold text-slate-800">KAZI SuperApp</span>
								</div>
								<span class="text-[9px] font-bold uppercase tracking-wider px-1.5 py-0.2 rounded-sm bg-slate-100 text-slate-500 font-mono">
									{isBn ? 'স্পনসর্ড' : 'Sponsored'}
								</span>
							</div>

							<!-- Banner Image -->
							{#if form.media_url}
								<div class="w-full h-32 bg-slate-100 overflow-hidden relative">
									<img
										src={form.media_url}
										alt=""
										class="w-full h-full object-cover"
										onerror={(e) => {
											(e.currentTarget as HTMLImageElement).src = 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=500';
										}}
									/>
									<span class="absolute bottom-2 right-2 px-2 py-0.5 rounded-md bg-black/60 text-white text-[9px] font-bold backdrop-blur-xs">
										AD
									</span>
								</div>
							{/if}

							<!-- Copy & Headline -->
							<div class="p-3 space-y-1.5">
								<h4 class="text-xs font-black text-slate-900 leading-tight">
									{form.headline || (isBn ? 'শিরোনাম লিখুন...' : 'Enter headline...')}
								</h4>
								<p class="text-[10px] text-slate-600 line-clamp-2 leading-relaxed">
									{form.body || (isBn ? 'অফারের বিবরণ লিখুন...' : 'Enter description...')}
								</p>

								<!-- CTA Button -->
								<div class="pt-1.5">
									<div class="w-full py-1.5 px-3 rounded-xl bg-indigo-600 text-white text-[11px] font-bold text-center shadow-xs flex items-center justify-center gap-1.5">
										<span>{form.cta_text || 'Order Now'}</span>
										<ExternalLink class="w-3 h-3" />
									</div>
								</div>
							</div>
						</div>

						<!-- Simulated Bottom Dummy Feed -->
						<div class="p-2.5 rounded-xl bg-white border border-slate-100 opacity-60 space-y-1.5">
							<div class="w-20 h-2 bg-slate-200 rounded-sm"></div>
							<div class="w-full h-12 bg-slate-100 rounded-lg"></div>
						</div>
					</div>

					<!-- Mobile Bottom Navigation Bar -->
					<div class="h-10 bg-white border-t border-slate-100 flex items-center justify-around px-4">
						<div class="w-4 h-4 rounded-full bg-indigo-600"></div>
						<div class="w-4 h-4 rounded-full bg-slate-200"></div>
						<div class="w-4 h-4 rounded-full bg-slate-200"></div>
					</div>
				</div>

				<!-- Home Bar Indicator -->
				<div class="w-24 h-1 bg-slate-500 rounded-full mx-auto mt-1 z-20"></div>
			</div>
		</div>
	</form>
</div>
