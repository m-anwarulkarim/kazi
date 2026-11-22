<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Sparkles,
		DollarSign,
		Calendar,
		Image as ImageIcon,
		CheckCircle2,
		Smartphone,
		TrendingUp,
		Tag
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let adId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		name: '',
		type: 'sponsored_search',
		status: 'active',
		headline: '',
		body: '',
		media_url: '',
		cta_text: 'Order Now',
		cta_link: '/food',
		budget_total_bdt: 2000,
		budget_daily_bdt: 500,
		starts_at: '',
		ends_at: ''
	});

	onMount(async () => {
		try {
			const res = await api.get<any>(`/restaurants/my/ads/${adId}`);
			const data = res?.data || res;
			if (data) {
				const c = data.campaign || data;
				const cr = data.creative || {};
				form.name = c.name || '';
				form.type = c.type || 'sponsored_search';
				form.status = c.status || 'active';
				form.budget_total_bdt = (c.budget_total || 200000) / 100;
				form.budget_daily_bdt = (c.budget_daily || 50000) / 100;
				if (c.starts_at) form.starts_at = new Date(c.starts_at).toISOString().slice(0, 10);
				if (c.ends_at) form.ends_at = new Date(c.ends_at).toISOString().slice(0, 10);

				form.headline = cr.headline || '';
				form.body = cr.body || '';
				form.media_url = cr.media_url || '';
				form.cta_text = cr.cta_text || 'Order Now';
				form.cta_link = cr.cta_link || '/food';
			}
		} catch (err: any) {
			toast.error(isBn ? 'বিজ্ঞাপন লোড করা যায়নি' : 'Failed to load ad details');
		} finally {
			loading = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(isBn ? 'বিজ্ঞাপনের নাম দিন' : 'Enter ad name');
			return;
		}
		if (form.budget_daily_bdt > form.budget_total_bdt) {
			toast.error(isBn ? 'দৈনিক বাজেট মোট বাজেটের চেয়ে বেশি হতে পারে না' : 'Daily budget cannot exceed total budget');
			return;
		}

		saving = true;
		try {
			const payload = {
				name: form.name.trim(),
				status: form.status,
				budget_total_bdt: form.budget_total_bdt,
				budget_daily_bdt: form.budget_daily_bdt,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.media_url.trim() || undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined,
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			};

			await api.put(`/restaurants/my/ads/${adId}`, payload);
			toast.success(isBn ? 'বিজ্ঞাপন সফলভাবে আপডেট করা হয়েছে!' : 'Ad updated successfully!');
			goto('/merchant/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'বিজ্ঞাপন এডিট করুন' : 'Edit Ad'} — KAZI Merchant</title>
</svelte:head>

<div class="p-4 sm:p-6 lg:p-8 space-y-6 max-w-7xl mx-auto">
	<!-- Top Back Navigation -->
	<div class="flex items-center gap-3">
		<a
			href="/merchant/ads"
			class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Megaphone class="w-6 h-6 text-indigo-600" />
				{isBn ? 'বিজ্ঞাপন এডিট করুন (Edit Ad)' : 'Edit Ad Campaign'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn ? 'বাজেট, সময়সীমা, ব্যানার এবং আকর্ষণীয় টেক্সট পরিবর্তন করুন' : 'Update budget, dates, headlines, and creative media'}
			</p>
		</div>
	</div>

	{#if loading}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-12 text-center text-slate-400">
			<div class="w-8 h-8 border-3 border-indigo-600 border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			{isBn ? 'বিজ্ঞাপন ডাটা লোড হচ্ছে...' : 'Loading ad details...'}
		</Card>
	{:else}
		<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-12 gap-8">
			<!-- Left Form Column -->
			<div class="lg:col-span-7 space-y-6">
				<!-- Basic Details Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
					<div class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2">
						<Tag class="w-4 h-4 text-indigo-600" />
						{isBn ? 'ক্যাম্পেইনের নাম ও স্ট্যাটাস' : 'Campaign Basics'}
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-700">
							{isBn ? 'বিজ্ঞাপনের নাম' : 'Ad Campaign Name'}
						</label>
						<input
							type="text"
							bind:value={form.name}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'বিজ্ঞাপনের ধরন' : 'Placement Type'}
							</label>
							<div class="px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-100 text-xs font-bold text-slate-600 uppercase">
								{form.type.replace('_', ' ')}
							</div>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'স্ট্যাটাস' : 'Status'}
							</label>
							<select
								bind:value={form.status}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							>
								<option value="active">{isBn ? 'সক্রিয় (Active)' : 'Active'}</option>
								<option value="paused">{isBn ? 'পজ (Paused)' : 'Paused'}</option>
							</select>
						</div>
					</div>
				</Card>

				<!-- Budget & Schedule Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
					<div class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2">
						<DollarSign class="w-4 h-4 text-emerald-600" />
						{isBn ? 'বাজেট ও সময়সীমা' : 'Budget & Schedule'}
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'মোট বাজেট (৳)' : 'Total Budget (BDT)'}
							</label>
							<div class="relative">
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-sm font-bold text-slate-400">৳</span>
								<input
									type="number"
									min="100"
									step="50"
									bind:value={form.budget_total_bdt}
									class="w-full pl-8 pr-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-bold text-slate-900 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
								/>
							</div>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'দৈনিক বাজেট (৳)' : 'Daily Budget (BDT)'}
							</label>
							<div class="relative">
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-sm font-bold text-slate-400">৳</span>
								<input
									type="number"
									min="50"
									step="50"
									bind:value={form.budget_daily_bdt}
									class="w-full pl-8 pr-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-bold text-slate-900 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
								/>
							</div>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'শুরুর তারিখ' : 'Start Date'}
							</label>
							<input
								type="date"
								bind:value={form.starts_at}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'শেষের তারিখ' : 'End Date'}
							</label>
							<input
								type="date"
								bind:value={form.ends_at}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
						</div>
					</div>
				</Card>

				<!-- Creative Content Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
					<div class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2">
						<ImageIcon class="w-4 h-4 text-purple-600" />
						{isBn ? 'বিজ্ঞাপনের ব্যানার ও কনটেন্ট' : 'Ad Creative Copy & Media'}
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-700">
							{isBn ? 'প্রধান শিরোনাম (Headline)' : 'Ad Headline'}
						</label>
						<input
							type="text"
							bind:value={form.headline}
							placeholder={isBn ? 'যেমন: বিশেষ বিরিয়ানি কম্বো অফার!' : 'e.g. 50% Off Mega Biryani Feast'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-700">
							{isBn ? 'বিজ্ঞাপনের বিস্তারিত (Body Copy)' : 'Body Description'}
						</label>
						<textarea
							rows="3"
							bind:value={form.body}
							placeholder={isBn ? 'অফার সম্পর্কে বিস্তারিত লিখুন...' : 'Describe your offer...'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all resize-none"
						></textarea>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-700">
							{isBn ? 'ব্যানার ছবি / ইমেজ URL' : 'Banner Image URL'}
						</label>
						<input
							type="url"
							bind:value={form.media_url}
							placeholder="https://images.unsplash.com/..."
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'বাটনের লেখা (CTA Text)' : 'Call To Action (CTA)'}
							</label>
							<select
								bind:value={form.cta_text}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							>
								<option value="Order Now">{isBn ? 'অর্ডার করুন (Order Now)' : 'Order Now'}</option>
								<option value="View Menu">{isBn ? 'মেনু দেখুন (View Menu)' : 'View Menu'}</option>
								<option value="Get Offer">{isBn ? 'অফার নিন (Get Offer)' : 'Get Offer'}</option>
								<option value="Learn More">{isBn ? 'বিস্তারিত জানুন (Learn More)' : 'Learn More'}</option>
							</select>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-700">
								{isBn ? 'ক্লিক লিংক (Target Link)' : 'Target Route'}
							</label>
							<input
								type="text"
								bind:value={form.cta_link}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
						</div>
					</div>
				</Card>

				<!-- Submit Buttons -->
				<div class="flex items-center justify-end gap-3 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={() => goto('/merchant/ads')}
						class="rounded-xl px-5"
					>
						{isBn ? 'বাতিল' : 'Cancel'}
					</Button>
					<Button
						type="submit"
						disabled={saving}
						class="rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white font-bold px-6 shadow-sm shadow-indigo-500/25 cursor-pointer"
					>
						{#if saving}
							<div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></div>
							{isBn ? 'আপডেট হচ্ছে...' : 'Saving...'}
						{:else}
							<CheckCircle2 class="w-4 h-4 mr-2" />
							{isBn ? 'আপডেট সেভ করুন' : 'Save Changes'}
						{/if}
					</Button>
				</div>
			</div>

			<!-- Right Live Customer Mobile Phone Simulator Column -->
			<div class="lg:col-span-5 space-y-4">
				<div class="sticky top-20">
					<div class="flex items-center justify-between mb-3 px-1">
						<span class="text-xs font-bold text-slate-700 flex items-center gap-1.5">
							<Smartphone class="w-4 h-4 text-indigo-600" />
							{isBn ? 'লাইভ কাস্টমার অ্যাপ প্রিভিউ' : 'Live Customer App Simulator'}
						</span>
						<span class="text-[10px] font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-full border border-emerald-200">
							{isBn ? 'রিয়েল-টাইম' : 'Live Preview'}
						</span>
					</div>

					<!-- Mobile Phone Frame -->
					<div class="w-full max-w-[340px] mx-auto bg-slate-900 rounded-[44px] p-3 shadow-2xl ring-1 ring-slate-800">
						<!-- Speaker & Camera Dynamic Notch -->
						<div class="relative bg-slate-950 rounded-[34px] overflow-hidden border border-slate-800 min-h-[580px] flex flex-col justify-between">
							<div class="absolute top-2 left-1/2 -translate-x-1/2 w-24 h-4 bg-slate-900 rounded-full z-20 flex items-center justify-end px-2">
								<div class="w-2 h-2 rounded-full bg-slate-800"></div>
							</div>

							<!-- Mock SuperApp Header -->
							<div class="pt-8 px-4 pb-3 bg-white border-b border-slate-100 flex items-center justify-between">
								<div class="text-[11px] font-black text-indigo-600 tracking-tight">KAZI FOOD</div>
								<div class="text-[9px] text-slate-400 font-mono">12:45 PM</div>
							</div>

							<!-- Phone Screen Body -->
							<div class="flex-1 p-3 bg-slate-50 space-y-3 overflow-y-auto">
								<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
									{isBn ? 'স্পনসরড বিজ্ঞাপন স্লট' : 'Sponsored Placement'}
								</div>

								<!-- Sponsored Card Simulation -->
								<div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden transition-all">
									{#if form.media_url}
										<div class="relative h-36 bg-slate-100 overflow-hidden">
											<img
												src={form.media_url}
												alt="Ad Preview"
												class="w-full h-full object-cover"
												onerror={(e) => {
													(e.currentTarget as HTMLImageElement).src = 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=600';
												}}
											/>
											<span class="absolute top-2 left-2 text-[9px] font-extrabold uppercase px-1.5 py-0.5 rounded bg-black/60 text-white backdrop-blur-xs">
												{isBn ? 'স্পনসরড' : 'SPONSORED'}
											</span>
										</div>
									{:else}
										<div class="h-28 bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white relative">
											<span class="absolute top-2 left-2 text-[9px] font-extrabold uppercase px-1.5 py-0.5 rounded bg-black/40 text-white backdrop-blur-xs">
												SPONSORED
											</span>
											<Megaphone class="w-8 h-8 opacity-40" />
										</div>
									{/if}

									<div class="p-3.5 space-y-1.5">
										<div class="font-extrabold text-sm text-slate-900 leading-tight">
											{form.headline || (isBn ? 'আপনার বিজ্ঞাপনের শিরোনাম' : 'Your Ad Headline Here')}
										</div>
										<p class="text-[11px] text-slate-500 line-clamp-2 leading-relaxed">
											{form.body || (isBn ? 'এখানে অফারের আকর্ষণীয় বিবরণ দেখানো হবে যা ক্রেতাদের আকৃষ্ট করবে।' : 'Detailed promotional copy will appear here directly to your target customers.')}
										</p>
										<div class="pt-2 flex items-center justify-between border-t border-slate-100">
											<span class="text-[10px] font-bold text-indigo-600">
												৳{formatNumber(form.budget_daily_bdt)} / day
											</span>
											<span class="text-[10px] font-extrabold bg-indigo-600 text-white px-2.5 py-1 rounded-lg shadow-2xs">
												{form.cta_text || 'Order Now'}
											</span>
										</div>
									</div>
								</div>

								<!-- Context Mockup Items -->
								<div class="opacity-40 space-y-2 pointer-events-none">
									<div class="h-14 rounded-xl bg-slate-200 animate-pulse"></div>
									<div class="h-14 rounded-xl bg-slate-200 animate-pulse"></div>
								</div>
							</div>

							<!-- Phone Home Indicator -->
							<div class="py-2 flex justify-center bg-white border-t border-slate-100">
								<div class="w-28 h-1 bg-slate-300 rounded-full"></div>
							</div>
						</div>
					</div>
				</div>
			</div>
		</form>
	{/if}
</div>
